package metrics

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"testing"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type testTransport struct{ transport.Transporter }

func (testTransport) Kind() transport.Kind { return transport.KindGRPC }
func (testTransport) Operation() string    { return "/room/Join" }

func TestRequestMetrics(t *testing.T) {
	t.Parallel()

	if flag.Arg(0) != "child:"+t.Name() {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}

		runIsolated(t, exe)

		return
	}

	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	otel.SetMeterProvider(provider)
	t.Cleanup(func() {
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	Init("room")
	wantErr := errors.BadRequest("INVALID", "invalid route")
	ctx := transport.NewServerContext(t.Context(), testTransport{})
	ctx = transport.NewClientContext(ctx, testTransport{})
	for _, mw := range []middleware.Middleware{Server(), Client()} {
		_, err := mw(func(context.Context, any) (any, error) { return nil, wantErr })(ctx, nil)
		require.Same(t, wantErr, err, "changed handler error")
	}
	var result metricdata.ResourceMetrics
	if err := reader.Collect(ctx, &result); err != nil {
		t.Fatal(err)
	}
	labels := attribute.NewSet(attribute.String("kind", "grpc"), attribute.String("operation", "/room/Join"))
	calls := attribute.NewSet(attribute.String("kind", "grpc"), attribute.String("operation", "/room/Join"), attribute.Int("code", 400), attribute.String("reason", "INVALID"))
	var counter, histogram bool
	for _, scope := range result.ScopeMetrics {
		if scope.Scope.Name != "room" {
			continue
		}
		for _, m := range scope.Metrics {
			switch m.Name {
			case "server_requests_code_total":
				points := m.Data.(metricdata.Sum[int64]).DataPoints
				counter = len(points) == 1 && points[0].Value == 2 && points[0].Attributes.Equals(&calls)
			case "server_requests_seconds_bucket":
				points := m.Data.(metricdata.Histogram[float64]).DataPoints
				histogram = len(points) == 1 && points[0].Count == 2 && points[0].Attributes.Equals(&labels)
			}
		}
	}
	if !counter || !histogram {
		t.Fatalf("incorrect request metrics: %+v", result.ScopeMetrics)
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
