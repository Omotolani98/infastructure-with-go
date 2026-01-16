# Module 10: Kubernetes Basics

## Overview

This module introduces Kubernetes programming with Go. You'll learn the Kubernetes architecture, how to interact with the API using client-go, and understand the resource model. This foundation is essential for building controllers and operators.

**Why this matters for Infrastructure Engineering:**
- Kubernetes is the standard for container orchestration
- Most cloud-native tools integrate with Kubernetes
- Understanding the API enables powerful automation
- Foundation for building controllers and operators

---

## Prerequisites

- Completed modules 01-09
- Kubernetes cluster access (minikube, kind, or cloud)
- kubectl installed and configured
- Basic Kubernetes concepts (pods, deployments, services)

---

## Learning Objectives

By the end of this module, you will be able to:

- [ ] Understand Kubernetes architecture
- [ ] Use client-go to interact with the API
- [ ] Perform CRUD operations on resources
- [ ] Use informers for efficient watching
- [ ] Work with dynamic clients
- [ ] Handle authentication and contexts

---

## Key Concepts

### 1. Kubernetes Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Control Plane                            │
├─────────────────┬─────────────────┬─────────────────┬──────────┤
│  API Server     │  etcd           │  Controller     │ Scheduler│
│                 │                 │  Manager        │          │
│  - REST API     │  - State store  │  - Controllers  │  - Pod   │
│  - Auth         │  - Consistent   │  - Reconcile    │  placement│
│  - Admission    │  - Distributed  │    loops        │          │
└────────┬────────┴─────────────────┴─────────────────┴──────────┘
         │
         │ API
         ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Worker Nodes                            │
├─────────────────────────┬───────────────────────────────────────┤
│  kubelet                │  Container Runtime                    │
│  - Pod lifecycle        │  - containerd/docker                  │
│  - Health checks        │  - Run containers                     │
├─────────────────────────┼───────────────────────────────────────┤
│  kube-proxy             │  Pods                                 │
│  - Network rules        │  - Your applications                  │
│  - Service routing      │  - Sidecar containers                 │
└─────────────────────────┴───────────────────────────────────────┘
```

### 2. Setting Up client-go

```go
import (
    "context"
    "flag"
    "path/filepath"

    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/rest"
    "k8s.io/client-go/tools/clientcmd"
    "k8s.io/client-go/util/homedir"
)

// In-cluster configuration (for pods running in Kubernetes)
func getInClusterClient() (*kubernetes.Clientset, error) {
    config, err := rest.InClusterConfig()
    if err != nil {
        return nil, err
    }
    return kubernetes.NewForConfig(config)
}

// Out-of-cluster configuration (for local development)
func getLocalClient() (*kubernetes.Clientset, error) {
    var kubeconfig string
    if home := homedir.HomeDir(); home != "" {
        kubeconfig = filepath.Join(home, ".kube", "config")
    }

    config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
    if err != nil {
        return nil, err
    }

    return kubernetes.NewForConfig(config)
}

// Combined approach
func getClient() (*kubernetes.Clientset, error) {
    // Try in-cluster first
    config, err := rest.InClusterConfig()
    if err != nil {
        // Fall back to kubeconfig
        kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
        config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
        if err != nil {
            return nil, err
        }
    }

    return kubernetes.NewForConfig(config)
}

// With specific context
func getClientWithContext(contextName string) (*kubernetes.Clientset, error) {
    kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")

    config, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
        &clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfig},
        &clientcmd.ConfigOverrides{CurrentContext: contextName},
    ).ClientConfig()

    if err != nil {
        return nil, err
    }

    return kubernetes.NewForConfig(config)
}
```

### 3. Working with Pods

```go
import (
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// List pods
func listPods(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*corev1.PodList, error) {
    return clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
}

// List with label selector
func listPodsByLabel(ctx context.Context, clientset *kubernetes.Clientset, namespace, labelSelector string) (*corev1.PodList, error) {
    return clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
        LabelSelector: labelSelector, // e.g., "app=nginx"
    })
}

// Get single pod
func getPod(ctx context.Context, clientset *kubernetes.Clientset, namespace, name string) (*corev1.Pod, error) {
    return clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
}

// Create pod
func createPod(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*corev1.Pod, error) {
    pod := &corev1.Pod{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "nginx-pod",
            Namespace: namespace,
            Labels: map[string]string{
                "app": "nginx",
            },
        },
        Spec: corev1.PodSpec{
            Containers: []corev1.Container{
                {
                    Name:  "nginx",
                    Image: "nginx:latest",
                    Ports: []corev1.ContainerPort{
                        {ContainerPort: 80},
                    },
                },
            },
        },
    }

    return clientset.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
}

// Update pod
func updatePodLabels(ctx context.Context, clientset *kubernetes.Clientset, namespace, name string, labels map[string]string) (*corev1.Pod, error) {
    pod, err := clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
    if err != nil {
        return nil, err
    }

    pod.Labels = labels
    return clientset.CoreV1().Pods(namespace).Update(ctx, pod, metav1.UpdateOptions{})
}

// Delete pod
func deletePod(ctx context.Context, clientset *kubernetes.Clientset, namespace, name string) error {
    return clientset.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

// Watch pods
func watchPods(ctx context.Context, clientset *kubernetes.Clientset, namespace string) error {
    watcher, err := clientset.CoreV1().Pods(namespace).Watch(ctx, metav1.ListOptions{})
    if err != nil {
        return err
    }
    defer watcher.Stop()

    for event := range watcher.ResultChan() {
        pod := event.Object.(*corev1.Pod)
        fmt.Printf("Event: %s Pod: %s Status: %s\n",
            event.Type, pod.Name, pod.Status.Phase)
    }

    return nil
}
```

### 4. Working with Deployments

```go
import (
    appsv1 "k8s.io/api/apps/v1"
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Create deployment
func createDeployment(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*appsv1.Deployment, error) {
    replicas := int32(3)

    deployment := &appsv1.Deployment{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "nginx-deployment",
            Namespace: namespace,
        },
        Spec: appsv1.DeploymentSpec{
            Replicas: &replicas,
            Selector: &metav1.LabelSelector{
                MatchLabels: map[string]string{
                    "app": "nginx",
                },
            },
            Template: corev1.PodTemplateSpec{
                ObjectMeta: metav1.ObjectMeta{
                    Labels: map[string]string{
                        "app": "nginx",
                    },
                },
                Spec: corev1.PodSpec{
                    Containers: []corev1.Container{
                        {
                            Name:  "nginx",
                            Image: "nginx:1.21",
                            Ports: []corev1.ContainerPort{
                                {ContainerPort: 80},
                            },
                            Resources: corev1.ResourceRequirements{
                                Requests: corev1.ResourceList{
                                    corev1.ResourceCPU:    resource.MustParse("100m"),
                                    corev1.ResourceMemory: resource.MustParse("128Mi"),
                                },
                                Limits: corev1.ResourceList{
                                    corev1.ResourceCPU:    resource.MustParse("200m"),
                                    corev1.ResourceMemory: resource.MustParse("256Mi"),
                                },
                            },
                        },
                    },
                },
            },
        },
    }

    return clientset.AppsV1().Deployments(namespace).Create(ctx, deployment, metav1.CreateOptions{})
}

// Scale deployment
func scaleDeployment(ctx context.Context, clientset *kubernetes.Clientset, namespace, name string, replicas int32) (*appsv1.Deployment, error) {
    deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
    if err != nil {
        return nil, err
    }

    deployment.Spec.Replicas = &replicas
    return clientset.AppsV1().Deployments(namespace).Update(ctx, deployment, metav1.UpdateOptions{})
}

// Update deployment image
func updateDeploymentImage(ctx context.Context, clientset *kubernetes.Clientset, namespace, name, containerName, image string) (*appsv1.Deployment, error) {
    deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
    if err != nil {
        return nil, err
    }

    for i := range deployment.Spec.Template.Spec.Containers {
        if deployment.Spec.Template.Spec.Containers[i].Name == containerName {
            deployment.Spec.Template.Spec.Containers[i].Image = image
            break
        }
    }

    return clientset.AppsV1().Deployments(namespace).Update(ctx, deployment, metav1.UpdateOptions{})
}

// Get deployment status
func getDeploymentStatus(ctx context.Context, clientset *kubernetes.Clientset, namespace, name string) error {
    deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
    if err != nil {
        return err
    }

    fmt.Printf("Deployment: %s\n", deployment.Name)
    fmt.Printf("Replicas: %d/%d\n", deployment.Status.ReadyReplicas, *deployment.Spec.Replicas)
    fmt.Printf("Available: %d\n", deployment.Status.AvailableReplicas)
    fmt.Printf("Updated: %d\n", deployment.Status.UpdatedReplicas)

    for _, condition := range deployment.Status.Conditions {
        fmt.Printf("Condition: %s = %s\n", condition.Type, condition.Status)
    }

    return nil
}
```

### 5. Services and ConfigMaps

```go
// Create service
func createService(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*corev1.Service, error) {
    service := &corev1.Service{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "nginx-service",
            Namespace: namespace,
        },
        Spec: corev1.ServiceSpec{
            Selector: map[string]string{
                "app": "nginx",
            },
            Ports: []corev1.ServicePort{
                {
                    Port:       80,
                    TargetPort: intstr.FromInt(80),
                },
            },
            Type: corev1.ServiceTypeClusterIP,
        },
    }

    return clientset.CoreV1().Services(namespace).Create(ctx, service, metav1.CreateOptions{})
}

// Create ConfigMap
func createConfigMap(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*corev1.ConfigMap, error) {
    configMap := &corev1.ConfigMap{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "app-config",
            Namespace: namespace,
        },
        Data: map[string]string{
            "config.yaml": `
database:
  host: localhost
  port: 5432
logging:
  level: info
`,
        },
    }

    return clientset.CoreV1().ConfigMaps(namespace).Create(ctx, configMap, metav1.CreateOptions{})
}

// Create Secret
func createSecret(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*corev1.Secret, error) {
    secret := &corev1.Secret{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "app-secret",
            Namespace: namespace,
        },
        Type: corev1.SecretTypeOpaque,
        StringData: map[string]string{
            "username": "admin",
            "password": "secretpassword",
        },
    }

    return clientset.CoreV1().Secrets(namespace).Create(ctx, secret, metav1.CreateOptions{})
}
```

### 6. Informers

```go
import (
    "k8s.io/client-go/informers"
    "k8s.io/client-go/tools/cache"
)

func useInformers(clientset *kubernetes.Clientset) {
    // Create shared informer factory
    factory := informers.NewSharedInformerFactory(clientset, time.Minute*10)

    // Get pod informer
    podInformer := factory.Core().V1().Pods().Informer()

    // Add event handlers
    podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
        AddFunc: func(obj interface{}) {
            pod := obj.(*corev1.Pod)
            fmt.Printf("Pod added: %s/%s\n", pod.Namespace, pod.Name)
        },
        UpdateFunc: func(oldObj, newObj interface{}) {
            oldPod := oldObj.(*corev1.Pod)
            newPod := newObj.(*corev1.Pod)
            fmt.Printf("Pod updated: %s/%s (old phase: %s, new phase: %s)\n",
                newPod.Namespace, newPod.Name, oldPod.Status.Phase, newPod.Status.Phase)
        },
        DeleteFunc: func(obj interface{}) {
            pod := obj.(*corev1.Pod)
            fmt.Printf("Pod deleted: %s/%s\n", pod.Namespace, pod.Name)
        },
    })

    // Start informers
    stopCh := make(chan struct{})
    factory.Start(stopCh)

    // Wait for cache sync
    if !cache.WaitForCacheSync(stopCh, podInformer.HasSynced) {
        fmt.Println("Failed to sync")
        return
    }

    // Use the lister (read from cache, not API)
    podLister := factory.Core().V1().Pods().Lister()
    pods, _ := podLister.Pods("default").List(labels.Everything())
    for _, pod := range pods {
        fmt.Printf("Pod from cache: %s\n", pod.Name)
    }

    // Keep running
    <-stopCh
}
```

### 7. Dynamic Client

```go
import (
    "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
    "k8s.io/apimachinery/pkg/runtime/schema"
    "k8s.io/client-go/dynamic"
)

func useDynamicClient(config *rest.Config) error {
    dynamicClient, err := dynamic.NewForConfig(config)
    if err != nil {
        return err
    }

    // Define the resource we want to work with
    gvr := schema.GroupVersionResource{
        Group:    "apps",
        Version:  "v1",
        Resource: "deployments",
    }

    // List deployments
    list, err := dynamicClient.Resource(gvr).Namespace("default").List(ctx, metav1.ListOptions{})
    if err != nil {
        return err
    }

    for _, item := range list.Items {
        name, _, _ := unstructured.NestedString(item.Object, "metadata", "name")
        replicas, _, _ := unstructured.NestedInt64(item.Object, "spec", "replicas")
        fmt.Printf("Deployment: %s, Replicas: %d\n", name, replicas)
    }

    // Create unstructured resource
    deployment := &unstructured.Unstructured{
        Object: map[string]interface{}{
            "apiVersion": "apps/v1",
            "kind":       "Deployment",
            "metadata": map[string]interface{}{
                "name": "dynamic-deployment",
            },
            "spec": map[string]interface{}{
                "replicas": 1,
                "selector": map[string]interface{}{
                    "matchLabels": map[string]interface{}{
                        "app": "dynamic",
                    },
                },
                "template": map[string]interface{}{
                    "metadata": map[string]interface{}{
                        "labels": map[string]interface{}{
                            "app": "dynamic",
                        },
                    },
                    "spec": map[string]interface{}{
                        "containers": []interface{}{
                            map[string]interface{}{
                                "name":  "nginx",
                                "image": "nginx:latest",
                            },
                        },
                    },
                },
            },
        },
    }

    _, err = dynamicClient.Resource(gvr).Namespace("default").Create(ctx, deployment, metav1.CreateOptions{})
    return err
}
```

### 8. Namespaces and RBAC

```go
// Create namespace
func createNamespace(ctx context.Context, clientset *kubernetes.Clientset, name string) (*corev1.Namespace, error) {
    namespace := &corev1.Namespace{
        ObjectMeta: metav1.ObjectMeta{
            Name: name,
            Labels: map[string]string{
                "environment": "development",
            },
        },
    }

    return clientset.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
}

// Create ServiceAccount
func createServiceAccount(ctx context.Context, clientset *kubernetes.Clientset, namespace, name string) (*corev1.ServiceAccount, error) {
    sa := &corev1.ServiceAccount{
        ObjectMeta: metav1.ObjectMeta{
            Name:      name,
            Namespace: namespace,
        },
    }

    return clientset.CoreV1().ServiceAccounts(namespace).Create(ctx, sa, metav1.CreateOptions{})
}

// Create Role
func createRole(ctx context.Context, clientset *kubernetes.Clientset, namespace string) (*rbacv1.Role, error) {
    role := &rbacv1.Role{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "pod-reader",
            Namespace: namespace,
        },
        Rules: []rbacv1.PolicyRule{
            {
                APIGroups: []string{""},
                Resources: []string{"pods"},
                Verbs:     []string{"get", "list", "watch"},
            },
        },
    }

    return clientset.RbacV1().Roles(namespace).Create(ctx, role, metav1.CreateOptions{})
}

// Create RoleBinding
func createRoleBinding(ctx context.Context, clientset *kubernetes.Clientset, namespace, roleName, saName string) (*rbacv1.RoleBinding, error) {
    binding := &rbacv1.RoleBinding{
        ObjectMeta: metav1.ObjectMeta{
            Name:      "read-pods",
            Namespace: namespace,
        },
        RoleRef: rbacv1.RoleRef{
            APIGroup: "rbac.authorization.k8s.io",
            Kind:     "Role",
            Name:     roleName,
        },
        Subjects: []rbacv1.Subject{
            {
                Kind:      "ServiceAccount",
                Name:      saName,
                Namespace: namespace,
            },
        },
    }

    return clientset.RbacV1().RoleBindings(namespace).Create(ctx, binding, metav1.CreateOptions{})
}
```

---

## Hands-on Exercises

### Exercise 1: Cluster Explorer
Build a CLI that:
1. Lists all namespaces
2. Lists pods in a namespace
3. Shows pod details
4. Gets pod logs

### Exercise 2: Deployment Manager
Create a tool that:
1. Creates deployments
2. Scales deployments
3. Updates images
4. Watches rollout status

### Exercise 3: Resource Monitor
Build a monitoring tool:
1. Watch all pods
2. Track status changes
3. Alert on failures
4. Show resource usage

### Exercise 4: Config Manager
Create a config management tool:
1. Create ConfigMaps from files
2. Update ConfigMaps
3. Create Secrets
4. Apply to deployments

### Exercise 5: Namespace Manager
Build namespace automation:
1. Create namespaces with defaults
2. Apply resource quotas
3. Set up RBAC
4. Clean up old namespaces

---

## Mini-Projects

### Project 1: kubectl Lite
Build a simplified kubectl.

**Requirements:**
- get, create, delete commands
- Multiple resource types
- YAML/JSON output
- Watch mode
- Context switching

### Project 2: Pod Debugger
Create a debugging tool.

**Requirements:**
- Interactive shell into pods
- Port forwarding
- Log streaming
- Resource inspection
- Event history

### Project 3: Deployment Dashboard
Build a deployment dashboard.

**Requirements:**
- List all deployments
- Show health status
- Rollback capability
- Scale controls
- Real-time updates

### Project 4: Resource Reporter
Create a resource usage reporter.

**Requirements:**
- Collect pod metrics
- Namespace summaries
- Resource quotas
- Cost estimation
- Export to CSV/JSON

---

## Resources

### Official Documentation
- [client-go](https://github.com/kubernetes/client-go)
- [API Reference](https://kubernetes.io/docs/reference/kubernetes-api/)
- [API Conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md)

### Tutorials
- [client-go Examples](https://github.com/kubernetes/client-go/tree/master/examples)
- [Programming Kubernetes](https://programming-kubernetes.info/)

### Books
- "Programming Kubernetes" by Hausenblas & Schimanski
- "Kubernetes Patterns" by Ibryam & Huss

---

## Checklist

### Client Setup
- [ ] In-cluster config
- [ ] Out-of-cluster config
- [ ] Context switching
- [ ] Authentication

### Core Resources
- [ ] Pods CRUD
- [ ] Deployments CRUD
- [ ] Services
- [ ] ConfigMaps
- [ ] Secrets
- [ ] Namespaces

### Advanced
- [ ] Watch resources
- [ ] Use informers
- [ ] Dynamic client
- [ ] Label selectors
- [ ] Field selectors

### RBAC
- [ ] ServiceAccounts
- [ ] Roles
- [ ] RoleBindings
- [ ] ClusterRoles

---

## Next Steps

Once you've completed this module, move on to:

**[11-kubernetes-controllers](../11-kubernetes-controllers/)** - Building Kubernetes controllers with controller-runtime.
