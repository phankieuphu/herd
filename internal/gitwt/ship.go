package gitwt

import (
	"errors"
	"fmt"
	"strings"
)

// MergeWorktree merges a clean worktree's branch into the main repository's
// current branch, then removes the worktree and deletes the merged branch.
func MergeWorktree(repo, wtPath, branch string) (string, error) {
	if repo == "" || wtPath == "" || branch == "" {
		return "", errors.New("missing repo, worktree path, or branch")
	}
	if Dirty(wtPath) {
		return "", errors.New("worktree has uncommitted changes; commit them before merging")
	}
	if Dirty(repo) {
		return "", errors.New("main repository has uncommitted changes; commit or stash them first")
	}
	target := Branch(repo)
	if target == "" {
		return "", errors.New("main repository is in detached HEAD state")
	}
	if target == branch {
		return "", fmt.Errorf("main repository is already on branch %s", branch)
	}
	if _, err := git(repo, "merge", "--no-ff", branch, "-m", fmt.Sprintf("Merge %s into %s", branch, target)); err != nil {
		// Abort any conflicted merge so the main repo is never left broken.
		_, _ = git(repo, "merge", "--abort")
		return "", fmt.Errorf("merge conflict (aborted): %w", err)
	}
	if _, err := Remove(repo, wtPath, branch, false); err != nil {
		return fmt.Sprintf("merged %s into %s (cleanup warning: %v)", branch, target, err), nil
	}
	return fmt.Sprintf("merged %s into %s & removed worktree", branch, target), nil
}

// PRScript returns a shell script for a tmux popup that pushes the current
// branch and opens a GitHub pull request via the gh CLI.
func PRScript(branch string) string {
	b := branch
	if b == "" {
		b = "$(git symbolic-ref --short -q HEAD)"
	} else {
		b = "'" + strings.ReplaceAll(b, "'", `'\''`) + "'"
	}
	return `if ! command -v gh >/dev/null 2>&1; then ` +
		`printf '\033[31mgh CLI not found.\033[0m Install it from https://cli.github.com\n'; ` +
		`printf '\nPress Enter to close…'; read _; exit 1; fi; ` +
		`BR=` + b + `; ` +
		`if [ -n "$(git status --porcelain)" ]; then ` +
		`printf '\033[33mNote: worktree has uncommitted changes.\033[0m\n'; git status --short; echo; fi; ` +
		`printf '\033[1mPushing %s…\033[0m\n' "$BR"; ` +
		`git push -u origin "$BR" && gh pr create --fill; ` +
		`printf '\nPress Enter to close…'; read _`
}
