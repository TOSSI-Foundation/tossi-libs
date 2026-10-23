// Copyright 2019 Communication Service/Software Laboratory, National Chiao Tung University (free5gc.org)
//
// SPDX-License-Identifier: Apache-2.0

package httpwrapper

import (
	"context"
	"net/http"
	"testing"
)

const testLocation = "https://tossi.local/"

func TestNewRequest(t *testing.T) {
	req, err := http.NewRequestWithContext(context.Background(),
		"GET", "http://localhost:8080?name=TOSSI&location=USA", nil)
	if err != nil {
		t.Errorf("TestNewRequest error: %+v", err)
	}
	req.Header.Set("Location", testLocation)
	request := NewRequest(req, 1000)

	if got := request.Header.Get("Location"); got != testLocation {
		t.Errorf("Header.Get(\"Location\") = %q, want %q", got, testLocation)
	}

	if got := request.Query.Get("name"); got != "TOSSI" {
		t.Errorf("Query.Get(\"name\") = %q, want %q", got, "TOSSI")
	}

	if got := request.Query.Get("location"); got != "USA" {
		t.Errorf("Query.Get(\"location\") = %q, want %q", got, "USA")
	}

	if got := request.Body; got != 1000 {
		t.Errorf("Body = %v, want %v", got, 1000)
	}
}

func TestNewResponse(t *testing.T) {
	response := NewResponse(http.StatusCreated, map[string][]string{
		"Location": {"https://tossi.local/"},
		"Refresh":  {"url=https://docs.tossi.local"},
	}, 1000)

	if got := response.Header.Get("Location"); got != "https://tossi.local/" {
		t.Errorf("Header.Get(\"Location\") = %q, want %q", got, "https://tossi.local/")
	}

	if got := response.Header.Get("Refresh"); got != "url=https://docs.tossi.local" {
		t.Errorf("Header.Get(\"Refresh\") = %q, want %q", got, "url=https://docs.tossi.local")
	}

	if got := response.Body; got != 1000 {
		t.Errorf("Body = %v, want %v", got, 1000)
	}
}
