// Package xlog configures structured service logging with OpenTelemetry trace IDs.
package xlog

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
)

const MsgKey = slog.MessageKey

// Init installs the service logger. Both zap and json select JSON output.
func Init(logType, logLevel, profile, color, name, version, nodeName string) *slog.Logger {
	logger := newLogger(os.Stdout, logType, logLevel).With(
		"profile", profile, "color", color, "svc", name, "sver", version, "node", nodeName,
	)
	slog.SetDefault(logger)
	return logger
}

func newLogger(w io.Writer, logType, logLevel string) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(logLevel)); err != nil {
		level = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: level, AddSource: true, ReplaceAttr: logAttr}
	var h slog.Handler
	switch logType {
	case "zap", "json":
		h = slog.NewJSONHandler(w, opts)
	default:
		h = slog.NewTextHandler(w, opts)
	}
	return slog.New(traceHandler{h})
}

func logAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return a
	}
	switch a.Key {
	case slog.TimeKey:
		if a.Value.Kind() == slog.KindTime {
			return slog.String("ts", a.Value.Time().Format(time.DateTime))
		}
	case slog.LevelKey:
		if level, ok := a.Value.Any().(slog.Level); ok {
			return slog.String(a.Key, strings.ToLower(level.String()))
		}
	case slog.SourceKey:
		if src, ok := a.Value.Any().(*slog.Source); ok {
			return slog.String("caller", fmt.Sprintf("%s:%d", filepath.Base(src.File), src.Line))
		}
	}
	return a
}

type traceHandler struct{ slog.Handler }

func (h traceHandler) Handle(ctx context.Context, r slog.Record) error {
	r = r.Clone()
	r.AddAttrs(slog.String("trace", tracing.TraceID(ctx)), slog.String("span", tracing.SpanID(ctx)))
	return h.Handler.Handle(ctx, r)
}

func (h traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceHandler{h.Handler.WithAttrs(attrs)}
}

func (h traceHandler) WithGroup(name string) slog.Handler {
	return traceHandler{h.Handler.WithGroup(name)}
}
