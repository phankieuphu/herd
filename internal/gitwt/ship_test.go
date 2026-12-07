package gitwt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeWorktree(t *testing.T) {
	repo := t.TempDir()
	wtRoot := t.TempDir()

	mustGit := func(dir string, args ...string) {
		t.Helper()
		if _, err := git(dir, args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit(repo, "init")
	mustGit(repo, "config", "user.email", "test@example.com")
	mustGit(repo, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(repo, "add", ".")
	mustGit(repo, "commit", "-m", "init")

	wt, err := Add(repo, wtRoot, "herd/", "fix-auth")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt.Path, "auth.go"), []byte("package auth\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Dirty worktree must be refused
	if _, err := MergeWorktree(repo, wt.Path, wt.Branch); err == nil {
		t.Fatal("expected error for dirty worktree")
	}

	// Commit change in worktree, then merge
	mustGit(wt.Path, "add", ".")
	mustGit(wt.Path, "commit", "-m", "add auth")

	msg, err := MergeWorktree(repo, wt.Path, wt.Branch)
	if err != nil {
		t.Fatalf("MergeWorktree: %v", err)
	}
	if !strings.Contains(msg, "merged") {
		t.Fatalf("unexpected msg: %q", msg)
	}
	// File must now exist in main repo, and worktree + branch must be cleaned up
	if _, err := os.Stat(filepath.Join(repo, "auth.go")); err != nil {
		t.Fatalf("merged file missing in main repo: %v", err)
	}
	if _, err := os.Stat(wt.Path); !os.IsNotExist(err) {
		t.Fatalf("worktree path should be removed")
	}
	if BranchExists(repo, wt.Branch) {
		t.Fatalf("branch %s should be deleted after merge", wt.Branch)
	}
}
