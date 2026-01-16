# Module 15: Service Mesh

## Overview

Service meshes provide advanced networking capabilities for microservices. This module covers Envoy proxy, Istio internals, xDS protocol, and building mesh components. You'll understand how modern service meshes work at the code level.

**Why this matters for Infrastructure Engineering:**
- Service meshes are critical for microservices
- Envoy/Istio power many production systems
- Understanding internals helps debug complex issues
- Extending mesh requires deep knowledge

---

## Prerequisites

- Completed Part 1-3 and Module 10-12 (Kubernetes)
- Basic understanding of proxies and networking
- Kubernetes cluster for testing

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Understand service mesh architecture
- [ ] Work with Envoy configuration
- [ ] Implement xDS control plane
- [ ] Build Envoy filters (WASM)
- [ ] Configure Istio resources
- [ ] Debug mesh networking

---

## Key Concepts

### 1. Service Mesh Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                       Control Plane                             │
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐            │
│  │   Pilot     │  │   Citadel   │  │   Galley    │            │
│  │  (Config)   │  │  (Security) │  │ (Validation)│            │
│  └──────┬──────┘  └──────┬──────┘  └─────────────┘            │
│         │                │                                     │
│         │     xDS        │  Certs                              │
│         ▼                ▼                                     │
└─────────────────────────────────────────────────────────────────┘
                          │
         ┌────────────────┼────────────────┐
         │                │                │
         ▼                ▼                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        Data Plane                               │
│                                                                 │
│  ┌─────────────┐      ┌─────────────┐      ┌─────────────┐    │
│  │   Pod A     │      │   Pod B     │      │   Pod C     │    │
│  │ ┌─────────┐ │      │ ┌─────────┐ │      │ ┌─────────┐ │    │
│  │ │  App    │ │      │ │  App    │ │      │ │  App    │ │    │
│  │ └────┬────┘ │      │ └────┬────┘ │      │ └────┬────┘ │    │
│  │      │      │      │      │      │      │      │      │    │
│  │ ┌────▼────┐ │      │ ┌────▼────┐ │      │ ┌────▼────┐ │    │
│  │ │  Envoy  │◄├──────┼►│  Envoy  │◄├──────┼►│  Envoy  │ │    │
│  │ │ (Sidecar)│ │      │ │ (Sidecar)│ │      │ │ (Sidecar)│ │    │
│  │ └─────────┘ │      │ └─────────┘ │      │ └─────────┘ │    │
│  └─────────────┘      └─────────────┘      └─────────────┘    │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 2. Envoy Configuration

```yaml
# envoy.yaml - Basic configuration
static_resources:
  listeners:
    - name: listener_0
      address:
        socket_address:
          address: 0.0.0.0
          port_value: 8080
      filter_chains:
        - filters:
            - name: envoy.filters.network.http_connection_manager
              typed_config:
                "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
                stat_prefix: ingress_http
                route_config:
                  name: local_route
                  virtual_hosts:
                    - name: local_service
                      domains: ["*"]
                      routes:
                        - match:
                            prefix: "/"
                          route:
                            cluster: service_backend
                http_filters:
                  - name: envoy.filters.http.router
                    typed_config:
                      "@type": type.googleapis.com/envoy.extensions.filters.http.router.v3.Router

  clusters:
    - name: service_backend
      connect_timeout: 5s
      type: LOGICAL_DNS
      lb_policy: ROUND_ROBIN
      load_assignment:
        cluster_name: service_backend
        endpoints:
          - lb_endpoints:
              - endpoint:
                  address:
                    socket_address:
                      address: backend
                      port_value: 8080
```

### 3. xDS Control Plane

```go
// xDS server implementation
package main

import (
    "context"
    "log"
    "net"

    cluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
    core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
    endpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
    listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
    route "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
    hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
    "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
    "github.com/envoyproxy/go-control-plane/pkg/server/v3"
    "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
    "google.golang.org/grpc"
    "google.golang.org/protobuf/types/known/anypb"
    "google.golang.org/protobuf/types/known/durationpb"
)

func main() {
    // Create snapshot cache
    snapshotCache := cache.NewSnapshotCache(true, cache.IDHash{}, nil)

    // Create initial snapshot
    snapshot, _ := cache.NewSnapshot("1",
        map[resource.Type][]types.Resource{
            resource.ClusterType:  {makeCluster("service1")},
            resource.EndpointType: {makeEndpoint("service1", "10.0.0.1", 8080)},
            resource.ListenerType: {makeListener("listener_0", "service1")},
            resource.RouteType:    {makeRoute("route_0", "service1")},
        },
    )

    snapshotCache.SetSnapshot(context.Background(), "node-1", snapshot)

    // Start gRPC server
    grpcServer := grpc.NewServer()
    xdsServer := server.NewServer(context.Background(), snapshotCache, nil)

    // Register xDS services
    discoverygrpc.RegisterAggregatedDiscoveryServiceServer(grpcServer, xdsServer)

    lis, _ := net.Listen("tcp", ":18000")
    log.Println("xDS server listening on :18000")
    grpcServer.Serve(lis)
}

func makeCluster(name string) *cluster.Cluster {
    return &cluster.Cluster{
        Name:                 name,
        ConnectTimeout:       durationpb.New(5 * time.Second),
        ClusterDiscoveryType: &cluster.Cluster_Type{Type: cluster.Cluster_EDS},
        EdsClusterConfig: &cluster.Cluster_EdsClusterConfig{
            EdsConfig: &core.ConfigSource{
                ConfigSourceSpecifier: &core.ConfigSource_Ads{
                    Ads: &core.AggregatedConfigSource{},
                },
            },
        },
        LbPolicy: cluster.Cluster_ROUND_ROBIN,
    }
}

func makeEndpoint(clusterName, address string, port uint32) *endpoint.ClusterLoadAssignment {
    return &endpoint.ClusterLoadAssignment{
        ClusterName: clusterName,
        Endpoints: []*endpoint.LocalityLbEndpoints{
            {
                LbEndpoints: []*endpoint.LbEndpoint{
                    {
                        HostIdentifier: &endpoint.LbEndpoint_Endpoint{
                            Endpoint: &endpoint.Endpoint{
                                Address: &core.Address{
                                    Address: &core.Address_SocketAddress{
                                        SocketAddress: &core.SocketAddress{
                                            Address: address,
                                            PortSpecifier: &core.SocketAddress_PortValue{
                                                PortValue: port,
                                            },
                                        },
                                    },
                                },
                            },
                        },
                    },
                },
            },
        },
    }
}

func makeListener(name, clusterName string) *listener.Listener {
    routerConfig, _ := anypb.New(&router.Router{})

    manager := &hcm.HttpConnectionManager{
        StatPrefix: "http",
        RouteSpecifier: &hcm.HttpConnectionManager_Rds{
            Rds: &hcm.Rds{
                ConfigSource: &core.ConfigSource{
                    ConfigSourceSpecifier: &core.ConfigSource_Ads{
                        Ads: &core.AggregatedConfigSource{},
                    },
                },
                RouteConfigName: "route_0",
            },
        },
        HttpFilters: []*hcm.HttpFilter{
            {
                Name:       "envoy.filters.http.router",
                ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: routerConfig},
            },
        },
    }

    managerAny, _ := anypb.New(manager)

    return &listener.Listener{
        Name: name,
        Address: &core.Address{
            Address: &core.Address_SocketAddress{
                SocketAddress: &core.SocketAddress{
                    Address: "0.0.0.0",
                    PortSpecifier: &core.SocketAddress_PortValue{
                        PortValue: 8080,
                    },
                },
            },
        },
        FilterChains: []*listener.FilterChain{
            {
                Filters: []*listener.Filter{
                    {
                        Name: "envoy.filters.network.http_connection_manager",
                        ConfigType: &listener.Filter_TypedConfig{
                            TypedConfig: managerAny,
                        },
                    },
                },
            },
        },
    }
}

func makeRoute(name, clusterName string) *route.RouteConfiguration {
    return &route.RouteConfiguration{
        Name: name,
        VirtualHosts: []*route.VirtualHost{
            {
                Name:    "local_service",
                Domains: []string{"*"},
                Routes: []*route.Route{
                    {
                        Match: &route.RouteMatch{
                            PathSpecifier: &route.RouteMatch_Prefix{
                                Prefix: "/",
                            },
                        },
                        Action: &route.Route_Route{
                            Route: &route.RouteAction{
                                ClusterSpecifier: &route.RouteAction_Cluster{
                                    Cluster: clusterName,
                                },
                            },
                        },
                    },
                },
            },
        },
    }
}
```

### 4. Dynamic Configuration Updates

```go
// Updating xDS configuration dynamically
type ConfigManager struct {
    cache   cache.SnapshotCache
    version int
    mu      sync.Mutex
}

func NewConfigManager() *ConfigManager {
    return &ConfigManager{
        cache:   cache.NewSnapshotCache(true, cache.IDHash{}, nil),
        version: 0,
    }
}

func (m *ConfigManager) AddEndpoint(ctx context.Context, nodeID, clusterName, address string, port uint32) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    m.version++

    // Get current snapshot
    currentSnap, err := m.cache.GetSnapshot(nodeID)
    if err != nil {
        // Create new snapshot
        currentSnap, _ = cache.NewSnapshot(fmt.Sprintf("%d", m.version), nil)
    }

    // Get current endpoints
    endpoints := currentSnap.GetResources(resource.EndpointType)

    // Add new endpoint
    newEndpoint := makeEndpoint(clusterName, address, port)
    endpoints[clusterName] = newEndpoint

    // Create new snapshot
    snapshot, err := cache.NewSnapshot(
        fmt.Sprintf("%d", m.version),
        map[resource.Type][]types.Resource{
            resource.EndpointType: resourceSlice(endpoints),
            // Include other resources...
        },
    )
    if err != nil {
        return err
    }

    return m.cache.SetSnapshot(ctx, nodeID, snapshot)
}

func (m *ConfigManager) RemoveEndpoint(ctx context.Context, nodeID, clusterName, address string) error {
    // Similar logic to remove endpoint
    return nil
}

// Watch for Kubernetes service changes and update xDS
func (m *ConfigManager) WatchKubernetesServices(ctx context.Context, clientset *kubernetes.Clientset) {
    informer := informers.NewSharedInformerFactory(clientset, time.Minute)

    serviceInformer := informer.Core().V1().Services().Informer()
    serviceInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
        AddFunc: func(obj interface{}) {
            svc := obj.(*corev1.Service)
            m.handleServiceAdd(ctx, svc)
        },
        UpdateFunc: func(oldObj, newObj interface{}) {
            svc := newObj.(*corev1.Service)
            m.handleServiceUpdate(ctx, svc)
        },
        DeleteFunc: func(obj interface{}) {
            svc := obj.(*corev1.Service)
            m.handleServiceDelete(ctx, svc)
        },
    })

    informer.Start(ctx.Done())
}
```

### 5. Istio Custom Resources

```go
// Working with Istio resources
import (
    networkingv1alpha3 "istio.io/api/networking/v1alpha3"
    "istio.io/client-go/pkg/apis/networking/v1alpha3"
    versionedclient "istio.io/client-go/pkg/clientset/versioned"
)

// Create VirtualService
func createVirtualService(ctx context.Context, client versionedclient.Interface) error {
    vs := &v1alpha3.VirtualService{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "my-service",
            Namespace: "default",
        },
        Spec: networkingv1alpha3.VirtualService{
            Hosts: []string{"my-service"},
            Http: []*networkingv1alpha3.HTTPRoute{
                {
                    Match: []*networkingv1alpha3.HTTPMatchRequest{
                        {
                            Headers: map[string]*networkingv1alpha3.StringMatch{
                                "version": {
                                    MatchType: &networkingv1alpha3.StringMatch_Exact{
                                        Exact: "v2",
                                    },
                                },
                            },
                        },
                    },
                    Route: []*networkingv1alpha3.HTTPRouteDestination{
                        {
                            Destination: &networkingv1alpha3.Destination{
                                Host:   "my-service",
                                Subset: "v2",
                            },
                        },
                    },
                },
                {
                    Route: []*networkingv1alpha3.HTTPRouteDestination{
                        {
                            Destination: &networkingv1alpha3.Destination{
                                Host:   "my-service",
                                Subset: "v1",
                            },
                            Weight: 90,
                        },
                        {
                            Destination: &networkingv1alpha3.Destination{
                                Host:   "my-service",
                                Subset: "v2",
                            },
                            Weight: 10,
                        },
                    },
                },
            },
        },
    }

    _, err := client.NetworkingV1alpha3().VirtualServices("default").Create(ctx, vs, metav1.CreateOptions{})
    return err
}

// Create DestinationRule
func createDestinationRule(ctx context.Context, client versionedclient.Interface) error {
    dr := &v1alpha3.DestinationRule{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "my-service",
            Namespace: "default",
        },
        Spec: networkingv1alpha3.DestinationRule{
            Host: "my-service",
            TrafficPolicy: &networkingv1alpha3.TrafficPolicy{
                ConnectionPool: &networkingv1alpha3.ConnectionPoolSettings{
                    Tcp: &networkingv1alpha3.ConnectionPoolSettings_TCPSettings{
                        MaxConnections: 100,
                    },
                    Http: &networkingv1alpha3.ConnectionPoolSettings_HTTPSettings{
                        H2UpgradePolicy: networkingv1alpha3.ConnectionPoolSettings_HTTPSettings_UPGRADE,
                    },
                },
                OutlierDetection: &networkingv1alpha3.OutlierDetection{
                    Consecutive_5XxErrors: &wrappers.UInt32Value{Value: 5},
                    Interval:              &duration.Duration{Seconds: 30},
                    BaseEjectionTime:      &duration.Duration{Seconds: 60},
                },
            },
            Subsets: []*networkingv1alpha3.Subset{
                {
                    Name:   "v1",
                    Labels: map[string]string{"version": "v1"},
                },
                {
                    Name:   "v2",
                    Labels: map[string]string{"version": "v2"},
                },
            },
        },
    }

    _, err := client.NetworkingV1alpha3().DestinationRules("default").Create(ctx, dr, metav1.CreateOptions{})
    return err
}
```

### 6. WASM Filter Development

```go
// Envoy WASM filter in Go using TinyGo
// Build: tinygo build -o filter.wasm -scheduler=none -target=wasi main.go

package main

import (
    "github.com/tetratelabs/proxy-wasm-go-sdk/proxywasm"
    "github.com/tetratelabs/proxy-wasm-go-sdk/proxywasm/types"
)

func main() {
    proxywasm.SetVMContext(&vmContext{})
}

type vmContext struct {
    types.DefaultVMContext
}

func (*vmContext) NewPluginContext(contextID uint32) types.PluginContext {
    return &pluginContext{}
}

type pluginContext struct {
    types.DefaultPluginContext
    config string
}

func (ctx *pluginContext) OnPluginStart(pluginConfigurationSize int) types.OnPluginStartStatus {
    data, err := proxywasm.GetPluginConfiguration()
    if err != nil {
        proxywasm.LogCriticalf("error reading plugin config: %v", err)
        return types.OnPluginStartStatusFailed
    }
    ctx.config = string(data)
    return types.OnPluginStartStatusOK
}

func (ctx *pluginContext) NewHttpContext(contextID uint32) types.HttpContext {
    return &httpContext{config: ctx.config}
}

type httpContext struct {
    types.DefaultHttpContext
    config string
}

func (ctx *httpContext) OnHttpRequestHeaders(numHeaders int, endOfStream bool) types.Action {
    // Add custom header
    err := proxywasm.AddHttpRequestHeader("x-custom-header", "my-value")
    if err != nil {
        proxywasm.LogErrorf("failed to add header: %v", err)
    }

    // Log request
    path, _ := proxywasm.GetHttpRequestHeader(":path")
    method, _ := proxywasm.GetHttpRequestHeader(":method")
    proxywasm.LogInfof("Request: %s %s", method, path)

    return types.ActionContinue
}

func (ctx *httpContext) OnHttpResponseHeaders(numHeaders int, endOfStream bool) types.Action {
    // Modify response headers
    status, _ := proxywasm.GetHttpResponseHeader(":status")
    proxywasm.LogInfof("Response status: %s", status)

    proxywasm.AddHttpResponseHeader("x-processed-by", "wasm-filter")

    return types.ActionContinue
}

func (ctx *httpContext) OnHttpRequestBody(bodySize int, endOfStream bool) types.Action {
    if !endOfStream {
        return types.ActionPause
    }

    body, err := proxywasm.GetHttpRequestBody(0, bodySize)
    if err != nil {
        proxywasm.LogErrorf("failed to get body: %v", err)
        return types.ActionContinue
    }

    proxywasm.LogInfof("Request body size: %d", len(body))

    return types.ActionContinue
}
```

### 7. Rate Limiting with Envoy

```go
// Rate limit service implementation
import (
    pb "github.com/envoyproxy/go-control-plane/envoy/service/ratelimit/v3"
    "google.golang.org/grpc"
)

type RateLimitService struct {
    pb.UnimplementedRateLimitServiceServer
    limiter *redis.Client
}

func (s *RateLimitService) ShouldRateLimit(ctx context.Context, req *pb.RateLimitRequest) (*pb.RateLimitResponse, error) {
    responses := make([]*pb.RateLimitResponse_DescriptorStatus, len(req.Descriptors))

    for i, descriptor := range req.Descriptors {
        key := buildKey(req.Domain, descriptor)
        limit := s.getLimit(descriptor)

        // Check rate limit
        count, err := s.limiter.Incr(ctx, key).Result()
        if err != nil {
            return nil, err
        }

        if count == 1 {
            s.limiter.Expire(ctx, key, time.Duration(limit.Unit)*time.Second)
        }

        status := &pb.RateLimitResponse_DescriptorStatus{
            Code:           pb.RateLimitResponse_OK,
            CurrentLimit:   limit,
            LimitRemaining: uint32(max(0, int64(limit.RequestsPerUnit)-count)),
        }

        if count > int64(limit.RequestsPerUnit) {
            status.Code = pb.RateLimitResponse_OVER_LIMIT
        }

        responses[i] = status
    }

    overallCode := pb.RateLimitResponse_OK
    for _, r := range responses {
        if r.Code == pb.RateLimitResponse_OVER_LIMIT {
            overallCode = pb.RateLimitResponse_OVER_LIMIT
            break
        }
    }

    return &pb.RateLimitResponse{
        OverallCode: overallCode,
        Statuses:    responses,
    }, nil
}

func buildKey(domain string, descriptor *pb.RateLimitDescriptor) string {
    parts := []string{domain}
    for _, entry := range descriptor.Entries {
        parts = append(parts, entry.Key, entry.Value)
    }
    return strings.Join(parts, "_")
}

func (s *RateLimitService) getLimit(descriptor *pb.RateLimitDescriptor) *pb.RateLimitResponse_RateLimit {
    // Look up limit based on descriptor
    return &pb.RateLimitResponse_RateLimit{
        RequestsPerUnit: 100,
        Unit:            pb.RateLimitResponse_RateLimit_MINUTE,
    }
}
```

### 8. Mesh Debugging Tools

```go
// Tool to debug mesh connectivity
func main() {
    cmd := &cobra.Command{
        Use:   "mesh-debug",
        Short: "Debug service mesh connectivity",
    }

    cmd.AddCommand(
        analyzeCommand(),
        proxyConfigCommand(),
        listenerCommand(),
    )

    cmd.Execute()
}

func analyzeCommand() *cobra.Command {
    return &cobra.Command{
        Use:   "analyze [service]",
        Short: "Analyze mesh configuration for a service",
        RunE: func(cmd *cobra.Command, args []string) error {
            if len(args) < 1 {
                return fmt.Errorf("service name required")
            }

            // Get Envoy config from admin API
            config, err := getEnvoyConfig(args[0])
            if err != nil {
                return err
            }

            // Analyze listeners
            fmt.Println("Listeners:")
            for _, l := range config.Listeners {
                fmt.Printf("  - %s (%s)\n", l.Name, l.Address)
            }

            // Analyze clusters
            fmt.Println("\nClusters:")
            for _, c := range config.Clusters {
                fmt.Printf("  - %s (type: %s, endpoints: %d)\n",
                    c.Name, c.Type, len(c.Endpoints))
            }

            // Analyze routes
            fmt.Println("\nRoutes:")
            for _, r := range config.Routes {
                fmt.Printf("  - %s -> %s\n", r.Match, r.Cluster)
            }

            return nil
        },
    }
}

func getEnvoyConfig(podName string) (*EnvoyConfig, error) {
    // Execute kubectl port-forward and query admin API
    // GET http://localhost:15000/config_dump

    return nil, nil
}
```

---

## Hands-on Exercises

### Exercise 1: Basic xDS Server
Build a minimal xDS control plane:
1. Implement CDS (Cluster Discovery)
2. Implement EDS (Endpoint Discovery)
3. Test with Envoy

### Exercise 2: Dynamic Configuration
Create dynamic config management:
1. Watch Kubernetes services
2. Update Envoy config
3. Handle failures

### Exercise 3: WASM Filter
Build a WASM filter that:
1. Logs all requests
2. Adds custom headers
3. Implements basic auth

### Exercise 4: Traffic Management
Implement traffic control:
1. Canary deployments
2. A/B testing
3. Circuit breaking

### Exercise 5: Observability Integration
Add observability:
1. Metrics export
2. Distributed tracing
3. Access logging

---

## Mini-Projects

### Project 1: Simple Service Mesh
Build a minimal service mesh.

**Requirements:**
- xDS control plane
- Sidecar injection
- Service discovery
- Load balancing
- Health checking

### Project 2: Traffic Mirror
Create traffic mirroring system.

**Requirements:**
- Mirror traffic to test cluster
- Configurable percentage
- Header-based routing
- Result comparison

### Project 3: Auth Proxy
Build an authentication sidecar.

**Requirements:**
- JWT validation
- RBAC enforcement
- Rate limiting
- Audit logging

### Project 4: Mesh Dashboard
Create a mesh visualization tool.

**Requirements:**
- Service topology
- Traffic flow
- Error rates
- Latency metrics

---

## Resources

### Official Documentation
- [Envoy Documentation](https://www.envoyproxy.io/docs)
- [Istio Documentation](https://istio.io/latest/docs/)
- [xDS Protocol](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol)

### Libraries
- [go-control-plane](https://github.com/envoyproxy/go-control-plane)
- [proxy-wasm-go-sdk](https://github.com/tetratelabs/proxy-wasm-go-sdk)
- [istio client-go](https://github.com/istio/client-go)

### Examples
- [Envoy examples](https://github.com/envoyproxy/envoy/tree/main/examples)
- [Istio samples](https://github.com/istio/istio/tree/master/samples)

---

## Checklist

### Envoy Basics
- [ ] Understand configuration
- [ ] Listeners
- [ ] Clusters
- [ ] Routes
- [ ] Filters

### xDS Protocol
- [ ] CDS (Clusters)
- [ ] EDS (Endpoints)
- [ ] LDS (Listeners)
- [ ] RDS (Routes)
- [ ] ADS (Aggregated)

### Control Plane
- [ ] Snapshot cache
- [ ] gRPC server
- [ ] Dynamic updates
- [ ] Node identification

### WASM Filters
- [ ] TinyGo setup
- [ ] Request handling
- [ ] Response handling
- [ ] Configuration

### Istio Resources
- [ ] VirtualService
- [ ] DestinationRule
- [ ] Gateway
- [ ] ServiceEntry

### Debugging
- [ ] Envoy admin API
- [ ] Configuration dump
- [ ] Stats and metrics
- [ ] Access logs

---

## Next Steps

Congratulations on completing the learning roadmap! Continue to:

**[projects](../projects/)** - Capstone projects to apply everything you've learned.
