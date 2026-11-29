package git

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-git/go-billy/v6"
	"github.com/spf13/afero"
)

var (
	// ensure the adapter implements the billy contracts go-git needs.
	_ billy.Basic      = new(Fs)
	_ billy.Dir        = new(Fs)
	_ billy.Filesystem = new(Fs)
	_ billy.File       = new(file)
)

const (
	// tempFileMode mirrors billy's default for temporary files.
	tempFileMode os.FileMode = 0o600
	// maxTempAttempts bounds the uniqueness retry loop in [Fs.TempFile].
	maxTempAttempts = 10000
)

// Fs is a [billy.Filesystem] adapter over an [afero.Fs], so that go-git can
// operate on the same filesystem the rest of goship uses.
type Fs struct {
	a    afero.Fs
	root string
}

// NewFs creates a new Fs adapter over the given afero filesystem, rooted at
// that filesystem's base.
func NewFs(a afero.Fs) *Fs {
	return &Fs{a: a}
}

// --- billy.Basic -----------------------------------------------------------

// Create implements [billy.Basic].
func (f *Fs) Create(name string) (billy.File, error) {
	name, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	fl, err := f.a.Create(name)
	if err != nil {
		return nil, err
	}
	return &file{File: fl, name: name}, nil
}

// Open implements [billy.Basic].
func (f *Fs) Open(name string) (billy.File, error) {
	name, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	fl, err := f.a.Open(name)
	if err != nil {
		return nil, err
	}
	return &file{File: fl, name: name}, nil
}

// OpenFile implements [billy.Basic].
func (f *Fs) OpenFile(name string, flag int, perm fs.FileMode) (billy.File, error) {
	resolved, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	fl, err := f.a.OpenFile(resolved, flag, perm)
	if err != nil {
		return nil, err
	}
	return &file{File: fl, name: name}, nil
}

// Stat implements [billy.Basic].
func (f *Fs) Stat(name string) (fs.FileInfo, error) {
	resolved, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	return f.a.Stat(resolved)
}

// Rename implements [billy.Basic].
func (f *Fs) Rename(oldpath, newpath string) error {
	from, err := f.resolve(oldpath)
	if err != nil {
		return err
	}
	to, err := f.resolve(newpath)
	if err != nil {
		return err
	}
	return f.a.Rename(from, to)
}

// Remove implements [billy.Basic].
func (f *Fs) Remove(name string) error {
	resolved, err := f.resolve(name)
	if err != nil {
		return err
	}
	return f.a.Remove(resolved)
}

// Join implements [billy.Basic].
func (f *Fs) Join(elem ...string) string {
	return filepath.Join(elem...)
}

// --- billy.TempFile --------------------------------------------------------

// TempFile implements [billy.TempFile].
func (f *Fs) TempFile(dir, prefix string) (billy.File, error) {
	if dir == "" {
		if f.root != "" {
			dir = ".tmp"
		} else {
			dir = os.TempDir()
		}
	}

	var (
		fl      afero.File
		lastErr error
	)
	for range maxTempAttempts {
		name := f.Join(dir, prefix+nextSuffix())
		resolved, err := f.resolve(name)
		if err != nil {
			return nil, err
		}
		fl, err = f.a.OpenFile(resolved, os.O_RDWR|os.O_CREATE|os.O_EXCL, tempFileMode)
		if errors.Is(err, os.ErrExist) {
			lastErr = err
			continue
		}
		if err != nil {
			return nil, err
		}
		return &file{File: fl, name: name}, nil
	}
	return nil, lastErr
}

// --- billy.Dir -------------------------------------------------------------

// ReadDir implements [billy.Dir].
func (f *Fs) ReadDir(dir string) ([]fs.DirEntry, error) {
	resolved, err := f.resolve(dir)
	if err != nil {
		return nil, err
	}
	fis, err := afero.ReadDir(f.a, resolved)
	if err != nil {
		return nil, err
	}

	entries := make([]fs.DirEntry, len(fis))
	for i, fi := range fis {
		entries[i] = dirEntry{fi}
	}
	return entries, nil
}

// MkdirAll implements [billy.Dir].
func (f *Fs) MkdirAll(name string, perm fs.FileMode) error {
	resolved, err := f.resolve(name)
	if err != nil {
		return err
	}
	return f.a.MkdirAll(resolved, perm)
}

// --- billy.Symlink ---------------------------------------------------------

// Lstat implements [billy.Symlink], falling back to [Fs.Stat] when the
// underlying filesystem does not distinguish links from their targets.
func (f *Fs) Lstat(name string) (fs.FileInfo, error) {
	resolved, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	if l, ok := f.a.(afero.Lstater); ok {
		fi, _, err := l.LstatIfPossible(resolved)
		return fi, err
	}
	return f.a.Stat(resolved)
}

// Symlink implements [billy.Symlink]. Following billy's chroot contract,
// absolute targets are rewritten to be rooted under the adapter's base before
// being stored, relative targets are kept as provided, and the link itself
// must stay inside the root.
func (f *Fs) Symlink(target, link string) error {
	l, ok := f.a.(afero.Linker)
	if !ok {
		return afero.ErrNoSymlink
	}
	if f.root != "" && filepath.IsAbs(target) {
		target = filepath.Join(f.root, target)
	}
	resolved, err := f.resolve(link)
	if err != nil {
		return err
	}
	return l.SymlinkIfPossible(target, resolved)
}

// Readlink implements [billy.Symlink].
func (f *Fs) Readlink(link string) (string, error) {
	l, ok := f.a.(afero.LinkReader)
	if !ok {
		return "", afero.ErrNoReadlink
	}
	resolved, err := f.resolve(link)
	if err != nil {
		return "", err
	}
	return l.ReadlinkIfPossible(resolved)
}

// --- billy.Chroot ----------------------------------------------------------

// Chroot implements [billy.Chroot] by re-rooting the adapter at dir.
func (f *Fs) Chroot(dir string) (billy.Filesystem, error) {
	return &Fs{a: f.a, root: f.joinRoot(dir)}, nil
}

// Root implements [billy.Chroot].
func (f *Fs) Root() string {
	return f.root
}

// --- helpers ---------------------------------------------------------------

// resolve maps a path relative to the adapter's root onto the underlying
// filesystem. Paths that escape the root are rejected with
// [billy.ErrCrossedBoundary], mirroring billy's chroot contract so a Chroot
// actually contains files.
func (f *Fs) resolve(name string) (string, error) {
	if f.root == "" {
		return name, nil
	}
	if crossed(name) {
		return "", billy.ErrCrossedBoundary
	}
	return filepath.Join(f.root, name), nil
}

// joinRoot joins a path into the current root without boundary checking, used
// when establishing a deeper root.
func (f *Fs) joinRoot(name string) string {
	if f.root == "" {
		return filepath.Clean(name)
	}
	return filepath.Join(f.root, filepath.Clean(name))
}

// crossed reports whether a root-relative path escapes the root, mirroring
// billy's chroot boundary check.
func crossed(name string) bool {
	name = filepath.ToSlash(name)
	name = strings.TrimLeft(name, "/")
	name = path.Clean(name)
	return name == ".." || strings.HasPrefix(name, "../")
}

// file adapts an [afero.File] to [billy.File]. [afero.File] already provides
// every required method except a Stat that returns [fs.FileInfo], which is
// shadowed here.
type file struct {
	afero.File

	name string
}

// Name returns the path the file was opened at, as passed to [billy.Basic].
func (f *file) Name() string {
	return f.name
}

// Stat implements [billy.File] by widening [os.FileInfo] to [fs.FileInfo].
func (f *file) Stat() (fs.FileInfo, error) {
	return f.File.Stat()
}

// dirEntry adapts an [os.FileInfo] to [fs.DirEntry].
type dirEntry struct {
	os.FileInfo
}

// Name implements [fs.DirEntry].
func (d dirEntry) Name() string { return d.FileInfo.Name() }

// IsDir implements [fs.DirEntry].
func (d dirEntry) IsDir() bool { return d.FileInfo.IsDir() }

// Type implements [fs.DirEntry].
func (d dirEntry) Type() fs.FileMode { return d.Mode() }

// Info implements [fs.DirEntry].
func (d dirEntry) Info() (fs.FileInfo, error) { return d.FileInfo, nil }

// nextSuffix returns a base-36 random string, as used to disambiguate temp
// file names in [Fs.TempFile].
func nextSuffix() string {
	return strconv.FormatInt(int64(rand.IntN(1_000_000_000)), 36)
}
