package runtime

import "testing"

func TestPullRef(t *testing.T) {
	prev := Binary()
	t.Cleanup(func() { SetBinary(prev) })

	for image, want := range map[string]string{
		"postgres:16":               "docker.io/library/postgres:16",
		"bitnami/kafka:3":           "docker.io/bitnami/kafka:3",
		"ghcr.io/acme/api:1":        "ghcr.io/acme/api:1",
		"localhost:5000/api":        "localhost:5000/api",
		"localhost/api:1":           "localhost/api:1",
		"docker.io/library/redis:7": "docker.io/library/redis:7",
	} {
		SetBinary("/usr/bin/podman")
		if got := PullRef(image); got != want {
			t.Errorf("podman: PullRef(%q) = %q, want %q", image, got, want)
		}
		SetBinary("docker")
		if got := PullRef(image); got != image {
			t.Errorf("docker: PullRef(%q) = %q, want it untouched", image, got)
		}
	}
}
