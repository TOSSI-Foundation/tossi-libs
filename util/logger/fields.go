// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// ObjectFields returns v as key-value fields for one log line: v is written as JSON, and each member of an object
// becomes its own field named key.member (config.access.ifname=ens1f0), in the order the JSON gives them. A whole
// configuration or rule is then readable on one line, without a Go %+v dump (which shows pointers as addresses). A
// value that is not an object is one field, key=value.
func ObjectFields(key string, v any) []any {
	raw, err := json.Marshal(v)
	if err != nil {
		return []any{key, fmt.Sprintf("%+v", v)}
	}
	return flatten(nil, key, raw)
}

// flatten adds the JSON value raw to fields under key, one field per member of an object, members of objects inside
// it as key.member.member. An empty object is one field, key={}; a JSON null is key=null.
func flatten(fields []any, key string, raw json.RawMessage) []any {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if t := bytes.TrimSpace(raw); len(t) > 0 && t[0] == '{' {
		if _, err := d.Token(); err == nil {
			members := 0
			for d.More() {
				tok, err := d.Token()
				if err != nil {
					break
				}
				var member json.RawMessage
				if err := d.Decode(&member); err != nil {
					break
				}
				name, _ := tok.(string)
				fields = flatten(fields, key+"."+name, member)
				members++
			}
			if members == 0 {
				fields = append(fields, key, "{}")
			}
			return fields
		}
	}
	var value any
	if err := d.Decode(&value); err != nil {
		return append(fields, key, string(raw))
	}
	if value == nil {
		value = "null"
	}
	return append(fields, key, value)
}
