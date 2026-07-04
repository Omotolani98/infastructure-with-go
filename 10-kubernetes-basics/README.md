# Module 10: Kubernetes Basics ☸️

> **The pitch:** Welcome to the big leagues — except here's the plot twist: **you already know almost everything in this module.** Kubernetes is etcd (Module 08) + watch loops (Module 08) + container lifecycles (Module 09) + health checks (Module 09) + an HTTP API (Module 06). Today those puzzle pieces snap together, and your Go code starts commanding a real cluster.

**⏱️ Total: ~6–7 hours in 20–30 min quests.**

**You need:** Modules 01–03, 06, 09. Plus a local cluster — [kind](https://kind.sigs.k8s.io/) is perfect: `go install sigs.k8s.io/kind@latest && kind create cluster` (~2 min). And `kubectl`.

---

## 🚀 Quick Win (7 minutes — your Go code talks to a real cluster)

```bash
kind create cluster 2>/dev/null; # no-op if you already have one
mkdir -p ~/go-quests/10 && cd ~/go-quests/10
go mod init quests/10
go get k8s.io/client-go@latest
cat << 'EOF' > main.go
package main

import (
    "context"
    "fmt"
    "log"
    "path/filepath"

    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
    "k8s.io/client-go/util/homedir"
)

func main() {
    kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
    config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
    if err != nil {
        log.Fatal(err)
    }
    clientset, err := kubernetes.NewForConfig(config)
    if err != nil {
        log.Fatal(err)
    }

    pods, err := clientset.CoreV1().Pods("").List(context.Background(), metav1.ListOptions{})
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("☸️  the cluster has %d pods:\n", len(pods.Items))
    for _, p := range pods.Items {
        fmt.Printf("  %s/%s — %s\n", p.Namespace, p.Name, p.Status.Phase)
    }
}
EOF
go run main.go
```

Those are *real pods* in a *real cluster*, enumerated by *your code*. That's `kubectl get pods -A`, and you just wrote it. ✅

> 🔁 **Back after a break?** `kind create cluster` if needed, run the pod lister, next unticked box.

---

## 🗺️ Quest Map

| Quest | Time | You get |
|-------|------|---------|
| 1. The mental model | ~15 min | Why K8s is "just" a database + control loops |
| 2. Pods CRUD | ~30 min | Create/inspect/delete pods from Go |
| 3. Deployments | ~30 min | The resource you'll touch most in real life |
| 4. Watch 🌟 | ~20 min | The live feed — K8s' beating heart |
| 5. Informers | ~30 min | Watch, industrial grade (controllers eat these) |
| 6. ConfigMaps, Services, RBAC | ~25 min | The supporting cast |
| 🏗️ Boss fight | ~2 hrs | `kubectl-lite`, your own kubectl |

---

## Quest 1: The Mental Model ⏱️ ~15 min (reading quest — but it rewires your brain)

**One sentence:** Kubernetes is a database of "desired state" (etcd) plus a swarm of loops that make reality match it — nothing more.

```
       YOU: "I want 3 nginx replicas"        (kubectl apply / your Go code)
        │
        ▼
 ┌─────────────┐     stores it in      ┌────────┐
 │ API Server   │ ───────────────────▶ │  etcd  │   ← Module 08 Quest 5!
 └─────────────┘                       └────────┘
        ▲ watch                            
        │ "something changed!"              
 ┌──────┴────────────┐   ┌───────────┐   ┌─────────┐
 │ Controller Manager │   │ Scheduler │   │ kubelet  │ ← runs containers (Module 09!)
 │ "3 wanted, 2 exist │   │ "put pod  │   │ on each  │
 │  → make 1 more"    │   │  on node2"│   │ node     │
 └───────────────────┘   └───────────┘   └─────────┘
```

Everything — *everything* — is: write desired state to the database, and some loop somewhere notices and fixes reality. `kubectl` is just an HTTP client for the API server. So is client-go. So is the thing you're building this module.

**👐 Try it now:** Run `kubectl get pod -v=8 -A 2>&1 | grep GET` and see kubectl's actual HTTP requests. It's been a REST API all along. You've built REST clients since Module 06.

**🎯 Done when:** you can finish this sentence without looking: "A controller is a loop that compares ___ state with ___ state and ___." (desired / actual / fixes the difference)

- [ ] Quest 1 complete

---

## Quest 2: Pods CRUD ⏱️ ~30 min

**One sentence:** Every resource follows the same client-go grammar — `clientset.<Group>().<Resource>(namespace).<Verb>(...)` — learn it once, use it for everything.

```go
// The grammar in action:
pods, err := clientset.CoreV1().Pods("default").List(ctx, metav1.ListOptions{})
pod, err  := clientset.CoreV1().Pods("default").Get(ctx, "my-pod", metav1.GetOptions{})
err        = clientset.CoreV1().Pods("default").Delete(ctx, "my-pod", metav1.DeleteOptions{})

// Filter by label — how EVERYTHING finds everything in K8s:
pods, err = clientset.CoreV1().Pods("default").List(ctx, metav1.ListOptions{
    LabelSelector: "app=nginx",
})

// Creating a pod = building the struct (Module 02 embedding, at scale):
pod := &corev1.Pod{
    ObjectMeta: metav1.ObjectMeta{
        Name:   "hello-pod",
        Labels: map[string]string{"app": "hello"},
    },
    Spec: corev1.PodSpec{
        Containers: []corev1.Container{{
            Name:  "web",
            Image: "nginx:latest",
        }},
    },
}
created, err := clientset.CoreV1().Pods("default").Create(ctx, pod, metav1.CreateOptions{})
```

Fun recognition moment: `ObjectMeta` embedded in every resource? You *predicted* this design in Module 02 Quest 5 with your `Metadata` struct.

**👐 Try it now:** Create `hello-pod` from Go, verify with `kubectl get pods`, inspect its `Status.Phase` from Go until it's `Running`, then delete it from Go and watch it vanish from kubectl.

**🎯 Done when:** a pod is born and dies entirely at your program's command, and kubectl confirms your version of events.

- [ ] Quest 2 complete

---

## Quest 3: Deployments ⏱️ ~30 min

**One sentence:** A Deployment is "keep N copies of this pod template alive" — the single most-used resource in Kubernetes, and scaling it is just editing a number.

```go
replicas := int32(3)
deployment := &appsv1.Deployment{
    ObjectMeta: metav1.ObjectMeta{Name: "web"},
    Spec: appsv1.DeploymentSpec{
        Replicas: &replicas,                 // pointer! so "unset" ≠ "zero" (Module 01 Quest 5!)
        Selector: &metav1.LabelSelector{
            MatchLabels: map[string]string{"app": "web"},
        },
        Template: corev1.PodTemplateSpec{     // the pod recipe to stamp out
            ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "web"}},
            Spec: corev1.PodSpec{
                Containers: []corev1.Container{{Name: "web", Image: "nginx:1.25"}},
            },
        },
    },
}
clientset.AppsV1().Deployments("default").Create(ctx, deployment, metav1.CreateOptions{})

// Scaling = get, change the number, update:
d, _ := clientset.AppsV1().Deployments("default").Get(ctx, "web", metav1.GetOptions{})
five := int32(5)
d.Spec.Replicas = &five
clientset.AppsV1().Deployments("default").Update(ctx, d, metav1.UpdateOptions{})
```

**👐 Try it now:** Create the deployment from Go, then write `scale.go` that takes a number as an arg. Run `kubectl get pods -w` in a second terminal and scale 3 → 5 → 1 from Go. Watching pods materialize and vaporize on your command is the best demo in this whole curriculum.

**🎯 Done when:** you've puppeteered pod counts from your own program while watching it live.

- [ ] Quest 3 complete

---

## Quest 4: Watch 🌟 ⏱️ ~20 min

**One sentence:** `.Watch()` gives you a channel of ADDED/MODIFIED/DELETED events — the exact mechanism every controller in the K8s universe is built on.

```go
watcher, err := clientset.CoreV1().Pods("default").Watch(ctx, metav1.ListOptions{})
if err != nil { return err }
defer watcher.Stop()

for event := range watcher.ResultChan() {
    pod := event.Object.(*corev1.Pod)          // type assertion — Module 02!
    fmt.Printf("🔔 %s: %s (%s)\n", event.Type, pod.Name, pod.Status.Phase)
}
```

Déjà vu? It should be triple: this is etcd watch (Module 08) + Docker events (Module 09) + a Go channel (Module 03). Same idea, biggest stage.

**👐 Try it now:** Run the watcher, then in another terminal `kubectl run test --image=nginx` and `kubectl delete pod test`. Watch ADDED → MODIFIED (Pending) → MODIFIED (Running) → DELETED scroll by. That's a pod's whole biography, live.

**🎯 Done when:** you can watch a pod's phase transitions in real time and it feels normal, even mundane. (It's not — you're watching a distributed system think.)

- [ ] Quest 4 complete 🌟

---

## Quest 5: Informers ⏱️ ~30 min

**One sentence:** An informer is Watch with a local cache and reconnect logic — you read from memory instead of hammering the API server, which is why every real controller uses them.

```go
factory := informers.NewSharedInformerFactory(clientset, 10*time.Minute)
podInformer := factory.Core().V1().Pods().Informer()

podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
    AddFunc: func(obj interface{}) {
        pod := obj.(*corev1.Pod)
        fmt.Printf("➕ %s/%s\n", pod.Namespace, pod.Name)
    },
    UpdateFunc: func(oldObj, newObj interface{}) {
        oldPod, newPod := oldObj.(*corev1.Pod), newObj.(*corev1.Pod)
        if oldPod.Status.Phase != newPod.Status.Phase {
            fmt.Printf("🔄 %s: %s → %s\n", newPod.Name, oldPod.Status.Phase, newPod.Status.Phase)
        }
    },
    DeleteFunc: func(obj interface{}) {
        fmt.Printf("➖ %s\n", obj.(*corev1.Pod).Name)
    },
})

stopCh := make(chan struct{})
factory.Start(stopCh)
cache.WaitForCacheSync(stopCh, podInformer.HasSynced)

// Reads now come from the local cache — free and instant:
podLister := factory.Core().V1().Pods().Lister()
pods, _ := podLister.Pods("default").List(labels.Everything())
```

**👐 Try it now:** Port your Quest 4 watcher to an informer. Notice the startup burst of Add events — that's the cache syncing (a full "here's the current world" download before the live feed starts).

**🎯 Done when:** you can explain the difference in one line: watch = raw event stream; informer = event stream + synced local cache + resilience. Module 11 builds directly on this.

- [ ] Quest 5 complete

---

## Quest 6: The Supporting Cast ⏱️ ~25 min

**One sentence:** ConfigMaps carry config, Services give pods a stable address, and RBAC decides who may do what — all just more structs through the same grammar.

```go
// ConfigMap — config data as a resource:
configMap := &corev1.ConfigMap{
    ObjectMeta: metav1.ObjectMeta{Name: "app-config"},
    Data: map[string]string{"LOG_LEVEL": "debug", "PORT": "8080"},
}
clientset.CoreV1().ConfigMaps("default").Create(ctx, configMap, metav1.CreateOptions{})

// Service — a stable name + load balancer over pods matching labels:
service := &corev1.Service{
    ObjectMeta: metav1.ObjectMeta{Name: "web-svc"},
    Spec: corev1.ServiceSpec{
        Selector: map[string]string{"app": "web"},       // finds your Quest 3 pods
        Ports:    []corev1.ServicePort{{Port: 80, TargetPort: intstr.FromInt(80)}},
    },
}

// RBAC (skim, revisit in Module 12): a Role lists allowed verbs on resources;
// a RoleBinding grants it to a ServiceAccount. "pod-reader can get/list/watch pods."
```

**👐 Try it now:** Create the ConfigMap and Service from Go. Then `kubectl port-forward svc/web-svc 8081:80` and open localhost:8081 — nginx, served through *your* Service over *your* Deployment.

**🎯 Done when:** the browser hits nginx through the Service you created programmatically.

- [ ] Quest 6 complete

---

## 🏗️ Boss Fight: kubectl-lite ⏱️ ~2 hrs (Module 05 + Module 10 = this)

Build your own kubectl. You already have the CLI skeleton skills (Module 05) and now the cluster skills — this boss is the crossover episode.

**The spec:**
1. `kl get pods [-n namespace]` — table output: NAME, STATUS, AGE (tabwriter!)
2. `kl get deployments` — NAME, READY (`2/3` style from Status), AGE
3. `kl scale deployment web --replicas=5`
4. `kl delete pod <name>` 
5. `kl watch pods` — live event feed (Quest 4)
6. `-o json|yaml` on the get commands (Module 05 Quest 4 code, nearly verbatim)

**Session split:** ① `get pods` table, ② deployments + scale, ③ delete + watch, ④ output formats + polish.

**🎯 Done when:** you can administer your kind cluster for a whole session without touching real kubectl. Take the screenshot. Update the resume.

- [ ] 🏆 Boss down — **commit:** `git commit -am "Module 10: wrote my own kubectl ☸️😤"`

---

## 🧪 Optional Side Quests

- **Pod doctor** (~40 min): list pods that are NOT Running/Succeeded, print their container statuses and last events — a one-shot cluster health report.
- **Namespace janitor** (~30 min): delete namespaces labeled `temp=true` older than 1 hour. Careful with the pointy end.
- **Dynamic client detour** (~30 min): list deployments via `dynamic.NewForConfig` and `unstructured` maps — the "no types, just JSON" client you'll appreciate in Module 12 when CRDs appear.

---

## 😵 Overwhelmed? The minimum viable module

Quests 1, 2, 3, 4 + boss fight items 1–4 only. Informers can wait until Module 11 makes them load-bearing; RBAC until Module 12.

---

## 📚 If you want more

- [client-go examples](https://github.com/kubernetes/client-go/tree/master/examples) — official, surprisingly readable now
- 📖 "Programming Kubernetes" (Hausenblas & Schimanski) — THE book for the next two modules
- [Kubernetes API reference](https://kubernetes.io/docs/reference/kubernetes-api/) — bookmark it

---

## ➡️ Next up

**[11-kubernetes-controllers](../11-kubernetes-controllers/)** — you stop *querying* the cluster and start *teaching it new behaviors*. The reconcile loop awaits, and after Quest 1 of this module, you already know its secret.
