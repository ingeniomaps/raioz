package detect

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Script names that launch a service, most likely first. A host service
// runs `dev`; an image usually runs `start`.
var (
	hostLaunchOrder  = []string{"dev", "start", "serve"}
	imageLaunchOrder = []string{"start", "serve", "dev"}
)

// relevantScripts returns the names worth reading for a port, in a fixed
// order (map iteration is random): the launch scripts, each followed by its
// `name:*` variants, then `build`, which still names the framework. `test`
// or `storybook` say nothing about the service, so the rest only counts when
// no script launches it.
func relevantScripts(scripts map[string]string, launchOrder []string) []string {
	all := make([]string, 0, len(scripts))
	for name := range scripts {
		all = append(all, name)
	}
	sort.Strings(all)

	pick := func(base string) (out []string) {
		if _, ok := scripts[base]; ok {
			out = append(out, base)
		}
		for _, name := range all {
			if strings.HasPrefix(name, base+":") {
				out = append(out, name)
			}
		}
		return out
	}

	var launch []string
	for _, base := range launchOrder {
		launch = append(launch, pick(base)...)
	}
	if len(launch) == 0 {
		return all
	}
	return append(launch, pick("build")...)
}

// portFromScripts returns the port the first telling script points at: the
// one it spells out, else its framework's default. 0 when none does.
func portFromScripts(scripts map[string]string, launchOrder []string) int {
	for _, name := range relevantScripts(scripts, launchOrder) {
		if port := explicitPort(scripts[name]); port > 0 {
			return port
		}
		if port := frameworkPort(scriptWords(scripts[name])); port > 0 {
			return port
		}
	}
	return 0
}

// The trailing group rejects `-p 5432:5432`, a docker mapping.
var portRegex = regexp.MustCompile(`(?:--port[=\s]\s*|PORT=|(?:^|\s)-p[=\s]?\s*)(\d{4,5})(?:[^\d:]|$)`)

func explicitPort(cmd string) int {
	m := portRegex.FindStringSubmatch(cmd)
	if m == nil {
		return 0
	}
	port, err := strconv.Atoi(m[1])
	if err != nil || port > 65535 {
		return 0
	}
	return port
}

// scriptWords splits a script into lowercase words, reducing the ways of
// naming a tool (`node_modules/.bin/vite`, `vite@latest`) to its bare name.
func scriptWords(cmd string) []string {
	words := strings.FieldsFunc(strings.ToLower(cmd), func(r rune) bool {
		return strings.ContainsRune(" \t\r\n;&|()'\"", r)
	})
	for i, w := range words {
		if _, bin, ok := strings.Cut(w, ".bin/"); ok {
			w = bin
		}
		if at := strings.LastIndex(w, "@"); at > 0 {
			w = w[:at]
		}
		switch w {
		case "@angular/cli":
			w = "ng"
		case "electron-vite":
			w = "vite"
		}
		words[i] = w
	}
	return words
}

// frameworkPort returns the default port of the framework a script runs.
func frameworkPort(words []string) int {
	for i, w := range words {
		next := ""
		if i+1 < len(words) {
			next = words[i+1]
		}
		switch w {
		case "next", "nuxt", "react-scripts":
			return 3000
		case "vite":
			switch next {
			case "build", "optimize":
				continue // serves nothing
			case "preview":
				return 4173
			}
			return 5173
		case "ng":
			if next == "serve" || next == "s" {
				return 4200
			}
		}
	}
	return 0
}

// hotReloadCommands are the tools that reload on their own, as the words
// that must appear in sequence.
var hotReloadCommands = [][]string{
	{"next", "dev"}, {"nuxt", "dev"}, {"remix", "dev"},
	{"nodemon"}, {"ts-node-dev"}, {"tsx", "watch"},
	{"webpack", "serve"}, {"webpack-dev-server"},
	{"ng", "serve"}, {"react-scripts", "start"},
}

// hasHotReload checks if a script command indicates built-in hot-reload.
func hasHotReload(cmd string) bool {
	words := scriptWords(cmd)
	for i, w := range words {
		if w == "vite" && (i+1 == len(words) ||
			!slices.Contains([]string{"build", "optimize", "preview"}, words[i+1])) {
			return true
		}
		for _, seq := range hotReloadCommands {
			if len(words)-i >= len(seq) && slices.Equal(words[i:i+len(seq)], seq) {
				return true
			}
		}
	}
	return false
}
