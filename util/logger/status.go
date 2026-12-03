// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"go.uber.org/zap"
)

// startTime is when this program started: the ready line's took= and the status line's uptime= count from it.
var startTime = time.Now()

var readyOnce, statusOnce sync.Once

// LogReady writes "TossiCore <NF> ready" the first time it is called in this program run, with took= (the time since
// the program started) and the given key-value fields. Later calls do nothing, so an NF can call it after every NRF
// registration: only the first one writes the line.
func LogReady(log *zap.SugaredLogger, nf string, keysAndValues ...any) {
	readyOnce.Do(func() {
		log.Infow("TossiCore "+nf+" ready", ReadyFields(keysAndValues...)...)
	})
}

// ReadyFields returns the key-value fields of a ready line: took= (the time since the program started, such as
// 2.345s), then keysAndValues. For an NF that writes its ready line with another logger.
func ReadyFields(keysAndValues ...any) []any {
	return append([]any{"took", time.Since(startTime).Round(time.Millisecond).String()}, keysAndValues...)
}

// StatusInterval returns how often the status line is written: TOSSI_STATUS_INTERVAL as a Go duration (such as 30s
// or 5m); 1 minute when it is not set or not a duration; 0 (no status line) when it is 0 or negative.
func StatusInterval() time.Duration {
	v := os.Getenv("TOSSI_STATUS_INTERVAL")
	if v == "" {
		return time.Minute
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return time.Minute
	}
	if d < 0 {
		return 0
	}
	return d
}

// StartStatus writes "TossiCore <NF> status" every StatusInterval from its own goroutine, until the program ends: the
// numbers the NF gives, then its uptime, goroutine count and heap in use. numbers is called for each line, from that
// goroutine, so it must be safe to call while the NF works; nil means the NF has no numbers of its own. Only the first
// call starts the line.
func StartStatus(log *zap.SugaredLogger, nf string, numbers func() []any) {
	every := StatusInterval()
	if every == 0 {
		return
	}
	statusOnce.Do(func() {
		go func() {
			for range time.Tick(every) {
				writeStatus(log, nf, numbers)
			}
		}()
	})
}

// writeStatus writes one status line. A panic in numbers is written as a warning instead, so the NF keeps running and
// the next line is tried again.
func writeStatus(log *zap.SugaredLogger, nf string, numbers func() []any) {
	defer func() {
		if p := recover(); p != nil {
			log.Warnw("TossiCore "+nf+" status numbers could not be read", "panic", p)
		}
	}()
	var own []any
	if numbers != nil {
		own = numbers()
	}
	fields := StatusFields(func() []any { return own })
	if statusIsNews(fmt.Sprint(own), time.Now()) {
		log.Infow("TossiCore "+nf+" status", fields...)
	} else {
		log.Debugw("TossiCore "+nf+" status", fields...)
	}
}

// StatusInfoEvery is the longest time between two INFO status lines when the NF's numbers stay the same.
const StatusInfoEvery = 30 * time.Minute

var lastStatus struct {
	mu   sync.Mutex
	nums string
	at   time.Time
}

// statusIsNews says whether a status line is written at INFO: when the NF's own numbers changed since the last INFO
// line, or StatusInfoEvery after it. Otherwise it is DEBUG: uptime, goroutines and heap alone are not news, and a
// line every minute at INFO buried the events an operator reads the log for.
func statusIsNews(nums string, now time.Time) bool {
	lastStatus.mu.Lock()
	defer lastStatus.mu.Unlock()
	if nums == lastStatus.nums && !lastStatus.at.IsZero() && now.Sub(lastStatus.at) < StatusInfoEvery {
		return false
	}
	lastStatus.nums, lastStatus.at = nums, now
	return true
}

// StatusFields returns the key-value fields of a status line: the numbers the NF gives (none when numbers is nil),
// then its uptime (such as 1h2m3s), goroutine count and heap in use in MB. For an NF that writes its status line with
// another logger.
func StatusFields(numbers func() []any) []any {
	var fields []any
	if numbers != nil {
		fields = numbers()
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	return append(fields, "uptime", time.Since(startTime).Round(time.Second).String(),
		"goroutines", runtime.NumGoroutine(), "heap_mb", mem.HeapInuse>>20)
}
