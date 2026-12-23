package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Workspace struct {
	root string
}

type Entry struct {
	Name  string
	Path  string
	IsDir bool
	Size  int64
}

func Open(path string) (*Workspace, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("workspace path is empty")
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace path: %w", err)
	}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("stat workspace: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("workspace path is not a directory")
	}

	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace symlinks: %w", err)
	}

	return &Workspace{root: real}, nil
}

func (w *Workspace) Root() string {
	return w.root
}

// resolve checks lexical traversal and existing parent symlinks before an
// operation is allowed to access a path inside the workspace.
func (w *Workspace) resolve(name string) (string, error) {
	if w == nil || w.root == "" {
		return "", errors.New("workspace is not initialized")
	}
	if strings.TrimSpace(name) == "" {
		return "", errors.New("path is empty")
	}

	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) {
		return "", errors.New("absolute paths are not allowed")
	}

	target := filepath.Join(w.root, clean)
	rel, err := filepath.Rel(w.root, target)
	if err != nil {
		return "", err
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		if rel == "." {
			return "", errors.New("workspace root is not a file")
		}
		return "", errors.New("path escapes workspace")
	}

	parent := filepath.Dir(target)
	realParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("resolve parent path: %w", err)
		}
		return target, nil
	}

	realRel, err := filepath.Rel(w.root, realParent)
	if err != nil || realRel == ".." || strings.HasPrefix(realRel, ".."+string(filepath.Separator)) {
		return "", errors.New("path escapes workspace through a symlink")
	}

	return target, nil
}

func (w *Workspace) CreateFile(name string) error {
	path, err := w.resolve(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return file.Close()
}

func (w *Workspace) ReadFile(name string) ([]byte, error) {
	path, err := w.resolve(name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (w *Workspace) WriteFile(name string, data []byte) error {
	path, err := w.resolve(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (w *Workspace) List(name string) ([]Entry, error) {
	path := "."
	if name != "" && name != "." {
		var err error
		path, err = w.resolve(name)
		if err != nil {
			return nil, err
		}
	} else {
		path = w.root
	}

	items, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		info, err := item.Info()
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{
			Name:  item.Name(),
			Path:  filepath.Join(name, item.Name()),
			IsDir: item.IsDir(),
			Size:  info.Size(),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return entries, nil
}
