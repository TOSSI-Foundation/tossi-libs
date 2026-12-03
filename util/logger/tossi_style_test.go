// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestTimeText(t *testing.T) {
	india := time.FixedZone("IST", 5*60*60+30*60)

	in := time.Date(2026, time.November, 3, 15, 35, 38, 362_000_000, india)
	if got, want := timeText(in), "2026-11-03 10:05:38.362"; got != want {
		t.Errorf("timeText() = %q, want %q", got, want)
	}

	in = time.Date(2026, time.November, 3, 15, 35, 38, 7_000_000, india)
	if got, want := timeText(in), "2026-11-03 10:05:38.007"; got != want {
		t.Errorf("timeText() = %q, want %q", got, want)
	}
}

func TestLevelText(t *testing.T) {
	cases := []struct {
		level zapcore.Level
		want  string
	}{
		{zapcore.DebugLevel, "DEBUG"},
		{zapcore.InfoLevel, "INFO "},
		{zapcore.WarnLevel, "WARN "},
		{zapcore.ErrorLevel, "ERROR"},
		{zapcore.DPanicLevel, "PANIC"},
		{zapcore.PanicLevel, "PANIC"},
		{zapcore.FatalLevel, "FATAL"},
		{zapcore.Level(9), "LEVEL(9)"},
	}
	for _, c := range cases {
		if got := levelText(c.level); got != c.want {
			t.Errorf("levelText(%d) = %q, want %q", c.level, got, c.want)
		}
	}
}

func TestPaint(t *testing.T) {
	if got, want := paint("ERROR", colourRed, true), "\x1b[31mERROR\x1b[0m"; got != want {
		t.Errorf("paint(on) = %q, want %q", got, want)
	}
	if got, want := paint("ERROR", colourRed, false), "ERROR"; got != want {
		t.Errorf("paint(off) = %q, want %q", got, want)
	}
	if got, want := paint("", colourRed, true), ""; got != want {
		t.Errorf("paint(empty) = %q, want %q", got, want)
	}
	if got, want := paint("ERROR", "", true), "ERROR"; got != want {
		t.Errorf("paint(no colour) = %q, want %q", got, want)
	}
}

func TestPad(t *testing.T) {
	cases := []struct {
		text  string
		width int
		want  string
	}{
		{"AMF", 5, "AMF  "},
		{"NWDAF", 5, "NWDAF"},
		{"NGAP", 8, "NGAP    "},
		{"NrfRegistration", 8, "NrfRegistration"},
		{"", 3, "   "},
	}
	for _, c := range cases {
		if got := pad(c.text, c.width); got != c.want {
			t.Errorf("pad(%q, %d) = %q, want %q", c.text, c.width, got, c.want)
		}
	}
}

func TestLevelColour(t *testing.T) {
	cases := []struct {
		level zapcore.Level
		want  string
	}{
		{zapcore.DebugLevel, colourGrey},
		{zapcore.InfoLevel, colourGreen},
		{zapcore.WarnLevel, colourYellow},
		{zapcore.ErrorLevel, colourRed},
		{zapcore.DPanicLevel, colourRed},
		{zapcore.PanicLevel, colourRed},
		{zapcore.FatalLevel, colourRed},
		{zapcore.Level(9), ""},
	}
	for _, c := range cases {
		if got := levelColour(c.level); got != c.want {
			t.Errorf("levelColour(%d) = %q, want %q", c.level, got, c.want)
		}
	}
}

func TestFieldText(t *testing.T) {
	cases := []struct {
		field zapcore.Field
		want  string
	}{
		{zap.String("ran_addr", "192.168.1.111:61517"), "ran_addr=192.168.1.111:61517"},
		{zap.Int("seq", 1139), "seq=1139"},
		{zap.Bool("ok", true), "ok=true"},
		{zap.Duration("took", 56*time.Second), "took=56s"},
		{zap.String("cause", "context deadline exceeded"), `cause="context deadline exceeded"`},
		{zap.Error(errors.New("no route to host")), `error="no route to host"`},
		{zap.String("supi", ""), `supi=""`},
		{zap.String("q", `say "hi"`), `q="say \"hi\""`},
	}
	for _, c := range cases {
		if got := fieldText(c.field); got != c.want {
			t.Errorf("fieldText(%s) = %s, want %s", c.field.Key, got, c.want)
		}
	}
}

func TestFormatLine(t *testing.T) {
	at := time.Date(2026, time.November, 3, 10, 5, 38, 362_000_000, time.UTC)

	info := zapcore.Entry{Level: zapcore.InfoLevel, Time: at, Message: "handle NG Setup request",
		Caller: zapcore.EntryCaller{Defined: true, File: "/src/amf/ngap/handler.go", Line: 589}}
	infoFields := []zapcore.Field{zap.String("component", "AMF"), zap.String("category", "NGAP"),
		zap.String("ran_addr", "192.168.1.111:61517")}
	if got, want := formatLine(info, infoFields, false), "2026-11-03 10:05:38.362  AMF    NGAP      INFO   handle NG Setup request  ran_addr=192.168.1.111:61517"; got != want {
		t.Errorf("INFO line\n got  %q\n want %q", got, want)
	}
	if got, want := formatLine(info, infoFields, true), "\x1b[90m2026-11-03 10:05:38.362\x1b[0m  \x1b[38;5;208mAMF  \x1b[0m  NGAP      \x1b[32mINFO \x1b[0m  handle NG Setup request  \x1b[38;5;139mran_addr=\x1b[0m192.168.1.111:61517"; got != want {
		t.Errorf("coloured INFO line\n got  %q\n want %q", got, want)
	}

	errEnt := zapcore.Entry{Level: zapcore.ErrorLevel, Time: at, Message: "[ConfirmAuth] context deadline exceeded",
		Caller: zapcore.EntryCaller{Defined: true, File: "/src/udm/producer/generate_auth_data.go", Line: 124}}
	errFields := []zapcore.Field{zap.String("component", "UDM"), zap.String("category", "UEAU"),
		zap.String("supi", "imsi-001010100007499"), zap.Int("tries", 3)}
	if got, want := formatLine(errEnt, errFields, false), "2026-11-03 10:05:38.362  UDM    UEAU      ERROR  [ConfirmAuth] context deadline exceeded  supi=imsi-001010100007499 tries=3  (producer/generate_auth_data.go:124)"; got != want {
		t.Errorf("ERROR line\n got  %q\n want %q", got, want)
	}

	bare := zapcore.Entry{Level: zapcore.WarnLevel, Time: at, Message: "line one\nline two\n"}
	if got, want := formatLine(bare, nil, false), "2026-11-03 10:05:38.362  -      -         WARN   line one\\nline two"; got != want {
		t.Errorf("line without NF, category or caller\n got  %q\n want %q", got, want)
	}
}

func TestTossiCore(t *testing.T) {
	var buf bytes.Buffer
	core := newTossiCore(zapcore.InfoLevel, zapcore.AddSync(&buf), false)
	log := zap.New(core).Sugar()
	ngap := log.With("component", "AMF", "category", "NGAP")
	gmm := log.With("component", "AMF", "category", "GMM")

	ngap.Infow("handle NG Setup request", "ran_addr", "192.168.1.111:61517")
	gmm.Info("registration accepted")
	ngap.Debug("not written: below the INFO level")

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2:\n%s", len(lines), buf.String())
	}
	if want := "  AMF    NGAP      INFO   handle NG Setup request  ran_addr=192.168.1.111:61517"; lines[0][23:] != want {
		t.Errorf("line 1 after the time\n got  %q\n want %q", lines[0][23:], want)
	}
	if want := "  AMF    GMM       INFO   registration accepted"; lines[1][23:] != want {
		t.Errorf("line 2 after the time (the GMM logger must not get NGAP's fields)\n got  %q\n want %q",
			lines[1][23:], want)
	}
}

func TestColourWanted(t *testing.T) {
	cases := []struct {
		tossi, noColor string
		want           bool
	}{
		{"always", "", true},
		{"always", "1", true},
		{"never", "", false},
		{"auto", "1", false},
		{"", "1", false},
		{"", "", false}, // go test's stdout is a pipe, not a terminal
	}
	for _, c := range cases {
		t.Setenv("TOSSI_LOG_COLOR", c.tossi)
		t.Setenv("NO_COLOR", c.noColor)
		if got := colourWanted(); got != c.want {
			t.Errorf("TOSSI_LOG_COLOR=%q NO_COLOR=%q: colourWanted() = %v, want %v", c.tossi, c.noColor, got, c.want)
		}
	}
}

// syncAnswers is an output whose Sync answers err, like a pipe (EINVAL) or a full disk (EIO).
type syncAnswers struct {
	bytes.Buffer
	err error
}

func (s *syncAnswers) Sync() error { return s.err }

func TestSyncOfAnOutputThatCannotBeFlushedIsNoError(t *testing.T) {
	pipe := newTossiCore(zapcore.InfoLevel, &syncAnswers{err: syscall.EINVAL}, false)
	if err := pipe.Sync(); err != nil {
		t.Errorf("Sync on a pipe = %v, want nil", err)
	}
	disk := newTossiCore(zapcore.InfoLevel, &syncAnswers{err: syscall.EIO}, false)
	if err := disk.Sync(); !errors.Is(err, syscall.EIO) {
		t.Errorf("Sync on a failing disk = %v, want EIO", err)
	}
}

func TestCategoryText(t *testing.T) {
	for in, want := range map[string]string{"App": "MAIN", "CFG": "CONFIG", "ctx": "CONTEXT", "NrfRegistration": "NRF-REG",
		"NGAP": "NGAP", "Producer": "PRODUCER", "-": "-"} {
		if got := categoryText(in); got != want {
			t.Errorf("categoryText(%q) = %q, want %q", in, got, want)
		}
	}
	for in, name := range categoryNames {
		if len(name) > 8 {
			t.Errorf("categoryNames[%q] = %q is wider than the 8-letter column", in, name)
		}
	}
}

func TestNfOf(t *testing.T) {
	for in, want := range map[string]string{"amf": "AMF", "nwdaf": "NWDAF", "pfcpiface": "UPF", "webconsole": "NMS",
		"logger.test": "LIB"} {
		if got := nfOf(in); got != want {
			t.Errorf("nfOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLogStart(t *testing.T) {
	var buf bytes.Buffer
	log := zap.New(newTossiCore(zapcore.InfoLevel, zapcore.AddSync(&buf), false)).Sugar()
	LogStart(log.With("component", "AMF", "category", "App"), "AMF")
	line := strings.TrimSuffix(buf.String(), "\n")
	if want := "  AMF    MAIN      INFO   TossiCore AMF starting  version=dev build="; !strings.HasPrefix(line[23:], want) {
		t.Errorf("start line after the time\n got  %q\n want %q...", line[23:], want)
	}
	if !strings.Contains(line, " go=go1.") || !strings.HasSuffix(line, " times=UTC") {
		t.Errorf("start line lacks the Go version or times=UTC: %q", line)
	}
}

func TestSBIRequestLine(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var buf bytes.Buffer
	log := zap.New(newTossiCore(zapcore.DebugLevel, zapcore.AddSync(&buf), false)).Sugar()
	engine := NewGinWithZap(log.With("component", "NRF", "category", "GIN"))
	engine.GET("/nnrf-disc/v1/nf-instances", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/nnrf-disc/v1/nf-instances?target-nf-type=AUSF", nil)
	req.RemoteAddr = "10.42.166.182:40000"
	engine.ServeHTTP(httptest.NewRecorder(), req)

	line := strings.TrimSuffix(buf.String(), "\n")
	want := "  NRF    SBI       DEBUG  GET /nnrf-disc/v1/nf-instances?target-nf-type=AUSF  status=200 client=10.42.166.182 took="
	if !strings.HasPrefix(line[23:], want) {
		t.Errorf("SBI line after the time\n got  %q\n want %q...", line[23:], want)
	}
}

// A request that worked is DEBUG (its handler logs the event); a refused one is INFO, a server error WARN. At the
// default INFO level a 200 writes nothing.
func TestSBIRequestLineLevelFollowsTheStatus(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var buf bytes.Buffer
	log := zap.New(newTossiCore(zapcore.InfoLevel, zapcore.AddSync(&buf), false)).Sugar()
	engine := NewGinWithZap(log.With("component", "NRF", "category", "GIN"))
	for path, code := range map[string]int{"/ok": http.StatusOK, "/missing": http.StatusNotFound, "/broken": http.StatusServiceUnavailable} {
		code := code
		engine.GET(path, func(c *gin.Context) { c.Status(code) })
	}
	for _, path := range []string{"/ok", "/missing", "/broken"} {
		engine.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	out := buf.String()
	if strings.Contains(out, "GET /ok") {
		t.Errorf("a 200 must not be written at INFO:\n%s", out)
	}
	if !strings.Contains(out, "INFO   GET /missing") || !strings.Contains(out, "WARN   GET /broken") {
		t.Errorf("want the 404 at INFO and the 503 at WARN:\n%s", out)
	}
}
