// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ANSI colour codes for TossiCore logs; colourReset ends a coloured part.
const (
	colourReset  = "\x1b[0m"
	colourOrange = "\x1b[38;5;208m"
	colourRed    = "\x1b[31m"
	colourGreen  = "\x1b[32m"
	colourYellow = "\x1b[33m"
	colourGrey   = "\x1b[90m"
	colourKey    = "\x1b[38;5;139m" // field names: a soft violet, apart from the grey time
)

// timeText returns t as text in UTC, shaped like 2026-11-03 10:05:38.362.
func timeText(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05.000")
}

// levelText returns l as a word exactly 5 characters wide, such as "INFO " or "ERROR".
func levelText(l zapcore.Level) string {
	switch l {
	case zapcore.DebugLevel:
		return "DEBUG"
	case zapcore.InfoLevel:
		return "INFO "
	case zapcore.WarnLevel:
		return "WARN "
	case zapcore.ErrorLevel:
		return "ERROR"
	case zapcore.DPanicLevel, zapcore.PanicLevel:
		return "PANIC"
	case zapcore.FatalLevel:
		return "FATAL"
	default:
		return l.CapitalString()
	}
}

// paint returns text wrapped in colour and a reset, or text unchanged when colour is off, the text is empty or
// there is no colour.
func paint(text, colour string, on bool) string {
	if !on || text == "" || colour == "" {
		return text
	}
	return colour + text + colourReset
}

// pad returns text with spaces added on the right up to width; text that is already as wide or wider is never cut.
func pad(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}

// levelColour returns the colour of l's word: grey DEBUG, green INFO, yellow WARN, red ERROR/PANIC/FATAL, none otherwise.
func levelColour(l zapcore.Level) string {
	switch l {
	case zapcore.DebugLevel:
		return colourGrey
	case zapcore.InfoLevel:
		return colourGreen
	case zapcore.WarnLevel:
		return colourYellow
	case zapcore.ErrorLevel, zapcore.DPanicLevel, zapcore.PanicLevel, zapcore.FatalLevel:
		return colourRed
	default:
		return ""
	}
}

// fieldText returns one field as key=value, such as seq=1139 or cause="context deadline exceeded".
func fieldText(f zapcore.Field) string {
	enc := zapcore.NewMapObjectEncoder()
	f.AddTo(enc)
	value := fmt.Sprint(enc.Fields[f.Key])

	if value == "" || strings.ContainsAny(value, " =\"") {
		value = strconv.Quote(value)
	}
	return f.Key + "=" + value
}

// formatLine returns one TossiCore log line: time, NF, category, level, message, key=value fields and, from WARN up,
// the code location. With colour on, only the time and code location (grey), NF (orange), level and field names
// (soft violet) are coloured.
func formatLine(ent zapcore.Entry, fields []zapcore.Field, colour bool) string {
	nf, category := "-", "-"
	var rest []string
	for _, f := range fields {
		switch f.Key {
		case "component":
			nf = f.String
		case "category":
			category = f.String
		default:
			rest = append(rest, fieldText(f))
		}
	}
	if nf == "LIB" {
		nf = processNF
	}

	var b strings.Builder
	b.WriteString(paint(timeText(ent.Time), colourGrey, colour))
	b.WriteString("  " + paint(pad(nf, 5), colourOrange, colour))
	b.WriteString("  " + pad(categoryText(category), 8))
	b.WriteString("  " + paint(levelText(ent.Level), levelColour(ent.Level), colour))
	b.WriteString("  " + strings.ReplaceAll(strings.TrimRight(ent.Message, " \t\r\n"), "\n", `\n`))
	for i, kv := range rest {
		sep := " "
		if i == 0 {
			sep = "  "
		}
		key, value, _ := strings.Cut(kv, "=")
		b.WriteString(sep + paint(key+"=", colourKey, colour) + value)
	}
	if ent.Level >= zapcore.WarnLevel && ent.Caller.Defined {
		b.WriteString("  " + paint("("+ent.Caller.TrimmedPath()+")", colourGrey, colour))
	}
	return b.String()
}

// tossiCore is the zap core of every TossiCore NF: it writes each log entry as one formatLine line.
type tossiCore struct {
	zapcore.LevelEnabler
	out    zapcore.WriteSyncer
	colour bool
	fields []zapcore.Field
}

func newTossiCore(level zapcore.LevelEnabler, out zapcore.WriteSyncer, colour bool) *tossiCore {
	return &tossiCore{LevelEnabler: level, out: out, colour: colour}
}

// NewTossiCore returns a core that writes TossiCore lines to out: for an NF that writes to more than stdout, such as a
// log file next to it (joined to its stdout core with zapcore.NewTee).
func NewTossiCore(level zapcore.LevelEnabler, out zapcore.WriteSyncer, colour bool) zapcore.Core {
	return newTossiCore(level, out, colour)
}

// With returns a copy of the core that adds fields (such as component and category) to every line it writes.
func (c *tossiCore) With(fields []zapcore.Field) zapcore.Core {
	clone := *c
	clone.fields = make([]zapcore.Field, 0, len(c.fields)+len(fields))
	clone.fields = append(clone.fields, c.fields...)
	clone.fields = append(clone.fields, fields...)
	return &clone
}

// Check tells zap whether this core writes ent, by its level.
func (c *tossiCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

// Write writes ent with the core's own fields and the call's fields as one line; before a panic or fatal exit the
// line is flushed, so it is never lost.
func (c *tossiCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	all := make([]zapcore.Field, 0, len(c.fields)+len(fields))
	all = append(all, c.fields...)
	all = append(all, fields...)
	if _, err := io.WriteString(c.out, formatLine(ent, all, c.colour)+"\n"); err != nil {
		return err
	}
	if ent.Level > zapcore.ErrorLevel {
		return c.Sync()
	}
	return nil
}

// Sync flushes lines still buffered on their way out. A pipe or a terminal cannot be flushed and answers EINVAL
// (ENOTSUP, ENOTTY on some systems): nothing is waiting there, so that is not an error.
func (c *tossiCore) Sync() error {
	err := c.out.Sync()
	if errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOTSUP) || errors.Is(err, syscall.ENOTTY) {
		return nil
	}
	return err
}

// NewTossiLogger returns the logger of a TossiCore NF: TossiCore lines on stdout from level up, coloured only when
// colourWanted says so.
func NewTossiLogger(level zapcore.LevelEnabler) *zap.Logger {
	core := newTossiCore(level, zapcore.Lock(os.Stdout), colourWanted())
	return zap.New(core, zap.AddCaller(), zap.ErrorOutput(zapcore.Lock(os.Stderr)))
}

// ColourWanted reports whether TossiCore lines get colour, for NFs that build their own core (see colourWanted).
func ColourWanted() bool {
	return colourWanted()
}

// colourWanted reports whether log lines get colour: TOSSI_LOG_COLOR=always or never decides; otherwise (auto) colour
// only when NO_COLOR is not set and stdout is a terminal a person is looking at.
func colourWanted() bool {
	switch os.Getenv("TOSSI_LOG_COLOR") {
	case "always":
		return true
	case "never":
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// categoryNames gives each category name its TossiCore name: capitals, at most 8 letters, one spelling for
// one area. A category not listed here is shown in capitals.
var categoryNames = map[string]string{
	"App":             "MAIN",
	"CFG":             "CONFIG",
	"CTX":             "CONTEXT",
	"Context":         "CONTEXT",
	"ctx":             "CONTEXT",
	"GIN":             "SBI",
	"HDLR":            "HANDLER",
	"CB":              "CALLBACK",
	"EE":              "EVENTS",
	"EventExposure":   "EVENTS",
	"DRepo":           "DB",
	"DBRepo":          "DB",
	"Mongoapi":        "MONGO",
	"NrfRegistration": "NRF-REG",
	"PollConfig":      "CFG-POLL",
	"TxnFsm":          "TXN-FSM",
	"QosFsm":          "QOS-FSM",
	"UeAuthPost":      "UE-AUTH",
	"PolicyAuth":      "POL-AUTH",
	"NssaiAvail":      "NSSAI-AV",
	"NotifyEvent":     "NOTIFY",
	"LocInfo":         "LOCATION",
	"DSCV":            "DISCOVER",
	"Bdtpolicy":       "BDT",
	"TraffInfl":       "TRAF-INF",
	"AsSessQos":       "AS-QOS",
	"5gAkaAuth":       "5G-AKA",
	"EapAkaAuth":      "EAP-AKA",
	"PduSess":         "PDU-SESS",
}

// categoryText returns the TossiCore name of category c, such as MAIN for App or NRF-REG for NrfRegistration.
func categoryText(c string) string {
	if name, ok := categoryNames[c]; ok {
		return name
	}
	return strings.ToUpper(c)
}

// processNF is the NF this program is. Lines that the shared libraries write (component LIB) show it instead, so the
// NF column always names the NF that wrote the line.
var processNF = nfOf(filepath.Base(os.Args[0]))

// nfOf returns the NF a program file is, such as AMF for amf, UPF for pfcpiface or NMS for webconsole; LIB when the
// program is not an NF (a test, a tool).
func nfOf(program string) string {
	switch program {
	case "pfcpiface":
		return "UPF"
	case "webconsole", "webui":
		return "NMS"
	}
	switch name := strings.ToUpper(program); name {
	case "AMF", "AUSF", "NEF", "NMS", "NRF", "NSSF", "NWDAF", "PCF", "SMF", "UDM", "UDR", "UPF":
		return name
	}
	return "LIB"
}

// version and build name the image an NF program was built for. The image build sets them:
// go build -ldflags "-X github.com/TOSSI-Foundation/Tossi-libs/util/logger.version=3.3.2
// -X github.com/TOSSI-Foundation/Tossi-libs/util/logger.build=edcb4bb"
var version, build string

// LogStart writes the first line of a TossiCore NF, such as
// "TossiCore AMF starting  version=3.3.2 build=edcb4bb go=go1.27.1 times=UTC".
func LogStart(log *zap.SugaredLogger, nf string) {
	v, b := BuildInfo()
	log.Infow("TossiCore "+nf+" starting", "version", v, "build", b, "go", runtime.Version(), "times", "UTC")
}

// BuildInfo returns the version ("dev" when the image build did not set it) and the build of this program.
func BuildInfo() (string, string) {
	if version == "" {
		return "dev", buildID()
	}
	return version, buildID()
}

// buildID returns build when the image build set it; otherwise the git commit Go recorded when it compiled the
// program (with -dirty when there were uncommitted changes), or "unknown".
func buildID() string {
	if build != "" {
		return build
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	rev, dirty := "", false
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			rev = setting.Value
		case "vcs.modified":
			dirty = setting.Value == "true"
		}
	}
	if rev == "" {
		return "unknown"
	}
	if len(rev) > 7 {
		rev = rev[:7]
	}
	if dirty {
		rev += "-dirty"
	}
	return rev
}
