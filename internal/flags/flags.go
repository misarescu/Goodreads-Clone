// Package flags evaluates feature flags with OpenFeature. Flags are served by
// flagd when FLAGD_HOST is set; otherwise no provider is set and every flag
// evaluates to its default.
package flags

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"sync"
	"time"

	flagd "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg"
	"github.com/open-feature/go-sdk/openfeature"
)

// Flag is a known feature flag.
type Flag struct {
	Key     string
	Default bool
}

var (
	mu       sync.RWMutex
	registry = map[string]Flag{}
)

// Register declares a known flag. It replaces an earlier declaration of the
// same key. The registry starts empty.
func Register(key string, def bool) {
	mu.Lock()
	defer mu.Unlock()
	registry[key] = Flag{Key: key, Default: def}
}

// NewUI is the key of the flag that ships the redesigned UI.
const NewUI = "new-ui"

// RegisterDefaults declares the flags the application ships, all off by default.
func RegisterDefaults() {
	Register(NewUI, false)
}

// Unregister removes a flag from the registry (for tests).
func Unregister(key string) {
	mu.Lock()
	defer mu.Unlock()
	delete(registry, key)
}

// Known returns the known flags sorted by key.
func Known() []Flag {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Flag, 0, len(registry))
	for _, f := range registry {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Setup sets the flagd provider (RPC mode) when host is non-empty and returns
// whether it did. An empty port means 8013. It does not wait for flagd: a
// flagd that is down only means defaults.
func Setup(host, port string) (bool, error) {
	if host == "" {
		return false, nil
	}
	p := uint64(8013)
	if port != "" {
		v, err := strconv.ParseUint(port, 10, 16)
		if err != nil {
			return false, fmt.Errorf("invalid FLAGD_PORT %q: %w", port, err)
		}
		p = v
	}
	provider, err := flagd.NewProvider(
		flagd.WithHost(host),
		flagd.WithPort(uint16(p)),
		flagd.WithRPCResolver(),
		// No cache: the provider's cache keeps results until flagd reports a
		// change, and a ConfigMap reload (..data symlink swap) can go unreported.
		flagd.WithoutCache(),
	)
	if err != nil {
		return false, fmt.Errorf("create flagd provider: %w", err)
	}
	logProviderEvents()
	// Wait for the provider's initialization, but only briefly: a flagd that is
	// down only means defaults. Evaluating while Init runs races in the SDK.
	done := make(chan error, 1)
	go func() { done <- openfeature.SetProviderAndWait(provider) }()
	select {
	case err := <-done:
		if err != nil {
			slog.Warn("flagd provider not ready, using defaults until it is", "error", err)
		}
	case <-time.After(providerInitWait):
		slog.Warn("flagd provider not ready yet, using defaults until it is")
	}
	return true, nil
}

// providerInitWait bounds how long Setup waits for the provider to initialize.
const providerInitWait = 3 * time.Second

var eventsOnce sync.Once

// logProviderEvents logs the provider's lifecycle events, so a provider that
// is not ready or not hearing changes shows in the logs.
func logProviderEvents() {
	eventsOnce.Do(func() {
		levels := map[openfeature.EventType]slog.Level{
			openfeature.ProviderReady:        slog.LevelInfo,
			openfeature.ProviderError:        slog.LevelError,
			openfeature.ProviderStale:        slog.LevelWarn,
			openfeature.ProviderConfigChange: slog.LevelInfo,
		}
		for ev, level := range levels {
			cb := func(d openfeature.EventDetails) {
				slog.Log(context.Background(), level, "flag provider event",
					"event", string(ev), "provider", d.ProviderName, "message", d.Message)
			}
			openfeature.AddHandler(ev, openfeature.EventCallback(&cb))
		}
	})
}

// Shutdown releases the provider.
func Shutdown() { openfeature.Shutdown() }

// EvaluationContext builds the evaluation context from the visitor and user
// cookies' values. The email is left out when empty.
func EvaluationContext(visitor, email string) openfeature.EvaluationContext {
	attrs := map[string]any{}
	if email != "" {
		attrs["email"] = email
	}
	return openfeature.NewEvaluationContext(visitor, attrs)
}

// Evaluate returns every known flag for evalCtx. An evaluation error falls
// back to the flag's default and is logged.
func Evaluate(ctx context.Context, evalCtx openfeature.EvaluationContext) map[string]bool {
	client := openfeature.NewClient("goodreads")
	known := Known()
	out := make(map[string]bool, len(known))
	for _, f := range known {
		v, err := client.BooleanValue(ctx, f.Key, f.Default, evalCtx)
		if err != nil {
			slog.Warn("flag evaluation failed, using default", "flag", f.Key, "error", err)
			v = f.Default
		}
		out[f.Key] = v
	}
	return out
}
