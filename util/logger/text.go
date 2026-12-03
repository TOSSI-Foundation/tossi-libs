// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// Text writes any value for a log field the way a person wants to read it. Unlike fmt's %+v, it follows pointers to
// the values they point to (fmt shows a pointer inside a struct as an address such as 0xc000123456), leaves out the
// struct fields that are not set, and writes an error with its message and a value with a String method with it. It
// stops 4 levels deep and after 50 items of a list or a map.
func Text(v any) string {
	var b strings.Builder
	writeText(&b, reflect.ValueOf(v), 0)
	return b.String()
}

// Lazy is Text worked out only when a line is really written: zap writes a fmt.Stringer value by calling its String
// method at that moment. For DEBUG lines, whose values must cost (almost) nothing while DEBUG is off.
func Lazy(v any) fmt.Stringer {
	return lazyText{v}
}

type lazyText struct{ v any }

func (l lazyText) String() string { return Text(l.v) }

const (
	textMaxDepth = 4
	textMaxItems = 50
)

func writeText(b *strings.Builder, v reflect.Value, depth int) {
	if !v.IsValid() {
		b.WriteString("null")
		return
	}
	if (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) && v.IsNil() {
		b.WriteString("null")
		return
	}
	if v.CanInterface() {
		switch x := v.Interface().(type) {
		case error:
			b.WriteString(x.Error())
			return
		case fmt.Stringer:
			b.WriteString(x.String())
			return
		}
	}
	if depth > textMaxDepth {
		b.WriteString("...")
		return
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		writeText(b, v.Elem(), depth)
	case reflect.Struct:
		b.WriteString("{")
		t, first := v.Type(), true
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			if !t.Field(i).IsExported() || f.IsZero() {
				continue
			}
			if !first {
				b.WriteString(" ")
			}
			first = false
			b.WriteString(t.Field(i).Name + ":")
			writeText(b, f, depth+1)
		}
		b.WriteString("}")
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			fmt.Fprintf(b, "%x", v.Bytes())
			return
		}
		b.WriteString("[")
		for i := 0; i < v.Len(); i++ {
			if i == textMaxItems {
				fmt.Fprintf(b, " ...%d more", v.Len()-i)
				break
			}
			if i > 0 {
				b.WriteString(" ")
			}
			writeText(b, v.Index(i), depth+1)
		}
		b.WriteString("]")
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
		b.WriteString("map[")
		for i, k := range keys {
			if i == textMaxItems {
				fmt.Fprintf(b, " ...%d more", len(keys)-i)
				break
			}
			if i > 0 {
				b.WriteString(" ")
			}
			writeText(b, k, depth+1)
			b.WriteString(":")
			writeText(b, v.MapIndex(k), depth+1)
		}
		b.WriteString("]")
	default:
		if v.CanInterface() {
			fmt.Fprint(b, v.Interface())
		} else {
			fmt.Fprint(b, v)
		}
	}
}
