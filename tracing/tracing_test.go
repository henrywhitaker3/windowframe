package tracing

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os/user"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
)

func TestInitTracerEndpointConfiguration(t *testing.T) {
	previousProvider := otel.GetTracerProvider()
	previousLocalProvider := TracerProvider
	previousPropagator := otel.GetTextMapPropagator()
	previousTransport := http.DefaultClient.Transport
	t.Cleanup(func() {
		otel.SetTracerProvider(previousProvider)
		TracerProvider = previousLocalProvider
		otel.SetTextMapPropagator(previousPropagator)
		http.DefaultClient.Transport = previousTransport
	})

	for _, tc := range []struct {
		name     string
		endpoint string
		env      string
		enabled  bool
	}{
		{name: "no endpoint"},
		{name: "explicit endpoint", endpoint: "server", enabled: true},
		{name: "generic environment endpoint", env: "OTEL_EXPORTER_OTLP_ENDPOINT", enabled: true},
		{name: "traces environment endpoint", env: "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", enabled: true},
		{name: "stdout", endpoint: "stdout", enabled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
			t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
			requests := make(chan string, 1)
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					requests <- r.URL.Path
					w.WriteHeader(http.StatusOK)
				}),
			)
			defer server.Close()
			endpoint := tc.endpoint
			if endpoint == "server" {
				endpoint = server.URL
			}
			if tc.env != "" {
				t.Setenv(tc.env, server.URL)
			}
			provider, err := InitTracer(TracingOpts{Endpoint: endpoint}, "")
			require.NoError(t, err)
			defer func() { require.NoError(t, provider.Shutdown(context.Background())) }()
			_, span := NewSpan(context.Background(), "test")
			require.Equal(t, tc.enabled, span.IsRecording())
			span.End()
			require.NoError(t, provider.ForceFlush(context.Background()))
			if tc.enabled && tc.endpoint != "stdout" {
				require.Len(t, requests, 1)
			} else {
				require.Empty(t, requests)
			}
		})
	}
}

func TestProcessOwnerAttribute(t *testing.T) {
	t.Run("uses the current username", func(t *testing.T) {
		attr := processOwnerAttribute(func() (*user.User, error) {
			return &user.User{Username: "service"}, nil
		}, "10001")

		require.Equal(t, "process.owner", string(attr.Key))
		require.Equal(t, "service", attr.Value.AsString())
	})

	t.Run("uses the process UID when the user cannot be resolved", func(t *testing.T) {
		attr := processOwnerAttribute(func() (*user.User, error) {
			return nil, errors.New("user not found")
		}, "10001")

		require.Equal(t, "process.owner", string(attr.Key))
		require.Equal(t, "10001", attr.Value.AsString())
	})

	t.Run("uses the process UID when the resolved user has no username", func(t *testing.T) {
		attr := processOwnerAttribute(func() (*user.User, error) {
			return &user.User{}, nil
		}, "10001")

		require.Equal(t, "10001", attr.Value.AsString())
	})
}
