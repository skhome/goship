package git

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/cache"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/storage/filesystem"
	"github.com/go-git/go-git/v6/storage/filesystem/dotgit"
	"github.com/sourcegraph/jsonrpc2"
	"github.com/spf13/afero"

	"github.com/skhome/goship/api/plugin/protocol"
)

const Name = "git"

type Plugin struct {
	workspacePath string
	fs            afero.Fs
	repo          *git.Repository
}

// NewPluginHandler creates a new protocol.Handler for the Git plugin.
func NewPluginHandler(fs afero.Fs) *protocol.Handler {
	p := &Plugin{fs: fs}

	return &protocol.Handler{
		// lifecycle messages
		Initialize: p.Initialize,
		Shutdown:   p.Shutdown,
		Exit:       p.Exit,
		// version
		Version: p.Version,
	}
}

// Initialize handles the `initialize` message for the plugin.
func (p *Plugin) Initialize(_ context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	// validate workspace path
	path, err := validateWorkspacePath(params.WorkspacePath)
	if err != nil {
		return nil, err
	}
	p.workspacePath = path

	// verify that workspace is an actual git repo
	repo, err := p.openAt(path)
	if err != nil {
		return nil, protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "workspace is not a git repository", err.Error())
	}
	p.repo = repo

	return &protocol.InitializeResult{
		PluginInfo: &protocol.PluginInfo{
			Name: Name,
		},
		Capabilities: protocol.PluginCapabilities{
			VersionProvider: &protocol.VersionProvider{
				ProvidesVersionControlData: true,
			},
		},
	}, nil
}

// Shutdown handles the `shutdown` message for the plugin.
func (p *Plugin) Shutdown(_ context.Context) error {
	return nil
}

// Exit handles the `exit` notification for the plugin.
func (p *Plugin) Exit(_ context.Context) {
}

// Version handles the `prepare/version` message for the plugin.
func (p *Plugin) Version(_ context.Context, _ *protocol.VersionParams) (*protocol.VersionResult, error) {
	if p.repo == nil {
		return &protocol.VersionResult{}, nil
	}

	result := new(protocol.VersionResult)

	head, err := p.repo.Head()
	if err != nil {
		if !errors.Is(err, plumbing.ErrReferenceNotFound) {
			return nil, err
		}
		return result, nil
	}

	p.collectCommitInfo(result, head)
	p.collectBranchInfo(result, head)
	p.collectTagInfo(result, head)
	p.collectWorktreeState(result)
	p.collectVersions(result, head)

	return result, nil
}

func (p *Plugin) collectCommitInfo(version *protocol.VersionResult, ref *plumbing.Reference) {
	if commit, tag, err := p.resolveCommit(ref); err == nil {
		version.Commit = commit.Hash.String()
		version.Committer = &protocol.Identity{
			Name:  commit.Committer.Name,
			Email: commit.Committer.Email,
			When:  commit.Committer.When.UTC().Format(time.RFC3339),
		}
		version.Author = &protocol.Identity{
			Name:  commit.Author.Name,
			Email: commit.Author.Email,
			When:  commit.Author.When.UTC().Format(time.RFC3339),
		}
		if tag != nil {
			version.Tagger = &protocol.Identity{
				Name:  tag.Tagger.Name,
				Email: tag.Tagger.Email,
				When:  tag.Tagger.When.UTC().UTC().Format(time.RFC3339),
			}
		}
	}
}

func (p *Plugin) collectBranchInfo(version *protocol.VersionResult, ref *plumbing.Reference) {
	if ref.Name().IsBranch() {
		version.Branch = ref.Name().Short()
	}
}

func (p *Plugin) collectTagInfo(version *protocol.VersionResult, ref *plumbing.Reference) {
	if ref.Name().IsTag() {
		version.Tag = ref.Name().Short()
	}
}

func (p *Plugin) collectWorktreeState(version *protocol.VersionResult) {
	if worktree, err := p.repo.Worktree(); err == nil {
		if status, err := worktree.Status(); err == nil {
			version.Dirty = !status.IsClean()
		}
	}
}

// versionTag pairs a semver tag with the position of its commit in the
// reachability order, so equal versions can be ordered by graph position.
type versionTag struct {
	version *semver.Version
	pos     int
}

func (p *Plugin) collectVersions(version *protocol.VersionResult, head *plumbing.Reference) {
	reachable, err := p.reachableCommits(head)
	if err != nil || len(reachable) == 0 {
		return
	}

	tags := p.reachableVersionTags(reachable)
	if len(tags) == 0 {
		return
	}

	current := tags[0]
	// A HEAD checked out on a semver tag pins the current version to that
	// tag; any other checkout (branch, detached, non-semver tag) falls back
	// to the highest reachable semver tag.
	if head.Name().IsTag() {
		if parsed, err := semver.NewVersion(head.Name().Short()); err == nil {
			current = versionTag{version: parsed}
		}
	}
	version.CurrentVersion = current.version.Original()

	for _, tag := range tags {
		// The first tag below the current version, or an equal version
		// attached to a different commit (e.g. a re-tagged build), is
		// the previous version.
		if tag.version.LessThan(current.version) ||
			(tag.version.Equal(current.version) && tag.pos != current.pos && tag.version.Original() != current.version.Original()) {
			version.PreviousVersion = tag.version.Original()
			return
		}
	}
}

func (p *Plugin) reachableVersionTags(reachable []plumbing.Hash) []versionTag {
	pos := make(map[plumbing.Hash]int, len(reachable))
	for index, hash := range reachable {
		pos[hash] = index
	}

	tags := make([]versionTag, 0)
	refs, err := p.repo.Tags()
	if err != nil {
		return nil
	}
	if err := refs.ForEach(func(ref *plumbing.Reference) error {
		hash := ref.Hash()
		// If the ref targets a tag object (annotated tag), peel it down to
		// the commit; otherwise the ref already targets the commit (lightweight).
		if tagObj, terr := p.repo.TagObject(hash); terr == nil {
			commit, cerr := tagObj.Commit()
			if cerr != nil {
				return cerr
			}
			hash = commit.Hash
		}
		index, ok := pos[hash]
		if !ok {
			return nil
		}
		if v, err := semver.NewVersion(ref.Name().Short()); err == nil {
			tags = append(tags, versionTag{version: v, pos: index})
		}
		return nil
	}); err != nil {
		return nil
	}

	slices.SortFunc(tags, func(a, b versionTag) int {
		switch a.version.Compare(b.version) {
		case -1:
			return 1
		case 1:
			return -1
		default:
			return a.pos - b.pos
		}
	})
	return tags
}

func (p *Plugin) reachableCommits(ref *plumbing.Reference) ([]plumbing.Hash, error) {
	commit, _, err := p.resolveCommit(ref)
	if err != nil {
		return nil, err
	}

	reachable := make([]plumbing.Hash, 0)
	commits := object.NewCommitPreorderIter(commit, nil, nil)
	for {
		next, err := commits.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		reachable = append(reachable, next.Hash)
	}
	return reachable, nil
}

func (p *Plugin) openAt(base string) (*git.Repository, error) {
	fs := NewFs(p.fs)
	path := base
	for {
		dot, err := fs.Chroot(filepath.Join(path, ".git"))
		if err != nil {
			return nil, err
		}
		if info, statErr := dot.Stat(""); statErr == nil && info.IsDir() {
			st := filesystem.NewStorageWithOptions(
				dotgit.NewRepositoryFilesystem(dot, dot),
				cache.NewObjectLRUDefault(),
				filesystem.Options{},
			)
			wt, err := fs.Chroot(path)
			if err != nil {
				return nil, err
			}
			return git.Open(st, wt)
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return nil, statErr
		}
		parent := filepath.Dir(path)
		if parent == path {
			// reached filesystem root
			return nil, git.ErrRepositoryNotExists
		}
		path = parent
	}
}

func (p *Plugin) resolveCommit(ref *plumbing.Reference) (*object.Commit, *object.Tag, error) {
	if tag, err := p.repo.TagObject(ref.Hash()); err == nil {
		commit, err := tag.Commit()
		if err != nil {
			return nil, tag, err
		}
		return commit, tag, nil
	}
	commit, err := p.repo.CommitObject(ref.Hash())
	return commit, nil, err
}

func validateWorkspacePath(path string) (string, error) {
	if path == "" {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "missing workspace path", nil)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid workspace path", path)
	}
	return absPath, err
}
