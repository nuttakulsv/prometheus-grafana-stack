// A small shop that shows how to instrument a service. The same program runs as
// "shop", which takes orders, and as "payment", which shop calls.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	service  = cmp.Or(os.Getenv("SERVICE"), "shop")
	duration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Time to answer a request.",
		Buckets: []float64{.005, .01, .025, .05, .1, .2, .3, .5, 1, 2, 5},
	}, []string{"route", "method", "code"})
	client = &http.Client{Timeout: 3 * time.Second, Transport: otelhttp.NewTransport(http.DefaultTransport)}

	// Set through POST /chaos, to see what an incident looks like.
	chaosErrors  atomic.Int64 // percent of charges that fail
	chaosLatency atomic.Int64 // extra milliseconds per charge
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	flush, err := tracing(ctx)
	if err != nil {
		slog.Error("tracing", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	if service == "payment" {
		handle(mux, "POST /charge", charge)
		// Published on localhost, where any web page you visit could otherwise post to it.
		mux.Handle("POST /chaos", http.NewCrossOriginProtection().Handler(http.HandlerFunc(chaos)))
	} else {
		handle(mux, "GET /products", products)
		handle(mux, "POST /checkout", checkout)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	mux.Handle("GET /metrics", promhttp.HandlerFor(prometheus.DefaultGatherer, promhttp.HandlerOpts{EnableOpenMetrics: true}))

	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		wait, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = srv.Shutdown(wait)
	}()
	logger.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		logger.Error("stopped", "error", err)
	}
	wait, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = flush(wait)
}

func tracing(ctx context.Context) (func(context.Context) error, error) {
	exporter, err := otlptracehttp.New(ctx) // reads OTEL_EXPORTER_OTLP_ENDPOINT
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(semconv.SchemaURL, semconv.ServiceName(service))))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{}) // carries the trace from shop to payment
	return tp.Shutdown, nil
}

var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service)

// handle adds a trace, a metric that points at the trace, and one log line per request.
func handle(mux *http.ServeMux, pattern string, h func(http.ResponseWriter, *http.Request) error) {
	// A counter that first appears at 5 hides those 5 from rate(), so start every series at 0.
	method, _, _ := strings.Cut(pattern, " ")
	for _, code := range []string{"200", "500", "502"} {
		duration.WithLabelValues(pattern, method, code)
	}
	mux.Handle(pattern, otelhttp.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		code := http.StatusOK
		err := h(w, r)
		if err != nil {
			code = http.StatusInternalServerError
			if e := (statusError)(0); errors.As(err, &e) {
				code = int(e)
			}
			http.Error(w, http.StatusText(code), code)
		}
		took := time.Since(start)

		span := trace.SpanContextFromContext(r.Context())
		observer := duration.WithLabelValues(r.Pattern, r.Method, strconv.Itoa(code))
		if span.IsSampled() {
			observer.(prometheus.ExemplarObserver).ObserveWithExemplar(took.Seconds(), prometheus.Labels{"trace_id": span.TraceID().String()})
		} else {
			observer.Observe(took.Seconds())
		}
		level := slog.LevelInfo
		if code >= 500 {
			level = slog.LevelError
		}
		attrs := []any{"route", r.Pattern, "code", code, "ms", took.Milliseconds(), "trace_id", span.TraceID().String()}
		if err != nil {
			attrs = append(attrs, "error", err.Error())
		}
		logger.Log(r.Context(), level, "request", attrs...)
	}), pattern))
}

type statusError int

func (e statusError) Error() string { return http.StatusText(int(e)) }

func products(w http.ResponseWriter, _ *http.Request) error {
	work(5, 20)
	return json.NewEncoder(w).Encode([]string{"กาแฟ", "ชาไทย", "โอเลี้ยง"})
}

func checkout(w http.ResponseWriter, r *http.Request) error {
	work(10, 30)
	req, err := http.NewRequestWithContext(r.Context(), "POST", os.Getenv("PAYMENT_URL")+"/charge", nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("payment did not answer: %w", errors.Join(statusError(http.StatusBadGateway), err))
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("payment answered %d: %w", res.StatusCode, statusError(http.StatusBadGateway))
	}
	return json.NewEncoder(w).Encode(map[string]string{"status": "paid"})
}

func charge(w http.ResponseWriter, _ *http.Request) error {
	work(20, 60)
	time.Sleep(time.Duration(chaosLatency.Load()) * time.Millisecond)
	if rand.Int64N(100) < chaosErrors.Load() {
		return errors.New("bank connection refused")
	}
	fmt.Fprintln(w, "ok")
	return nil
}

func chaos(w http.ResponseWriter, r *http.Request) {
	for name, v := range map[string]*atomic.Int64{"errors": &chaosErrors, "latency": &chaosLatency} {
		if q := r.FormValue(name); q != "" {
			n, err := strconv.ParseInt(q, 10, 64)
			if err != nil || n < 0 || n > 10_000 {
				http.Error(w, name+" must be a number from 0 to 10000", http.StatusBadRequest)
				return
			}
			v.Store(n)
		}
	}
	logger.Warn("chaos changed", "errors_percent", chaosErrors.Load(), "latency_ms", chaosLatency.Load())
	fmt.Fprintf(w, "errors=%d%% latency=+%dms\n", chaosErrors.Load(), chaosLatency.Load())
}

func work(minMS, maxMS int) {
	time.Sleep(time.Duration(minMS+rand.IntN(maxMS-minMS)) * time.Millisecond)
}
