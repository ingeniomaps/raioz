package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"raioz/internal/domain/models"
)

// inferFromCompose extracts useful info from a compose project directory.
func inferFromCompose(result *models.DetectResult, path string) {
	// Also check if there's a Dockerfile alongside (for builds)
	dockerfile := filepath.Join(path, "Dockerfile")
	if fileExists(dockerfile) {
		result.Dockerfile = dockerfile
		result.Files = append(result.Files, "Dockerfile")
	}

	result.StartCommand = "docker compose up -d"
	result.DevCommand = "docker compose up"
	result.HasHotReload = false
}

// inferFromDockerfile extracts useful info when only a Dockerfile is present.
func inferFromDockerfile(result *models.DetectResult, path string) {
	result.StartCommand = "docker build -t service . && docker run service"
	result.ExposedPort = dockerfileExposedPort(filepath.Join(path, "Dockerfile"))

	// Check if there's also a package.json or go.mod for better port inference
	if fileExists(filepath.Join(path, "package.json")) {
		result.Files = append(result.Files, "package.json")
		inferPortFromPackageJSON(result, filepath.Join(path, "package.json"))
	} else if fileExists(filepath.Join(path, "go.mod")) {
		result.Files = append(result.Files, "go.mod")
	}
}

// packageJSON is a minimal representation for parsing.
type packageJSON struct {
	Scripts map[string]string `json:"scripts"`
	Main    string            `json:"main"`
}

// inferFromPackageJSON parses package.json to find dev command and port.
func inferFromPackageJSON(result *models.DetectResult, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		result.StartCommand = "npm start"
		return
	}

	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		result.StartCommand = "npm start"
		return
	}

	// Prefer dev script, fall back to start
	if _, ok := pkg.Scripts["dev"]; ok {
		result.DevCommand = "npm run dev"
		result.StartCommand = "npm run dev"
	} else if _, ok := pkg.Scripts["start"]; ok {
		result.StartCommand = "npm start"
		result.DevCommand = "npm start"
	} else {
		result.StartCommand = "npm start"
	}

	for _, name := range relevantScripts(pkg.Scripts, hostLaunchOrder) {
		if hasHotReload(pkg.Scripts[name]) {
			result.HasHotReload = true
			break
		}
	}

	if result.Port == 0 {
		result.Port = portFromScripts(pkg.Scripts, hostLaunchOrder)
	}
}

// inferPortFromPackageJSON guesses the port of an image from the
// package.json next to its Dockerfile.
func inferPortFromPackageJSON(result *models.DetectResult, path string) {
	if result.Port > 0 {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return
	}
	result.Port = portFromScripts(pkg.Scripts, imageLaunchOrder)
}

// inferFromMakefile checks for common targets in a Makefile.
func inferFromMakefile(result *models.DetectResult, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		result.StartCommand = "make"
		return
	}

	content := string(data)
	targets := []string{"dev", "run", "start", "serve", "up"}

	for _, target := range targets {
		if strings.Contains(content, target+":") {
			result.StartCommand = "make " + target
			result.DevCommand = "make " + target
			return
		}
	}

	result.StartCommand = "make"
}
