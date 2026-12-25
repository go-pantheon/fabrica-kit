// Package metrics provides functionality for metrics collection and monitoring
// using OpenTelemetry for both server and client operations.
package metrics

import (
	"sync/atomic"

	"github.com/go-kratos/kratos/contrib/otel/v3/metrics"
	"github.com/go-kratos/kratos/v3/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

type instruments struct {
	requests metric.Int64Counter
	seconds  metric.Float64Histogram
}

var current atomic.Pointer[instruments]

func init() {
	Init("")
}

// Init initializes metrics collectors with the given service name.
// Both middleware paths share the original server instruments, including the _bucket suffix.
func Init(name string) {
	meter := otel.Meter(name)

	req, err := metrics.DefaultRequestsCounter(meter, metrics.DefaultServerRequestsCounterName)
	if err != nil {
		panic(err)
	}

	sec, err := metrics.DefaultSecondsHistogram(meter, "server_requests_seconds_bucket")
	if err != nil {
		panic(err)
	}

	current.Store(&instruments{requests: req, seconds: sec})
}

// Server returns a middleware that collects metrics for server operations.
func Server() middleware.Middleware {
	m := current.Load()
	return metrics.Server(
		metrics.WithSeconds(m.seconds),
		metrics.WithRequests(m.requests),
	)
}

// Client returns a middleware that collects metrics for client operations.
func Client() middleware.Middleware {
	m := current.Load()
	return metrics.Client(
		metrics.WithSeconds(m.seconds),
		metrics.WithRequests(m.requests),
	)
}
