package git

import (
	"context"
	"os"
	"testing"
)

func TestGetCommitSHA(t *testing.T) {
	// Every git call goes through runGit with its Dir set: a bare exec.Command
	// here ran in the package dir and wrote user.* into raioz's own .git/config.
	tmpDir := initLocalRepo(t, t.TempDir(), "main")

	// Test GetCommitSHA
	sha, err := GetCommitSHA(context.Background(), tmpDir)
	if err != nil {
		t.Errorf("GetCommitSHA() error = %v", err)
	}

	if sha == "" {
		t.Error("GetCommitSHA() returned empty string")
	}

	if len(sha) > 12 {
		t.Errorf("GetCommitSHA() returned SHA longer than 12 chars: %s", sha)
	}
}

func TestGetCommitSHA_NotGitRepo(t *testing.T) {
	// Create a temporary directory without git
	tmpDir, err := os.MkdirTemp("", "raioz-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Test with non-git directory
	_, err = GetCommitSHA(context.Background(), tmpDir)
	if err == nil {
		t.Error("GetCommitSHA() should return error for non-git directory")
	}
}
