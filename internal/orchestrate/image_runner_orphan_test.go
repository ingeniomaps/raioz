package orchestrate

import (
	"context"
	"errors"
	"os"
	"testing"

	"raioz/internal/mocks"
	"raioz/internal/naming"
)

// stubOrphanHooks replaces the docker calls of the missing-compose fallback
// with a fixed label set and records which containers get removed.
func stubOrphanHooks(t *testing.T, labels map[string]string, inspectErr error) *[]string {
	t.Helper()
	prevLabel, prevRemove := containerLabelFn, removeContainerFn
	t.Cleanup(func() { containerLabelFn, removeContainerFn = prevLabel, prevRemove })

	var removed []string
	containerLabelFn = func(_ context.Context, _, key string) (string, error) {
		return labels[key], inspectErr
	}
	removeContainerFn = func(_ context.Context, name string) error {
		removed = append(removed, name)
		return nil
	}
	return &removed
}

func TestImageRunner_Stop_MissingCompose(t *testing.T) {
	svc := makeImageSvc()
	svc.ProjectName = "stop-orphan-" + t.Name()
	t.Cleanup(func() { os.RemoveAll(naming.TempDir(svc.ProjectName)) })

	owned := map[string]string{
		naming.LabelManaged: "true",
		naming.LabelService: svc.Name,
		composeProjectLabel: DepComposeProjectNameFor(svc.ProjectName, svc.Name, false),
	}
	sharedScope := map[string]string{
		naming.LabelManaged: "true",
		naming.LabelService: svc.Name,
		composeProjectLabel: DepComposeProjectNameFor(svc.ProjectName, svc.Name, true),
	}
	otherProject := map[string]string{
		naming.LabelManaged: "true",
		naming.LabelService: svc.Name,
		composeProjectLabel: DepComposeProjectNameFor("other", svc.Name, false),
	}

	tests := []struct {
		name       string
		labels     map[string]string
		shared     bool
		inspectErr error
		wantRemove bool
		wantErr    bool
	}{
		{name: "raioz container for this dep is removed", labels: owned, wantRemove: true},
		{name: "shared dep matches the shared scope", labels: sharedScope, shared: true, wantRemove: true},
		{name: "same name from another project is kept", labels: otherProject},
		{name: "container started by hand is kept", labels: map[string]string{}},
		{name: "inspect error is reported", labels: owned, inspectErr: errors.New("timeout"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			removed := stubOrphanHooks(t, tt.labels, tt.inspectErr)
			s := svc
			s.SharedDep = tt.shared
			r := &ImageRunner{docker: &mocks.MockDockerRunner{
				DownWithContextFunc: func(context.Context, string) error {
					t.Error("no compose on disk: DownWithContext must not run")
					return nil
				},
			}}

			err := r.Stop(context.Background(), s)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Stop error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := len(*removed) == 1 && (*removed)[0] == s.ContainerName; got != tt.wantRemove {
				t.Errorf("removed = %v, want removal %v", *removed, tt.wantRemove)
			}
		})
	}
}
