# Module 13: Prometheus & Observability

## Overview

Observability is critical for operating infrastructure at scale. This module covers instrumenting Go applications with Prometheus, building custom exporters, and integrating with the broader observability ecosystem. You'll learn the patterns used by production monitoring systems.

**Why this matters for Infrastructure Engineering:**
- Prometheus is the standard for cloud-native monitoring
- Every infrastructure tool needs metrics
- Understanding metrics helps debug production issues
- Alerting enables proactive operations

---

## Prerequisites

- Completed Part 1-3
- Basic understanding of monitoring concepts
- Docker for running Prometheus locally

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Instrument Go applications with Prometheus
- [ ] Build custom exporters
- [ ] Create and expose metrics
- [ ] Set up alerting rules
- [ ] Use OpenTelemetry for tracing
- [ ] Build observability dashboards

---

## Key Concepts

### 1. Prometheus Metrics Basics

```go
import (
    "net/http"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

// Counter - only goes up
var httpRequestsTotal = promauto.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total number of HTTP requests",
    },
    []string{"method", "path", "status"},
)

// Gauge - can go up and down
var activeConnections = promauto.NewGauge(
    prometheus.GaugeOpts{
        Name: "active_connections",
        Help: "Number of active connections",
    },
)

// Histogram - distributions with buckets
var requestDuration = promauto.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request duration in seconds",
        Buckets: prometheus.DefBuckets, // .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
    },
    []string{"method", "path"},
)

// Summary - similar to histogram but calculates quantiles
var requestSize = promauto.NewSummaryVec(
    prometheus.SummaryOpts{
        Name:       "http_request_size_bytes",
        Help:       "HTTP request size in bytes",
        Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
    },
    []string{"method"},
)

func main() {
    http.Handle("/metrics", promhttp.Handler())
    http.ListenAndServe(":8080", nil)
}
```

### 2. Instrumenting HTTP Servers

```go
import (
    "net/http"
    "time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    httpRequests = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Namespace: "myapp",
            Subsystem: "http",
            Name:      "requests_total",
            Help:      "Total HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    httpDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Namespace: "myapp",
            Subsystem: "http",
            Name:      "request_duration_seconds",
            Help:      "HTTP request duration",
            Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
        },
        []string{"method", "path"},
    )

    httpInFlight = promauto.NewGauge(
        prometheus.GaugeOpts{
            Namespace: "myapp",
            Subsystem: "http",
            Name:      "requests_in_flight",
            Help:      "HTTP requests currently in flight",
        },
    )
)

// Middleware for automatic instrumentation
func instrumentHandler(path string, handler http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        httpInFlight.Inc()
        defer httpInFlight.Dec()

        // Wrap response writer to capture status code
        wrapped := &statusResponseWriter{ResponseWriter: w, statusCode: 200}

        handler.ServeHTTP(wrapped, r)

        duration := time.Since(start).Seconds()
        status := fmt.Sprintf("%d", wrapped.statusCode)

        httpRequests.WithLabelValues(r.Method, path, status).Inc()
        httpDuration.WithLabelValues(r.Method, path).Observe(duration)
    })
}

type statusResponseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (w *statusResponseWriter) WriteHeader(code int) {
    w.statusCode = code
    w.ResponseWriter.WriteHeader(code)
}

func main() {
    mux := http.NewServeMux()

    mux.Handle("/api/users", instrumentHandler("/api/users", http.HandlerFunc(usersHandler)))
    mux.Handle("/api/orders", instrumentHandler("/api/orders", http.HandlerFunc(ordersHandler)))
    mux.Handle("/metrics", promhttp.Handler())

    http.ListenAndServe(":8080", mux)
}
```

### 3. Custom Collectors

```go
import (
    "github.com/prometheus/client_golang/prometheus"
)

// Custom collector for dynamic metrics
type DatabaseCollector struct {
    db *sql.DB

    connections *prometheus.Desc
    queries     *prometheus.Desc
}

func NewDatabaseCollector(db *sql.DB) *DatabaseCollector {
    return &DatabaseCollector{
        db: db,
        connections: prometheus.NewDesc(
            "database_connections",
            "Number of database connections",
            []string{"state"},
            nil,
        ),
        queries: prometheus.NewDesc(
            "database_queries_total",
            "Total database queries",
            nil,
            nil,
        ),
    }
}

func (c *DatabaseCollector) Describe(ch chan<- *prometheus.Desc) {
    ch <- c.connections
    ch <- c.queries
}

func (c *DatabaseCollector) Collect(ch chan<- prometheus.Metric) {
    stats := c.db.Stats()

    ch <- prometheus.MustNewConstMetric(
        c.connections,
        prometheus.GaugeValue,
        float64(stats.OpenConnections),
        "open",
    )

    ch <- prometheus.MustNewConstMetric(
        c.connections,
        prometheus.GaugeValue,
        float64(stats.InUse),
        "in_use",
    )

    ch <- prometheus.MustNewConstMetric(
        c.connections,
        prometheus.GaugeValue,
        float64(stats.Idle),
        "idle",
    )
}

func main() {
    db, _ := sql.Open("postgres", "...")

    collector := NewDatabaseCollector(db)
    prometheus.MustRegister(collector)

    http.Handle("/metrics", promhttp.Handler())
    http.ListenAndServe(":8080", nil)
}
```

### 4. Building an Exporter

```go
package main

import (
    "encoding/json"
    "net/http"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

// External service metrics
type ServiceMetrics struct {
    ActiveUsers int     `json:"active_users"`
    Requests    int64   `json:"total_requests"`
    ErrorRate   float64 `json:"error_rate"`
    Uptime      float64 `json:"uptime_seconds"`
}

type ServiceExporter struct {
    serviceURL string
    client     *http.Client

    activeUsers *prometheus.Desc
    requests    *prometheus.Desc
    errorRate   *prometheus.Desc
    uptime      *prometheus.Desc
    scrapeErrors prometheus.Counter
}

func NewServiceExporter(url string) *ServiceExporter {
    return &ServiceExporter{
        serviceURL: url,
        client:     &http.Client{Timeout: 5 * time.Second},

        activeUsers: prometheus.NewDesc(
            "service_active_users",
            "Number of active users",
            nil, nil,
        ),
        requests: prometheus.NewDesc(
            "service_requests_total",
            "Total requests processed",
            nil, nil,
        ),
        errorRate: prometheus.NewDesc(
            "service_error_rate",
            "Current error rate",
            nil, nil,
        ),
        uptime: prometheus.NewDesc(
            "service_uptime_seconds",
            "Service uptime in seconds",
            nil, nil,
        ),
        scrapeErrors: prometheus.NewCounter(prometheus.CounterOpts{
            Name: "service_exporter_scrape_errors_total",
            Help: "Total scrape errors",
        }),
    }
}

func (e *ServiceExporter) Describe(ch chan<- *prometheus.Desc) {
    ch <- e.activeUsers
    ch <- e.requests
    ch <- e.errorRate
    ch <- e.uptime
    e.scrapeErrors.Describe(ch)
}

func (e *ServiceExporter) Collect(ch chan<- prometheus.Metric) {
    metrics, err := e.fetchMetrics()
    if err != nil {
        e.scrapeErrors.Inc()
        e.scrapeErrors.Collect(ch)
        return
    }

    ch <- prometheus.MustNewConstMetric(e.activeUsers, prometheus.GaugeValue, float64(metrics.ActiveUsers))
    ch <- prometheus.MustNewConstMetric(e.requests, prometheus.CounterValue, float64(metrics.Requests))
    ch <- prometheus.MustNewConstMetric(e.errorRate, prometheus.GaugeValue, metrics.ErrorRate)
    ch <- prometheus.MustNewConstMetric(e.uptime, prometheus.GaugeValue, metrics.Uptime)
    e.scrapeErrors.Collect(ch)
}

func (e *ServiceExporter) fetchMetrics() (*ServiceMetrics, error) {
    resp, err := e.client.Get(e.serviceURL + "/status")
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var metrics ServiceMetrics
    if err := json.NewDecoder(resp.Body).Decode(&metrics); err != nil {
        return nil, err
    }

    return &metrics, nil
}

func main() {
    exporter := NewServiceExporter("http://localhost:9000")
    prometheus.MustRegister(exporter)

    http.Handle("/metrics", promhttp.Handler())
    log.Println("Starting exporter on :9100")
    log.Fatal(http.ListenAndServe(":9100", nil))
}
```

### 5. OpenTelemetry Tracing

```go
import (
    "context"

    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/sdk/resource"
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
    "go.opentelemetry.io/otel/trace"
)

func initTracer() (*sdktrace.TracerProvider, error) {
    exporter, err := jaeger.New(jaeger.WithCollectorEndpoint(
        jaeger.WithEndpoint("http://localhost:14268/api/traces"),
    ))
    if err != nil {
        return nil, err
    }

    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String("my-service"),
            attribute.String("environment", "production"),
        )),
    )

    otel.SetTracerProvider(tp)
    return tp, nil
}

func processRequest(ctx context.Context, userID string) error {
    tracer := otel.Tracer("my-service")

    ctx, span := tracer.Start(ctx, "processRequest")
    defer span.End()

    span.SetAttributes(
        attribute.String("user.id", userID),
    )

    // Child span
    if err := fetchUserData(ctx, userID); err != nil {
        span.RecordError(err)
        return err
    }

    return nil
}

func fetchUserData(ctx context.Context, userID string) error {
    tracer := otel.Tracer("my-service")

    ctx, span := tracer.Start(ctx, "fetchUserData",
        trace.WithAttributes(attribute.String("user.id", userID)),
    )
    defer span.End()

    // Database call
    _, dbSpan := tracer.Start(ctx, "database.query")
    // Do database query...
    dbSpan.End()

    return nil
}

func main() {
    tp, err := initTracer()
    if err != nil {
        log.Fatal(err)
    }
    defer tp.Shutdown(context.Background())

    // Your application code...
}
```

### 6. Logging with Structure

```go
import (
    "os"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

func initLogger() *zap.Logger {
    config := zap.NewProductionConfig()
    config.EncoderConfig.TimeKey = "timestamp"
    config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

    logger, _ := config.Build()
    return logger
}

func main() {
    logger := initLogger()
    defer logger.Sync()

    // Structured logging
    logger.Info("Server starting",
        zap.String("host", "localhost"),
        zap.Int("port", 8080),
    )

    // With context
    reqLogger := logger.With(
        zap.String("request_id", "abc123"),
        zap.String("user_id", "user456"),
    )

    reqLogger.Info("Processing request")
    reqLogger.Error("Request failed",
        zap.Error(err),
        zap.Duration("duration", time.Since(start)),
    )
}

// HTTP middleware for request logging
func loggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            requestID := uuid.New().String()

            // Add to context
            ctx := context.WithValue(r.Context(), "request_id", requestID)
            r = r.WithContext(ctx)

            wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}
            next.ServeHTTP(wrapped, r)

            logger.Info("HTTP request",
                zap.String("request_id", requestID),
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.Int("status", wrapped.statusCode),
                zap.Duration("duration", time.Since(start)),
                zap.String("remote_addr", r.RemoteAddr),
            )
        })
    }
}
```

### 7. Alerting Rules

```yaml
# prometheus/rules/alerts.yml
groups:
  - name: application
    rules:
      - alert: HighErrorRate
        expr: |
          sum(rate(http_requests_total{status=~"5.."}[5m])) /
          sum(rate(http_requests_total[5m])) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value | humanizePercentage }}"

      - alert: HighLatency
        expr: |
          histogram_quantile(0.95,
            sum(rate(http_request_duration_seconds_bucket[5m])) by (le, path)
          ) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency on {{ $labels.path }}"
          description: "P95 latency is {{ $value | humanizeDuration }}"

      - alert: ServiceDown
        expr: up == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Service {{ $labels.job }} is down"

      - alert: HighMemoryUsage
        expr: |
          process_resident_memory_bytes / 1024 / 1024 > 500
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage"
          description: "Memory usage is {{ $value | humanize }}MB"
```

### 8. Grafana Dashboard JSON

```go
// Programmatically create Grafana dashboards
import (
    "encoding/json"
)

type Dashboard struct {
    Title  string  `json:"title"`
    Panels []Panel `json:"panels"`
}

type Panel struct {
    Title   string   `json:"title"`
    Type    string   `json:"type"`
    Targets []Target `json:"targets"`
    GridPos GridPos  `json:"gridPos"`
}

type Target struct {
    Expr   string `json:"expr"`
    Legend string `json:"legendFormat"`
}

type GridPos struct {
    H int `json:"h"`
    W int `json:"w"`
    X int `json:"x"`
    Y int `json:"y"`
}

func createDashboard() *Dashboard {
    return &Dashboard{
        Title: "My Application Dashboard",
        Panels: []Panel{
            {
                Title: "Request Rate",
                Type:  "graph",
                Targets: []Target{
                    {
                        Expr:   "sum(rate(http_requests_total[5m])) by (path)",
                        Legend: "{{ path }}",
                    },
                },
                GridPos: GridPos{H: 8, W: 12, X: 0, Y: 0},
            },
            {
                Title: "Error Rate",
                Type:  "graph",
                Targets: []Target{
                    {
                        Expr:   `sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))`,
                        Legend: "error rate",
                    },
                },
                GridPos: GridPos{H: 8, W: 12, X: 12, Y: 0},
            },
            {
                Title: "Latency P95",
                Type:  "graph",
                Targets: []Target{
                    {
                        Expr:   "histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))",
                        Legend: "p95",
                    },
                },
                GridPos: GridPos{H: 8, W: 12, X: 0, Y: 8},
            },
        },
    }
}
```

---

## Hands-on Exercises

### Exercise 1: Basic Instrumentation
Instrument a web service with:
1. Request counter
2. Request duration histogram
3. Active connections gauge
4. Error rate

### Exercise 2: Custom Exporter
Build an exporter for a service that:
1. Fetches metrics from HTTP endpoint
2. Exposes Prometheus metrics
3. Handles errors gracefully
4. Includes exporter health metrics

### Exercise 3: Distributed Tracing
Add tracing to a microservices app:
1. Configure OpenTelemetry
2. Add spans to handlers
3. Propagate context
4. View in Jaeger

### Exercise 4: Alerting Setup
Create alerting rules for:
1. High error rate
2. High latency
3. Service down
4. Resource exhaustion

### Exercise 5: Dashboard Creation
Build a Grafana dashboard with:
1. Request rate graph
2. Error rate panel
3. Latency heatmap
4. Resource usage gauges

---

## Mini-Projects

### Project 1: Full Observability Stack
Set up complete observability.

**Requirements:**
- Prometheus metrics
- Jaeger tracing
- Structured logging
- Grafana dashboards
- Alert rules

### Project 2: SLO Dashboard
Create an SLO tracking system.

**Requirements:**
- Define SLIs
- Calculate error budgets
- Burn rate alerts
- Historical tracking
- Reports

### Project 3: Custom Metrics Aggregator
Build a metrics aggregation service.

**Requirements:**
- Collect from multiple sources
- Aggregate and transform
- Push to Prometheus
- Handle backpressure
- Retry logic

### Project 4: Anomaly Detector
Create an anomaly detection system.

**Requirements:**
- Collect metrics
- Baseline calculation
- Anomaly detection
- Alert generation
- Dashboard visualization

---

## Resources

### Official Documentation
- [Prometheus Go Client](https://github.com/prometheus/client_golang)
- [OpenTelemetry Go](https://opentelemetry.io/docs/go/)
- [Zap Logger](https://github.com/uber-go/zap)

### Tutorials
- [Instrumenting Go Applications](https://prometheus.io/docs/guides/go-application/)
- [OpenTelemetry Getting Started](https://opentelemetry.io/docs/go/getting-started/)

### Books
- "Prometheus: Up & Running" by Brian Brazil
- "Distributed Tracing in Practice" by Austin Parker

---

## Checklist

### Prometheus
- [ ] Counter metrics
- [ ] Gauge metrics
- [ ] Histogram metrics
- [ ] Summary metrics
- [ ] Custom labels
- [ ] Custom collectors

### HTTP Instrumentation
- [ ] Request counting
- [ ] Duration histograms
- [ ] In-flight gauge
- [ ] Error tracking

### Exporters
- [ ] Custom collector
- [ ] External data fetch
- [ ] Error handling
- [ ] Health metrics

### Tracing
- [ ] OpenTelemetry setup
- [ ] Span creation
- [ ] Context propagation
- [ ] Attributes
- [ ] Error recording

### Logging
- [ ] Structured logging
- [ ] Log levels
- [ ] Request context
- [ ] Correlation IDs

### Alerting
- [ ] Recording rules
- [ ] Alert rules
- [ ] Severity levels
- [ ] Annotations

---

## Next Steps

Once you've completed this module, move on to:

**[14-terraform-pulumi](../14-terraform-pulumi/)** - Infrastructure as Code with Go providers.
