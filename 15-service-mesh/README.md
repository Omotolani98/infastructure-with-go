# Module 15: Service Mesh 🕸️

> **The pitch:** End-game content. A service mesh sounds impossibly fancy until you see the trick: it's your Module 06 reverse proxy (Envoy, but industrial), deployed next to every app (a sidecar), configured by a central brain over gRPC (the xDS protocol). You've built every ingredient. This module assembles them at the highest level of the game — including writing your own control plane.

**⏱️ Total: ~6–8 hours in 25–40 min quests. This is the deepest water in the curriculum — go slow, and know that even partial completion here puts you in rare company.**

**You need:** Modules 06 (proxies, gRPC), 09–10 (containers, K8s), Docker. Istio experience nice-to-have, not required.

---

## 🚀 Quick Win (10 minutes — boss around an Envoy)

```bash
mkdir -p ~/go-quests/15 && cd ~/go-quests/15
cat << 'EOF' > envoy.yaml
static_resources:
  listeners:
    - name: main
      address:
        socket_address: { address: 0.0.0.0, port_value: 10000 }
      filter_chains:
        - filters:
            - name: envoy.filters.network.http_connection_manager
              typed_config:
                "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
                stat_prefix: ingress
                route_config:
                  virtual_hosts:
                    - name: all
                      domains: ["*"]
                      routes:
                        - match: { prefix: "/" }
                          route: { cluster: backend }
                http_filters:
                  - name: envoy.filters.http.router
                    typed_config:
                      "@type": type.googleapis.com/envoy.extensions.filters.http.router.v3.Router
  clusters:
    - name: backend
      type: LOGICAL_DNS
      connect_timeout: 5s
      load_assignment:
        cluster_name: backend
        endpoints:
          - lb_endpoints:
              - endpoint:
                  address:
                    socket_address: { address: httpbin.org, port_value: 80 }
EOF
docker run -d --name envoy -p 10000:10000 -p 9901:9901 \
  -v $PWD/envoy.yaml:/etc/envoy/envoy.yaml envoyproxy/envoy:v1.30-latest
curl -s localhost:10000/get | head -5
```

You just routed traffic through **the same proxy that carries most of the internet's microservice traffic** — the one inside Istio, App Mesh, and half the API gateways on Earth. Bonus: open http://localhost:9901 — Envoy's admin panel, your new debugging playground. ✅

> 🔁 **Back after a break?** `docker start envoy`, curl through it, poke the admin panel, next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. The mesh mental model | ~15 min | Sidecars + control plane, demystified |
| 2. Envoy config anatomy | ~30 min | Listener → route → cluster, in your fingers |
| 3. xDS: config over gRPC 🌟 | ~40 min | YOUR Go server configures Envoy live |
| 4. Dynamic updates | ~30 min | Change routing with zero restarts |
| 5. Istio's API | ~25 min | VirtualService & friends (mostly reading) |
| 6. WASM filters | ~35 min | Your Go code running INSIDE the proxy |
| 🏗️ Boss fight | ~2–3 hrs | A tiny service mesh, end to end |

---

## Quest 1: The Mesh Mental Model ⏱️ ~15 min (reading quest)

**One sentence:** Put a proxy next to every app (sidecar), make all traffic flow through the proxies, and control every proxy from one brain — now retries, mTLS, canaries, and metrics are *infrastructure*, not app code.

```
        CONTROL PLANE (the brain — e.g. Istio's istiod)
                    │  xDS over gRPC: "here's your routing table"
      ┌─────────────┼─────────────┐
      ▼             ▼             ▼
 ┌─────────┐   ┌─────────┐   ┌─────────┐
 │ App A   │   │ App B   │   │ App C   │
 │  ↕      │   │  ↕      │   │  ↕      │      DATA PLANE
 │ Envoy ◄─┼───┼► Envoy ◄─┼───┼► Envoy │      (the muscle)
 └─────────┘   └─────────┘   └─────────┘
```

The punchline for you specifically: **the control plane is a Go program that watches Kubernetes and pushes config over gRPC.** Watch loops (Module 10) + gRPC (Module 06). That's istiod's whole job, and Quest 3 is you doing it.

**🎯 Done when:** you can explain why apps in a mesh get retries and mTLS "for free." (Their traffic passes through a proxy that does it — the app never knows.)

- [ ] Quest 1 complete

---

## Quest 2: Envoy Config Anatomy ⏱️ ~30 min

**One sentence:** Every Envoy config is the same three nouns — a **listener** (where traffic enters) with **routes** (matching rules) pointing at **clusters** (groups of backends) — everything else is decoration.

```
listener :10000  →  route "/api → api_cluster"  →  cluster api_cluster [10.0.0.1, 10.0.0.2]
```

**👐 Try it now:** Evolve your Quick Win config by hand:
1. Run two local backends (your Module 06 servers, or `python3 -m http.server 9001/9002`)
2. Cluster with BOTH endpoints, `lb_policy: ROUND_ROBIN` — curl repeatedly, watch alternation (your Module 06 boss fight, now delegated to Envoy)
3. Two routes: `/one → cluster_a`, `/two → cluster_b` — path-based routing
4. Explore http://localhost:9901/config_dump and find your own config echoed back at you

**🎯 Done when:** you can hand-write listener→route→cluster from memory, and the admin panel's `/stats` shows your requests counted per cluster.

- [ ] Quest 2 complete

---

## Quest 3: xDS — Config Over gRPC 🌟 ⏱️ ~40 min — the boss-adjacent quest

**One sentence:** xDS is "discovery service" gRPC APIs — Envoy connects to YOUR server and asks "what are my listeners? clusters? endpoints?" and obeys whatever you answer.

The good news: [go-control-plane](https://github.com/envoyproxy/go-control-plane) does the protocol; you fill a **snapshot cache** with resources:

```go
import (
    "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
    "github.com/envoyproxy/go-control-plane/pkg/server/v3"
)

snapshotCache := cache.NewSnapshotCache(true, cache.IDHash{}, nil)

snapshot, _ := cache.NewSnapshot("v1", map[resource.Type][]types.Resource{
    resource.ClusterType:  {makeCluster("backend")},
    resource.EndpointType: {makeEndpoints("backend", "127.0.0.1", 9001)},
    resource.ListenerType: {makeListener("main", 10000)},
    resource.RouteType:    {makeRoute("main_route", "backend")},
})
snapshotCache.SetSnapshot(ctx, "envoy-node-1", snapshot)

grpcServer := grpc.NewServer()
xdsServer := server.NewServer(ctx, snapshotCache, nil)
discoverygrpc.RegisterAggregatedDiscoveryServiceServer(grpcServer, xdsServer)
// listen on :18000 — Module 06 gRPC, big-league edition
```

The `makeCluster`/`makeListener` builders are verbose protobuf struct-stuffing — tedious, not hard. Copy from go-control-plane's [example](https://github.com/envoyproxy/go-control-plane/tree/main/internal/example) and modify; that's what professionals do too.

**👐 Try it now:** Point an Envoy at your control plane (its bootstrap config = just "my xDS server is at :18000, my id is envoy-node-1" — the example repo has it). Start YOUR server, start Envoy, curl :10000 → traffic flows through config that **your Go program invented at runtime**.

**🎯 Done when:** `curl localhost:10000` works with an envoy.yaml that contains no routes at all — they all came from your code. Sit with how cool that is.

- [ ] Quest 3 complete 🌟

---

## Quest 4: Dynamic Updates ⏱️ ~30 min

**One sentence:** Push a new snapshot with a bumped version and every connected Envoy re-routes instantly — no restarts, no dropped requests; this is the mesh's whole magic trick.

```go
type ConfigManager struct {
    cache   cache.SnapshotCache
    version int
    mu      sync.Mutex          // Module 03, still earning its keep
}

func (m *ConfigManager) SetBackends(ctx context.Context, addrs []string) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.version++
    snapshot, err := cache.NewSnapshot(fmt.Sprintf("v%d", m.version),
        map[resource.Type][]types.Resource{
            resource.EndpointType: {makeEndpointsFor("backend", addrs)},
            // ... other resources carried over ...
        })
    if err != nil {
        return err
    }
    return m.cache.SetSnapshot(ctx, "envoy-node-1", snapshot)
}
```

**👐 Try it now:** Add a tiny HTTP admin endpoint to your control plane (`POST /backends` with a JSON list). Run a curl loop through Envoy, then live-switch the backend set from 9001 to 9002. The responses change mid-loop, zero downtime. Then the thought experiment: replace your admin endpoint with a K8s informer (Module 10 Quest 5) feeding pod IPs in... and you've described Istio's core loop exactly.

**🎯 Done when:** you've re-routed live traffic with an API call and the curl loop never noticed.

- [ ] Quest 4 complete

---

## Quest 5: Istio's API ⏱️ ~25 min (mostly reading, deliberately light)

**One sentence:** Istio wraps everything you just did in CRDs (Module 12!) — `VirtualService` = routes, `DestinationRule` = cluster policy — and istiod compiles them into the same xDS you've been speaking.

The two resources that matter, in YAML (how you'll actually meet them):

```yaml
# VirtualService: routing rules → becomes RDS config
apiVersion: networking.istio.io/v1beta1
kind: VirtualService
metadata: { name: my-service }
spec:
  hosts: ["my-service"]
  http:
    - route:
        - destination: { host: my-service, subset: v1 }
          weight: 90
        - destination: { host: my-service, subset: v2 }
          weight: 10          # ← a canary release, in 2 lines

---
# DestinationRule: subsets + traffic policy → becomes CDS config
apiVersion: networking.istio.io/v1beta1
kind: DestinationRule
metadata: { name: my-service }
spec:
  host: my-service
  subsets:
    - name: v1
      labels: { version: v1 }
    - name: v2
      labels: { version: v2 }
```

**👐 Try it now (choose your depth):** *Light:* just trace the mapping — which quest-3 concept does each field become? *Full:* `istioctl install` on kind, deploy two versions of an echo app, apply the 90/10 split, curl 20 times, count. Then run `istioctl proxy-config routes <pod>` and see YOUR xDS vocabulary in the output.

**🎯 Done when:** VirtualService reads to you as "oh, that's just RDS with nice ergonomics" — because it is.

- [ ] Quest 5 complete

---

## Quest 6: WASM Filters ⏱️ ~35 min

**One sentence:** Compile Go (TinyGo) to WebAssembly and Envoy runs it on every request — your code, injected into the data plane itself.

```go
// Build: tinygo build -o filter.wasm -scheduler=none -target=wasi main.go
func (ctx *httpContext) OnHttpRequestHeaders(numHeaders int, endOfStream bool) types.Action {
    proxywasm.AddHttpRequestHeader("x-processed-by", "my-wasm-filter")

    path, _ := proxywasm.GetHttpRequestHeader(":path")
    if strings.HasPrefix(path, "/admin") {
        proxywasm.SendHttpResponse(403, nil, []byte("nope 🙅"), -1)   // your code, blocking requests in-proxy
        return types.ActionPause
    }
    return types.ActionContinue
}
```

(Uses [proxy-wasm-go-sdk](https://github.com/tetratelabs/proxy-wasm-go-sdk); requires TinyGo. If the toolchain fights you for more than one session, reading the SDK's examples and moving on is an honorable completion — WASM filters are a niche specialty even among mesh people.)

**👐 Try it now:** SDK's example + the wasm filter block in envoy.yaml → curl and find your header in the response; curl `/admin` and get bounced by your own in-proxy bouncer.

**🎯 Done when:** a request was modified or rejected by Go code running *inside Envoy*, or you've consciously banked this as "know it exists" and moved on. Both count. Tick the box.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: A Tiny Service Mesh ⏱️ ~2–3 hrs

Assemble the module into **meshlet** — a genuinely-yours miniature mesh.

**The spec:**
1. Three copies of a demo app in Docker (each returns its own name), each paired with an Envoy sidecar container (docker network or compose — your Module 09 boss fight tooling shines here)
2. Your xDS control plane (Quests 3–4) configures ALL sidecars from one snapshot cache
3. Control plane admin API: `POST /route` sets traffic weights between app versions — demo an 80/20 canary shifting to 0/100, live, under a curl loop
4. Health checking: control plane polls backends (Module 03 worker pool!) and ejects dead ones from the endpoint set — kill a container, traffic reroutes within seconds
5. Observability cherry: scrape the Envoy admin `/stats/prometheus` endpoints into a Module 13 dashboard — per-service traffic and errors, mesh-style

**Session split:** ① sidecars + static routing through one Envoy each, ② central control plane driving all of them, ③ canary weights API, ④ health ejection + dashboard.

**🎯 Done when:** the kill-a-backend demo shows traffic instantly flowing around the failure while your dashboard draws it happening. That's a service mesh. Yours. Under 1000 lines.

- [ ] 🏆 **END-GAME BOSS DOWN** — **commit:** `git commit -am "Module 15: I built a service mesh. an actual service mesh. 🕸️"`

---

## 🧪 Optional Side Quests

- **Rate-limit service** (~45 min): Envoy can outsource rate-limit decisions over gRPC — implement the `RateLimitService` interface backed by Redis (Module 08!). Your Go service saying yes/no to every request.
- **mesh-debug CLI** (~40 min): Cobra tool that queries Envoy admin APIs and pretty-prints listeners/clusters/routes — a mini `istioctl proxy-config` (Module 05, final appearance).
- **K8s-native control plane** (~90 min): swap the boss fight's admin API for a K8s informer feeding endpoints from real pod IPs. At that point you have re-derived istiod's architecture from first principles.

---

## 😵 Overwhelmed? Absolutely fair — this is the summit

Minimum viable module: Quests 1, 2, 3 + boss steps 1–3. Envoy anatomy + a working xDS control plane already puts you past most senior engineers. Quests 5–6 are garnish; the mesh mental model is the meal.

---

## 📚 If you want more

- [xDS protocol docs](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol) — the primary source
- [go-control-plane](https://github.com/envoyproxy/go-control-plane) — including the example server you cribbed from (as intended)
- [Istio docs](https://istio.io/latest/docs/) — now readable as "a UI over things I've built"

---

## ➡️ Next up

🎉🎉🎉 **CURRICULUM COMPLETE.** All that remains is the victory lap:

**[projects/](../projects/)** — capstone projects that bundle everything into portfolio pieces. You're no longer learning infrastructure Go. You're doing it.
