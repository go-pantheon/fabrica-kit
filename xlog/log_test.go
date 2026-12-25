package xlog

import (
	"bytes"
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestServiceLog(t *testing.T) {
	t.Parallel()

	if flag.Arg(0) != "child:"+t.Name() {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}

		runIsolated(t, exe)

		return
	}

	logger := Init("zap", "warn", "dev", "blue", "gate", "v1", "node1")
	if logger != slog.Default() || logger.Enabled(t.Context(), slog.LevelInfo) || !logger.Enabled(t.Context(), slog.LevelWarn) {
		t.Fatal("Init did not install the configured logger")
	}
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}})
	ctx := trace.ContextWithSpanContext(t.Context(), sc)
	for _, format := range []string{"zap", "json"} {
		var buf bytes.Buffer
		log := newLogger(&buf, format, "warn").With("svc", "gate")
		log.InfoContext(ctx, "hidden")
		log.WarnContext(ctx, "request", "oid", 42)
		var obj map[string]any
		if err := json.Unmarshal(buf.Bytes(), &obj); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]any{"svc": "gate", "level": "warn", MsgKey: "request", "oid": float64(42), "trace": sc.TraceID().String(), "span": sc.SpanID().String()} {
			if obj[key] != want {
				t.Errorf("%s: %s = %v, want %v", format, key, obj[key], want)
			}
		}
		caller, _ := obj["caller"].(string)
		if !strings.Contains(caller, "log_test.go:") || obj["ts"] == nil {
			t.Errorf("missing caller or timestamp: %v", obj)
		}
	}
}

func runIsolated(t *testing.T, exe string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), exe)

	cmd.Args = append(cmd.Args, "-test.run=^"+t.Name()+"$", "--", "child:"+t.Name())

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
