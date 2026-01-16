# Module 14: Terraform & Pulumi

## Overview

Infrastructure as Code (IaC) allows you to manage infrastructure through code. This module covers writing Terraform providers and Pulumi providers in Go, enabling you to extend these tools to manage any resource. You'll learn the patterns used by production IaC systems.

**Why this matters for Infrastructure Engineering:**
- IaC is essential for modern infrastructure management
- Custom providers extend capabilities to any API
- Understanding providers helps debug IaC issues
- Go is the language for Terraform/Pulumi providers

---

## Prerequisites

- Completed Part 1-3
- Basic Terraform/Pulumi knowledge
- Understanding of REST APIs

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Understand provider architecture
- [ ] Build Terraform providers with the Plugin Framework
- [ ] Implement CRUD operations for resources
- [ ] Handle resource state and imports
- [ ] Build Pulumi providers
- [ ] Test and document providers

---

## Key Concepts

### 1. Terraform Provider Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Terraform CLI                            │
│                                                                 │
│  ┌──────────────────┐                                          │
│  │ Configuration    │  .tf files                               │
│  │ (HCL)            │                                          │
│  └────────┬─────────┘                                          │
│           │                                                     │
│           ▼                                                     │
│  ┌──────────────────┐                                          │
│  │ Terraform Core   │  Plan, Apply, State                      │
│  └────────┬─────────┘                                          │
│           │                                                     │
│           │  gRPC                                               │
│           ▼                                                     │
└───────────│─────────────────────────────────────────────────────┘
            │
┌───────────│─────────────────────────────────────────────────────┐
│           ▼                                                     │
│  ┌──────────────────┐                                          │
│  │ Provider Plugin  │  Your Go code                            │
│  │                  │                                          │
│  │  - Resources     │  CRUD operations                         │
│  │  - Data Sources  │  Read-only operations                    │
│  │  - Schema        │  Configuration structure                 │
│  └────────┬─────────┘                                          │
│           │                                                     │
│           │  HTTP/SDK                                           │
│           ▼                                                     │
│  ┌──────────────────┐                                          │
│  │ External API     │  AWS, GCP, Custom API                    │
│  └──────────────────┘                                          │
│                                                                 │
│                     Provider Process                            │
└─────────────────────────────────────────────────────────────────┘
```

### 2. Setting Up Provider Project

```bash
# Create provider project
mkdir terraform-provider-mycloud
cd terraform-provider-mycloud

go mod init github.com/mycompany/terraform-provider-mycloud

# Install dependencies
go get github.com/hashicorp/terraform-plugin-framework
go get github.com/hashicorp/terraform-plugin-go
```

```go
// main.go
package main

import (
    "context"
    "flag"
    "log"

    "github.com/hashicorp/terraform-plugin-framework/providerserver"
    "github.com/mycompany/terraform-provider-mycloud/internal/provider"
)

var version = "dev"

func main() {
    var debug bool

    flag.BoolVar(&debug, "debug", false, "enable debug mode")
    flag.Parse()

    opts := providerserver.ServeOpts{
        Address: "registry.terraform.io/mycompany/mycloud",
        Debug:   debug,
    }

    err := providerserver.Serve(context.Background(), provider.New(version), opts)
    if err != nil {
        log.Fatal(err.Error())
    }
}
```

### 3. Provider Definition

```go
// internal/provider/provider.go
package provider

import (
    "context"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/provider"
    "github.com/hashicorp/terraform-plugin-framework/provider/schema"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/types"
)

type MyCloudProvider struct {
    version string
}

type MyCloudProviderModel struct {
    Endpoint types.String `tfsdk:"endpoint"`
    APIKey   types.String `tfsdk:"api_key"`
}

func New(version string) func() provider.Provider {
    return func() provider.Provider {
        return &MyCloudProvider{
            version: version,
        }
    }
}

func (p *MyCloudProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
    resp.TypeName = "mycloud"
    resp.Version = p.version
}

func (p *MyCloudProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
    resp.Schema = schema.Schema{
        Description: "Interact with MyCloud API",
        Attributes: map[string]schema.Attribute{
            "endpoint": schema.StringAttribute{
                Description: "API endpoint URL",
                Optional:    true,
            },
            "api_key": schema.StringAttribute{
                Description: "API key for authentication",
                Required:    true,
                Sensitive:   true,
            },
        },
    }
}

func (p *MyCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
    var config MyCloudProviderModel

    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Create API client
    endpoint := "https://api.mycloud.com"
    if !config.Endpoint.IsNull() {
        endpoint = config.Endpoint.ValueString()
    }

    client := NewClient(endpoint, config.APIKey.ValueString())

    // Make client available to resources and data sources
    resp.DataSourceData = client
    resp.ResourceData = client
}

func (p *MyCloudProvider) Resources(_ context.Context) []func() resource.Resource {
    return []func() resource.Resource{
        NewServerResource,
        NewDatabaseResource,
    }
}

func (p *MyCloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
    return []func() datasource.DataSource{
        NewServersDataSource,
    }
}
```

### 4. Resource Implementation

```go
// internal/provider/server_resource.go
package provider

import (
    "context"
    "fmt"

    "github.com/hashicorp/terraform-plugin-framework/path"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/types"
)

type ServerResource struct {
    client *Client
}

type ServerResourceModel struct {
    ID          types.String `tfsdk:"id"`
    Name        types.String `tfsdk:"name"`
    Size        types.String `tfsdk:"size"`
    Region      types.String `tfsdk:"region"`
    IPAddress   types.String `tfsdk:"ip_address"`
    Status      types.String `tfsdk:"status"`
    CreatedAt   types.String `tfsdk:"created_at"`
}

func NewServerResource() resource.Resource {
    return &ServerResource{}
}

func (r *ServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_server"
}

func (r *ServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = schema.Schema{
        Description: "Manages a server in MyCloud",
        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                Description: "Server ID",
                Computed:    true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "name": schema.StringAttribute{
                Description: "Server name",
                Required:    true,
            },
            "size": schema.StringAttribute{
                Description: "Server size (small, medium, large)",
                Required:    true,
            },
            "region": schema.StringAttribute{
                Description: "Deployment region",
                Required:    true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.RequiresReplace(),
                },
            },
            "ip_address": schema.StringAttribute{
                Description: "Public IP address",
                Computed:    true,
            },
            "status": schema.StringAttribute{
                Description: "Server status",
                Computed:    true,
            },
            "created_at": schema.StringAttribute{
                Description: "Creation timestamp",
                Computed:    true,
            },
        },
    }
}

func (r *ServerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*Client)
    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Resource Configure Type",
            fmt.Sprintf("Expected *Client, got: %T", req.ProviderData),
        )
        return
    }

    r.client = client
}

func (r *ServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    var plan ServerResourceModel

    resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Create server via API
    server, err := r.client.CreateServer(ctx, &CreateServerRequest{
        Name:   plan.Name.ValueString(),
        Size:   plan.Size.ValueString(),
        Region: plan.Region.ValueString(),
    })
    if err != nil {
        resp.Diagnostics.AddError("Error creating server", err.Error())
        return
    }

    // Map response to state
    plan.ID = types.StringValue(server.ID)
    plan.IPAddress = types.StringValue(server.IPAddress)
    plan.Status = types.StringValue(server.Status)
    plan.CreatedAt = types.StringValue(server.CreatedAt)

    resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *ServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    var state ServerResourceModel

    resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Read server from API
    server, err := r.client.GetServer(ctx, state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError("Error reading server", err.Error())
        return
    }

    // Update state
    state.Name = types.StringValue(server.Name)
    state.Size = types.StringValue(server.Size)
    state.Region = types.StringValue(server.Region)
    state.IPAddress = types.StringValue(server.IPAddress)
    state.Status = types.StringValue(server.Status)
    state.CreatedAt = types.StringValue(server.CreatedAt)

    resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *ServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    var plan ServerResourceModel
    var state ServerResourceModel

    resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
    resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Update server via API
    server, err := r.client.UpdateServer(ctx, state.ID.ValueString(), &UpdateServerRequest{
        Name: plan.Name.ValueString(),
        Size: plan.Size.ValueString(),
    })
    if err != nil {
        resp.Diagnostics.AddError("Error updating server", err.Error())
        return
    }

    // Update state
    plan.ID = state.ID
    plan.IPAddress = types.StringValue(server.IPAddress)
    plan.Status = types.StringValue(server.Status)
    plan.CreatedAt = types.StringValue(server.CreatedAt)

    resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *ServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var state ServerResourceModel

    resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
    if resp.Diagnostics.HasError() {
        return
    }

    err := r.client.DeleteServer(ctx, state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError("Error deleting server", err.Error())
        return
    }
}

// ImportState allows importing existing resources
func (r *ServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
```

### 5. Data Source Implementation

```go
// internal/provider/servers_data_source.go
package provider

import (
    "context"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
)

type ServersDataSource struct {
    client *Client
}

type ServersDataSourceModel struct {
    Region  types.String  `tfsdk:"region"`
    Servers []ServerModel `tfsdk:"servers"`
}

type ServerModel struct {
    ID        types.String `tfsdk:"id"`
    Name      types.String `tfsdk:"name"`
    Size      types.String `tfsdk:"size"`
    Region    types.String `tfsdk:"region"`
    IPAddress types.String `tfsdk:"ip_address"`
    Status    types.String `tfsdk:"status"`
}

func NewServersDataSource() datasource.DataSource {
    return &ServersDataSource{}
}

func (d *ServersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_servers"
}

func (d *ServersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        Description: "List servers in MyCloud",
        Attributes: map[string]schema.Attribute{
            "region": schema.StringAttribute{
                Description: "Filter by region",
                Optional:    true,
            },
            "servers": schema.ListNestedAttribute{
                Description: "List of servers",
                Computed:    true,
                NestedObject: schema.NestedAttributeObject{
                    Attributes: map[string]schema.Attribute{
                        "id":         schema.StringAttribute{Computed: true},
                        "name":       schema.StringAttribute{Computed: true},
                        "size":       schema.StringAttribute{Computed: true},
                        "region":     schema.StringAttribute{Computed: true},
                        "ip_address": schema.StringAttribute{Computed: true},
                        "status":     schema.StringAttribute{Computed: true},
                    },
                },
            },
        },
    }
}

func (d *ServersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
    if req.ProviderData == nil {
        return
    }
    d.client = req.ProviderData.(*Client)
}

func (d *ServersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var config ServersDataSourceModel

    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Fetch servers from API
    servers, err := d.client.ListServers(ctx, config.Region.ValueString())
    if err != nil {
        resp.Diagnostics.AddError("Error listing servers", err.Error())
        return
    }

    // Map to model
    for _, s := range servers {
        config.Servers = append(config.Servers, ServerModel{
            ID:        types.StringValue(s.ID),
            Name:      types.StringValue(s.Name),
            Size:      types.StringValue(s.Size),
            Region:    types.StringValue(s.Region),
            IPAddress: types.StringValue(s.IPAddress),
            Status:    types.StringValue(s.Status),
        })
    }

    resp.Diagnostics.Append(resp.State.Set(ctx, config)...)
}
```

### 6. API Client

```go
// internal/provider/client.go
package provider

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type Client struct {
    endpoint   string
    apiKey     string
    httpClient *http.Client
}

func NewClient(endpoint, apiKey string) *Client {
    return &Client{
        endpoint: endpoint,
        apiKey:   apiKey,
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

type Server struct {
    ID        string `json:"id"`
    Name      string `json:"name"`
    Size      string `json:"size"`
    Region    string `json:"region"`
    IPAddress string `json:"ip_address"`
    Status    string `json:"status"`
    CreatedAt string `json:"created_at"`
}

type CreateServerRequest struct {
    Name   string `json:"name"`
    Size   string `json:"size"`
    Region string `json:"region"`
}

type UpdateServerRequest struct {
    Name string `json:"name"`
    Size string `json:"size"`
}

func (c *Client) CreateServer(ctx context.Context, req *CreateServerRequest) (*Server, error) {
    body, _ := json.Marshal(req)

    httpReq, err := http.NewRequestWithContext(ctx, "POST", c.endpoint+"/servers", bytes.NewReader(body))
    if err != nil {
        return nil, err
    }

    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
    httpReq.Header.Set("Content-Type", "application/json")

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
        return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }

    var server Server
    if err := json.NewDecoder(resp.Body).Decode(&server); err != nil {
        return nil, err
    }

    return &server, nil
}

func (c *Client) GetServer(ctx context.Context, id string) (*Server, error) {
    httpReq, err := http.NewRequestWithContext(ctx, "GET", c.endpoint+"/servers/"+id, nil)
    if err != nil {
        return nil, err
    }

    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode == http.StatusNotFound {
        return nil, fmt.Errorf("server not found")
    }

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }

    var server Server
    if err := json.NewDecoder(resp.Body).Decode(&server); err != nil {
        return nil, err
    }

    return &server, nil
}

func (c *Client) UpdateServer(ctx context.Context, id string, req *UpdateServerRequest) (*Server, error) {
    body, _ := json.Marshal(req)

    httpReq, err := http.NewRequestWithContext(ctx, "PUT", c.endpoint+"/servers/"+id, bytes.NewReader(body))
    if err != nil {
        return nil, err
    }

    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
    httpReq.Header.Set("Content-Type", "application/json")

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var server Server
    if err := json.NewDecoder(resp.Body).Decode(&server); err != nil {
        return nil, err
    }

    return &server, nil
}

func (c *Client) DeleteServer(ctx context.Context, id string) error {
    httpReq, err := http.NewRequestWithContext(ctx, "DELETE", c.endpoint+"/servers/"+id, nil)
    if err != nil {
        return err
    }

    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
        return fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }

    return nil
}

func (c *Client) ListServers(ctx context.Context, region string) ([]Server, error) {
    url := c.endpoint + "/servers"
    if region != "" {
        url += "?region=" + region
    }

    httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var servers []Server
    if err := json.NewDecoder(resp.Body).Decode(&servers); err != nil {
        return nil, err
    }

    return servers, nil
}
```

### 7. Testing Provider

```go
// internal/provider/server_resource_test.go
package provider

import (
    "testing"

    "github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccServerResource(t *testing.T) {
    resource.Test(t, resource.TestCase{
        PreCheck:                 func() { testAccPreCheck(t) },
        ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
        Steps: []resource.TestStep{
            // Create and Read testing
            {
                Config: testAccServerResourceConfig("test-server"),
                Check: resource.ComposeAggregateTestCheckFunc(
                    resource.TestCheckResourceAttr("mycloud_server.test", "name", "test-server"),
                    resource.TestCheckResourceAttr("mycloud_server.test", "size", "small"),
                    resource.TestCheckResourceAttr("mycloud_server.test", "region", "us-west-1"),
                    resource.TestCheckResourceAttrSet("mycloud_server.test", "id"),
                    resource.TestCheckResourceAttrSet("mycloud_server.test", "ip_address"),
                ),
            },
            // ImportState testing
            {
                ResourceName:      "mycloud_server.test",
                ImportState:       true,
                ImportStateVerify: true,
            },
            // Update testing
            {
                Config: testAccServerResourceConfig("test-server-updated"),
                Check: resource.ComposeAggregateTestCheckFunc(
                    resource.TestCheckResourceAttr("mycloud_server.test", "name", "test-server-updated"),
                ),
            },
            // Delete testing is automatic
        },
    })
}

func testAccServerResourceConfig(name string) string {
    return fmt.Sprintf(`
provider "mycloud" {
  api_key = "test-key"
}

resource "mycloud_server" "test" {
  name   = %[1]q
  size   = "small"
  region = "us-west-1"
}
`, name)
}
```

### 8. Pulumi Provider (Basics)

```go
// Pulumi providers follow a similar pattern
package main

import (
    "github.com/pulumi/pulumi-go-provider"
    "github.com/pulumi/pulumi-go-provider/infer"
)

type Server struct{}

type ServerArgs struct {
    Name   string `pulumi:"name"`
    Size   string `pulumi:"size"`
    Region string `pulumi:"region"`
}

type ServerState struct {
    pulumi.ResourceState
    ServerArgs
    ID        string `pulumi:"id"`
    IPAddress string `pulumi:"ipAddress"`
    Status    string `pulumi:"status"`
}

func (s *Server) Create(ctx context.Context, name string, input ServerArgs, preview bool) (string, ServerState, error) {
    if preview {
        return "", ServerState{}, nil
    }

    // Create server via API
    server, err := createServer(input)
    if err != nil {
        return "", ServerState{}, err
    }

    return server.ID, ServerState{
        ServerArgs: input,
        ID:         server.ID,
        IPAddress:  server.IPAddress,
        Status:     server.Status,
    }, nil
}

func main() {
    provider.RunProvider("mycloud", "1.0.0", infer.Provider{
        Resources: []infer.InferredResource{
            infer.Resource[*Server, ServerArgs, ServerState](),
        },
    })
}
```

---

## Hands-on Exercises

### Exercise 1: Simple Provider
Build a provider for a mock API:
1. Provider configuration
2. Single resource type
3. CRUD operations
4. Data source

### Exercise 2: Complex Resource
Add complex resource features:
1. Nested attributes
2. Computed values
3. Plan modifiers
4. Validators

### Exercise 3: Resource Import
Implement import functionality:
1. Import by ID
2. Handle missing resources
3. Partial imports

### Exercise 4: Provider Testing
Write comprehensive tests:
1. Unit tests for client
2. Acceptance tests
3. Import state tests

### Exercise 5: Documentation
Create provider documentation:
1. Provider docs
2. Resource docs
3. Data source docs
4. Examples

---

## Mini-Projects

### Project 1: DNS Provider
Build a DNS management provider.

**Requirements:**
- DNS zones
- DNS records
- Record types (A, CNAME, MX)
- TTL configuration
- Import existing

### Project 2: Certificate Provider
Create a certificate management provider.

**Requirements:**
- Certificate requests
- Key generation
- Renewal
- Revocation
- Integration with Let's Encrypt

### Project 3: Database Provider
Build a database provisioning provider.

**Requirements:**
- Database instances
- Users and roles
- Databases
- Backups
- Replicas

### Project 4: Service Discovery Provider
Create a service discovery provider.

**Requirements:**
- Service registration
- Health checks
- Tags/metadata
- Queries
- Catalog

---

## Resources

### Official Documentation
- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
- [Terraform Provider Development](https://developer.hashicorp.com/terraform/plugin)
- [Pulumi Provider Development](https://www.pulumi.com/docs/guides/pulumi-packages/how-to-author/)

### Examples
- [terraform-provider-aws](https://github.com/hashicorp/terraform-provider-aws)
- [terraform-provider-kubernetes](https://github.com/hashicorp/terraform-provider-kubernetes)

---

## Checklist

### Provider Setup
- [ ] Project structure
- [ ] Main entry point
- [ ] Provider schema
- [ ] Configuration

### Resources
- [ ] Schema definition
- [ ] Create operation
- [ ] Read operation
- [ ] Update operation
- [ ] Delete operation
- [ ] Import state

### Data Sources
- [ ] Schema definition
- [ ] Read operation
- [ ] Filtering

### Advanced
- [ ] Nested attributes
- [ ] Plan modifiers
- [ ] Validators
- [ ] Timeouts

### Testing
- [ ] Unit tests
- [ ] Acceptance tests
- [ ] Import tests

### Documentation
- [ ] Provider docs
- [ ] Resource docs
- [ ] Examples

---

## Next Steps

Once you've completed this module, move on to:

**[15-service-mesh](../15-service-mesh/)** - Service mesh internals and Envoy.
