package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

// 1. What does the function take? Build each input. That's ARRANGE.
// 2. What does it give back? Call it, then use the result. That's ACT.
// 3. What's its job? Check that the job got done. That's ASSERT.
// 4. Make the test fail on purpose once, to prove it can.
func TestLogRequests(t *testing.T) {
	//ARRANGE
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil)) //create JSONHandler that writes to &buf using given options (nil)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot) //StatusTeapot = status code 418
	})

	handler := LogRequests(logger, next)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	//ACT
	handler.ServeHTTP(rec, req)

	//ASSERT
	if !strings.Contains(buf.String(), `"status":418`) {
		t.Fatalf("log does not contain status 418, got: %s", buf.String())
	}
}

// A request carrying a trace must log its trace_id, so a log line can be
// looked up in Jaeger. A request without one must not log an empty or zero ID.
func TestLogRequestsIncludesTraceID(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := LogRequests(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	traceID, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	spanID, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: traceID, SpanID: spanID})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/v1/payments", nil).WithContext(ctx))
	if !strings.Contains(buf.String(), `"trace_id":"4bf92f3577b34da6a3ce929d0e0e4736"`) {
		t.Errorf("log missing trace_id: %s", buf.String())
	}

	buf.Reset()
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/v1/payments", nil))
	if strings.Contains(buf.String(), "trace_id") {
		t.Errorf("untraced request logged a trace_id: %s", buf.String())
	}
}

// EnvOr treats an empty variable the same as an unset one. os.Getenv can't
// tell the two apart, so `PORT=` in a manifest falls back to the default
// rather than producing ":" as a listen address.
func TestEnvOr(t *testing.T) {
	const key = "LEDGERLINE_HTTPX_TEST_KEY"
	const def = "fallback"

	tests := []struct {
		name  string
		set   bool // false: the variable is unset
		value string
		want  string
	}{
		{name: "set", set: true, value: "http://psp-sim", want: "http://psp-sim"},
		{name: "unset", set: false, want: def},
		{name: "empty counts as unset", set: true, value: "", want: def},
		{name: "spaces kept", set: true, value: "  a b  ", want: "  a b  "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// t.Setenv restores the old value on cleanup, including after
			// the Unsetenv below. It also forbids t.Parallel, which is why
			// nothing in this file runs in parallel.
			t.Setenv(key, tc.value)
			if !tc.set {
				if err := os.Unsetenv(key); err != nil {
					t.Fatalf("%s: unsetenv: %v", tc.name, err)
				}
			}
			if got := EnvOr(key, def); got != tc.want {
				t.Errorf("%s: EnvOr = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

// Every request produces exactly one log line whose status matches what the
// client received. A handler that never calls WriteHeader still gets 200, so
// the recorder must default to it.
func TestLogRequestsStatusAndFields(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		next   http.HandlerFunc
		want   int
	}{
		{"explicit 201", http.MethodPost, "/v1/payments",
			func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusCreated) }, 201},
		{"explicit 404", http.MethodGet, "/v1/payments/missing",
			func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) }, 404},
		{"explicit 500", http.MethodPost, "/v1/refunds",
			func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusInternalServerError) }, 500},
		{"write without WriteHeader", http.MethodGet, "/healthz",
			func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) }, 200},
		{"writes nothing", http.MethodGet, "/readyz",
			func(w http.ResponseWriter, r *http.Request) {}, 200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, nil))
			rec := httptest.NewRecorder()

			LogRequests(logger, tc.next).ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))

			if rec.Code != tc.want {
				t.Errorf("%s: client got status %d, want %d", tc.name, rec.Code, tc.want)
			}

			lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
			if len(lines) != 1 {
				t.Fatalf("%s: got %d log lines, want 1: %q", tc.name, len(lines), buf.String())
			}
			var entry map[string]any
			if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
				t.Fatalf("%s: log line is not JSON: %v: %s", tc.name, err, lines[0])
			}

			// encoding/json decodes every JSON number into float64.
			wantFields := map[string]any{
				"msg":    "request",
				"method": tc.method,
				"path":   tc.path,
				"status": float64(tc.want),
			}
			for k, want := range wantFields {
				if got := entry[k]; got != want {
					t.Errorf("%s: log %q = %v, want %v", tc.name, k, got, want)
				}
			}
			if d, ok := entry["duration_ms"].(float64); !ok || d < 0 {
				t.Errorf("%s: log duration_ms = %v, want a number >= 0", tc.name, entry["duration_ms"])
			}
		})
	}
}
