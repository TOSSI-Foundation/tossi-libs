// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestLogReadyWritesOnce(t *testing.T) {
	readyOnce = sync.Once{}
	t.Cleanup(func() { readyOnce = sync.Once{} })
	core, logs := observer.New(zap.InfoLevel)
	log := zap.New(core).Sugar()

	LogReady(log, "AMF", "heartbeat_s", 10)
	LogReady(log, "AMF", "heartbeat_s", 10)

	if n := logs.FilterMessage("TossiCore AMF ready").Len(); n != 1 {
		t.Fatalf("%d ready lines, want 1: %v", n, logs.All())
	}
	ctx := logs.All()[0].ContextMap()
	if _, ok := ctx["took"]; !ok || ctx["heartbeat_s"] != int64(10) {
		t.Errorf("fields %v, want took= and heartbeat_s=10", ctx)
	}
}

func TestStatusInterval(t *testing.T) {
	for _, c := range []struct {
		env  string
		want time.Duration
	}{
		{"", time.Minute},
		{"30s", 30 * time.Second},
		{"5m", 5 * time.Minute},
		{"0", 0},
		{"-1s", 0},
		{"often", time.Minute},
	} {
		t.Setenv("TOSSI_STATUS_INTERVAL", c.env)
		if got := StatusInterval(); got != c.want {
			t.Errorf("TOSSI_STATUS_INTERVAL=%q: %v, want %v", c.env, got, c.want)
		}
	}
}

func TestStatusLineHasTheNumbersFirst(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	writeStatus(zap.New(core).Sugar(), "SMF", func() []any { return []any{"sessions", 3, "upfs", 1} })

	all := logs.FilterMessage("TossiCore SMF status").All()
	if len(all) != 1 {
		t.Fatalf("%d status lines, want 1: %v", len(all), logs.All())
	}
	var keys []string
	for _, f := range all[0].Context {
		keys = append(keys, f.Key)
	}
	want := []string{"sessions", "upfs", "uptime", "goroutines", "heap_mb"}
	if len(keys) != len(want) {
		t.Fatalf("keys %v, want %v", keys, want)
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Fatalf("keys %v, want %v", keys, want)
		}
	}
}

func TestStatusLineSurvivesAPanicInTheNumbers(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	writeStatus(zap.New(core).Sugar(), "AMF", func() []any { panic("pool gone") })

	if n := logs.FilterMessage("TossiCore AMF status numbers could not be read").Len(); n != 1 {
		t.Errorf("%d warning lines, want 1: %v", n, logs.All())
	}
}

func TestStatusLineWithoutNumbers(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	writeStatus(zap.New(core).Sugar(), "UDR", nil)

	if all := logs.FilterMessage("TossiCore UDR status").All(); len(all) != 1 || len(all[0].Context) != 3 {
		t.Errorf("want one line with uptime, goroutines and heap_mb: %v", logs.All())
	}
}
