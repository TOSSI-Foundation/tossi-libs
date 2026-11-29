package openapi

import "testing"

type pdPtr struct{ Title, Detail *string }
type pdStr struct{ Title, Detail string }

func ptr(s string) *string { return &s }

// Title / Detail as *string (the 3GPP models) print their text, never "%!s(*string=0x...)"
func TestFormatErrorMessageReadsPointerFields(t *testing.T) {
	for _, c := range []struct {
		v    any
		want string
	}{
		{&pdPtr{ptr("Not Found"), ptr("CONTEXT_NOT_FOUND")}, "404 Not Found (CONTEXT_NOT_FOUND)"},
		{&pdPtr{ptr("Not Found"), nil}, "404 Not Found"},
		{&pdPtr{nil, nil}, "404"},
		{&pdStr{"Not Found", "CONTEXT_NOT_FOUND"}, "404 Not Found (CONTEXT_NOT_FOUND)"},
		{&struct{ X int }{1}, "404"},
	} {
		if got := FormatErrorMessage("404", c.v); got != c.want {
			t.Fatalf("%+v: got %q, want %q", c.v, got, c.want)
		}
	}
}
