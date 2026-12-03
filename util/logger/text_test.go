// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"errors"
	"net"
	"strings"
	"testing"
)

type testProblem struct {
	Title  *string
	Status *int32
	Cause  *string
	Detail string
	hidden int
}

func TestTextFollowsPointersAndLeavesOutUnsetFields(t *testing.T) {
	title, status, cause := "Not Found", int32(404), "USER_NOT_FOUND"
	p := &testProblem{Title: &title, Status: &status, Cause: &cause, hidden: 7}
	if got, want := Text(p), "{Title:Not Found Status:404 Cause:USER_NOT_FOUND}"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTextOfSmallValues(t *testing.T) {
	var nilProblem *testProblem
	for _, c := range []struct {
		in   any
		want string
	}{
		{nil, "null"},
		{nilProblem, "null"},
		{errors.New("context deadline exceeded"), "context deadline exceeded"},
		{net.ParseIP("10.1.1.7"), "10.1.1.7"},
		{[]byte{0x0a, 0xff}, "0aff"},
		{[]int{1, 2}, "[1 2]"},
		{map[string]int{"b": 2, "a": 1}, "map[a:1 b:2]"},
		{"imsi-001010000000001", "imsi-001010000000001"},
		{42, "42"},
	} {
		if got := Text(c.in); got != c.want {
			t.Errorf("Text(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

type testLoop struct{ Next *testLoop }

func TestTextStopsDeepAndLong(t *testing.T) {
	l := &testLoop{}
	l.Next = l // a value that points to itself
	if got := Text(l); !strings.Contains(got, "...") {
		t.Errorf("a value that points to itself: %q", got)
	}
	long := make([]int, 60)
	if got := Text(long); !strings.HasSuffix(got, "...10 more]") {
		t.Errorf("60 items: %q", got)
	}
}

func TestLazyIsTextWhenWritten(t *testing.T) {
	title := "Not Found"
	p := &testProblem{Title: &title}
	if got, want := Lazy(p).String(), Text(p); got != want {
		t.Errorf("Lazy %q, Text %q", got, want)
	}
}
