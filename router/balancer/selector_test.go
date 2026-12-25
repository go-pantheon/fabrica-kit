package balancer

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v3/registry"
	"github.com/go-kratos/kratos/v3/selector"
	"github.com/go-pantheon/fabrica-kit/profile"
	"github.com/go-pantheon/fabrica-kit/router/routetable"
	"github.com/go-pantheon/fabrica-kit/xcontext"
	"google.golang.org/grpc/metadata"
)

type pinnedRoute struct{ routetable.ReadOnlyRouteTable }

func (pinnedRoute) Get(_ context.Context, color string, oid int64) (string, error) {
	if color != "blue" || oid != 42 {
		return "", selector.ErrNoAvailable
	}
	return "pinned", nil
}

func TestSelectorPinnedRoute(t *testing.T) {
	t.Parallel()

	ctx := metadata.AppendToOutgoingContext(t.Context(), xcontext.CtxColor, "blue", xcontext.CtxOID, "42")
	sel := newBalancerBuilder(WithRouteTable(pinnedRoute{}), WithBalancerType(TypeReader)).Build()
	node := func(addr, color string) selector.Node {
		return selector.NewNode("grpc", addr, &registry.ServiceInstance{Metadata: map[string]string{profile.ColorKey: color}})
	}
	filter := selector.WithNodeFilter(NewFilter())
	sel.Apply([]selector.Node{node("other", "blue"), node("pinned", "blue")})
	n, done, err := sel.Select(ctx, filter)
	if err != nil || n == nil || n.Address() != "pinned" || done == nil {
		t.Fatalf("pinned route: node=%v, callback=%t, err=%v", n, done != nil, err)
	}
	done(ctx, selector.DoneInfo{})
	sel.Apply([]selector.Node{node("pinned", "red")})
	if _, _, err := sel.Select(ctx, filter); !errors.Is(err, selector.ErrNoAvailable) {
		t.Fatalf("wrong color: %v", err)
	}
}
