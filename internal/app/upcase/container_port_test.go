package upcase

import (
	"context"
	"errors"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
)

// stubImagePorts answers what a built image exposes; none means not built.
func stubImagePorts(t *testing.T, ports ...int) {
	t.Helper()
	prev := imagePickPortFn
	imagePickPortFn = func(_ context.Context, _ string, preferred int) (int, error) {
		for _, p := range ports {
			if p == preferred {
				return p, nil
			}
		}
		if len(ports) == 0 {
			return 0, errors.New("no such image")
		}
		return ports[0], nil
	}
	t.Cleanup(func() { imagePickPortFn = prev })
}

func TestDockerfileServicePorts(t *testing.T) {
	mapped := func(specs ...string) models.Service {
		return models.Service{Docker: &models.DockerConfig{Ports: specs}}
	}
	tests := []struct {
		name      string
		svc       models.Service
		det       models.DetectResult
		image     []int
		port      int
		hostPort  int
		container bool
	}{
		{"port: is the host side", models.Service{Port: 7601},
			models.DetectResult{ExposedPort: 3000, Port: 5173}, nil, 3000, 7601, false},
		{"EXPOSE beats the guess", models.Service{},
			models.DetectResult{ExposedPort: 3000, Port: 5173}, nil, 3000, 0, true},
		{"nothing exposed: port: on both sides", models.Service{Port: 7601},
			models.DetectResult{Port: 5173}, nil, 7601, 7601, false},
		{"exposed by the base image", models.Service{Port: 7601},
			models.DetectResult{Port: 5173}, []int{80}, 80, 7601, false},
		{"Dockerfile beats a lower inherited port", models.Service{},
			models.DetectResult{ExposedPort: 8080}, []int{80, 8080}, 8080, 0, true},
		{"Dockerfile edited since the build", models.Service{},
			models.DetectResult{ExposedPort: 3002}, []int{3001}, 3001, 0, true},
		{"ports: beats an inherited port", mapped("8080:3000"),
			models.DetectResult{}, []int{80}, 3000, 8080, false},
		{"ports: with address", mapped("127.0.0.1:8080:3000/tcp"),
			models.DetectResult{}, nil, 3000, 8080, false},
		{"ports: picks the mapping of the exposed port", mapped("9229:9229", "8080:3000"),
			models.DetectResult{ExposedPort: 3000}, nil, 3000, 8080, false},
		{"docker picks the host port", mapped("3000"),
			models.DetectResult{}, nil, 3000, 0, true},
		{"only a guess", models.Service{}, models.DetectResult{Port: 3000}, nil, 3000, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubImagePorts(t, tt.image...)
			tt.det.Runtime = models.RuntimeDockerfile
			deps := &models.Deps{
				Project:  models.Project{Name: "p"},
				Services: map[string]models.Service{"api": tt.svc},
			}
			ep := buildEndpoints(context.Background(), nil, deps, DetectionMap{"api": tt.det}, nil)["api"]
			if ep.Port != tt.port || ep.HostPort != tt.hostPort || ep.ContainerOnly != tt.container {
				t.Errorf("endpoint = %d/%d/%v, want %d/%d/%v", ep.Port, ep.HostPort, ep.ContainerOnly,
					tt.port, tt.hostPort, tt.container)
			}
			if route := buildProxyRoute(context.Background(), nil, deps, "api", &tt.det); route.Port != tt.port {
				t.Errorf("route port = %d, want %d", route.Port, tt.port)
			}
		})
	}
}

func TestBuildProxyRoute_ProxyPortBeatsExpose(t *testing.T) {
	deps := &models.Deps{Project: models.Project{Name: "p"}, Services: map[string]models.Service{
		"api": {ProxyOverride: &models.ServiceProxyOverride{Port: 9000}},
	}}
	det := &models.DetectResult{Runtime: models.RuntimeDockerfile, ExposedPort: 3000}
	if got := buildProxyRoute(context.Background(), nil, deps, "api", det).Port; got != 9000 {
		t.Errorf("port = %d, want 9000", got)
	}
}

// The proxy is a container: the host side of `publish:` means nothing to it.
func TestBuildProxyRoute_PublishedDepUsesContainerPort(t *testing.T) {
	deps := &models.Deps{Project: models.Project{Name: "p"}, Infra: map[string]models.InfraEntry{
		"tool": {Inline: &models.Infra{Image: "adminer",
			Publish: &models.PublishSpec{Ports: []int{17610}}, Expose: []int{8080}}},
	}}
	detections := DetectionMap{"tool": {Runtime: models.RuntimeImage}}
	allocs, err := AllocateHostPorts(deps, detections)
	if err != nil {
		t.Fatal(err)
	}
	applyPortAllocs(detections, allocs)
	det := detections["tool"]
	if got := buildProxyRoute(context.Background(), nil, deps, "tool", &det).Port; got != 8080 {
		t.Errorf("route port = %d, want 8080", got)
	}
	ep := buildEndpoints(context.Background(), nil, deps, detections, allocs)["tool"]
	if ep.Port != 8080 || ep.HostPort != 17610 {
		t.Errorf("endpoint = %d/%d, want 8080/17610", ep.Port, ep.HostPort)
	}
}

// A port only the built image declares is unknown until the service starts;
// the services after it must still be handed it.
func TestStartServices_RefreshesPortAfterBuild(t *testing.T) {
	initI18nUp(t)
	stubImagePorts(t, 80)
	eps := map[string]interfaces.ServiceEndpoint{"web": {Name: "web", Runtime: models.RuntimeDockerfile}}
	err := NewUseCase(&Dependencies{}).startServices(context.Background(), startServicesParams{
		deps: &models.Deps{Project: models.Project{Name: "p"},
			Services: map[string]models.Service{"web": {}}},
		detections:   DetectionMap{"web": {Runtime: models.RuntimeDockerfile}},
		serviceNames: []string{"web"},
		endpoints:    eps,
		dispatcher:   &recordingDispatcher{},
		projectDir:   t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if eps["web"].Port != 80 {
		t.Errorf("port = %d, want 80", eps["web"].Port)
	}
}
