package gorpcconv_test

import (
	"errors"
	"testing"

	"github.com/foomo/gotsrpc/v3/semconv"
	"github.com/foomo/gotsrpc/v3/semconv/gorpcconv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type harness struct {
	recorder *tracetest.SpanRecorder
	reader   *sdkmetric.ManualReader
	opts     []semconv.Option
}

func newHarness() *harness {
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))

	return &harness{
		recorder: recorder,
		reader:   reader,
		opts: []semconv.Option{
			semconv.WithTracerProvider(tp),
			semconv.WithMeterProvider(mp),
		},
	}
}

func (h *harness) metricNames(t *testing.T) []string {
	t.Helper()

	var rm metricdata.ResourceMetrics
	require.NoError(t, h.reader.Collect(t.Context(), &rm))

	var names []string

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			names = append(names, m.Name)
		}
	}

	return names
}

func attrValue(attrs []attribute.KeyValue, key string) (attribute.Value, bool) {
	for _, a := range attrs {
		if string(a.Key) == key {
			return a.Value, true
		}
	}

	return attribute.Value{}, false
}

func TestServer_SuccessLifecycle(t *testing.T) {
	t.Parallel()

	h := newHarness()

	srv := gorpcconv.NewServer("github.com/foo/bar", "UserService", h.opts...)
	call := srv.Handle("GetUser")
	call.End()

	spans := h.recorder.Ended()
	require.Len(t, spans, 1)
	span := spans[0]
	assert.Equal(t, "UserService/GetUser", span.Name())
	assert.Equal(t, codes.Unset, span.Status().Code)

	enc, ok := attrValue(span.Attributes(), "gotsrpc.encoding")
	require.True(t, ok)
	assert.Equal(t, "gob", enc.AsString())

	assert.Contains(t, h.metricNames(t), "rpc.server.call.duration")
}

func TestServer_ErrorLifecycle(t *testing.T) {
	t.Parallel()

	h := newHarness()

	srv := gorpcconv.NewServer("pkg", "Svc", h.opts...)
	call := srv.Handle("M")
	call.RecordError(errors.New("boom"), 500)
	call.End()

	span := h.recorder.Ended()[0]
	assert.Equal(t, codes.Error, span.Status().Code)
	code, ok := attrValue(span.Attributes(), "rpc.status_code")
	require.True(t, ok)
	assert.Equal(t, "500", code.AsString())
}

func TestClient_SuccessLifecycle(t *testing.T) {
	t.Parallel()

	h := newHarness()

	client := gorpcconv.NewClient(append(h.opts, semconv.WithClientService("github.com/foo/bar", "UserService"))...)
	call := client.Start("GetUser")
	call.End()

	spans := h.recorder.Ended()
	require.Len(t, spans, 1)
	assert.Equal(t, "UserService/GetUser", spans[0].Name())
	assert.Contains(t, h.metricNames(t), "rpc.client.call.duration")
}

func TestClient_ErrorLifecycle(t *testing.T) {
	t.Parallel()

	h := newHarness()

	client := gorpcconv.NewClient(append(h.opts, semconv.WithClientService("pkg", "Svc"))...)
	call := client.Start("M")
	call.RecordError(errors.New("boom"), 502)
	call.End()

	span := h.recorder.Ended()[0]
	assert.Equal(t, codes.Error, span.Status().Code)
	code, ok := attrValue(span.Attributes(), "rpc.status_code")
	require.True(t, ok)
	assert.Equal(t, "502", code.AsString())
}

func TestMetrics_PackageAndErrorCode(t *testing.T) {
	t.Parallel()

	h := newHarness()

	srv := gorpcconv.NewServer("github.com/foo/bar", "UserService", h.opts...)
	scall := srv.Handle("GetUser")
	scall.RecordError(errors.New("boom"), 42)
	scall.End()

	client := gorpcconv.NewClient(append(h.opts, semconv.WithClientService("github.com/foo/bar", "UserService"))...)
	ccall := client.Start("GetUser")
	ccall.RecordError(errors.New("bad gateway"), 7)
	ccall.End()

	var rm metricdata.ResourceMetrics
	require.NoError(t, h.reader.Collect(t.Context(), &rm))

	seen := map[string]bool{}

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			hist, ok := m.Data.(metricdata.Histogram[float64])
			require.True(t, ok)
			require.Len(t, hist.DataPoints, 1)

			attrs := hist.DataPoints[0].Attributes.ToSlice()
			pkg, ok := attrValue(attrs, "gotsrpc.package")
			require.True(t, ok, m.Name)
			assert.Equal(t, "github.com/foo/bar", pkg.AsString())

			wantCode := map[string]string{
				"rpc.server.call.duration": "42",
				"rpc.client.call.duration": "7",
			}[m.Name]
			code, ok := attrValue(attrs, "rpc.status_code")
			require.True(t, ok, m.Name)
			assert.Equal(t, wantCode, code.AsString(), m.Name)

			seen[m.Name] = true
		}
	}

	assert.True(t, seen["rpc.server.call.duration"])
	assert.True(t, seen["rpc.client.call.duration"])
}

func TestClient_ErrorWithoutCode(t *testing.T) {
	t.Parallel()

	h := newHarness()

	client := gorpcconv.NewClient(append(h.opts, semconv.WithClientService("pkg", "Svc"))...)
	call := client.Start("M")
	call.RecordError(errors.New("boom"), 0)
	call.End()

	span := h.recorder.Ended()[0]
	assert.Equal(t, codes.Error, span.Status().Code)
	_, ok := attrValue(span.Attributes(), "rpc.status_code")
	assert.False(t, ok)
}
