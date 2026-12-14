package sessionmanager

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/aoagents/agent-orchestrator/backend/internal/domain"
	"github.com/aoagents/agent-orchestrator/backend/internal/errors"
	"github.com/aoagents/agent-orchestrator/backend/internal/ports"
	aoprocess "github.com/aoagents/agent-orchestrator/backend/internal/process"
)

var ErrReviewPath = errors.New("invalid review checkout")

func registeredReviewPath(ctx context.Context, root, path string) (string, error) {
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "\r\n") {
		return "", errors.Errorf("%w: use an absolute path from git worktree list", ErrReviewPath)
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", errors.Errorf("%w: %v", ErrReviewPath, err)
	}
	raw, err := aoprocess.CommandContext(ctx, "git", "-C", root, "worktree", "list", "--porcelain", "-z").Output()
	if err != nil {
		return "", errors.Errorf("%w: cannot list project worktrees: %v", ErrReviewPath, err)
	}
	for _, record := range strings.Split(string(raw), "\x00\x00") {
		first, _, _ := strings.Cut(record, "\x00")
		name, ok := strings.CutPrefix(first, "worktree ")
		if !ok || filepath.Clean(name) != target {
			continue
		}
		common, ok := spawnGitSingleLine(ctx, root, "rev-parse", "--path-format=absolute", "--git-common-dir")
		other, valid := spawnGitSingleLine(ctx, target, "rev-parse", "--path-format=absolute", "--git-common-dir")
		top, worktree := spawnGitSingleLine(ctx, target, "rev-parse", "--show-toplevel")
		if ok && valid && worktree && common == other && top == target {
			return target, nil
		}
		break
	}
	return "", errors.Errorf("%w: %q is not a live worktree of %q", ErrReviewPath, path, root)
}

func reviewSession(rec domain.SessionRecord) bool {
	return ports.IsReviewDirectory(rec.ProjectID, rec.Metadata.WorkspacePath) ||
		(rec.Metadata.WorkspacePath == "" && rec.Metadata.WorkspaceRepoPath != "" && rec.Metadata.Branch == "" && rec.Metadata.ImportSource == nil && !rec.BorrowsWorkspace())
}
