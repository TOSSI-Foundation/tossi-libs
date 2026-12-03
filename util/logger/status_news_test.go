// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// A status line is INFO when the NF's numbers changed or StatusInfoEvery passed; the same numbers again are DEBUG.
func TestStatusLineIsInfoOnlyWhenItsNumbersChange(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	log := zap.New(core).Sugar()
	sessions := 3
	nums := func() []any { return []any{"sessions", sessions} }
	writeStatus(log, "SMF", nums)
	writeStatus(log, "SMF", nums)
	sessions = 4
	writeStatus(log, "SMF", nums)
	got := []zapcore.Level{}
	for _, e := range logs.All() {
		got = append(got, e.Level)
	}
	want := []zapcore.Level{zap.InfoLevel, zap.DebugLevel, zap.InfoLevel}
	if len(got) != len(want) {
		t.Fatalf("levels %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("levels %v, want %v", got, want)
		}
	}
}

func TestStatusLineIsInfoAgainAfterTheLongGap(t *testing.T) {
	now := time.Now()
	if !statusIsNews("[gap 1]", now) {
		t.Fatal("first line must be INFO")
	}
	if statusIsNews("[gap 1]", now.Add(time.Minute)) {
		t.Fatal("same numbers a minute later must be DEBUG")
	}
	if !statusIsNews("[gap 1]", now.Add(StatusInfoEvery)) {
		t.Fatal("same numbers after StatusInfoEvery must be INFO again")
	}
}
