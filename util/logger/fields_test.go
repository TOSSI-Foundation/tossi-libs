// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"fmt"
	"testing"
)

type testIface struct {
	IfName string `json:"ifname"`
}

type testConf struct {
	Mode     string            `json:"mode"`
	Access   testIface         `json:"access"`
	Peers    []string          `json:"peers"`
	Empty    struct{}          `json:"empty"`
	Missing  *testIface        `json:"missing"`
	Timeouts map[string]string `json:"timeouts,omitempty"`
	Port     int               `json:"port"`
}

func TestObjectFields(t *testing.T) {
	got := ObjectFields("config", testConf{Mode: "dpdk", Access: testIface{IfName: "ens1f0"}, Peers: []string{"smf"}, Port: 8805})
	want := []any{"config.mode", "dpdk", "config.access.ifname", "ens1f0", "config.peers", "[smf]",
		"config.empty", "{}", "config.missing", "null", "config.port", "8805"}
	if len(got) != len(want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	for i := range want {
		if fmt.Sprint(got[i]) != fmt.Sprint(want[i]) {
			t.Fatalf("field %d: got %v, want %v\n got %v", i, got[i], want[i], got)
		}
	}
}

func TestObjectFieldsOfAValueThatIsNotAnObject(t *testing.T) {
	if got := ObjectFields("n", 5); len(got) != 2 || got[0] != "n" || fmt.Sprint(got[1]) != "5" {
		t.Errorf("got %v, want [n 5]", got)
	}
	// a value JSON cannot write (a channel) falls back to its Go form
	if got := ObjectFields("c", make(chan int)); len(got) != 2 || got[0] != "c" {
		t.Errorf("got %v", got)
	}
}
