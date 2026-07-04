# Module 11: Kubernetes Controllers 🧙

> **The pitch:** Until now you've *asked* the cluster to do things. A controller *teaches the cluster to want things* — a loop that runs forever going "is reality right? no? fix it." That's the entire secret of Kubernetes, and today you write one. This is genuinely wizard-tier stuff, and you're ready for it.

**⏱️ Total: ~6–8 hours in 20–30 min quests.**

**You need:** Module 10 (especially the mental model + watch/informers quests) and your kind cluster.

---

## 🚀 Quick Win (10 minutes — a working controller, for real)

```bash
mkdir -p ~/go-quests/11 && cd ~/go-quests/11
go mod init quests/11
go get sigs.k8s.io/controller-runtime@latest
cat << 'EOF' > main.go
package main

import (
    "context"
    "os"

    corev1 "k8s.io/api/core/v1"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/log"
    "sigs.k8s.io/controller-runtime/pkg/log/zap"
)

type PodWatcher struct{ client.Client }

func (r *PodWatcher) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    var pod corev1.Pod
    if err := r.Get(ctx, req.NamespacedName, &pod); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }
    logger.Info("👀 noticed a pod", "name", pod.Name, "phase", pod.Status.Phase)
    return ctrl.Result{}, nil
}

func main() {
    ctrl.SetLogger(zap.New(zap.UseDevMode(true)))
    mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{})
    if err != nil {
        os.Exit(1)
    }
    if err := ctrl.NewControllerManagedBy(mgr).
        For(&corev1.Pod{}).
        Complete(&PodWatcher{mgr.GetClient()}); err != nil {
        os.Exit(1)
    }
    mgr.Start(ctrl.SetupSignalHandler())
}
EOF
go run main.go
```

Leave it running; in another terminal: `kubectl run boop --image=nginx`. Watch your controller *notice*. Delete the pod. It notices again. **That's a real Kubernetes controller — ~40 lines.** ✅

> 🔁 **Back after a break?** Run the Quick Win controller, boop a pod at it, continue from the next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. Reconcile — the sacred loop 🌟 | ~25 min | The one idea this module orbits |
| 2. Actually changing things | ~25 min | Your controller mutates the cluster |
| 3. Requeue & results | ~15 min | "check again later" done properly |
| 4. Owns & CreateOrUpdate | ~30 min | Managing child resources like a Deployment does |
| 5. Predicates | ~15 min | Stop reconciling the whole world |
| 6. Finalizers | ~25 min | Cleanup-before-delete, the K8s way |
| 🏗️ Boss fight | ~2 hrs | ConfigMap-sync controller (a real-world tool) |

---

## Quest 1: Reconcile — The Sacred Loop 🌟 ⏱️ ~25 min

**One sentence:** `Reconcile(req)` gets called with a name whenever *anything* about that object changes, and its only job is: read current state, compare to desired, converge — **idempotently**.

The three commandments of Reconcile:

```go
func (r *MyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // 1. FETCH — and tolerate absence (it may already be deleted; that's fine):
    var pod corev1.Pod
    if err := r.Get(ctx, req.NamespacedName, &pod); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // 2. COMPARE — desired vs actual. NEVER assume "why" you were called.
    //    You don't get the event, only the name. Rebuild your view from state.

    // 3. CONVERGE — make the smallest change toward desired, then return.
    return ctrl.Result{}, nil
}
```

**Why idempotent?** Your Reconcile WILL be called multiple times for one change, at weird times, for reasons. Running it twice must be harmless. "Make it so" — not "do the thing once."

**👐 Try it now:** In your Quick Win controller, log something different for Pending vs Running vs Succeeded pods. Then `kubectl run` something and watch Reconcile fire 3–4 times for one pod as its phase moves. *Feel* the multiple-calls reality.

**🎯 Done when:** the phrase "level-based, not edge-based" means something to you: you react to *state* (level), not to *events* (edges).

- [ ] Quest 1 complete 🌟

---

## Quest 2: Actually Changing Things ⏱️ ~25 min

**One sentence:** The controller-runtime client can Get/List/Update anything, so your loop can now *push back* on reality.

```go
func (r *LabelReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    var pod corev1.Pod
    if err := r.Get(ctx, req.NamespacedName, &pod); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // Desired state: every pod has a "seen-by" label.
    if pod.Labels["seen-by"] == "my-controller" {
        return ctrl.Result{}, nil   // already converged — do NOTHING. Idempotence!
    }

    if pod.Labels == nil {
        pod.Labels = map[string]string{}
    }
    pod.Labels["seen-by"] = "my-controller"
    if err := r.Update(ctx, &pod); err != nil {
        return ctrl.Result{}, err   // returning an error = automatic retry w/ backoff
    }
    return ctrl.Result{}, nil
}
```

**👐 Try it now:** Run it, then `kubectl get pods --show-labels`. Every pod gets tagged — including ones created while your controller runs. Now `kubectl label pod <name> seen-by-` (removes it) and watch your controller *put it back within seconds*. That eerie self-healing? You built that.

**🎯 Done when:** you've fought your own controller over a label and lost. (The controller always wins. That's the point of controllers.)

- [ ] Quest 2 complete

---

## Quest 3: Requeue & Results ⏱️ ~15 min

**One sentence:** Your return value is a scheduling instruction: done, retry now, or check back in N.

```go
return ctrl.Result{}, nil                              // converged. sleep till next change.
return ctrl.Result{}, err                              // failed → auto-retry with backoff
return ctrl.Result{RequeueAfter: time.Minute}, nil     // fine for now, re-check in 1m
```

That third one is the polite way to poll — e.g. "deployment not ready yet, look again in 10s":

```go
if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
    return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
}
```

**👐 Try it now:** Make a deployment-watching reconciler that logs "⏳ 1/3 ready, checking again in 10s..." until ready, then "✅ fully rolled out". Create a 3-replica deployment and watch the countdown play out in your logs.

**🎯 Done when:** you know which of the three returns to use without thinking: happy? error? or just-not-yet?

- [ ] Quest 3 complete

---

## Quest 4: Owns & CreateOrUpdate ⏱️ ~30 min

**One sentence:** `Owns()` + owner references is how a parent resource manages children — it's literally how Deployment→ReplicaSet→Pod works, and now you get the same power.

```go
// Watch MyThing AND the Deployments it creates:
func (r *AppReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&appsv1.Deployment{}).
        Owns(&corev1.Pod{}).            // child changes → parent reconciled
        Complete(r)
}

// The golden pattern for managing a child resource:
deployment := &appsv1.Deployment{
    ObjectMeta: metav1.ObjectMeta{Name: app.Name + "-deploy", Namespace: app.Namespace},
}
result, err := ctrl.CreateOrUpdate(ctx, r.Client, deployment, func() error {
    // this mutate function describes DESIRED state — CreateOrUpdate
    // figures out whether that means create, patch, or nothing:
    deployment.Spec = desiredSpecFor(app)
    // owner reference: delete the parent → K8s garbage-collects this child. free cleanup!
    return ctrl.SetControllerReference(&app, deployment, r.Scheme)
})
```

`CreateOrUpdate` + a mutate function *is* idempotence-as-a-library. You'll use this exact shape in every operator you ever write.

**👐 Try it now:** Controller that, for every Namespace labeled `team=yes`, ensures a ConfigMap called `team-info` exists inside it (owned by... well, ConfigMaps can't be owned by namespaces across scopes — just create/update it). Delete the ConfigMap manually; watch it resurrect.

**🎯 Done when:** something you manage regrows within seconds of being deleted, and `kubectl describe` shows your annotations on it.

- [ ] Quest 4 complete

---

## Quest 5: Predicates ⏱️ ~15 min

**One sentence:** Predicates filter events *before* they reach Reconcile, so your controller isn't reconciling the entire cluster's noise.

```go
ctrl.NewControllerManagedBy(mgr).
    For(&corev1.Pod{}).
    WithEventFilter(predicate.Funcs{
        CreateFunc: func(e event.CreateEvent) bool {
            return e.Object.GetLabels()["managed"] == "true"   // only my pods
        },
        UpdateFunc: func(e event.UpdateEvent) bool {
            // only when the SPEC changed (generation bumps), not status noise:
            return e.ObjectOld.GetGeneration() != e.ObjectNew.GetGeneration()
        },
        DeleteFunc: func(e event.DeleteEvent) bool { return false },
    }).
    Complete(r)
```

**👐 Try it now:** Add a `managed=true` label filter to your Quest 2 labeler. Create one pod with the label, one without. Only one gets reconciled — check the logs.

**🎯 Done when:** your controller ignores a pod on purpose and you saw it happen.

- [ ] Quest 5 complete

---

## Quest 6: Finalizers ⏱️ ~25 min

**One sentence:** A finalizer is a "wait! I have cleanup to do!" sticky note on an object — Kubernetes won't fully delete it until every controller removes its note.

```go
const myFinalizer = "example.com/cleanup"

func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    var obj MyResource
    if err := r.Get(ctx, req.NamespacedName, &obj); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    if !obj.DeletionTimestamp.IsZero() {
        // Object is dying. Do our cleanup, then release it:
        if controllerutil.ContainsFinalizer(&obj, myFinalizer) {
            if err := r.cleanupExternalStuff(ctx, &obj); err != nil {
                return ctrl.Result{}, err          // cleanup failed → try again, deletion waits
            }
            controllerutil.RemoveFinalizer(&obj, myFinalizer)
            if err := r.Update(ctx, &obj); err != nil {
                return ctrl.Result{}, err
            }
        }
        return ctrl.Result{}, nil
    }

    // Alive: make sure our sticky note is on it.
    if !controllerutil.ContainsFinalizer(&obj, myFinalizer) {
        controllerutil.AddFinalizer(&obj, myFinalizer)
        if err := r.Update(ctx, &obj); err != nil {
            return ctrl.Result{}, err
        }
    }
    // ... normal reconcile ...
    return ctrl.Result{}, nil
}
```

This is how operators safely tear down cloud databases, DNS records, S3 buckets — anything living *outside* the cluster — before the in-cluster object vanishes.

**👐 Try it now:** Put a finalizer on ConfigMaps labeled `protected=true` whose "cleanup" is just a log line and a 5-second sleep. `kubectl delete` one and watch it hang in `Terminating` until your cleanup finishes. (You've seen resources stuck Terminating before, right? Now you know exactly why.)

**🎯 Done when:** you've made deletion wait for you, and the "stuck in Terminating" mystery from your past is solved forever.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: The ConfigMap Sync Controller ⏱️ ~2 hrs

Build a controller people actually deploy at real companies (several open-source tools do exactly this — after today you could've written them).

**The spec:**
1. Any ConfigMap labeled `sync=global` in the `default` namespace is the **source**
2. Your controller copies it into **every other namespace** (skip `kube-*`), adding an annotation `synced-from: default/<name>`
3. Source updated → all copies update (Quest 2 + 4)
4. Someone edits/deletes a copy → it converges back (self-healing — they always try, they never win)
5. Source deleted → all copies get cleaned up (finalizer! Quest 6)
6. New namespace appears → it receives all current global ConfigMaps (watch Namespaces too — `Watches` + a map function, or reconcile-all on namespace events)

**Session split:** ① sync one ConfigMap to all namespaces once, ② updates + self-heal, ③ finalizer cleanup, ④ new-namespace handling.

**🎯 Done when:** the full lifecycle demo works: create → fan-out, edit copy → snaps back, delete source → all copies vanish, new namespace → auto-populated. Record the terminal, it's mesmerizing.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 11: the cluster obeys my reconcile loop 🧙"`

---

## 🧪 Optional Side Quests

- **Time-based scaler** (~40 min): deployments annotated `scale-down-after: 18:00` get scaled to 0 in the evening (RequeueAfter is doing the scheduling!).
- **Orphan hunter** (~40 min): find ConfigMaps not referenced by any pod, log them; `--delete` flag makes it real. Dry-run first. Always dry-run first.
- **envtest taste** (~30 min): controller-runtime's `envtest` spins a real API server for tests — try one Reconcile test against it. (Module 04 muscle, cluster edition.)

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 2, 3 + boss fight steps 1–3 only. Reconcile + idempotence + requeue is the soul of the whole thing; finalizers and namespace-watching can join later. Even the reduced boss is a legit real-world tool.

---

## 📚 If you want more

- [Kubebuilder Book](https://book.kubebuilder.io/) — the definitive tutorial (Module 12 uses it heavily)
- [sample-controller](https://github.com/kubernetes/sample-controller) — controllers without controller-runtime, to see what it saves you
- 🎥 KubeCon "Writing Controllers" talks — search "AUNPLQVxvmw"

---

## ➡️ Next up

**[12-kubernetes-operators](../12-kubernetes-operators/)** — the final boss of the container saga: your OWN resource type. `kubectl get mythings` returning *your* API. Everything since Module 01 has been training for this.
