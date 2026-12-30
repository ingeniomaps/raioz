package upcase

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/fingerprint"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/refcount"
)

// stampServiceConfig records on the context what the service is about to be
// started with (ADR-052). Call it once the context is complete.
//
// The PORT raioz picked is left out: a process that listens elsewhere makes
// the next allocation follow it, which is not something the user changed.
// The declared one is there as HostPort.
func stampServiceConfig(svcCtx *interfaces.ServiceContext, env *models.EnvValue, projectDir string) {
	det := svcCtx.Detection
	own := map[string]string{
		"runtime":   string(det.Runtime),
		"path":      anchored(projectDir, svcCtx.Path),
		"network":   svcCtx.NetworkName,
		"ports":     strings.Join(svcCtx.Ports, ","),
		"hostPort":  strconv.Itoa(svcCtx.HostPort),
		"dependsOn": sortedList(svcCtx.DependsOn),
	}
	if det.IsDocker() {
		own["dockerfile"] = anchored(projectDir, det.Dockerfile)
	} else {
		own["command"] = det.StartCommand
		if det.DevCommand != "" {
			own["command"] = det.DevCommand
		}
		// A container takes a new cap while it runs; a process does not.
		if !svcCtx.Resources.IsZero() {
			own["resources"] = svcCtx.Resources.Memory + "/" + svcCtx.Resources.CPUsString()
		}
	}
	addEnvFiles(own, svcCtx.EnvFilePaths, projectDir)

	declared := map[string]string{}
	if env != nil {
		declared = env.GetVariables()
	}
	discovered := map[string]string{}
	for k, v := range svcCtx.EnvVars {
		if _, isOwn := declared[k]; isOwn {
			own["env."+k] = v
		} else if k != "PORT" {
			discovered[k] = v
		}
	}
	svcCtx.ConfigFingerprint = fingerprint.Of(own, discovered)
}

// stampDepConfig is stampServiceConfig for a dependency, which gets nothing
// but what it declares.
func stampDepConfig(svcCtx *interfaces.ServiceContext, projectDir string) {
	own := map[string]string{
		"network": svcCtx.NetworkName,
		"ports":   strings.Join(svcCtx.Ports, ","),
		"volumes": strings.Join(anchoredBinds(projectDir, svcCtx.Volumes), ","),
	}
	for k, v := range svcCtx.EnvVars {
		if k == "RAIOZ_ENV_FILE" {
			addEnvFiles(own, []string{v}, projectDir)
			continue
		}
		own["env."+k] = v
	}
	addEnvFiles(own, svcCtx.EnvFilePaths, projectDir)
	for i, f := range svcCtx.ExternalComposeFiles {
		own["compose."+strconv.Itoa(i)] = fingerprint.File(anchored(projectDir, f))
	}
	// The compose file may set limits of its own, so a cap raioz no longer
	// declares cannot be told from the container; its presence is recorded.
	if len(svcCtx.ExternalComposeFiles) > 0 && !svcCtx.Resources.IsZero() {
		own["capped"] = strconv.FormatBool(svcCtx.Resources.Memory != "") + "/" +
			strconv.FormatBool(svcCtx.Resources.CPUs > 0)
	}
	svcCtx.ConfigFingerprint = fingerprint.Of(own, nil)
}

// otherConsumers names the projects, other than this one, that hold a
// reference to a shared dependency (ADR-050).
func otherConsumers(deps *models.Deps, name string) []string {
	refs, err := refcount.Snapshot(deps.Workspace)
	if err != nil {
		logging.Warn("Could not read who uses the shared dependency", "dep", name, "error", err.Error())
		return nil
	}
	var others []string
	for _, project := range refs[name] {
		if project != deps.Project.Name {
			others = append(others, project)
		}
	}
	return others
}

// markSharedWith fills in who else uses the dependency, so the runner does
// not replace a container under another project.
func markSharedWith(svcCtx *interfaces.ServiceContext, deps *models.Deps, nameOverride string) {
	if naming.IsSharedDep(nameOverride) {
		svcCtx.SharedWith = otherConsumers(deps, svcCtx.Name)
	}
}

func addEnvFiles(own map[string]string, files []string, projectDir string) {
	for i, f := range files {
		own["envFile."+strconv.Itoa(i)] = fingerprint.File(anchored(projectDir, f))
	}
}

// anchored makes a declared path absolute against the project directory, so
// the same config reads the same from any working directory.
func anchored(projectDir, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(projectDir, path)
}

// anchoredBinds resolves relative bind mounts: `./data` declared by two
// projects that share a dependency is not the same directory.
func anchoredBinds(projectDir string, volumes []string) []string {
	out := make([]string, len(volumes))
	for i, v := range volumes {
		if strings.HasPrefix(v, ".") {
			source, target, _ := strings.Cut(v, ":")
			v = anchored(projectDir, source) + ":" + target
		}
		out[i] = v
	}
	return out
}

func sortedList(items []string) string {
	out := append([]string(nil), items...)
	sort.Strings(out)
	return strings.Join(out, ",")
}
