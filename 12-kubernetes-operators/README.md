# Module 12: Kubernetes Operators

## Overview

Operators extend Kubernetes to manage complex applications. This module covers building operators with the Operator SDK, defining Custom Resource Definitions (CRDs), and implementing the full operator pattern. You'll learn to encode operational knowledge into code.

**Why this matters for Infrastructure Engineering:**
- Operators automate Day-2 operations
- CRDs extend Kubernetes API
- Standard pattern for complex workloads
- Used by databases, monitoring, service meshes

---

## Prerequisites

- Completed [11-kubernetes-controllers](../11-kubernetes-controllers/)
- Understanding of reconciliation pattern
- Familiarity with Kubernetes API concepts

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Define Custom Resource Definitions
- [ ] Generate CRD code with kubebuilder
- [ ] Build operators with Operator SDK
- [ ] Implement webhooks for validation
- [ ] Handle upgrades and migrations
- [ ] Package and deploy operators

---

## Key Concepts

### 1. CRD Basics

```yaml
# Example CRD definition
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.mycompany.com
spec:
  group: mycompany.com
  versions:
    - name: v1alpha1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                replicas:
                  type: integer
                  minimum: 1
                  maximum: 10
                image:
                  type: string
              required:
                - image
            status:
              type: object
              properties:
                ready:
                  type: boolean
                phase:
                  type: string
      subresources:
        status: {}
      additionalPrinterColumns:
        - name: Replicas
          type: integer
          jsonPath: .spec.replicas
        - name: Ready
          type: boolean
          jsonPath: .status.ready
  scope: Namespaced
  names:
    plural: applications
    singular: application
    kind: Application
    shortNames:
      - app
```

### 2. Setting Up with Kubebuilder

```bash
# Install kubebuilder
curl -L -o kubebuilder https://go.kubebuilder.io/dl/latest/$(go env GOOS)/$(go env GOARCH)
chmod +x kubebuilder && mv kubebuilder /usr/local/bin/

# Initialize project
mkdir myoperator && cd myoperator
kubebuilder init --domain mycompany.com --repo github.com/mycompany/myoperator

# Create API (CRD + Controller)
kubebuilder create api --group apps --version v1alpha1 --kind Application

# Generate manifests
make manifests

# Install CRDs
make install

# Run locally
make run
```

### 3. Defining API Types

```go
// api/v1alpha1/application_types.go
package v1alpha1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ApplicationSpec defines the desired state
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

    // +optional
    Env []EnvVar `json:"env,omitempty"`

    // +optional
    Resources *ResourceRequirements `json:"resources,omitempty"`
}

type EnvVar struct {
    Name  string `json:"name"`
    Value string `json:"value,omitempty"`

    // +optional
    ValueFrom *EnvVarSource `json:"valueFrom,omitempty"`
}

type EnvVarSource struct {
    // +optional
    SecretKeyRef *SecretKeySelector `json:"secretKeyRef,omitempty"`
    // +optional
    ConfigMapKeyRef *ConfigMapKeySelector `json:"configMapKeyRef,omitempty"`
}

type SecretKeySelector struct {
    Name string `json:"name"`
    Key  string `json:"key"`
}

type ConfigMapKeySelector struct {
    Name string `json:"name"`
    Key  string `json:"key"`
}

type ResourceRequirements struct {
    // +optional
    Limits ResourceList `json:"limits,omitempty"`
    // +optional
    Requests ResourceList `json:"requests,omitempty"`
}

type ResourceList struct {
    CPU    string `json:"cpu,omitempty"`
    Memory string `json:"memory,omitempty"`
}

// ApplicationStatus defines the observed state
type ApplicationStatus struct {
    // +optional
    Phase string `json:"phase,omitempty"`

    // +optional
    Ready bool `json:"ready,omitempty"`

    // +optional
    AvailableReplicas int32 `json:"availableReplicas,omitempty"`

    // +optional
    Conditions []metav1.Condition `json:"conditions,omitempty"`

    // +optional
    ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Image",type=string,JSONPath=`.spec.image`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Application is the Schema for the applications API
type Application struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   ApplicationSpec   `json:"spec,omitempty"`
    Status ApplicationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ApplicationList contains a list of Application
type ApplicationList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitempty"`
    Items           []Application `json:"items"`
}

func init() {
    SchemeBuilder.Register(&Application{}, &ApplicationList{})
}
```

### 4. Operator Reconciler

```go
// controllers/application_controller.go
package controllers

import (
    "context"
    "fmt"

    appsv1 "k8s.io/api/apps/v1"
    corev1 "k8s.io/api/core/v1"
    "k8s.io/apimachinery/pkg/api/errors"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/runtime"
    "k8s.io/apimachinery/pkg/types"
    ctrl "sigs.k8s.io/controller-runtime"
    "sigs.k8s.io/controller-runtime/pkg/client"
    "sigs.k8s.io/controller-runtime/pkg/log"

    appsv1alpha1 "github.com/mycompany/myoperator/api/v1alpha1"
)

type ApplicationReconciler struct {
    client.Client
    Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.mycompany.com,resources=applications,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.mycompany.com,resources=applications/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.mycompany.com,resources=applications/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete

func (r *ApplicationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    logger := log.FromContext(ctx)

    // Fetch the Application
    var app appsv1alpha1.Application
    if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    logger.Info("Reconciling Application", "name", app.Name)

    // Reconcile Deployment
    deployment, err := r.reconcileDeployment(ctx, &app)
    if err != nil {
        return ctrl.Result{}, err
    }

    // Reconcile Service
    if err := r.reconcileService(ctx, &app); err != nil {
        return ctrl.Result{}, err
    }

    // Update status
    app.Status.AvailableReplicas = deployment.Status.AvailableReplicas
    app.Status.Ready = deployment.Status.ReadyReplicas == *deployment.Spec.Replicas
    app.Status.ObservedGeneration = app.Generation

    if app.Status.Ready {
        app.Status.Phase = "Running"
    } else {
        app.Status.Phase = "Progressing"
    }

    if err := r.Status().Update(ctx, &app); err != nil {
        return ctrl.Result{}, err
    }

    return ctrl.Result{}, nil
}

func (r *ApplicationReconciler) reconcileDeployment(ctx context.Context, app *appsv1alpha1.Application) (*appsv1.Deployment, error) {
    deployment := &appsv1.Deployment{
        ObjectMeta: metav1.ObjectMeta{
            Name:      app.Name,
            Namespace: app.Namespace,
        },
    }

    result, err := ctrl.CreateOrUpdate(ctx, r.Client, deployment, func() error {
        labels := map[string]string{
            "app.kubernetes.io/name":       app.Name,
            "app.kubernetes.io/managed-by": "application-operator",
        }

        deployment.Spec = appsv1.DeploymentSpec{
            Replicas: &app.Spec.Replicas,
            Selector: &metav1.LabelSelector{
                MatchLabels: labels,
            },
            Template: corev1.PodTemplateSpec{
                ObjectMeta: metav1.ObjectMeta{
                    Labels: labels,
                },
                Spec: corev1.PodSpec{
                    Containers: []corev1.Container{
                        {
                            Name:  "app",
                            Image: app.Spec.Image,
                            Ports: []corev1.ContainerPort{
                                {ContainerPort: 8080},
                            },
                            Env: r.buildEnvVars(app),
                        },
                    },
                },
            },
        }

        return ctrl.SetControllerReference(app, deployment, r.Scheme)
    })

    if err != nil {
        return nil, err
    }

    log.FromContext(ctx).Info("Deployment reconciled", "result", result)
    return deployment, nil
}

func (r *ApplicationReconciler) reconcileService(ctx context.Context, app *appsv1alpha1.Application) error {
    service := &corev1.Service{
        ObjectMeta: metav1.ObjectMeta{
            Name:      app.Name,
            Namespace: app.Namespace,
        },
    }

    _, err := ctrl.CreateOrUpdate(ctx, r.Client, service, func() error {
        service.Spec = corev1.ServiceSpec{
            Selector: map[string]string{
                "app.kubernetes.io/name": app.Name,
            },
            Ports: []corev1.ServicePort{
                {
                    Port:       80,
                    TargetPort: intstr.FromInt(8080),
                },
            },
            Type: corev1.ServiceType(app.Spec.ServiceType),
        }

        return ctrl.SetControllerReference(app, service, r.Scheme)
    })

    return err
}

func (r *ApplicationReconciler) buildEnvVars(app *appsv1alpha1.Application) []corev1.EnvVar {
    var envVars []corev1.EnvVar
    for _, e := range app.Spec.Env {
        envVar := corev1.EnvVar{Name: e.Name}
        if e.Value != "" {
            envVar.Value = e.Value
        } else if e.ValueFrom != nil {
            envVar.ValueFrom = &corev1.EnvVarSource{}
            if e.ValueFrom.SecretKeyRef != nil {
                envVar.ValueFrom.SecretKeyRef = &corev1.SecretKeySelector{
                    LocalObjectReference: corev1.LocalObjectReference{
                        Name: e.ValueFrom.SecretKeyRef.Name,
                    },
                    Key: e.ValueFrom.SecretKeyRef.Key,
                }
            }
        }
        envVars = append(envVars, envVar)
    }
    return envVars
}

func (r *ApplicationReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&appsv1alpha1.Application{}).
        Owns(&appsv1.Deployment{}).
        Owns(&corev1.Service{}).
        Complete(r)
}
```

### 5. Validating Webhooks

```go
// api/v1alpha1/application_webhook.go
package v1alpha1

import (
    "k8s.io/apimachinery/pkg/runtime"
    ctrl "sigs.k8s.io/controller-runtime"
    logf "sigs.k8s.io/controller-runtime/pkg/log"
    "sigs.k8s.io/controller-runtime/pkg/webhook"
)

var applicationlog = logf.Log.WithName("application-resource")

func (r *Application) SetupWebhookWithManager(mgr ctrl.Manager) error {
    return ctrl.NewWebhookManagedBy(mgr).
        For(r).
        Complete()
}

// +kubebuilder:webhook:path=/mutate-apps-mycompany-com-v1alpha1-application,mutating=true,failurePolicy=fail,sideEffects=None,groups=apps.mycompany.com,resources=applications,verbs=create;update,versions=v1alpha1,name=mapplication.kb.io,admissionReviewVersions=v1

var _ webhook.Defaulter = &Application{}

// Default implements webhook.Defaulter
func (r *Application) Default() {
    applicationlog.Info("default", "name", r.Name)

    // Set defaults
    if r.Spec.Replicas == 0 {
        r.Spec.Replicas = 1
    }
    if r.Spec.ServiceType == "" {
        r.Spec.ServiceType = "ClusterIP"
    }

    // Add default labels
    if r.Labels == nil {
        r.Labels = make(map[string]string)
    }
    r.Labels["app.kubernetes.io/managed-by"] = "application-operator"
}

// +kubebuilder:webhook:path=/validate-apps-mycompany-com-v1alpha1-application,mutating=false,failurePolicy=fail,sideEffects=None,groups=apps.mycompany.com,resources=applications,verbs=create;update;delete,versions=v1alpha1,name=vapplication.kb.io,admissionReviewVersions=v1

var _ webhook.Validator = &Application{}

// ValidateCreate implements webhook.Validator
func (r *Application) ValidateCreate() error {
    applicationlog.Info("validate create", "name", r.Name)
    return r.validateApplication()
}

// ValidateUpdate implements webhook.Validator
func (r *Application) ValidateUpdate(old runtime.Object) error {
    applicationlog.Info("validate update", "name", r.Name)

    oldApp := old.(*Application)

    // Prevent image change if not allowed
    if oldApp.Spec.Image != r.Spec.Image {
        // Add validation logic
    }

    return r.validateApplication()
}

// ValidateDelete implements webhook.Validator
func (r *Application) ValidateDelete() error {
    applicationlog.Info("validate delete", "name", r.Name)
    return nil
}

func (r *Application) validateApplication() error {
    var allErrs field.ErrorList

    // Validate image format
    if !strings.Contains(r.Spec.Image, ":") {
        allErrs = append(allErrs, field.Invalid(
            field.NewPath("spec").Child("image"),
            r.Spec.Image,
            "image must include a tag",
        ))
    }

    // Validate replicas
    if r.Spec.Replicas < 1 || r.Spec.Replicas > 10 {
        allErrs = append(allErrs, field.Invalid(
            field.NewPath("spec").Child("replicas"),
            r.Spec.Replicas,
            "replicas must be between 1 and 10",
        ))
    }

    if len(allErrs) == 0 {
        return nil
    }

    return apierrors.NewInvalid(
        schema.GroupKind{Group: "apps.mycompany.com", Kind: "Application"},
        r.Name, allErrs,
    )
}
```

### 6. API Versioning

```go
// api/v1alpha1/application_conversion.go
package v1alpha1

// Hub marks this version as the storage version
func (*Application) Hub() {}
```

```go
// api/v1beta1/application_types.go
package v1beta1

// v1beta1 has different structure

type ApplicationSpec struct {
    Image    string `json:"image"`
    Replicas int32  `json:"replicas,omitempty"`

    // New field in v1beta1
    Port int32 `json:"port,omitempty"`
}
```

```go
// api/v1beta1/application_conversion.go
package v1beta1

import (
    "sigs.k8s.io/controller-runtime/pkg/conversion"
    v1alpha1 "github.com/mycompany/myoperator/api/v1alpha1"
)

// ConvertTo converts this v1beta1 to the Hub version (v1alpha1)
func (src *Application) ConvertTo(dstRaw conversion.Hub) error {
    dst := dstRaw.(*v1alpha1.Application)

    dst.ObjectMeta = src.ObjectMeta
    dst.Spec.Image = src.Spec.Image
    dst.Spec.Replicas = src.Spec.Replicas
    // Handle new fields...

    return nil
}

// ConvertFrom converts from the Hub version (v1alpha1) to this version
func (dst *Application) ConvertFrom(srcRaw conversion.Hub) error {
    src := srcRaw.(*v1alpha1.Application)

    dst.ObjectMeta = src.ObjectMeta
    dst.Spec.Image = src.Spec.Image
    dst.Spec.Replicas = src.Spec.Replicas
    dst.Spec.Port = 8080 // Default for new field

    return nil
}
```

### 7. Testing Operators

```go
// controllers/application_controller_test.go
package controllers

import (
    "context"
    "time"

    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
    appsv1 "k8s.io/api/apps/v1"
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/apimachinery/pkg/types"

    appsv1alpha1 "github.com/mycompany/myoperator/api/v1alpha1"
)

var _ = Describe("Application Controller", func() {
    const (
        AppName      = "test-app"
        AppNamespace = "default"
        AppImage     = "nginx:1.21"
        timeout      = time.Second * 10
        interval     = time.Millisecond * 250
    )

    Context("When creating an Application", func() {
        It("Should create a Deployment", func() {
            ctx := context.Background()

            // Create Application
            app := &appsv1alpha1.Application{
                ObjectMeta: metav1.ObjectMeta{
                    Name:      AppName,
                    Namespace: AppNamespace,
                },
                Spec: appsv1alpha1.ApplicationSpec{
                    Image:    AppImage,
                    Replicas: 2,
                },
            }
            Expect(k8sClient.Create(ctx, app)).Should(Succeed())

            // Verify Deployment is created
            deploymentKey := types.NamespacedName{Name: AppName, Namespace: AppNamespace}
            createdDeployment := &appsv1.Deployment{}

            Eventually(func() bool {
                err := k8sClient.Get(ctx, deploymentKey, createdDeployment)
                return err == nil
            }, timeout, interval).Should(BeTrue())

            Expect(*createdDeployment.Spec.Replicas).Should(Equal(int32(2)))
            Expect(createdDeployment.Spec.Template.Spec.Containers[0].Image).Should(Equal(AppImage))
        })

        It("Should create a Service", func() {
            ctx := context.Background()

            serviceKey := types.NamespacedName{Name: AppName, Namespace: AppNamespace}
            createdService := &corev1.Service{}

            Eventually(func() bool {
                err := k8sClient.Get(ctx, serviceKey, createdService)
                return err == nil
            }, timeout, interval).Should(BeTrue())

            Expect(createdService.Spec.Type).Should(Equal(corev1.ServiceTypeClusterIP))
        })
    })

    Context("When updating an Application", func() {
        It("Should update the Deployment replicas", func() {
            ctx := context.Background()

            // Get Application
            appKey := types.NamespacedName{Name: AppName, Namespace: AppNamespace}
            app := &appsv1alpha1.Application{}
            Expect(k8sClient.Get(ctx, appKey, app)).Should(Succeed())

            // Update replicas
            app.Spec.Replicas = 3
            Expect(k8sClient.Update(ctx, app)).Should(Succeed())

            // Verify Deployment is updated
            deployment := &appsv1.Deployment{}
            Eventually(func() int32 {
                k8sClient.Get(ctx, appKey, deployment)
                return *deployment.Spec.Replicas
            }, timeout, interval).Should(Equal(int32(3)))
        })
    })

    Context("When deleting an Application", func() {
        It("Should delete owned resources", func() {
            ctx := context.Background()

            // Delete Application
            app := &appsv1alpha1.Application{}
            appKey := types.NamespacedName{Name: AppName, Namespace: AppNamespace}
            Expect(k8sClient.Get(ctx, appKey, app)).Should(Succeed())
            Expect(k8sClient.Delete(ctx, app)).Should(Succeed())

            // Verify Deployment is deleted
            deployment := &appsv1.Deployment{}
            Eventually(func() bool {
                err := k8sClient.Get(ctx, appKey, deployment)
                return errors.IsNotFound(err)
            }, timeout, interval).Should(BeTrue())
        })
    })
})
```

### 8. Packaging and Distribution

```bash
# Build and push operator image
make docker-build docker-push IMG=myregistry/myoperator:v1.0.0

# Generate bundle for OLM
make bundle IMG=myregistry/myoperator:v1.0.0

# Build bundle image
make bundle-build bundle-push BUNDLE_IMG=myregistry/myoperator-bundle:v1.0.0

# Generate Helm chart (optional)
kubebuilder edit --plugins=helm/v1-alpha

# Deploy with kustomize
make deploy IMG=myregistry/myoperator:v1.0.0
```

```yaml
# config/manager/manager.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: controller-manager
  namespace: system
spec:
  selector:
    matchLabels:
      control-plane: controller-manager
  replicas: 1
  template:
    spec:
      containers:
      - name: manager
        image: controller:latest
        args:
        - --leader-elect
        resources:
          limits:
            cpu: 200m
            memory: 100Mi
          requests:
            cpu: 100m
            memory: 20Mi
```

---

## Hands-on Exercises

### Exercise 1: Simple Database Operator
Create an operator for a simple database:
1. Define Database CRD
2. Create StatefulSet
3. Create headless Service
4. Manage credentials Secret

### Exercise 2: Webhook Implementation
Add webhooks to your operator:
1. Default values
2. Validate configuration
3. Prevent dangerous operations

### Exercise 3: Multi-Version API
Implement API versioning:
1. Create v1alpha1 and v1beta1
2. Add conversion webhooks
3. Migrate existing resources

### Exercise 4: Operator Testing
Write comprehensive tests:
1. Unit tests for reconciler
2. Integration tests with envtest
3. E2E tests with real cluster

### Exercise 5: Operator Packaging
Package your operator:
1. Build container image
2. Create OLM bundle
3. Deploy to cluster

---

## Mini-Projects

### Project 1: Cache Operator
Build a Redis/Memcached operator.

**Requirements:**
- Multiple instances
- Replication setup
- Automatic failover
- Metrics export
- Backup/restore

### Project 2: Certificate Operator
Create a certificate management operator.

**Requirements:**
- Certificate requests
- Auto-renewal
- Multiple issuers
- Secret management
- Webhook for injection

### Project 3: Tenant Operator
Build a multi-tenant namespace operator.

**Requirements:**
- Tenant CRD
- Namespace creation
- Resource quotas
- Network policies
- RBAC setup

### Project 4: Scheduled Job Operator
Create an enhanced CronJob operator.

**Requirements:**
- Complex schedules
- Job dependencies
- Retry policies
- Notifications
- History management

---

## Resources

### Official Documentation
- [Operator SDK](https://sdk.operatorframework.io/)
- [Kubebuilder Book](https://book.kubebuilder.io/)
- [OLM](https://olm.operatorframework.io/)

### Examples
- [prometheus-operator](https://github.com/prometheus-operator/prometheus-operator)
- [cert-manager](https://github.com/cert-manager/cert-manager)
- [strimzi-kafka-operator](https://github.com/strimzi/strimzi-kafka-operator)

### Videos
- [Writing a Kubernetes Operator - KubeCon](https://www.youtube.com/watch?v=89PdRvRUcPU)

---

## Checklist

### CRD Design
- [ ] Define spec fields
- [ ] Define status fields
- [ ] Add validation markers
- [ ] Add printer columns
- [ ] Document API

### Controller
- [ ] Implement Reconcile
- [ ] Handle all resources
- [ ] Update status
- [ ] Set owner references
- [ ] Use finalizers

### Webhooks
- [ ] Defaulting webhook
- [ ] Validating webhook
- [ ] Test webhooks
- [ ] Configure certificates

### Testing
- [ ] Unit tests
- [ ] Integration tests
- [ ] E2E tests
- [ ] Webhook tests

### Packaging
- [ ] Build image
- [ ] Create manifests
- [ ] OLM bundle
- [ ] Documentation

---

## Next Steps

Congratulations on completing Part 3: Containers & Orchestration! Move on to:

**[13-prometheus-observability](../13-prometheus-observability/)** - Metrics, monitoring, and observability.
