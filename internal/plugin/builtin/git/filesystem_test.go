package git_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-billy/v6"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/plugin/builtin/git"
)

func TestNewRoot(t *testing.T) {
	t.Parallel()

	f := git.NewFs(afero.NewMemMapFs())
	assert.Empty(t, f.Root())
}

func TestReadWriteRoundtrip(t *testing.T) {
	t.Parallel()

	fs := git.NewFs(afero.NewMemMapFs())

	f, err := fs.Create("hello.txt")
	require.NoError(t, err)
	n, err := f.Write([]byte("hello, billy"))
	require.NoError(t, err)
	require.Equal(t, len("hello, billy"), n)
	require.NoError(t, f.Close())

	got, err := fs.Open("hello.txt")
	require.NoError(t, err)
	defer got.Close()

	fi, err := got.Stat()
	require.NoError(t, err)
	assert.EqualValues(t, len("hello, billy"), fi.Size())
	assert.True(t, fi.Mode().IsRegular())
	assert.False(t, filepath.IsAbs(fi.Name()))
}

func TestFileReadAt(t *testing.T) {
	t.Parallel()

	fs := git.NewFs(afero.NewMemMapFs())

	f, err := fs.Create("data.bin")
	require.NoError(t, err)
	_, err = f.Write([]byte("0123456789"))
	require.NoError(t, err)
	defer f.Close()

	var buf [5]byte
	n, err := f.ReadAt(buf[:], 3)
	require.NoError(t, err)
	require.Equal(t, 5, n)
	assert.Equal(t, "34567", string(buf[:]))
}

func TestDirMkdirReadDir(t *testing.T) {
	t.Parallel()

	fs := git.NewFs(afero.NewMemMapFs())
	require.NoError(t, fs.MkdirAll(filepath.Join("sub", "dir"), 0o755))

	for _, name := range []string{"a.txt", "b.txt"} {
		f, err := fs.Create(filepath.Join("sub", "dir", name))
		require.NoError(t, err)
		_, err = f.Write([]byte("x"))
		require.NoError(t, err)
		require.NoError(t, f.Close())
	}

	entries, err := fs.ReadDir(filepath.Join("sub", "dir"))
	require.NoError(t, err)
	require.Len(t, entries, 2)

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
		assert.False(t, entry.IsDir())
	}
	assert.ElementsMatch(t, []string{"a.txt", "b.txt"}, names)
}

func TestRenameRemove(t *testing.T) {
	t.Parallel()

	fs := git.NewFs(afero.NewMemMapFs())

	src, err := fs.Create("src.txt")
	require.NoError(t, err)
	_, err = src.Write([]byte("data"))
	require.NoError(t, err)
	require.NoError(t, src.Close())

	require.NoError(t, fs.Rename("src.txt", "dst.txt"))

	_, err = fs.Open("src.txt")
	require.Error(t, err)

	require.NoError(t, fs.Remove("dst.txt"))
	_, err = fs.Open("dst.txt")
	require.Error(t, err)
}

func TestTempFile(t *testing.T) {
	t.Parallel()

	fs := git.NewFs(afero.NewMemMapFs())

	first, err := fs.TempFile("", "goship")
	require.NoError(t, err)
	name := first.Name()
	require.NoError(t, first.Close())
	assert.Contains(t, name, "goship")

	second, err := fs.TempFile("", "goship")
	require.NoError(t, err)
	require.NotEqual(t, name, second.Name())
	require.NoError(t, second.Close())
}

func TestSymlinkUnsupported(t *testing.T) {
	t.Parallel()

	// MemMapFs has no symlink support, so the adapter must surface the
	// afero "not supported" errors rather than panicking.
	fs := git.NewFs(afero.NewMemMapFs())

	err := fs.Symlink("/dev/null", "link")
	require.ErrorIs(t, err, afero.ErrNoSymlink)

	_, err = fs.Readlink("link")
	require.ErrorIs(t, err, afero.ErrNoReadlink)
}

func TestChroot(t *testing.T) {
	t.Parallel()

	base := git.NewFs(afero.NewMemMapFs())
	require.NoError(t, base.MkdirAll("root/sub", 0o755))

	f, err := base.Create("root/outside.txt")
	require.NoError(t, err)
	_, err = f.Write([]byte("outside"))
	require.NoError(t, err)
	require.NoError(t, f.Close())

	chroot, err := base.Chroot("root")
	require.NoError(t, err)
	assert.Equal(t, "root", chroot.Root())

	// paths that escape the chroot are rejected with billy.ErrCrossedBoundary
	_, err = chroot.Open("..")
	require.ErrorIs(t, err, billy.ErrCrossedBoundary)

	// absolute paths are re-rooted under the chroot base, as billy does
	asserted, err := chroot.Open("/outside.txt")
	require.NoError(t, err)
	require.NoError(t, asserted.Close())

	// files written inside the chroot live under the base root
	g, err := chroot.Create("inside.txt")
	require.NoError(t, err)
	require.NoError(t, g.Close())

	inner, err := base.Open(filepath.Join("root", "inside.txt"))
	require.NoError(t, err)
	require.NoError(t, inner.Close())
}

func TestJoin(t *testing.T) {
	t.Parallel()

	fs := git.NewFs(afero.NewMemMapFs())
	assert.Equal(t, filepath.Join("a", "b", "c"), fs.Join("a", "b", "c"))
	assert.Equal(t, filepath.Join("a", "..", "c"), fs.Join("a", "..", "c"))
}

func TestImplementsInterfaces(t *testing.T) {
	t.Parallel()

	var (
		_ billy.Basic      = new(git.Fs)
		_ billy.Dir        = new(git.Fs)
		_ billy.Filesystem = new(git.Fs)
	)

	fs := git.NewFs(afero.NewMemMapFs())
	f, err := fs.Create("i.txt")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	_ = f
}

func TestOsSymlinkRoundtrip(t *testing.T) {
	t.Parallel()

	// OsFs supports the symlink helpers end-to-end.
	dir := t.TempDir()
	base := git.NewFs(afero.NewOsFs())

	target := filepath.Join(dir, "real.txt")
	source, err := os.Create(target)
	require.NoError(t, err)
	_, err = source.WriteString("link target")
	require.NoError(t, err)
	require.NoError(t, source.Close())

	// the adapter is rooted at "", so its paths are absolute already
	link := filepath.Join(dir, "soft")
	err = base.Symlink(target, link)
	if errors.Is(err, afero.ErrNoSymlink) {
		t.Skip("symlink support unavailable in this environment")
	}
	require.NoError(t, err)

	resolved, err := base.Readlink(link)
	require.NoError(t, err)
	assert.NotEmpty(t, resolved)
}
