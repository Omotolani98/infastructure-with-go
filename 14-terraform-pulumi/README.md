# Module 14: Terraform & Pulumi 🪄

> **The pitch:** Every `terraform apply` you've ever run ended up in Go code exactly like what you're about to write. A provider is "just" a program that maps CRUD-on-an-API into Terraform's plan/apply dance — and after Module 12, the shape will feel eerily familiar: *schema + reconcile-ish CRUD + state*. New costume, same superhero.

**⏱️ Total: ~6–7 hours in 25–40 min quests.**

**You need:** Modules 01–06 (esp. HTTP clients). Having *used* Terraform at least once helps a lot — if you never have, spend one 25-min session with the [Terraform intro tutorial](https://developer.hashicorp.com/terraform/tutorials) first, it pays for itself immediately.

---

## 🚀 Quick Win (10 minutes — meet the machinery)

No fake API to build yet — the quick win is seeing the plugin protocol with your own eyes:

```bash
# 1. Watch Terraform manage its plugins:
mkdir -p ~/go-quests/14/hello-tf && cd ~/go-quests/14/hello-tf
cat << 'EOF' > main.tf
terraform {
  required_providers {
    random = { source = "hashicorp/random" }
  }
}

resource "random_pet" "server" {
  length = 3
}

output "name" { value = random_pet.server.id }
EOF
terraform init && terraform apply -auto-approve
```

You got a name like `mildly-intense-mongoose`. Now the reveal: `random_pet` is a **Go program** (`terraform-provider-random`) that Terraform downloaded, launched as a subprocess, and spoke gRPC to (Module 06!). Check it out: `ls .terraform/providers/registry.terraform.io/hashicorp/random/*/*/`. That binary is what you're building this module. ✅

> 🔁 **Back after a break?** `terraform plan` in your test dir to see where you left off, then next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. The mental model | ~15 min | Plan/apply/state — the whole trick |
| 2. A fake cloud to conquer | ~30 min | Your own API server (a remix of old quests) |
| 3. Provider skeleton | ~30 min | Terraform loading YOUR plugin 🤯 |
| 4. The resource: Create & Read 🌟 | ~40 min | `terraform apply` calls YOUR code |
| 5. Update, Delete & plan modifiers | ~30 min | The full lifecycle + "requires replace" |
| 6. Data sources & import | ~25 min | Read-only lookups; adopting existing infra |
| 🏗️ Boss fight | ~2 hrs | Ship the provider: tests, docs, demo |

---

## Quest 1: The Mental Model ⏱️ ~15 min (reading quest)

**One sentence:** Terraform keeps a *state file* of what it made, diffs it against your `.tf` files, and asks your provider to Create/Read/Update/Delete the difference.

```
 .tf files          state file            reality (the API)
 "I want X"    vs   "last time I made Y"   vs   what's actually there
      └────────────────┬────────────────────────┘
                       ▼
                terraform plan     ← the diff, shown to the human
                       ▼
                terraform apply    ← calls YOUR provider's C/R/U/D over gRPC
```

Sound familiar? It's reconciliation (Module 11) with a human approval step in the middle. Terraform is a *one-shot, ask-first* controller; Kubernetes is a *continuous, ask-never* one. Same desired-vs-actual soul.

**🎯 Done when:** you can answer: what happens if someone deletes a resource manually behind Terraform's back? (Next `plan`: provider's `Read` notices it's gone → diff says recreate. That's why `Read` matters.)

- [ ] Quest 1 complete

---

## Quest 2: A Fake Cloud to Conquer ⏱️ ~30 min

**One sentence:** You can't practice on AWS for free, so build "MyCloud" — an in-memory REST API for fake servers — which for you is now a remix of Modules 02+06.

Build a little HTTP API (one file, ~100 lines, you've done this dance):

- `POST /servers` `{"name","size","region"}` → creates, returns `{"id","name","size","region","ip_address","status":"running"}` (make up the IP)
- `GET /servers/{id}` · `PUT /servers/{id}` · `DELETE /servers/{id}` · `GET /servers`
- Store in a mutex-guarded map (Module 03). Require header `Authorization: Bearer test-key` (Module 06 middleware!)

**👐 Try it now:** Build it, run it on :9000, curl the full CRUD cycle. This is your practice dummy for the rest of the module — and writing a fake API from muscle memory in half an hour is itself a quiet flex.

**🎯 Done when:** curl can create, get, update, delete a fake server. Keep it running.

- [ ] Quest 2 complete

---

## Quest 3: Provider Skeleton ⏱️ ~30 min

**One sentence:** A provider is a Go program with a Schema (its config block) and a Configure step (build the API client) — the Plugin Framework handles all the gRPC plumbing.

```bash
mkdir -p ~/go-quests/14/terraform-provider-mycloud && cd $_
go mod init quests/terraform-provider-mycloud
go get github.com/hashicorp/terraform-plugin-framework
```

```go
// The provider type + its config schema:
type MyCloudProvider struct{ version string }

type MyCloudProviderModel struct {
    Endpoint types.String `tfsdk:"endpoint"`
    APIKey   types.String `tfsdk:"api_key"`
}

func (p *MyCloudProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
    resp.Schema = schema.Schema{
        Attributes: map[string]schema.Attribute{
            "endpoint": schema.StringAttribute{Optional: true},
            "api_key":  schema.StringAttribute{Required: true, Sensitive: true},
        },
    }
}

func (p *MyCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
    var config MyCloudProviderModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    client := NewClient(config.Endpoint.ValueString(), config.APIKey.ValueString())
    resp.ResourceData = client      // handed to every resource later
    resp.DataSourceData = client
}
```

**The local-dev trick** (so `terraform` finds YOUR binary instead of the registry) — `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "quests.dev/mycloud" = "/home/you/go/bin"   # wherever `go install` puts it
  }
  direct {}
}
```

**👐 Try it now:** Follow the [Plugin Framework provider tutorial](https://developer.hashicorp.com/terraform/tutorials/providers-plugin-framework) structure for `main.go` + `Metadata` + empty `Resources`/`DataSources`, then `go install .` and write a `.tf` that just configures `provider "mycloud" { api_key = "test-key" }`. `terraform plan` should succeed doing nothing.

**🎯 Done when:** Terraform runs YOUR compiled provider without exploding. (The dev_overrides warning banner = proof of life.)

- [ ] Quest 3 complete

---

## Quest 4: The Resource — Create & Read 🌟 ⏱️ ~40 min

**One sentence:** A resource = a schema (what the `.tf` block looks like) + CRUD methods that call your API and copy the response into Terraform state.

The schema teaches you Terraform's core vocabulary:

```go
resp.Schema = schema.Schema{
    Attributes: map[string]schema.Attribute{
        "id": schema.StringAttribute{
            Computed: true,                       // API decides, not the user
            PlanModifiers: []planmodifier.String{
                stringplanmodifier.UseStateForUnknown(),
            },
        },
        "name":   schema.StringAttribute{Required: true},
        "size":   schema.StringAttribute{Required: true},
        "region": schema.StringAttribute{
            Required: true,
            PlanModifiers: []planmodifier.String{
                stringplanmodifier.RequiresReplace(),   // can't move a server — rebuild it
            },
        },
        "ip_address": schema.StringAttribute{Computed: true},
        "status":     schema.StringAttribute{Computed: true},
    },
}
```

And Create is: read the plan → call the API → write everything back to state:

```go
func (r *ServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    var plan ServerResourceModel
    resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
    if resp.Diagnostics.HasError() {
        return
    }

    server, err := r.client.CreateServer(ctx, &CreateServerRequest{
        Name:   plan.Name.ValueString(),
        Size:   plan.Size.ValueString(),
        Region: plan.Region.ValueString(),
    })
    if err != nil {
        resp.Diagnostics.AddError("Error creating server", err.Error())
        return
    }

    plan.ID = types.StringValue(server.ID)
    plan.IPAddress = types.StringValue(server.IPAddress)
    plan.Status = types.StringValue(server.Status)
    resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}
```

(`Read` is the same shape in reverse: get state → GET the API → refresh state. The API client itself is your Module 06 Quest 4 ritual, verbatim.)

**👐 Try it now:** Implement `mycloud_server` with Create + Read (stub Update/Delete to just error for now), reinstall, and:

```hcl
resource "mycloud_server" "web" {
  name   = "web-01"
  size   = "small"
  region = "lagos-1"
}
output "ip" { value = mycloud_server.web.ip_address }
```

`terraform apply` → **your provider creates a server in your fake cloud and prints its IP.** Curl your API to confirm it's really there.

**🎯 Done when:** apply works, `terraform state show mycloud_server.web` shows the computed fields, and you're grinning at a terminal again.

- [ ] Quest 4 complete 🌟

---

## Quest 5: Update, Delete & the Plan Dance ⏱️ ~30 min

**One sentence:** Update reads both plan *and* state (the diff is implicit), Delete is the easy one, and `RequiresReplace` shows Terraform's plan engine doing your thinking for you.

```go
func (r *ServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    var plan, state ServerResourceModel
    resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
    resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
    if resp.Diagnostics.HasError() {
        return
    }

    server, err := r.client.UpdateServer(ctx, state.ID.ValueString(), &UpdateServerRequest{
        Name: plan.Name.ValueString(),
        Size: plan.Size.ValueString(),
    })
    if err != nil {
        resp.Diagnostics.AddError("Error updating server", err.Error())
        return
    }
    plan.ID = state.ID
    plan.IPAddress = types.StringValue(server.IPAddress)
    plan.Status = types.StringValue(server.Status)
    resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}
```

**👐 Try it now — the three-act demo:**
1. Change `size` to `"large"`, run `plan` → shows `~ update in-place`
2. Change `region`, run `plan` → shows `-/+ destroy and then create replacement` — **you never wrote that logic; your `RequiresReplace` marker taught the plan engine**
3. `terraform destroy` → your Delete runs, curl confirms the fake server's gone

**🎯 Done when:** you've seen `~`, `-/+`, and `-` plans all driven by your schema + CRUD.

- [ ] Quest 5 complete

---

## Quest 6: Data Sources & Import ⏱️ ~25 min

**One sentence:** Data sources are read-only queries (`data "mycloud_servers" "all" {}`), and import lets Terraform adopt resources it didn't create — both are thin wrappers over `Read`-style code.

```go
// Import is often ONE line:
func (r *ServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
```

**👐 Try it now:** ① Add a `mycloud_servers` data source that lists all servers (schema with a `Computed` nested list; Read calls your List endpoint). ② Create a server via raw curl (Terraform doesn't know it exists), then `terraform import mycloud_server.rogue <id>` — Terraform adopts the orphan.

**🎯 Done when:** `terraform plan` after the import shows no changes — state and reality agree about a server Terraform never created.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Ship the Provider ⏱️ ~2 hrs

Round it into something you'd show someone.

**The spec:**
1. Second resource: `mycloud_dns_record` (name, type A/CNAME, value, ttl) — add the endpoints to your fake cloud, then implement full CRUD. Second time through the pattern is where it actually sticks.
2. Validation: reject invalid `size` at plan time (validators in the schema), not at API time
3. One acceptance test with `terraform-plugin-testing` (create → check attrs → update → destroy — the framework drives real Terraform against your fake cloud)
4. Docs: a README with usage examples for both resources + the data source
5. **The demo:** one `main.tf` with 2 servers + DNS records pointing at their IPs (`mycloud_server.web.ip_address` reference — dependency graph magic), apply, screenshot the plan output, destroy

**Session split:** ① DNS endpoints + resource, ② validators + acceptance test, ③ docs + demo.

**🎯 Done when:** a full apply/destroy cycle manages 4+ resources with cross-references, cleanly, twice in a row (idempotence — the old friend).

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 14: I write the tools that write the infrastructure 🪄"`

---

## 🧪 Optional Side Quests

- **Pulumi flavor** (~45 min): the [pulumi-go-provider](https://github.com/pulumi/pulumi-go-provider) `infer` package derives the schema from your Go structs — port `mycloud_server` and compare ergonomics.
- **Read a real provider** (~30 min): browse [terraform-provider-kubernetes](https://github.com/hashicorp/terraform-provider-kubernetes) — you now know both sides of that bridge.
- **Retry & robustness** (~30 min): make your fake cloud randomly return 500s; add retry-with-backoff (Module 06 side quest!) to the provider client. Providers live and die by this in production.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 2, 3, 4 + Delete from Quest 5. A provider that can create, read, and destroy a resource is a legitimate provider — Update, data sources, and import are polish passes whenever.

---

## 📚 If you want more

- [Plugin Framework tutorial](https://developer.hashicorp.com/terraform/tutorials/providers-plugin-framework) — official, hands-on, mirrors this module's arc
- [Plugin Framework docs](https://developer.hashicorp.com/terraform/plugin/framework)
- [terraform-provider-aws](https://github.com/hashicorp/terraform-provider-aws) — the leviathan, for scale-appreciation only

---

## ➡️ Next up

**[15-service-mesh](../15-service-mesh/)** — the end-game content: Envoy, xDS, and the machinery behind service meshes. Or skip straight to **[the capstone projects](../projects/)** — you have everything you need.
