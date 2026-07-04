# Module 12: Kubernetes Operators 🏆

> **The pitch:** The final boss of the container saga. An operator = your own resource type (`kind: Application`!) + a controller that manages it. When you're done, `kubectl get applications` returns YOUR API, `kubectl apply` creates YOUR objects, and the cluster runs YOUR logic to make them real. This is how cert-manager, the Prometheus operator, and every database-on-K8s product works — and after Module 11, you're closer than you think.

**⏱️ Total: ~7–9 hours in 25–40 min quests. The longest module — treat it like a season finale: several sittings, zero rush.**

**You need:** Module 11 (non-negotiable — Reconcile, CreateOrUpdate, owner refs, finalizers all star in this movie), your kind cluster.

---

## 🚀 Quick Win (10 minutes — scaffold a whole operator)

Kubebuilder generates the entire project skeleton. Watching it work is the quick win:

```bash
# install kubebuilder (one time):
curl -L -o kubebuilder https://go.kubebuilder.io/dl/latest/$(go env GOOS)/$(go env GOARCH)
chmod +x kubebuilder && sudo mv kubebuilder /usr/local/bin/

mkdir -p ~/go-quests/12/app-operator && cd ~/go-quests/12/app-operator
kubebuilder init --domain quests.dev --repo quests.dev/app-operator
kubebuilder create api --group apps --version v1alpha1 --kind Application
# answer y to "Create Resource" and y to "Create Controller"

make install    # installs YOUR CRD into the cluster 😱
kubectl get crds | grep quests
kubectl api-resources | grep -i application
```

**Your own type is now in the Kubernetes API**, sitting right there next to `pods` and `deployments`. It does nothing yet — that's the rest of the module — but the cluster already speaks your language. ✅

> 🔁 **Back after a break?** `cd ~/go-quests/12/app-operator && make run` in one terminal, `kubectl get applications` in another, then next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Design your API 🌟 | ~30 min | The Spec/Status of your very own kind |
| 2. Validation markers | ~20 min | kubectl rejects bad specs — for free |
| 3. The operator reconciler | ~40 min | Application → Deployment + Service, alive |
| 4. Status & printer columns | ~25 min | `kubectl get apps` shows YOUR columns |
| 5. Webhooks | ~35 min | Defaulting & validation at admission time |
| 6. Testing with envtest | ~30 min | Ginkgo tests against a real API server |
| 🏗️ Boss fight | ~2–3 hrs | Ship it: image, deploy, full demo |

---

## Quest 1: Design Your API 🌟 ⏱️ ~30 min

**One sentence:** Your CRD is just Go structs with json tags — Spec is what users *want*, Status is what the world *is*, and you've been writing structs since Module 02.

Edit `api/v1alpha1/application_types.go`:

```go
type ApplicationSpec struct {
    // The container image to run.
    Image string `json:"image"`

    // How many replicas. Defaults to 1.
    Replicas int32 `json:"replicas,omitempty"`

    // Environment variables for the app.
    Env []EnvVar `json:"env,omitempty"`
}

type EnvVar struct {
    Name  string `json:"name"`
    Value string `json:"value"`
}

type ApplicationStatus struct {
    Phase             string `json:"phase,omitempty"`             // Progressing | Running
    Ready             bool   `json:"ready,omitempty"`
    AvailableReplicas int32  `json:"availableReplicas,omitempty"`
}
```

Then regenerate and reinstall — this is the loop you'll repeat all module:

```bash
make manifests && make install
```

**👐 Try it now:** After `make install`, apply your first Application:

```yaml
apiVersion: apps.quests.dev/v1alpha1
kind: Application
metadata:
  name: hello
spec:
  image: nginx:1.25
  replicas: 2
```

`kubectl get applications` shows it. It's *stored in etcd* like any first-class resource. It doesn't DO anything yet — patience, that's Quest 3.

**🎯 Done when:** `kubectl describe application hello` prints your spec back at you and you feel a little unhinged (in a good way).

- [ ] Quest 1 complete 🌟

---

## Quest 2: Validation Markers ⏱️ ~20 min

**One sentence:** `+kubebuilder:` comments above fields become OpenAPI validation in your CRD — bad specs get rejected by the API server before your code ever runs.

```go
type ApplicationSpec struct {
    // +kubebuilder:validation:Required
    // +kubebuilder:validation:MinLength=1
    Image string `json:"image"`

    // +kubebuilder:validation:Minimum=1
    // +kubebuilder:validation:Maximum=10
    // +kubebuilder:default=1
    Replicas int32 `json:"replicas,omitempty"`

    // +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
    // +kubebuilder:default=ClusterIP
    ServiceType string `json:"serviceType,omitempty"`
}
```

Yes — comments that compile into API behavior. It's weird. Everyone finds it weird. It's also wonderful.

**👐 Try it now:** Add the markers, `make manifests && make install`, then try to apply an Application with `replicas: 50`. Savor the rejection message. Try omitting `replicas` entirely and watch the default appear in `kubectl get -o yaml`.

**🎯 Done when:** the API server bounces garbage input and fills in defaults without a single line of your runtime code.

- [ ] Quest 2 complete

---

## Quest 3: The Operator Reconciler ⏱️ ~40 min — the heart of it

**One sentence:** Reconcile reads your Application and makes a Deployment + Service exist to match it — Module 11's `CreateOrUpdate` + owner refs, pointed at your own type.

In `internal/controller/application_controller.go`:

```go
func (r *ApplicationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    var app appsv1alpha1.Application
    if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // ── Deployment ──
    deployment := &appsv1.Deployment{
        ObjectMeta: metav1.ObjectMeta{Name: app.Name, Namespace: app.Namespace},
    }
    _, err := ctrl.CreateOrUpdate(ctx, r.Client, deployment, func() error {
        labels := map[string]string{"app.kubernetes.io/name": app.Name}
        deployment.Spec = appsv1.DeploymentSpec{
            Replicas: &app.Spec.Replicas,
            Selector: &metav1.LabelSelector{MatchLabels: labels},
            Template: corev1.PodTemplateSpec{
                ObjectMeta: metav1.ObjectMeta{Labels: labels},
                Spec: corev1.PodSpec{
                    Containers: []corev1.Container{{
                        Name:  "app",
                        Image: app.Spec.Image,
                        Ports: []corev1.ContainerPort{{ContainerPort: 8080}},
                    }},
                },
            },
        }
        return ctrl.SetControllerReference(&app, deployment, r.Scheme)
    })
    if err != nil {
        return ctrl.Result{}, err
    }

    // ── Service ── (same shape — write this one yourself)

    return ctrl.Result{}, nil
}

func (r *ApplicationReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&appsv1alpha1.Application{}).
        Owns(&appsv1.Deployment{}).
        Owns(&corev1.Service{}).
        Complete(r)
}
```

(Also add the `+kubebuilder:rbac:` markers for deployments/services above Reconcile — kubebuilder scaffolds examples.)

**👐 Try it now:** `make run`, then apply your `hello` Application. Now: `kubectl get deployments` — there it is. `kubectl get pods` — two nginx pods, conjured by YOUR operator from YOUR resource. Change `replicas: 2` → `4` in the Application, re-apply, watch pods multiply.

**🎯 Done when:** editing your Application resource causes real pods to appear and disappear. Sit with that for a second — you extended Kubernetes.

- [ ] Quest 3 complete

---

## Quest 4: Status & Printer Columns ⏱️ ~25 min

**One sentence:** Write the observed truth into `.status` via the status subresource, then teach `kubectl get` to display it.

```go
// At the end of Reconcile:
app.Status.AvailableReplicas = deployment.Status.AvailableReplicas
app.Status.Ready = deployment.Status.ReadyReplicas == *deployment.Spec.Replicas
if app.Status.Ready {
    app.Status.Phase = "Running"
} else {
    app.Status.Phase = "Progressing"
}
if err := r.Status().Update(ctx, &app); err != nil {   // status has its own Update!
    return ctrl.Result{}, err
}
```

And above the `Application` struct:

```go
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Image",type=string,JSONPath=`.spec.image`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
```

**👐 Try it now:** `make manifests && make install && make run`, apply an app, then watch `kubectl get applications` flip from `Progressing` to `Running` as pods come up. Custom columns in kubectl output = peak "my tool looks official" energy.

**🎯 Done when:** `kubectl get apps` (add a `shortName`! marker: `+kubebuilder:resource:shortName=app`) shows a status dashboard you designed.

- [ ] Quest 4 complete

---

## Quest 5: Webhooks ⏱️ ~35 min

**One sentence:** Admission webhooks let your code run *while* kubectl apply is happening — defaulting fills in blanks, validation says no to nonsense that markers can't catch.

```bash
kubebuilder create webhook --group apps --version v1alpha1 --kind Application --defaulting --programmatic-validation
```

```go
// Defaulting — runs on every create/update, before storage:
func (r *Application) Default() {
    if r.Spec.Replicas == 0 {
        r.Spec.Replicas = 1
    }
}

// Validation — cross-field logic markers can't express:
func (r *Application) ValidateCreate() (admission.Warnings, error) {
    if !strings.Contains(r.Spec.Image, ":") {
        return nil, fmt.Errorf("spec.image %q must include an explicit tag (no :latest surprises)", r.Spec.Image)
    }
    return nil, nil
}
```

Heads-up: webhooks need TLS certs, which is friction on a local cluster. **Totally acceptable path:** write the webhook code, understand it deeply, and test it via envtest (Quest 6) instead of wiring cert-manager into kind today. Knowing *what* webhooks do matters more than local TLS plumbing.

**🎯 Done when:** you can say when to use a marker (simple per-field rules) vs a webhook (defaults with logic, cross-field validation, anything computed).

- [ ] Quest 5 complete

---

## Quest 6: Testing with envtest ⏱️ ~30 min

**One sentence:** envtest boots a real API server + etcd for your tests, so you assert "creating an Application produces a Deployment" against the genuine article.

Kubebuilder already scaffolded the suite. The Ginkgo style is new but readable:

```go
It("should create a Deployment for an Application", func() {
    app := &appsv1alpha1.Application{
        ObjectMeta: metav1.ObjectMeta{Name: "test-app", Namespace: "default"},
        Spec:       appsv1alpha1.ApplicationSpec{Image: "nginx:1.25", Replicas: 2},
    }
    Expect(k8sClient.Create(ctx, app)).To(Succeed())

    deployment := &appsv1.Deployment{}
    Eventually(func() error {                      // async assertion — the key trick
        return k8sClient.Get(ctx, types.NamespacedName{
            Name: "test-app", Namespace: "default"}, deployment)
    }, 10*time.Second, 250*time.Millisecond).Should(Succeed())

    Expect(*deployment.Spec.Replicas).To(Equal(int32(2)))
})
```

**👐 Try it now:** `make test` runs the scaffolded suite. Add the test above (wire your reconciler into the suite's manager — the Kubebuilder book's testing chapter shows the 5 lines). Watch it pass against a real, temporary API server.

**🎯 Done when:** `make test` is green with at least one meaningful reconcile assertion of yours in it.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: Ship It ⏱️ ~2–3 hrs

The finale isn't more features — it's making your operator a *deployable artifact* and doing the full dress rehearsal.

**The spec:**
1. Add one real feature: `spec.env` gets wired into the Deployment's container env (Quest 3 muscle)
2. Finalizer (Module 11 Quest 6): on Application delete, log a "goodbye <name>" — standing in for real external cleanup
3. `make docker-build IMG=app-operator:v0.1.0` and load it into kind: `kind load docker-image app-operator:v0.1.0`
4. `make deploy IMG=app-operator:v0.1.0` — your operator now runs IN the cluster as a pod, like a real product
5. **The demo (record it):** apply an Application → pods appear → scale it → update image → `kubectl get apps` shows live status → delete → everything cleans up
6. Write a README for the operator repo with the demo YAML. Future employers read these.

**Session split:** ① env feature + finalizer, ② image build + in-cluster deploy (expect RBAC paper cuts; the scaffolded manifests handle most), ③ demo + README.

**🎯 Done when:** the operator manages Applications while running *inside* the cluster, with your laptop's `make run` shut off. Fully autonomous. Yours.

- [ ] 🏆 **FINAL BOSS DOWN** — **commit:** `git commit -am "Module 12: I extended Kubernetes itself 🏆☸️"` — and seriously, celebrate. Under 1% of engineers who use Kubernetes have ever built an operator.

---

## 🧪 Optional Side Quests (post-game content)

- **Multi-version API** (~60 min): add `v1beta1` with a new field + conversion functions. The enterprise skill.
- **Read a real one** (~45 min): skim [cert-manager](https://github.com/cert-manager/cert-manager)'s controllers. You will UNDERSTAND them now. That feeling is the whole curriculum paying off.
- **Tenant operator** (~2 hrs): `kind: Tenant` → namespace + quota + RBAC. Interview-story material.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 3, 4 + boss step 5's demo with `make run` (skip in-cluster deploy). A CRD + working reconciler + status IS an operator — the packaging is production polish you can add any time.

---

## 📚 If you want more

- [Kubebuilder Book](https://book.kubebuilder.io/) — your primary companion here; the CronJob tutorial is this module's story in long form
- [Operator SDK](https://sdk.operatorframework.io/) — kubebuilder's enterprise cousin (OLM packaging)
- Real operators to study: [prometheus-operator](https://github.com/prometheus-operator/prometheus-operator) · [strimzi](https://github.com/strimzi/strimzi-kafka-operator)

---

## ➡️ Next up

🎉🎉 **Part 3 complete. You build the things that run the cloud.** What's left is power-ups:

**[13-prometheus-observability](../13-prometheus-observability/)** — give your creations eyes: metrics, dashboards, alerts. Lighter than this module, with pretty graphs as the reward.
