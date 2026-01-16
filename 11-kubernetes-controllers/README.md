# Module 11: Kubernetes Controllers

## Overview

Controllers are the heart of Kubernetes. This module covers building custom controllers using controller-runtime, the reconciliation pattern, and handling events. You'll learn how Kubernetes maintains desired state through continuous reconciliation.

**Why this matters for Infrastructure Engineering:**
- Controllers automate operational tasks
- Custom controllers extend Kubernetes functionality
- Understanding reconciliation is key to Kubernetes mastery
- Foundation for building operators

---

## Prerequisites

- Completed [10-kubernetes-basics](../10-kubernetes-basics/)
- Understanding of Kubernetes resources and API
- Familiarity with informers and watchers

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Understand the controller pattern
- [ ] Build controllers with controller-runtime
- [ ] Implement reconciliation loops
- [ ] Handle events and requeue
- [ ] Use predicates for filtering
- [ ] Implement finalizers
- [ ] Test controllers

---

## Key Concepts

### 1. The Controller Pattern

```
┌──────────────────────────────────────────────────────────────────┐
│                      Controller Manager                          │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│   ┌─────────────┐    ┌─────────────┐    ┌─────────────┐        │
│   │ Controller 1│    │ Controller 2│    │ Controller 3│        │
│   │             │    │             │    │             │        │
│   │  Reconcile  │    │  Reconcile  │    │  Reconcile  │        │
│   │     Loop    │    │     Loop    │    │     Loop    │        │
│   └──────┬──────┘    └──────┬──────┘    └──────┬──────┘        │
│          │                  │                  │                │
│          ▼                  ▼                  ▼                │
│   ┌──────────────────────────────────────────────────────┐     │
│   │                    Work Queue                         │     │
│   │  [namespace/name] [namespace/name] [namespace/name]  │     │
│   └──────────────────────────────────────────────────────┘     │
│                              ▲                                  │
│                              │                                  │
│   ┌──────────────────────────────────────────────────────┐     │
│   │                     Informer Cache                    │     │
│   │            (Watches API Server for changes)           │     │
│   └──────────────────────────────────────────────────────┘     │
│                              ▲                                  │
└──────────────────────────────│──────────────────────────────────┘
                               │
                    ┌──────────┴──────────┐
                    │    API Server       │
                    │    (etcd backend)   │
                    └─────────────────────┘
```

### 2. Setting Up controller-runtime

```go
package main

import (
    "flag"
    "os"

    "k8s.io/apimachinery/pkg/runtime"
    utilruntime "k8s.io/apimachinery/pkg/util/runtime"
    clientgoscheme "k8s.io/client-go/kubernetes/scheme"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/log/zap"
)

var (
    scheme   = runtime.NewScheme()
    setupLog = ctrl.Log.WithName("setup")
)

func init() {
    utilruntime.Must(clientgoscheme.AddToScheme(scheme))
    // Add your custom types to scheme here
}

func main() {
    var metricsAddr string
    var enableLeaderElection bool

    flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "metrics endpoint")
    flag.BoolVar(&enableLeaderElection, "leader-elect", false, "enable leader election")
    flag.Parse()

    ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

    mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
        Scheme:             scheme,
        MetricsBindAddress: metricsAddr,
        Port:               9443,
        LeaderElection:     enableLeaderElection,
        LeaderElectionID:   "my-controller.example.com",
    })
    if err != nil {
        setupLog.Error(err, "unable to create manager")
        os.Exit(1)
    }

    // Setup controllers
    if err := (&PodReconciler{
        Client: mgr.GetClient(),
        Scheme: mgr.GetScheme(),
    }).SetupWithManager(mgr); err != nil {
        setupLog.Error(err, "unable to create controller")
        os.Exit(1)
    }

    setupLog.Info("starting manager")
    if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
        setupLog.Error(err, "problem running manager")
        os.Exit(1)
    }
}
```

### 3. Basic Reconciler

```go
package controllers

import (
    "context"

    corev1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/runtime"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/log"
)

type PodReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch;update;patch

func (r *PodReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    // Fetch the Pod
    var pod corev1.Pod
    if err := r.Get(ctx, req.NamespacedName, &pod); err != nil {
        // Pod not found - might have been deleted
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    logger.Info("Reconciling Pod", "name", pod.Name, "phase", pod.Status.Phase)

    // Your reconciliation logic here
    // ...

    // Return results:
    // - ctrl.Result{} - done, don't requeue
    // - ctrl.Result{Requeue: true} - requeue immediately
    // - ctrl.Result{RequeueAfter: time.Minute} - requeue after duration

    return ctrl.Result{}, nil
}

func (r *PodReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&corev1.Pod{}).
        Complete(r)
}
```

### 4. Reconciliation with Status Updates

```go
type DeploymentReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

func (r *DeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    // Fetch the Deployment
    var deployment appsv1.Deployment
    if err := r.Get(ctx, req.NamespacedName, &deployment); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // Check if deployment needs action
    if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
        logger.Info("Deployment not ready",
            "ready", deployment.Status.ReadyReplicas,
            "desired", *deployment.Spec.Replicas)

        // Requeue to check again
        return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
    }

    // Add an annotation to track reconciliation
    if deployment.Annotations == nil {
        deployment.Annotations = make(map[string]string)
    }
    deployment.Annotations["last-reconciled"] = time.Now().Format(time.RFC3339)

    if err := r.Update(ctx, &deployment); err != nil {
        logger.Error(err, "Failed to update deployment")
        return ctrl.Result{}, err
    }

    logger.Info("Deployment reconciled successfully")
    return ctrl.Result{}, nil
}
```

### 5. Watching Related Resources

```go
type DeploymentReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

func (r *DeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    var deployment appsv1.Deployment
    if err := r.Get(ctx, req.NamespacedName, &deployment); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // List pods owned by this deployment
    var podList corev1.PodList
    if err := r.List(ctx, &podList, client.InNamespace(req.Namespace),
        client.MatchingLabels(deployment.Spec.Selector.MatchLabels)); err != nil {
        return ctrl.Result{}, err
    }

    logger.Info("Found pods", "count", len(podList.Items))

    for _, pod := range podList.Items {
        logger.Info("Pod status", "name", pod.Name, "phase", pod.Status.Phase)
    }

    return ctrl.Result{}, nil
}

func (r *DeploymentReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&appsv1.Deployment{}).
        Owns(&corev1.Pod{}).  // Watch pods owned by deployment
        Complete(r)
}

// Watch with custom handler
func (r *DeploymentReconciler) SetupWithManagerAdvanced(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&appsv1.Deployment{}).
        Watches(
            &source.Kind{Type: &corev1.ConfigMap{}},
            handler.EnqueueRequestsFromMapFunc(r.findDeploymentsForConfigMap),
        ).
        Complete(r)
}

func (r *DeploymentReconciler) findDeploymentsForConfigMap(obj client.Object) []ctrl.Request {
    configMap := obj.(*corev1.ConfigMap)

    // Find deployments that reference this ConfigMap
    var deployments appsv1.DeploymentList
    r.List(context.Background(), &deployments,
        client.InNamespace(configMap.Namespace))

    var requests []ctrl.Request
    for _, dep := range deployments.Items {
        // Check if deployment uses this ConfigMap
        for _, volume := range dep.Spec.Template.Spec.Volumes {
            if volume.ConfigMap != nil && volume.ConfigMap.Name == configMap.Name {
                requests = append(requests, ctrl.Request{
                    NamespacedName: types.NamespacedName{
                        Name:      dep.Name,
                        Namespace: dep.Namespace,
                    },
                })
            }
        }
    }

    return requests
}
```

### 6. Predicates for Filtering

```go
import (
    "sigs.k8s.io/controller-runtime/pkg/event"
    "sigs.k8s.io/controller-runtime/pkg/predicate"
)

func (r *PodReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&corev1.Pod{}).
        WithEventFilter(predicate.Funcs{
            CreateFunc: func(e event.CreateEvent) bool {
                // Only reconcile pods with specific label
                return e.Object.GetLabels()["managed"] == "true"
            },
            UpdateFunc: func(e event.UpdateEvent) bool {
                // Only reconcile if generation changed (spec change)
                return e.ObjectOld.GetGeneration() != e.ObjectNew.GetGeneration()
            },
            DeleteFunc: func(e event.DeleteEvent) bool {
                // Don't reconcile deletes
                return false
            },
            GenericFunc: func(e event.GenericEvent) bool {
                return true
            },
        }).
        Complete(r)
}

// Common predicate patterns
func ignoreDeletionPredicate() predicate.Predicate {
    return predicate.Funcs{
        DeleteFunc: func(e event.DeleteEvent) bool {
            return false
        },
    }
}

func labelChangedPredicate() predicate.Predicate {
    return predicate.Funcs{
        UpdateFunc: func(e event.UpdateEvent) bool {
            return !reflect.DeepEqual(e.ObjectOld.GetLabels(), e.ObjectNew.GetLabels())
        },
    }
}
```

### 7. Finalizers

```go
const myFinalizerName = "example.com/finalizer"

func (r *ResourceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    var resource MyResource
    if err := r.Get(ctx, req.NamespacedName, &resource); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // Check if being deleted
    if !resource.ObjectMeta.DeletionTimestamp.IsZero() {
        // Object is being deleted
        if controllerutil.ContainsFinalizer(&resource, myFinalizerName) {
            // Run finalization logic
            if err := r.finalizeResource(ctx, &resource); err != nil {
                return ctrl.Result{}, err
            }

            // Remove finalizer
            controllerutil.RemoveFinalizer(&resource, myFinalizerName)
            if err := r.Update(ctx, &resource); err != nil {
                return ctrl.Result{}, err
            }
        }
        return ctrl.Result{}, nil
    }

    // Add finalizer if not present
    if !controllerutil.ContainsFinalizer(&resource, myFinalizerName) {
        controllerutil.AddFinalizer(&resource, myFinalizerName)
        if err := r.Update(ctx, &resource); err != nil {
            return ctrl.Result{}, err
        }
    }

    // Normal reconciliation logic
    logger.Info("Reconciling resource")

    return ctrl.Result{}, nil
}

func (r *ResourceReconciler) finalizeResource(ctx context.Context, resource *MyResource) error {
    // Cleanup external resources
    // - Delete cloud resources
    // - Remove DNS entries
    // - Clean up storage
    return nil
}
```

### 8. Owner References

```go
func (r *AppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    var app MyApp
    if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // Create or update deployment
    deployment := &appsv1.Deployment{
        ObjectMeta: metav1.ObjectMeta{
            Name:      app.Name + "-deployment",
            Namespace: app.Namespace,
        },
    }

    result, err := ctrl.CreateOrUpdate(ctx, r.Client, deployment, func() error {
        // Set desired state
        deployment.Spec = appsv1.DeploymentSpec{
            Replicas: &app.Spec.Replicas,
            Selector: &metav1.LabelSelector{
                MatchLabels: map[string]string{"app": app.Name},
            },
            Template: corev1.PodTemplateSpec{
                ObjectMeta: metav1.ObjectMeta{
                    Labels: map[string]string{"app": app.Name},
                },
                Spec: corev1.PodSpec{
                    Containers: []corev1.Container{
                        {
                            Name:  "main",
                            Image: app.Spec.Image,
                        },
                    },
                },
            },
        }

        // Set owner reference - deployment will be deleted when app is deleted
        return ctrl.SetControllerReference(&app, deployment, r.Scheme)
    })

    if err != nil {
        return ctrl.Result{}, err
    }

    logger.Info("Deployment reconciled", "result", result)
    return ctrl.Result{}, nil
}
```

### 9. Status Subresource

```go
// Update status separately (doesn't trigger reconcile)
func (r *AppReconciler) updateStatus(ctx context.Context, app *MyApp) error {
    app.Status.Ready = true
    app.Status.Replicas = app.Spec.Replicas
    app.Status.LastUpdated = metav1.Now()

    return r.Status().Update(ctx, app)
}

func (r *AppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    var app MyApp
    if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // Do reconciliation...

    // Update status at the end
    app.Status.Phase = "Ready"
    app.Status.Conditions = append(app.Status.Conditions, metav1.Condition{
        Type:               "Available",
        Status:             metav1.ConditionTrue,
        LastTransitionTime: metav1.Now(),
        Reason:             "DeploymentReady",
        Message:            "Deployment is available",
    })

    if err := r.Status().Update(ctx, &app); err != nil {
        return ctrl.Result{}, err
    }

    return ctrl.Result{}, nil
}
```

---

## Hands-on Exercises

### Exercise 1: Pod Label Controller
Build a controller that:
1. Watches all pods
2. Adds a timestamp label when pod starts
3. Removes pods older than 1 hour (in test namespace)

### Exercise 2: ConfigMap Sync Controller
Create a controller that:
1. Watches a "master" ConfigMap
2. Syncs it to all namespaces
3. Handles updates and deletes

### Exercise 3: Resource Quota Controller
Build a controller that:
1. Watches namespaces
2. Creates default ResourceQuota
3. Updates based on namespace labels

### Exercise 4: Deployment Scaler
Create a controller that:
1. Watches deployments with specific annotation
2. Scales based on time of day
3. Logs all scaling events

### Exercise 5: Secret Rotator
Build a controller that:
1. Watches secrets with rotation annotation
2. Generates new secrets periodically
3. Updates dependent deployments

---

## Mini-Projects

### Project 1: Namespace Provisioner
Build a namespace provisioning controller.

**Requirements:**
- Watch namespace creation
- Create default resources (NetworkPolicy, LimitRange)
- Apply RBAC from templates
- Set default annotations

### Project 2: Pod Restarter
Create a pod restart controller.

**Requirements:**
- Watch for specific annotation
- Restart pods on schedule
- Track restart history
- Respect PodDisruptionBudget

### Project 3: Config Watcher
Build a config reload controller.

**Requirements:**
- Watch ConfigMaps
- Trigger deployment rollouts
- Support annotation-based opt-in
- Rate limit restarts

### Project 4: Cleanup Controller
Create a resource cleanup controller.

**Requirements:**
- Find orphaned resources
- Configurable retention
- Dry-run mode
- Detailed logging

---

## Resources

### Official Documentation
- [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime)
- [Kubebuilder Book](https://book.kubebuilder.io/)
- [Controller Best Practices](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-api-machinery/controllers.md)

### Examples
- [sample-controller](https://github.com/kubernetes/sample-controller)
- [kubebuilder samples](https://github.com/kubernetes-sigs/kubebuilder/tree/master/docs/book/src/cronjob-tutorial)

### Videos
- [Writing Controllers - KubeCon](https://www.youtube.com/watch?v=AUNPLQVxvmw)

---

## Checklist

### Basics
- [ ] Set up controller-runtime
- [ ] Create manager
- [ ] Implement Reconcile method
- [ ] Register with manager

### Reconciliation
- [ ] Handle not found
- [ ] Requeue on error
- [ ] Requeue after duration
- [ ] Idempotent logic

### Watching
- [ ] Watch primary resource
- [ ] Watch owned resources
- [ ] Custom watch handlers
- [ ] Use predicates

### Ownership
- [ ] Set owner references
- [ ] Use CreateOrUpdate
- [ ] Handle cascading deletes

### Finalizers
- [ ] Add finalizers
- [ ] Implement cleanup
- [ ] Remove finalizers

### Status
- [ ] Update status subresource
- [ ] Use conditions
- [ ] Track observed generation

### Testing
- [ ] Unit test reconciler
- [ ] Integration tests
- [ ] Use envtest

---

## Next Steps

Once you've completed this module, move on to:

**[12-kubernetes-operators](../12-kubernetes-operators/)** - Building full operators with CRDs using Operator SDK.
