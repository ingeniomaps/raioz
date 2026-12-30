package orchestrate

import (
	"context"
	"strings"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/fingerprint"
	"raioz/internal/naming"
)

func TestConfigChanged(t *testing.T) {
	was := fingerprint.Of(map[string]string{"image": "a"}, nil)
	now := fingerprint.Of(map[string]string{"image": "b"}, nil)
	capped := &models.Resources{Memory: "64m"}

	tests := []struct {
		name    string
		inspect string
		svc     interfaces.ServiceContext
		want    bool
	}{
		{"same configuration", was + "|0|0", interfaces.ServiceContext{ConfigFingerprint: was}, false},
		{"another configuration", was + "|0|0", interfaces.ServiceContext{ConfigFingerprint: now}, true},
		{"created by an older raioz", "|67108864|0", interfaces.ServiceContext{ConfigFingerprint: now}, false},
		{"memory cap taken away", was + "|67108864|0", interfaces.ServiceContext{ConfigFingerprint: was}, true},
		{"cpu cap taken away", was + "|67108864|500000000",
			interfaces.ServiceContext{ConfigFingerprint: was, Resources: capped}, true},
		{"cap still declared", was + "|67108864|0",
			interfaces.ServiceContext{ConfigFingerprint: was, Resources: capped}, false},
		{"cap set by the user's compose file", was + "|67108864|0",
			interfaces.ServiceContext{ConfigFingerprint: was, ExternalComposeFiles: []string{"k.yml"}}, false},
		{"container gone", "", interfaces.ServiceContext{ConfigFingerprint: now}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeDockerReconcile(t, tt.inspect)
			tt.svc.ContainerName = "c"
			if got := configChanged(context.Background(), tt.svc); got != tt.want {
				t.Errorf("configChanged = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMustReplace_SharedDependency(t *testing.T) {
	was := fingerprint.Of(map[string]string{"image": "a"}, nil)
	svc := interfaces.ServiceContext{
		Name: "cache", ContainerName: "ws-cache", ProjectName: "p2", SharedDep: true,
		ConfigFingerprint: fingerprint.Of(map[string]string{"image": "b"}, nil),
	}
	fakeDockerReconcile(t, was+"|0|0")

	if !mustReplace(context.Background(), svc) {
		t.Error("the only project using it must get its configuration applied")
	}
	svc.SharedWith = []string{"p1"}
	if mustReplace(context.Background(), svc) {
		t.Error("a container another project uses must not be replaced")
	}
}

func TestMountsSameVolumes(t *testing.T) {
	svc := interfaces.ServiceContext{
		Name: "cache", ProjectName: "p2", SharedDep: true, Volumes: []string{"data:/data"},
	}
	scope := DepComposeProjectNameFor("p2", "cache", true)

	fakeDockerReconcile(t, scope+"_p2_data ")
	if !mountsSameVolumes(context.Background(), svc) {
		t.Error("its own volume reads as another one")
	}
	fakeDockerReconcile(t, scope+"_p1_data ")
	if mountsSameVolumes(context.Background(), svc) {
		t.Error("a volume of another project reads as its own")
	}
}

func TestDockerfileRunner_FailedBuildKeepsTheContainer(t *testing.T) {
	was := fingerprint.Of(map[string]string{"port": "1"}, nil)
	argsFile := fakeDockerReconcile(t, "running|true")
	dir := t.TempDir()
	script := dir + "/fake.sh"
	body := "#!/bin/sh\necho \"$@\" >> " + argsFile + "\ncase \"$*\" in\n" +
		"*HostConfig*) echo '" + was + "|0|0' ;;\ninspect*) echo 'running|true' ;;\nbuild*) exit 1 ;;\nesac\n"
	if err := writeExecutable(script, body); err != nil {
		t.Fatal(err)
	}
	withRuntimeBinary(t, script)

	err := (&DockerfileRunner{}).Start(context.Background(), interfaces.ServiceContext{
		Name: "web", ProjectName: "p", Path: dir, ContainerName: "raioz-p-web",
		Detection:         models.DetectResult{Runtime: models.RuntimeDockerfile, Dockerfile: dir + "/Dockerfile"},
		ConfigFingerprint: fingerprint.Of(map[string]string{"port": "2"}, nil),
	})
	if err == nil {
		t.Fatal("a failed build must be reported")
	}
	calls := readFakeDockerArgs(t, argsFile)
	if !strings.Contains(calls, "build") {
		t.Fatalf("the image was not rebuilt:\n%s", calls)
	}
	for _, line := range strings.Split(calls, "\n") {
		if strings.HasPrefix(line, "rm ") || strings.HasPrefix(line, "stop ") {
			t.Errorf("the running container was touched: %s", line)
		}
	}
}

func TestDropReplacedContainers(t *testing.T) {
	list := "raioz-p-web"
	tests := []struct {
		name    string
		runtime models.Runtime
		scope   string // compose project label of the container found
		removed bool
	}{
		{"dockerfile container, host now", models.RuntimeNPM, "", true},
		{"dockerfile container, compose now", models.RuntimeCompose, "", true},
		{"compose container, dockerfile now", models.RuntimeDockerfile, "web", true},
		{"dockerfile container, dockerfile still", models.RuntimeDockerfile, "", false},
		{"compose container, compose still", models.RuntimeCompose, "web", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script := t.TempDir() + "/fake.sh"
			if err := writeExecutable(script, "#!/bin/sh\necho "+list+"\n"); err != nil {
				t.Fatal(err)
			}
			withRuntimeBinary(t, script)
			removed := stubOrphanHooks(t, map[string]string{composeProjectLabel: tt.scope}, nil)
			dropReplacedContainers(context.Background(), interfaces.ServiceContext{
				Name: "web", ProjectName: "p", ConfigFingerprint: "1:a:",
				Detection: models.DetectResult{Runtime: tt.runtime},
			})
			if got := len(*removed) == 1; got != tt.removed {
				t.Errorf("removed = %v, want %v", *removed, tt.removed)
			}
		})
	}
}

func TestWithConfigLabel(t *testing.T) {
	if _, set := withConfigLabel(map[string]string{}, interfaces.ServiceContext{})[naming.LabelConfig]; set {
		t.Error("an unknown configuration must not be stamped")
	}
}
