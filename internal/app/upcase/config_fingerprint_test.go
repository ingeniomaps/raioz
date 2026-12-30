package upcase

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"raioz/internal/docker"
	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/fingerprint"
	"raioz/internal/state"
)

func hostCtx(mutate func(*interfaces.ServiceContext)) interfaces.ServiceContext {
	c := interfaces.ServiceContext{
		Name: "api", Path: "/p/api", NetworkName: "n", HostPort: 3000,
		Detection: models.DetectResult{Runtime: models.RuntimeNPM, StartCommand: "npm start"},
		EnvVars:   map[string]string{"PORT": "3000", "DB_URL": "x"},
	}
	if mutate != nil {
		mutate(&c)
	}
	stampServiceConfig(&c, nil, "/p")
	return c
}

func TestStampServiceConfig(t *testing.T) {
	base := hostCtx(nil).ConfigFingerprint
	tests := []struct {
		name   string
		mutate func(*interfaces.ServiceContext)
		want   bool
	}{
		{"nothing", nil, false},
		{"path written relative", func(c *interfaces.ServiceContext) { c.Path = "./api" }, false},
		{"allocated PORT follows the process", func(c *interfaces.ServiceContext) { c.EnvVars["PORT"] = "3001" }, false},
		{"proxy target", func(c *interfaces.ServiceContext) { c.ProxyTarget = "other" }, false},
		{"declared port", func(c *interfaces.ServiceContext) { c.HostPort = 3001 }, true},
		{"command", func(c *interfaces.ServiceContext) { c.Detection.DevCommand = "npm run dev" }, true},
		{"dependsOn", func(c *interfaces.ServiceContext) { c.DependsOn = []string{"db"} }, true},
		{"address of a dependency", func(c *interfaces.ServiceContext) { c.EnvVars["DB_URL"] = "y" }, true},
		{"cap", func(c *interfaces.ServiceContext) { c.Resources = &models.Resources{Memory: "1g"} }, true},
		{"runtime", func(c *interfaces.ServiceContext) { c.Detection.Runtime = models.RuntimeDockerfile }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fingerprint.Changed(base, hostCtx(tt.mutate).ConfigFingerprint); got != tt.want {
				t.Errorf("changed = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStampDepConfig(t *testing.T) {
	dir := t.TempDir()
	envFile, compose := filepath.Join(dir, "db.env"), filepath.Join(dir, "db.yml")
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stamp := func(projectDir string, volumes ...string) string {
		c := interfaces.ServiceContext{
			Name: "db", Volumes: volumes, ExternalComposeFiles: []string{compose},
			EnvVars: map[string]string{"RAIOZ_IMAGE": "postgres:16", "RAIOZ_ENV_FILE": envFile},
		}
		stampDepConfig(&c, projectDir)
		return c.ConfigFingerprint
	}
	write(envFile, "A=1")
	write(compose, "services: {}")
	base := stamp(dir, "data:/d", "./x:/x")

	if fingerprint.Changed(base, stamp(dir, "data:/d", "./x:/x")) {
		t.Error("the same dependency reads as changed")
	}
	if !fingerprint.Changed(base, stamp(t.TempDir(), "data:/d", "./x:/x")) {
		t.Error("a relative bind of another project reads as the same directory")
	}
	write(envFile, "A=2")
	afterEnv := stamp(dir, "data:/d", "./x:/x")
	if !fingerprint.Changed(base, afterEnv) {
		t.Error("the env file content is not taken into account")
	}
	write(compose, "services: {a: {}}")
	if !fingerprint.Changed(afterEnv, stamp(dir, "data:/d", "./x:/x")) {
		t.Error("the compose file content is not taken into account")
	}
}

// stubStops records what gets stopped instead of touching real processes.
func stubStops(t *testing.T) *[]int {
	t.Helper()
	var stopped []int
	prevStop, prevKill := stopHostServiceFn, killOrphansFn
	stopHostServiceFn = func(_ context.Context, pid int, _, _ string) error {
		stopped = append(stopped, pid)
		return nil
	}
	killOrphansFn = func(string, string) []int { return nil }
	t.Cleanup(func() { stopHostServiceFn, killOrphansFn = prevStop, prevKill })
	return &stopped
}

func TestStartServices_RelaunchesChangedHostService(t *testing.T) {
	initI18nUp(t)
	tests := []struct {
		name     string
		recorded func(current string) string
		runtime  models.Runtime
		relaunch bool
	}{
		{"same configuration", func(c string) string { return c }, models.RuntimeNPM, false},
		{"started by an older raioz", func(string) string { return "" }, models.RuntimeNPM, false},
		{"another configuration", func(string) string {
			return fingerprint.Of(map[string]string{"command": "old"}, nil)
		}, models.RuntimeNPM, true},
		{"now runs in a container", func(c string) string { return c }, models.RuntimeDockerfile, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			stopped := stubStops(t)
			dispatcher := &recordingDispatcher{}
			uc := &UseCase{deps: &Dependencies{}}
			p := startServicesParams{
				deps: &models.Deps{
					Project: models.Project{Name: "bench"},
					Services: map[string]models.Service{
						"web": {Source: models.SourceConfig{Kind: "local", Path: dir}},
					},
				},
				detections:   DetectionMap{"web": {Runtime: tt.runtime, StartCommand: "npm start"}},
				serviceNames: []string{"web"},
				portAllocs:   &PortAllocResult{RunningHost: map[string]int{"web": 4242}},
				dispatcher:   dispatcher,
				projectDir:   dir,
			}
			current := uc.buildStartContext("web", p.deps.Services["web"], p.detections["web"], p).ConfigFingerprint
			saved := &models.LocalState{Project: "bench"}
			saved.SetHostPID("web", 4242, tt.recorded(current))
			if err := state.SaveLocalState(dir, saved); err != nil {
				t.Fatal(err)
			}

			if err := uc.startServices(context.Background(), p); err != nil {
				t.Fatal(err)
			}
			if got := len(*stopped) == 1 && len(dispatcher.started) == 1; got != tt.relaunch {
				t.Errorf("stopped %v, started %v; want relaunch %v", *stopped, dispatcher.started, tt.relaunch)
			}
			if !tt.relaunch && dispatcher.adopted["web"] != 4242 {
				t.Error("the running service was not adopted")
			}
		})
	}
}

func TestVacatePorts(t *testing.T) {
	initI18nUp(t)
	stopped := stubStops(t)
	var containers []string
	prevStop, prevList, prevPorts, prevLabel := stopContainerFn, publishedPortsFn, groupPortsFn, containerLabelFn
	t.Cleanup(func() {
		stopContainerFn, publishedPortsFn, groupPortsFn, containerLabelFn = prevStop, prevList, prevPorts, prevLabel
	})
	containerLabelFn = func(_ context.Context, name, _ string) (string, error) {
		if name == "c-old" {
			return "", nil
		}
		return "1:a:", nil
	}
	stopContainerFn = func(_ context.Context, name string) error {
		containers = append(containers, name)
		return nil
	}
	publishedPortsFn = func(context.Context) ([]docker.PublishedPort, error) {
		return []docker.PublishedPort{
			{Container: "c-web", Project: "p", Service: "web", HostPort: 3000},
			{Container: "c-db", Project: "p", Service: "db", HostPort: 5432},
			{Container: "c-old", Project: "p", Service: "old", HostPort: 3000},
			{Container: "c-out", Project: "p", Service: "notInRun", HostPort: 3000},
			{Container: "c-other", Project: "q", Service: "web", HostPort: 3000},
			{Container: "c-shared", Service: "db", HostPort: 3000},
		}, nil
	}
	groupPortsFn = func(pid int) ([]int, bool) {
		return map[int][]int{10: {4000}, 11: {3000}}[pid], true
	}
	result := &PortAllocResult{
		Services:    map[string]PortAllocation{"api": {Port: 3000}, "job": {Port: 4000}},
		Deps:        map[string]DepPortAllocation{"db": {Mappings: []DepPortMapping{{HostPort: 5432}}}},
		RunningHost: map[string]int{"job": 10, "api": 11},
	}
	deps := &models.Deps{
		Project: models.Project{Name: "p"},
		Services: map[string]models.Service{
			"api": {}, "job": {}, "old": {}, "web": {Port: 4000},
		},
		Infra: map[string]models.InfraEntry{"db": {}},
	}
	detections := DetectionMap{"web": {Runtime: models.RuntimeDockerfile}}
	delete(result.Services, "job") // job moves off 4000, which goes to web

	vacatePorts(context.Background(), deps, detections, t.TempDir(), result)

	if len(*stopped) != 1 || (*stopped)[0] != 10 {
		t.Errorf("host services stopped = %v, want only job", *stopped)
	}
	if _, still := result.RunningHost["job"]; still {
		t.Error("a stopped service is still listed as running")
	}
	if len(containers) != 1 || containers[0] != "c-web" {
		t.Errorf("containers stopped = %v, want only c-web", containers)
	}
}

func TestKeepsDevOverride(t *testing.T) {
	initI18nUp(t)
	if keepsDevOverride(context.Background(), t.TempDir(), "db", t.TempDir(), "1:a:") {
		t.Error("a dependency that is not running cannot be kept")
	}
}

// A shared dependency kept on another project's configuration answers on that
// project's port, whatever this one declares.
func TestServedHostPort(t *testing.T) {
	stubPublishedHostPort(t, map[string]int{"shared-redis": 6379})
	deps, _ := sharedDepResult(true, 6380)
	m := DepPortMapping{HostPort: 6380, ContainerPort: 6379}
	if got := servedHostPort(context.Background(), deps, "redis", m); got != 6379 {
		t.Errorf("shared dependency: port = %d, want the live 6379", got)
	}
	stubPublishedHostPort(t, map[string]int{})
	if got := servedHostPort(context.Background(), deps, "redis", m); got != 6380 {
		t.Errorf("not running: port = %d, want the declared 6380", got)
	}
}

func TestReuseRunningDepHostPorts_KeepsPinnedLegacyPort(t *testing.T) {
	stubPublishedHostPort(t, map[string]int{"shared-redis": 6379})
	deps, result := sharedDepResult(false, 6380)
	result.Deps["redis"].Mappings[0].Pinned = true
	reuseRunningDepHostPorts(context.Background(), deps, result)
	if got := result.Deps["redis"].Mappings[0].HostPort; got != 6380 {
		t.Errorf("port = %d, want the pinned 6380", got)
	}
}
