# Module 13: Prometheus & Observability 📈

> **The pitch:** Everything you've built so far is a black box. This module gives it eyes. Three lines of Go and your app has a `/metrics` endpoint; add Prometheus and Grafana and suddenly you have *live dashboards of your own code*. Fair warning: watching your own graphs move is genuinely addictive — this is the module people don't want to stop playing with.

**⏱️ Total: ~5–6 hours in 20–30 min quests.**

**You need:** Modules 01–03 + 06. Docker for running Prometheus/Grafana. (K8s modules NOT required — you can do this right after Module 06 as a fun detour.)

---

## 🚀 Quick Win (7 minutes — your app gets a pulse)

```bash
mkdir -p ~/go-quests/13 && cd ~/go-quests/13
go mod init quests/13
go get github.com/prometheus/client_golang/prometheus/promhttp
cat << 'EOF' > main.go
package main

import (
    "net/http"

    "github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
    http.Handle("/metrics", promhttp.Handler())
    http.ListenAndServe(":8080", nil)
}
EOF
go run main.go &
curl -s localhost:8080/metrics | head -20
```

Look at all that! Goroutine counts, memory stats, GC timing — **the Go runtime instruments itself for free.** Every Prometheus-monitored Go service on Earth starts exactly here. ✅ (`kill %1` to stop.)

> 🔁 **Back after a break?** `curl localhost:8080/metrics | grep myapp` on whatever you built last, then next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. The four metric types 🌟 | ~25 min | Counter, Gauge, Histogram, Summary |
| 2. Instrument an HTTP server | ~25 min | The middleware trifecta everyone uses |
| 3. Run Prometheus + PromQL | ~30 min | Query your own metrics — the fun begins |
| 4. Grafana | ~25 min | The pretty graphs. THE reward quest |
| 5. Alerts | ~20 min | Rules that page people (not you, yet) |
| 6. Structured logs | ~15 min | zap: logs a machine can search |
| 🏗️ Boss fight | ~90 min | Full observability stack for YOUR url-shortener |

---

## Quest 1: The Four Metric Types 🌟 ⏱️ ~25 min

**One sentence:** Counter only goes up (requests served), Gauge goes both ways (active connections), Histogram buckets durations (latency), Summary is Histogram's fussy cousin you'll rarely need.

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

// Counter — lifetime total. Only ever .Inc() / .Add():
var requestsTotal = promauto.NewCounterVec(
    prometheus.CounterOpts{
        Name: "myapp_http_requests_total",
        Help: "Total HTTP requests",
    },
    []string{"method", "path", "status"},   // labels = free-form dimensions
)

// Gauge — current value. Up AND down:
var activeConnections = promauto.NewGauge(
    prometheus.GaugeOpts{Name: "myapp_active_connections", Help: "Right-now connections"},
)

// Histogram — observations sorted into buckets (for latencies, sizes):
var requestDuration = promauto.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "myapp_request_duration_seconds",
        Help:    "Request duration",
        Buckets: prometheus.DefBuckets,   // sensible defaults, don't overthink
    },
    []string{"method", "path"},
)

// Using them is one-liners:
requestsTotal.WithLabelValues("GET", "/todos", "200").Inc()
activeConnections.Inc()   // ...later... activeConnections.Dec()
requestDuration.WithLabelValues("GET", "/todos").Observe(0.042)
```

⚠️ **The one design rule:** labels multiply. `method × path × status` is fine; a `user_id` label with a million users will melt Prometheus. Low-cardinality labels only.

**👐 Try it now:** Add a counter and a gauge to your Quick Win app; bump them from a dummy endpoint; watch the numbers move in `/metrics` with repeated curls.

**🎯 Done when:** you can name which type fits: "jobs processed" (counter), "queue depth" (gauge), "job duration" (histogram).

- [ ] Quest 1 complete 🌟

---

## Quest 2: Instrument an HTTP Server ⏱️ ~25 min

**One sentence:** One middleware (Module 06 Quest 3!) gives every endpoint the sacred trio: request count, duration, in-flight gauge.

```go
func instrument(path string, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        inFlight.Inc()
        defer inFlight.Dec()

        wrapped := &statusWriter{ResponseWriter: w, status: 200}
        next.ServeHTTP(wrapped, r)

        requestsTotal.WithLabelValues(r.Method, path, fmt.Sprint(wrapped.status)).Inc()
        requestDuration.WithLabelValues(r.Method, path).Observe(time.Since(start).Seconds())
    })
}

type statusWriter struct {
    http.ResponseWriter
    status int
}

func (w *statusWriter) WriteHeader(code int) {
    w.status = code
    w.ResponseWriter.WriteHeader(code)
}
```

**👐 Try it now:** Wrap a couple of toy endpoints (one fast, one with `time.Sleep(300*time.Millisecond)`, one that returns 500 randomly ~10% of the time — this fake flakiness makes Quests 3–5 way more fun). Hammer them with a curl loop.

**🎯 Done when:** `/metrics` shows per-path counts and duration buckets that match what you did to the app.

- [ ] Quest 2 complete

---

## Quest 3: Run Prometheus + PromQL ⏱️ ~30 min

**One sentence:** Prometheus scrapes your `/metrics` every 15s and stores the history — then PromQL turns raw counters into rates, percentiles, and error ratios.

```yaml
# prometheus.yml
scrape_configs:
  - job_name: myapp
    static_configs:
      - targets: ["host.docker.internal:8080"]
```

```bash
docker run -d --name prom -p 9090:9090 \
  -v $PWD/prometheus.yml:/etc/prometheus/prometheus.yml prom/prometheus
# open http://localhost:9090
```

The three PromQL spells that cover 80% of real life:

```promql
# requests per second, per path:
sum(rate(myapp_http_requests_total[5m])) by (path)

# error rate (fraction of 5xx):
sum(rate(myapp_http_requests_total{status=~"5.."}[5m]))
  / sum(rate(myapp_http_requests_total[5m]))

# p95 latency:
histogram_quantile(0.95,
  sum(rate(myapp_request_duration_seconds_bucket[5m])) by (le))
```

**👐 Try it now:** Keep a curl loop hitting your flaky endpoint, then run all three queries in the Prometheus UI (use Graph view). Watch your ~10% error rate show up as an actual measured line.

**🎯 Done when:** the error-rate query displays roughly the failure rate you coded in. You measured your own bug. On purpose. Like a professional.

- [ ] Quest 3 complete

---

## Quest 4: Grafana ⏱️ ~25 min — the reward quest 🍬

**One sentence:** Grafana points at Prometheus and turns your PromQL into dashboards you'll leave open on a second monitor just to feel things.

```bash
docker run -d --name grafana -p 3000:3000 grafana/grafana
# open http://localhost:3000 (admin/admin)
# Connections → Data sources → Prometheus → URL: http://host.docker.internal:9090
```

Build a dashboard with 4 panels, one per PromQL spell:
1. **Request rate** by path (time series)
2. **Error rate** (time series, red, threshold line at 5%)
3. **p95 latency** (time series)
4. **In-flight requests** (stat panel, big number)

**👐 Try it now:** Build it, then perform for your dashboard: blast traffic with a loop and watch the rate climb; stop it and watch the decay. You are now the person in the movie hacking scene.

**🎯 Done when:** you've got a dashboard you're a little proud of. Screenshot it. This is the visible artifact of the whole module.

- [ ] Quest 4 complete

---

## Quest 5: Alerts ⏱️ ~20 min

**One sentence:** Alert rules are PromQL + a threshold + a duration — "if error rate > 5% for 5 minutes, scream."

```yaml
# rules/alerts.yml
groups:
  - name: application
    rules:
      - alert: HighErrorRate
        expr: |
          sum(rate(myapp_http_requests_total{status=~"5.."}[5m]))
            / sum(rate(myapp_http_requests_total[5m])) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate: {{ $value | humanizePercentage }}"

      - alert: ServiceDown
        expr: up == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "{{ $labels.job }} is down"
```

The `for: 5m` is the wisdom part: one bad scrape shouldn't page a human at 3am. Sustained badness should.

**👐 Try it now:** Wire the rules file into prometheus.yml (`rule_files: ["rules/*.yml"]`), restart, and check the Alerts tab. Crank your fake failure rate to 50%, wait, and watch the alert go from green → PENDING → FIRING. Then kill your app and watch ServiceDown fire too.

**🎯 Done when:** you've seen FIRING in red and felt the tiny jolt of ops adrenaline.

- [ ] Quest 5 complete

---

## Quest 6: Structured Logs ⏱️ ~15 min

**One sentence:** `zap` logs key-value JSON instead of prose, so machines (and future-you at 2am) can filter by field instead of grepping vibes.

```go
import "go.uber.org/zap"

logger, _ := zap.NewProduction()
defer logger.Sync()

logger.Info("request handled",
    zap.String("method", "GET"),
    zap.String("path", "/todos"),
    zap.Int("status", 200),
    zap.Duration("duration", elapsed),
)
// → {"level":"info","timestamp":"...","msg":"request handled","method":"GET",...}
```

**👐 Try it now:** Swap the `log.Printf` calls in any old project for zap. Pipe the output through `| grep '"status":500'` — that's the whole pitch, experienced.

**🎯 Done when:** your logs are JSON and you found a specific request in them with grep in one try.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Give Your URL Shortener Eyes ⏱️ ~90 min

Take your Module 08 URL shortener (or any HTTP app you've built) and give it the full production observability treatment.

**The spec:**
1. Instrument it: request trio (Quest 2) + **one business metric** — `shortener_redirects_total{code=...}`... wait, no — code is high-cardinality! Make it `shortener_redirects_total` and feel good about catching that yourself
2. A `shortener_cache_hits_total` / `misses_total` counter pair around the Redis layer — now cache effectiveness is a *graph*
3. Prometheus scraping it, Grafana dashboard: traffic, error rate, p95, cache hit ratio (`hits / (hits+misses)`)
4. One alert: error rate > 5% for 2m
5. Structured logs with zap throughout
6. Demo: traffic-generator script, dashboard on screen, break something on purpose, watch the alert fire, fix it, watch it resolve

**Session split:** ① instrument, ② Prometheus + dashboard, ③ alert + logs + the demo.

**🎯 Done when:** you can answer "is the cache even helping?" by *looking at a graph* instead of guessing. That's observability — the end of vibes-based debugging.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 13: my apps have eyes now 📈"`

---

## 🧪 Optional Side Quests

- **Custom exporter** (~45 min): a standalone binary that polls some third-party JSON status endpoint and re-exposes it as Prometheus metrics — this is a real product category (there are hundreds of `*_exporter` projects; now you can write one).
- **OpenTelemetry tracing** (~60 min): spans + Jaeger. The third pillar. Worth a session if you loved this module.
- **Operator metrics** (~20 min): your Module 12 operator already serves metrics on :8080 — controller-runtime instrumented it for free. Go look at `controller_runtime_reconcile_total`. Dashboard your own operator. Full circle.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 2, 3 + boss steps 1–3. Metrics + PromQL + one dashboard is the professional core; alerting and logging refine it later.

---

## 📚 If you want more

- [Instrumenting Go apps](https://prometheus.io/docs/guides/go-application/) — official, short
- 📖 "Prometheus: Up & Running" — Brian Brazil, the reference
- [Awesome Prometheus alerts](https://samber.github.io/awesome-prometheus-alerts/) — battle-tested rule library to steal from

---

## ➡️ Next up

**[14-terraform-pulumi](../14-terraform-pulumi/)** — Infrastructure as Code from the inside: write your own Terraform provider. Deep magic, but you've got the spellbook now.
