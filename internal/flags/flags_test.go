package flags

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"buf.build/gen/go/open-feature/flagd/connectrpc/go/flagd/evaluation/v2/evaluationv2connect"
	evaluationv2 "buf.build/gen/go/open-feature/flagd/protocolbuffers/go/flagd/evaluation/v2"
	"connectrpc.com/connect"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errProvider fails every boolean evaluation.
type errProvider struct{ openfeature.NoopProvider }

func (errProvider) BooleanEvaluation(
	_ context.Context, _ string, _ bool, _ openfeature.FlattenedContext,
) openfeature.BoolResolutionDetail {
	return openfeature.BoolResolutionDetail{
		Value: true,
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
			ResolutionError: openfeature.NewGeneralResolutionError(errors.New("boom").Error()),
			Reason:          openfeature.ErrorReason,
		},
	}
}

func TestEvaluationContext(t *testing.T) {
	ec := EvaluationContext("v1", "a@b.c")
	assert.Equal(t, "v1", ec.TargetingKey())
	assert.Equal(t, map[string]any{"email": "a@b.c"}, ec.Attributes())

	ec = EvaluationContext("v2", "")
	assert.Equal(t, "v2", ec.TargetingKey())
	assert.Empty(t, ec.Attributes())
}

func TestRegistry(t *testing.T) {
	Register("b", false)
	Register("a", true)
	t.Cleanup(func() { Unregister("a"); Unregister("b") })
	assert.Equal(t, []Flag{{"a", true}, {"b", false}}, Known())
}

func TestEvaluateDefaultsWithoutProvider(t *testing.T) {
	Register("x", false)
	t.Cleanup(func() { Unregister("x") })
	require.NoError(t, openfeature.SetProviderAndWait(openfeature.NoopProvider{}))
	assert.Equal(t, map[string]bool{"x": false}, Evaluate(context.Background(), EvaluationContext("v", "")))
}

func TestEvaluateUsesProvider(t *testing.T) {
	Register("on", false)
	t.Cleanup(func() { Unregister("on") })
	p := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"on": {Key: "on", State: memprovider.Enabled, DefaultVariant: "t",
			Variants: map[string]any{"t": true}},
	})
	require.NoError(t, openfeature.SetProviderAndWait(p))
	t.Cleanup(func() { _ = openfeature.SetProviderAndWait(openfeature.NoopProvider{}) })
	assert.Equal(t, map[string]bool{"on": true}, Evaluate(context.Background(), EvaluationContext("v", "")))
}

func TestEvaluateFallsBackOnProviderError(t *testing.T) {
	Register("x", false)
	t.Cleanup(func() { Unregister("x") })
	require.NoError(t, openfeature.SetProviderAndWait(errProvider{}))
	t.Cleanup(func() { _ = openfeature.SetProviderAndWait(openfeature.NoopProvider{}) })
	assert.Equal(t, map[string]bool{"x": false}, Evaluate(context.Background(), EvaluationContext("v", "")))
}

func TestSetupWithoutHost(t *testing.T) {
	ok, err := Setup("", "")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestSetupInvalidPort(t *testing.T) {
	_, err := Setup("flagd", "nope")
	assert.Error(t, err)
}

func TestRegisterDefaultsDeclaresNewUIOff(t *testing.T) {
	RegisterDefaults()
	t.Cleanup(func() { Unregister(NewUI) })
	assert.Contains(t, Known(), Flag{Key: "new-ui", Default: false})
	assert.Equal(t, map[string]bool{"new-ui": false}, Evaluate(context.Background(), EvaluationContext("v", "")))
}

// fakeFlagd is a flagd that serves new-ui from state and never reports a
// configuration change on its event stream, like a flagd whose ConfigMap
// reload (a ..data symlink swap) goes unnoticed.
type fakeFlagd struct {
	evaluationv2connect.UnimplementedServiceHandler

	on      atomic.Bool
	calls   atomic.Int32
	streams atomic.Int32
}

func (f *fakeFlagd) ResolveBoolean(
	_ context.Context, _ *connect.Request[evaluationv2.ResolveBooleanRequest],
) (*connect.Response[evaluationv2.ResolveBooleanResponse], error) {
	f.calls.Add(1)
	v := f.on.Load()
	variant := "off"
	if v {
		variant = "on"
	}
	return connect.NewResponse(&evaluationv2.ResolveBooleanResponse{
		Value: &v, Variant: &variant, Reason: "STATIC",
	}), nil
}

func (f *fakeFlagd) EventStream(
	ctx context.Context, _ *connect.Request[evaluationv2.EventStreamRequest],
	stream *connect.ServerStream[evaluationv2.EventStreamResponse],
) error {
	f.streams.Add(1)
	if err := stream.Send(&evaluationv2.EventStreamResponse{Type: "provider_ready"}); err != nil {
		return fmt.Errorf("send ready: %w", err)
	}
	<-ctx.Done()
	return nil
}

// A flag that flagd changes must show on the next evaluation even when no
// change event reaches the provider, so Setup must not cache evaluations.
func TestSetupEvaluationsAreNotCached(t *testing.T) {
	fake := &fakeFlagd{}
	mux := http.NewServeMux()
	mux.Handle(evaluationv2connect.NewServiceHandler(fake))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	Register("new-ui", false)
	t.Cleanup(func() {
		Unregister("new-ui")
		_ = openfeature.SetProviderAndWait(openfeature.NoopProvider{})
	})
	ok, err := Setup(u.Hostname(), u.Port())
	require.NoError(t, err)
	require.True(t, ok)

	evalCtx := EvaluationContext("v", "")
	// Evaluating before the provider is ready races with its initialization.
	require.Eventually(t, func() bool {
		return fake.streams.Load() > 0 && openfeature.NewClient("goodreads").State() == openfeature.ReadyState
	}, 5*time.Second, 20*time.Millisecond, "the provider never became ready")
	assert.False(t, Evaluate(context.Background(), evalCtx)["new-ui"])

	fake.on.Store(true)
	assert.True(t, Evaluate(context.Background(), evalCtx)["new-ui"],
		"flagd serves new-ui on, but the provider answered from its cache")
}
