package git_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/cache"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/storage/filesystem"
	"github.com/go-git/go-git/v6/storage/filesystem/dotgit"
	"github.com/sourcegraph/jsonrpc2"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin/builtin/git"
)

func init() {
	// disable host git config so commit auto-signing (commit.gpgsign) does
	// not depend on the machine running the tests
	os.Setenv("GIT_CONFIG_GLOBAL", "")
	os.Setenv("GIT_CONFIG_SYSTEM", "")
}

func TestInitialize(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultBranch := "main"

	tests := []struct {
		name        string
		setupFs     func(t *testing.T, fs afero.Fs)
		params      *protocol.InitializeParams
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, res *protocol.InitializeResult)
	}{
		{
			name: "success",
			setupFs: func(t *testing.T, fs afero.Fs) {
				initRepository(t, fs, defaultWorkspace, defaultBranch)
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, res *protocol.InitializeResult) {
				require.NotNil(t, res)
				require.NotNil(t, res.PluginInfo)
				assert.Equal(t, git.Name, res.PluginInfo.Name)
				require.NotNil(t, res.Capabilities.VersionProvider)
				assert.True(t, res.Capabilities.VersionProvider.ProvidesVersionControlData)
			},
		},
		{
			name:   "missing workspace path",
			params: &protocol.InitializeParams{},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr)
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "missing workspace path", respErr.Message)
			},
		},
		{
			name:   "workspace path does not exist",
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr)
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "workspace is not a git repository", respErr.Message)
			},
		},
		{
			name: "workspace path missing inside a repository",
			setupFs: func(t *testing.T, fs afero.Fs) {
				initRepository(t, fs, defaultWorkspace, defaultBranch)
			},
			params: &protocol.InitializeParams{
				WorkspacePath: filepath.Join(defaultWorkspace, "missing-subdir"),
			},
			checkResult: func(t *testing.T, res *protocol.InitializeResult) {
				require.NotNil(t, res)
			},
		},
		{
			name: "workspace is not a git repository",
			setupFs: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr)
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "workspace is not a git repository", respErr.Message)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare workspace
			fs := afero.NewMemMapFs()
			if tt.setupFs != nil {
				tt.setupFs(t, fs)
			}

			h := git.NewPluginHandler(fs)
			res, err := h.Initialize(t.Context(), tt.params)

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, res)
			}
		})
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultBranch := "main"
	defaultAuthor := &object.Signature{Name: "anton.author", Email: "anton@localhgost", When: time.Date(2026, 11, 28, 8, 10, 0, 0, time.UTC)}
	defaultCommitter := &object.Signature{Name: "charles.committer", Email: "charles@localhost", When: time.Date(2026, 11, 28, 9, 20, 0, 0, time.UTC)}
	defaultTagger := &object.Signature{Name: "tim.tagger", Email: "tim@localhost", When: time.Date(2026, 11, 28, 10, 30, 0, 0, time.UTC)}

	tests := []struct {
		name        string
		setup       func(t *testing.T, fs afero.Fs)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, version *protocol.VersionResult)
	}{
		{
			name: "empty repository",
			// (no commits)
			setup: func(t *testing.T, fs afero.Fs) {
				initRepository(t, fs, defaultWorkspace, defaultBranch)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				require.NotNil(t, version)
				assert.Equal(t, &protocol.VersionResult{}, version)
			},
		},
		{
			name: "commit data from branch",
			//         A (HEAD -> main)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.NotEmpty(t, version.Commit, "expected commit hash to not be empty")
				require.NotNil(t, version.Author, "expected author to be present")
				assert.Equal(t, defaultAuthor.Name, version.Author.Name)
				assert.Equal(t, defaultAuthor.Email, version.Author.Email)
				assert.Equal(t, defaultAuthor.When.UTC().Format(time.RFC3339), version.Author.When)
				require.NotNil(t, version.Committer, "expected committer to be present")
				assert.Equal(t, defaultCommitter.Name, version.Committer.Name)
				assert.Equal(t, defaultCommitter.Email, version.Committer.Email)
				assert.Equal(t, defaultCommitter.When.UTC().Format(time.RFC3339), version.Committer.When)
				assert.Nil(t, version.Tagger, "expected tagger to be empty")
				assert.Equal(t, defaultBranch, version.Branch)
				assert.Empty(t, version.Tag, "expected tag to be empty")
			},
		},
		{
			name: "commit data from tag",
			//         A (HEAD -> v1.0.0)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
				repo.tag(t, "v1.0.0", nil)
				repo.switchToTag(t, "v1.0.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.NotEmpty(t, version.Commit, "expected commit hash to not be empty")
				require.NotNil(t, version.Author, "expected author to be present")
				assert.Equal(t, defaultAuthor.Name, version.Author.Name)
				assert.Equal(t, defaultAuthor.Email, version.Author.Email)
				assert.Equal(t, defaultAuthor.When.UTC().Format(time.RFC3339), version.Author.When)
				require.NotNil(t, version.Committer, "expected committer to be present")
				assert.Equal(t, defaultCommitter.Name, version.Committer.Name)
				assert.Equal(t, defaultCommitter.Email, version.Committer.Email)
				assert.Equal(t, defaultCommitter.When.UTC().Format(time.RFC3339), version.Committer.When)
				assert.Nil(t, version.Tagger, "expected tagger to be empty")
				assert.Empty(t, version.Branch, "expected branch to be empty")
				assert.Equal(t, "v1.0.0", version.Tag)
			},
		},
		{
			name: "commit data from annotated tag",
			//         A (HEAD -> v1.0.0)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
				repo.tag(t, "v1.0.0", &gogit.CreateTagOptions{Message: "release v1.0.0", Tagger: defaultTagger})
				repo.switchToTag(t, "v1.0.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.NotEmpty(t, version.Commit, "expected commit hash to not be empty")
				require.NotNil(t, version.Author, "expected author to be present")
				assert.Equal(t, defaultAuthor.Name, version.Author.Name)
				assert.Equal(t, defaultAuthor.Email, version.Author.Email)
				assert.Equal(t, defaultAuthor.When.UTC().Format(time.RFC3339), version.Author.When)
				require.NotNil(t, version.Committer, "expected committer to be present")
				assert.Equal(t, defaultCommitter.Name, version.Committer.Name)
				assert.Equal(t, defaultCommitter.Email, version.Committer.Email)
				assert.Equal(t, defaultCommitter.When.UTC().Format(time.RFC3339), version.Committer.When)
				require.NotNil(t, version.Tagger, "expected tagger to be preseent")
				assert.Equal(t, defaultTagger.Name, version.Tagger.Name)
				assert.Equal(t, defaultTagger.Email, version.Tagger.Email)
				assert.Equal(t, defaultTagger.When.UTC().Format(time.RFC3339), version.Tagger.When)
				assert.Empty(t, version.Branch, "expected branch to be empty")
				assert.Equal(t, "v1.0.0", version.Tag)
			},
		},
		{
			name: "commit data from detached head",
			//         A (HEAD)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
				head, err := repo.repo.Head()
				require.NoError(t, err)
				repo.detachTo(t, head.Hash())
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.NotEmpty(t, version.Commit, "expected commit hash to not be empty")
				require.NotNil(t, version.Author, "expected author to be present")
				assert.Equal(t, defaultAuthor.Name, version.Author.Name)
				assert.Equal(t, defaultAuthor.Email, version.Author.Email)
				assert.Equal(t, defaultAuthor.When.UTC().Format(time.RFC3339), version.Author.When)
				require.NotNil(t, version.Committer, "expected committer to be present")
				assert.Equal(t, defaultCommitter.Name, version.Committer.Name)
				assert.Equal(t, defaultCommitter.Email, version.Committer.Email)
				assert.Equal(t, defaultCommitter.When.UTC().Format(time.RFC3339), version.Committer.When)
				assert.Nil(t, version.Tagger, "expected tagger to be empty")
				assert.Empty(t, version.Branch, "expected branch to be empty")
				assert.Empty(t, version.Tag, "expected tag to be empty")
			},
		},
		{
			name: "worktree state clean",
			//         A (HEAD -> main)   (untracked file: extra.md)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
				repo.addFile(t, filepath.Join(defaultWorkspace, "README.md"), "TEST")
				repo.stageFile(t, filepath.Join(defaultWorkspace, "README.md"))
				repo.commit(t, "adds README", defaultAuthor, defaultCommitter, false, false)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.False(t, version.Dirty)
			},
		},
		{
			name: "worktree state unstaged",
			//         A (HEAD -> main)   (untracked file)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
				repo.addFile(t, filepath.Join(defaultWorkspace, "README.md"), "TEST")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.True(t, version.Dirty)
			},
		},
		{
			name: "worktree state unstaged",
			//         A (HEAD -> main)   (staged file)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, true, true)
				repo.addFile(t, filepath.Join(defaultWorkspace, "README.md"), "TEST")
				repo.stageFile(t, filepath.Join(defaultWorkspace, "README.md"))
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.True(t, version.Dirty)
			},
		},
		{
			name: "versions - branch,direct,simple",
			//       A --- B (HEAD: main)
			//       |     |
			//    v1.0.0 v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,direct,simple",
			//       A --- B (HEAD: v1.1.0)
			//       |     |
			//    v1.0.0 v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
				repo.switchToTag(t, "v1.1.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - detached,direct,simple",
			//       A --- B (HEAD: B)
			//       |     |
			//    v1.0.0 v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
				head, err := repo.repo.Head()
				require.NoError(t, err)
				repo.detachTo(t, head.Hash())
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,direct,annotated",
			//       A --- B (HEAD: main)
			//       |     |
			//    v1.0.0 v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", &gogit.CreateTagOptions{Message: "release v1.0.0", Tagger: defaultTagger})
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", &gogit.CreateTagOptions{Message: "release v1.1.0", Tagger: defaultTagger})
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,direct,annotated",
			//       A --- B (HEAD: v1.1.0)
			//       |     |
			//    v1.0.0 v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", &gogit.CreateTagOptions{Message: "release v1.0.0", Tagger: defaultTagger})
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", &gogit.CreateTagOptions{Message: "release v1.1.0", Tagger: defaultTagger})
				repo.switchToTag(t, "v1.1.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - detached,direct,annotated",
			//       A --- B (HEAD: B)
			//       |     |
			//    v1.0.0 v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", &gogit.CreateTagOptions{Message: "release v1.0.0", Tagger: defaultTagger})
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", &gogit.CreateTagOptions{Message: "release v1.1.0", Tagger: defaultTagger})
				head, err := repo.repo.Head()
				require.NoError(t, err)
				repo.detachTo(t, head.Hash())
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,direct,ahead,simple",
			//         A --- B --- C (HEAD: v1.1.0)
			//         |     |     |
			//      v1.0.0 v1.1.0 v1.2.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.2.0", nil)
				repo.switchToTag(t, "v1.1.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,direct,ahead,annotated",
			//         A --- B --- C (HEAD: v1.1.0)
			//         |     |     |
			//      v1.0.0 v1.1.0 v1.2.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", &gogit.CreateTagOptions{Message: "release v1.0.0", Tagger: defaultTagger})
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", &gogit.CreateTagOptions{Message: "release v1.1.0", Tagger: defaultTagger})
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.2.0", &gogit.CreateTagOptions{Message: "release v1.2.0", Tagger: defaultTagger})
				repo.switchToTag(t, "v1.1.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,lowest,no-prev,simple",
			//         A --- B --- C (HEAD: v1.0.0)
			//         |
			//      v1.0.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.switchToTag(t, "v1.0.0")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.0.0", version.CurrentVersion)
				assert.Empty(t, version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,direct,ignore-cur,simple",
			//         A --- B --- C (HEAD: main)
			//         |     |     |
			//      v1.0.0 v1.1.0 extra
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "extra", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,direct,ignore-prev,simple",
			//         A --- B --- C (HEAD: main)
			//         |     |     |
			//      v1.0.0 extra v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "extra", nil)
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,no-semver,simple",
			//     A --- B (HEAD: main)
			//     |     |
			//  extra hotfix
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "extra", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "hotfix", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Empty(t, version.CurrentVersion)
				assert.Empty(t, version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,direct,ignore-cur,simple",
			//         A --- B --- C (HEAD: extra)
			//         |     |     |
			//      v1.0.0 v1.1.0 extra
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", nil)
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "extra", nil)
				repo.switchToTag(t, "extra")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - tag,direct,ignore-cur,annotated",
			//         A --- B --- C (HEAD: extra)
			//         |     |     |
			//      v1.0.0 v1.1.0 extra
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", &gogit.CreateTagOptions{Message: "release v1.0.0", Tagger: defaultTagger})
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.1.0", &gogit.CreateTagOptions{Message: "release v1.1.0", Tagger: defaultTagger})
				repo.commit(t, "third commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "extra", &gogit.CreateTagOptions{Message: "something extra", Tagger: defaultTagger})
				repo.switchToTag(t, "extra")
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,direct,single,simple",
			//         A --- B (HEAD: main)
			//               |
			//            v1.0.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.0.0", version.CurrentVersion)
				assert.Empty(t, version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,direct,multiple,simple",
			//         A --- B (HEAD: main)
			//               |
			//         v1.0.0,v1.1.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.commit(t, "first commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.tag(t, "v1.1.0", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.1.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,prerelease,simple",
			//     A --- B (HEAD: main)
			//     |     |
			// v1.0.0-rc.1 v1.0.0
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0-rc.1", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.0.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0-rc.1", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,build-metadata,simple",
			//     A --- B (HEAD: main)
			//     |     |
			// v1.0.0+build.1 v1.0.0+build.2
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0+build.1", nil)
				repo.commit(t, "second commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0+build.2", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v1.0.0+build.2", version.CurrentVersion)
				assert.Equal(t, "v1.0.0+build.1", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,merge,simple",
			// main   A(v1.3.0) --- B(v2.0.0) --- D (2.0.1) (HEAD: main)
			//                  \               /
			// 1.x               \- C(v1.3.1) -/
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.3.0", nil)
				repo.switchToBranch(t, "1.x", true)
				repo.commit(t, "fix on maintenance branch", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.3.1", nil)
				repo.switchToBranch(t, defaultBranch, false)
				repo.commit(t, "new feature on main branch", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v2.0.0", nil)
				repo.merge(t, "1.x", false)
				repo.tag(t, "v2.0.1", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v2.0.1", version.CurrentVersion)
				assert.Equal(t, "v2.0.0", version.PreviousVersion)
			},
		},
		{
			name: "versions - branch,merge,unmerged-tag-ignored",
			// main   A(v1.0.0) --- C(v2.0.0) (HEAD: main)
			//          \
			// 1.x     B(v9.9.9)
			setup: func(t *testing.T, fs afero.Fs) {
				repo := initRepository(t, fs, defaultWorkspace, defaultBranch)
				repo.commit(t, "initial commit", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v1.0.0", nil)
				repo.switchToBranch(t, "1.x", true)
				repo.commit(t, "release on unmerged branch", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v9.9.9", nil)
				repo.switchToBranch(t, defaultBranch, false)
				repo.commit(t, "new version on main", defaultAuthor, defaultCommitter, false, true)
				repo.tag(t, "v2.0.0", nil)
			},
			checkResult: func(t *testing.T, version *protocol.VersionResult) {
				assert.Equal(t, "v2.0.0", version.CurrentVersion)
				assert.Equal(t, "v1.0.0", version.PreviousVersion)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare workspace
			fs := afero.NewMemMapFs()
			if tt.setup != nil {
				tt.setup(t, fs)
			}

			h := git.NewPluginHandler(fs)
			_, err := h.Initialize(t.Context(), &protocol.InitializeParams{WorkspacePath: defaultWorkspace})
			require.NoError(t, err)

			res, err := h.Version(t.Context(), &protocol.VersionParams{})

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, res)
			}
		})
	}
}

type TestRepository struct {
	fs   afero.Fs
	repo *gogit.Repository
}

func initRepository(t *testing.T, fs afero.Fs, path, defaultBranch string) *TestRepository {
	t.Helper()

	require.NoError(t, fs.MkdirAll(filepath.Join(path, ".git"), 0o755))

	base := git.NewFs(fs)
	dot, err := base.Chroot(filepath.Join(path, ".git"))
	require.NoError(t, err)

	st := filesystem.NewStorageWithOptions(
		dotgit.NewRepositoryFilesystem(dot, dot),
		cache.NewObjectLRUDefault(),
		filesystem.Options{},
	)

	wt, err := base.Chroot(path)
	require.NoError(t, err)

	repo, err := gogit.Init(st, gogit.WithWorkTree(wt), gogit.WithDefaultBranch(plumbing.NewBranchReferenceName(defaultBranch)))
	require.NoError(t, err)

	return &TestRepository{fs: fs, repo: repo}
}

func (r *TestRepository) addFile(t *testing.T, path, content string) {
	t.Helper()

	dir := filepath.Dir(path)
	if dir != "." {
		require.NoError(t, r.fs.MkdirAll(dir, 0o755))
	}

	f, err := r.fs.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	require.NoError(t, err)

	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())
}

func (r *TestRepository) stageFile(t *testing.T, path string) {
	wt, err := r.repo.Worktree()
	require.NoError(t, err)

	_, err = wt.Add(path)
	require.NoError(t, err)
}

func (r *TestRepository) commit(t *testing.T, message string, author, committer *object.Signature, all, allowEmpty bool) {
	t.Helper()

	wt, err := r.repo.Worktree()
	require.NoError(t, err)

	_, err = wt.Commit(message, &gogit.CommitOptions{
		Author:            author,
		Committer:         committer,
		Signer:            nil,
		All:               all,
		AllowEmptyCommits: allowEmpty,
	})
	require.NoError(t, err)
}

func (r *TestRepository) tag(t *testing.T, name string, opts *gogit.CreateTagOptions) {
	t.Helper()

	head, err := r.repo.Head()
	require.NoError(t, err)

	_, err = r.repo.CreateTag(name, head.Hash(), opts)
	require.NoError(t, err)
}

func (r *TestRepository) switchToBranch(t *testing.T, name string, create bool) {
	t.Helper()

	wt, err := r.repo.Worktree()
	require.NoError(t, err)

	opts := &gogit.CheckoutOptions{
		Create: create,
		Branch: plumbing.NewBranchReferenceName(name),
		Keep:   true,
	}
	require.NoError(t, wt.Checkout(opts))
}

func (r *TestRepository) switchToTag(t *testing.T, name string) {
	t.Helper()

	wt, err := r.repo.Worktree()
	require.NoError(t, err)

	opts := &gogit.CheckoutOptions{
		Branch: plumbing.NewTagReferenceName(name),
		Keep:   true,
	}
	require.NoError(t, wt.Checkout(opts))

	// checkout does not update HEAD when switching to a tag automatically
	require.NoError(t, r.repo.Storer.SetReference(
		plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewTagReferenceName(name)),
	))
}

func (r *TestRepository) detachTo(t *testing.T, hash plumbing.Hash) {
	t.Helper()

	wt, err := r.repo.Worktree()
	require.NoError(t, err)

	opts := &gogit.CheckoutOptions{
		Hash: hash,
		Keep: true,
	}
	require.NoError(t, wt.Checkout(opts))
}

func (r *TestRepository) merge(t *testing.T, name string, fastForward bool) {
	t.Helper()

	ref, err := r.repo.Reference(plumbing.NewBranchReferenceName(name), false)
	require.NoError(t, err)

	if fastForward {
		opts := gogit.MergeOptions{
			Strategy: gogit.FastForwardMerge,
		}
		require.NoError(t, r.repo.Merge(*ref, opts))
		return
	}

	// No-FF merge: go-git v6 has no built-in merge-commit strategy, so the
	// merge commit is constructed manually. Under the "no conflicts" test
	// assumption the merge result tree is the branch tip's tree.
	head, err := r.repo.Storer.Reference(plumbing.HEAD)
	require.NoError(t, err)
	require.Equal(t, plumbing.SymbolicReference, head.Type(), "no-ff merge requires HEAD to be on a branch")

	branch := head.Target()
	require.True(t, branch.IsBranch(), "no-ff merge requires HEAD to be on a branch")

	branchRef, err := r.repo.Storer.Reference(branch)
	require.NoError(t, err)

	headCommit, err := r.repo.CommitObject(branchRef.Hash())
	require.NoError(t, err)

	branchCommit, err := r.repo.CommitObject(ref.Hash())
	require.NoError(t, err)

	branchTree, err := branchCommit.Tree()
	require.NoError(t, err)

	commit := &object.Commit{
		TreeHash:     branchTree.Hash,
		ParentHashes: []plumbing.Hash{headCommit.Hash, branchCommit.Hash},
		Author:       headCommit.Author,
		Committer:    headCommit.Committer,
		Message:      fmt.Sprintf("Merge branch '%s'", name),
	}

	enc := r.repo.Storer.NewEncodedObject()
	require.NoError(t, commit.Encode(enc))
	mergeHash, err := r.repo.Storer.SetEncodedObject(enc)
	require.NoError(t, err)

	require.NoError(t, r.repo.Storer.SetReference(plumbing.NewHashReference(branch, mergeHash)))
}
