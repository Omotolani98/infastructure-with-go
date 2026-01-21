package main

import "fmt"

func main() {
	p := Pod {
		Name: "caddy-pod",
		Namespace: "gateway",
		Labels: "services",
		Containers: []Containers{
			{Name: "caddy", Image: "caddy:latest", Ports: 8080, Resources: make([]string, 0)},
		},
	}

	fmt.Printf("Pod Name: %s\n", p.fullPodName())
}

type Pod struct {
	Name string
	Namespace string
	Labels string
	Containers []Containers
}

func (p Pod) fullPodName() string {
	return fmt.Sprintf("%s/%s", p.Namespace, p.Name)
}

type Containers struct {
	Name string
	Image string
	Ports int
	Resources []string
}
