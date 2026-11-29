package flags

import (
	"context"
	"errors"
	"testing"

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
