package detect

import (
	"os"
	"strconv"
	"strings"
)

// dockerfileExposedPort returns the lowest TCP port the final stage of a
// Dockerfile declares with EXPOSE, 0 when it declares none it can resolve.
// Lowest matches what raioz picks from a built image. A port inherited from
// the base image is not in the file: only the built image can tell.
func dockerfileExposedPort(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	type stage struct {
		vars  map[string]string
		ports []int
	}
	globals := map[string]string{} // ARGs before the first FROM
	named := map[string]stage{}
	cur := stage{vars: globals}
	curName := ""
	stages := 0

	for _, line := range dockerfileInstructions(string(data)) {
		op, rest, _ := strings.Cut(line, " ")
		rest = strings.TrimSpace(rest)
		switch strings.ToUpper(op) {
		case "FROM":
			if stages > 0 {
				named[strconv.Itoa(stages-1)] = cur
				if curName != "" {
					named[curName] = cur
				}
			}
			stages++
			var base string
			base, curName = parseFrom(rest)
			base = strings.ToLower(expandVars(base, globals))
			cur = stage{vars: map[string]string{}}
			if parent, ok := named[base]; ok {
				cur.ports = append(cur.ports, parent.ports...)
				for k, v := range parent.vars {
					cur.vars[k] = v
				}
			}
		case "ARG":
			for _, kv := range strings.Fields(rest) {
				key, val, hasDefault := strings.Cut(kv, "=")
				if !hasDefault {
					// Redeclares a global ARG inside the stage.
					if g, ok := globals[key]; ok {
						cur.vars[key] = g
					}
					continue
				}
				cur.vars[key] = expandVars(unquote(val), cur.vars)
			}
		case "ENV":
			setEnv(cur.vars, rest)
		case "EXPOSE":
			for _, spec := range strings.Fields(rest) {
				if p := tcpPort(expandVars(unquote(spec), cur.vars)); p > 0 {
					cur.ports = append(cur.ports, p)
				}
			}
		}
	}

	lowest := 0
	for _, p := range cur.ports {
		if lowest == 0 || p < lowest {
			lowest = p
		}
	}
	return lowest
}

// dockerfileInstructions joins continued lines and drops comments.
func dockerfileInstructions(content string) []string {
	var out []string
	var buf strings.Builder
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, "\t", " "))
		if line == "" || strings.HasPrefix(line, "#") {
			continue // both are skipped inside a continuation too
		}
		if head, continued := strings.CutSuffix(line, `\`); continued {
			buf.WriteString(head + " ")
			continue
		}
		buf.WriteString(line)
		out = append(out, strings.TrimSpace(buf.String()))
		buf.Reset()
	}
	if buf.Len() > 0 {
		out = append(out, strings.TrimSpace(buf.String()))
	}
	return out
}

// parseFrom splits `[--platform=x] image [AS name]`.
func parseFrom(rest string) (image, name string) {
	var args []string
	for _, f := range strings.Fields(rest) {
		if !strings.HasPrefix(f, "--") {
			args = append(args, f)
		}
	}
	if len(args) > 0 {
		image = args[0]
	}
	if len(args) == 3 && strings.EqualFold(args[1], "as") {
		name = strings.ToLower(args[2])
	}
	return image, name
}

// setEnv handles `ENV K=V K2=V2` and the older `ENV K V`.
func setEnv(vars map[string]string, rest string) {
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return
	}
	if !strings.Contains(fields[0], "=") {
		if len(fields) > 1 {
			vars[fields[0]] = expandVars(unquote(strings.Join(fields[1:], " ")), vars)
		}
		return
	}
	for _, f := range fields {
		if key, val, ok := strings.Cut(f, "="); ok {
			vars[key] = expandVars(unquote(val), vars)
		}
	}
}

// expandVars resolves $X, ${X} and ${X:-default}. An unknown variable
// expands to nothing, so the port it stood for is skipped.
func expandVars(s string, vars map[string]string) string {
	return os.Expand(s, func(expr string) string {
		key, def, _ := strings.Cut(expr, ":-")
		if v := vars[key]; v != "" {
			return v
		}
		return def
	})
}

func unquote(s string) string { return strings.Trim(s, `"'`) }

// tcpPort parses `3000`, `3000/tcp` or the start of `3000-3005`.
func tcpPort(spec string) int {
	num, proto, _ := strings.Cut(spec, "/")
	if proto != "" && !strings.EqualFold(proto, "tcp") {
		return 0
	}
	num, _, _ = strings.Cut(num, "-")
	p, err := strconv.Atoi(num)
	if err != nil || p <= 0 || p > 65535 {
		return 0
	}
	return p
}
