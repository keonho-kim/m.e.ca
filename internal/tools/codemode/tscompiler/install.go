// Purpose: Publish and verify the compiler shipped in the current MECA binary.
// Pattern: Content-addressed installation under the private state directory.
// Usage: Compile resolves the worker under its process-wide admission slot.
// Related: devtools/cmd/tsbundle/main.go, internal/config/statefs/root.go.
package tscompiler

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/keonho-kim/meca/internal/config/statefs"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

//go:embed LICENSE
var license []byte

//go:embed NOTICE.txt
var notice []byte

// Compile serializes access. The kernel change time catches modifications
// even when a replacement restores the original size and modification time.
type identity struct {
	path   string
	device uint64
	inode  uint64
	change unix.Timespec
}

var verified identity

func identify(path string) (identity, error) {
	var stat unix.Stat_t
	if err := unix.Lstat(path, &stat); err != nil {
		return identity{}, err
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Mode&0777 != 0700 || stat.Uid != uint32(os.Geteuid()) {
		return identity{}, fault.New(diag.IntegrityFailed, diag.CompilerIntegrity)
	}
	return identity{path, uint64(stat.Dev), stat.Ino, stat.Ctim}, nil
}

func resolve(ctx context.Context) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, statefs.DirectoryName, "runtime")
	name := "typescript-7-" + digest
	path := filepath.Join(dir, name, "tsc")
	if verified.path == path {
		if current, err := identify(path); err == nil && current == verified {
			return path, nil
		}
	}
	if !filepath.IsAbs(home) {
		return "", fault.New(diag.IntegrityFailed, diag.CompilerIntegrity)
	}
	state, err := statefs.Open(filepath.Dir(dir))
	if err != nil {
		return "", err
	}
	defer state.Close()
	root, err := statefs.Open(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	lock, err := statefs.Lock(ctx, root)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		if err = install(ctx, root, name); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	} else if !info.IsDir() || info.Mode().Perm()&0022 != 0 {
		return "", fault.New(diag.IntegrityFailed, diag.CompilerIntegrity)
	}
	current, err := identify(path)
	if err != nil {
		return "", err
	}
	file, err := root.Open(name + "/tsc")
	if err != nil {
		return "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err = io.Copy(h, file); err != nil {
		return "", err
	}
	after, err := identify(path)
	if err != nil || current != after || hex.EncodeToString(h.Sum(nil)) != digest {
		return "", fault.New(diag.IntegrityFailed, diag.CompilerIntegrity)
	}
	verified = current
	return path, nil
}

func install(ctx context.Context, root *os.Root, name string) error {
	temp := ".ts7-" + rand.Text()
	if err := root.Mkdir(temp, 0700); err != nil {
		return err
	}
	defer root.RemoveAll(temp)
	for file, data := range map[string][]byte{"LICENSE": license, "NOTICE.txt": notice} {
		if err := root.WriteFile(temp+"/"+file, data, 0600); err != nil {
			return err
		}
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return err
	}
	defer reader.Close()
	out, err := root.OpenFile(temp+"/tsc", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, reader)
	if err = errors.Join(err, out.Close()); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return root.Rename(temp, name)
}
