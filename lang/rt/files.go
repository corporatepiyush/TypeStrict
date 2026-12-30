package rt

import (
	"bufio"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
)

// Append adds text at the end of a file.
func (h File) Append(text string) IO[Unit] {
	return func(env Env) (Unit, any) {
		if h.mu != nil {
			h.mu.Lock()
			defer h.mu.Unlock()
		}
		if !h.appendOnly {
			if _, err := h.f.Seek(0, io.SeekEnd); err != nil {
				return Unit{}, fileError(err)
			}
		}
		if _, err := h.f.WriteString(text); err != nil {
			return Unit{}, fileError(err)
		}
		return Unit{}, nil
	}
}

// Exists reports whether a path is there.
func Exists(path string) IO[bool] {
	return func(env Env) (bool, any) {
		root, err := sandbox()
		if err != nil {
			return false, fileError(err)
		}
		if _, err = root.Stat(path); err == nil {
			return true, nil
		}
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, fileError(err)
	}
}

// Remove deletes a file.
func Remove(path string) IO[Unit] {
	return func(env Env) (Unit, any) {
		root, err := sandbox()
		if err == nil {
			err = root.Remove(path)
		}
		if err != nil {
			return Unit{}, fileError(err)
		}
		return Unit{}, nil
	}
}

// ListFiles names a directory's files, sorted. Normalizes "./sub" and "sub/" consistently
// with the other sandboxed file operations (`RT15`).
func ListFiles(directory string) IO[List[string]] {
	return func(env Env) (List[string], any) {
		root, err := sandbox()
		if err != nil {
			return List[string]{}, fileError(err)
		}
		clean := filepath.ToSlash(filepath.Clean(directory))
		entries, err := fs.ReadDir(root.FS(), clean)
		if err != nil {
			return List[string]{}, fileError(err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		slices.Sort(names)
		return List[string]{Items: names}, nil
	}
}

// FoldLines processes a file line by line in constant memory, respecting cancellation (`RT13`).
func FoldLines[A any](path string, start A, step func(A, string) A) IO[A] {
	return func(env Env) (A, any) {
		var zero A
		root, err := sandbox()
		if err != nil {
			return zero, fileError(err)
		}
		f, err := root.Open(path)
		if err != nil {
			return zero, fileError(err)
		}
		defer f.Close()
		lines := bufio.NewScanner(f)
		lines.Buffer(nil, maxInput)
		total := start
		for n := 0; lines.Scan(); n++ {
			if n&1023 == 0 {
				Check(env)
			}
			total = step(total, lines.Text())
		}
		if err := lines.Err(); err != nil {
			return zero, fileError(err)
		}
		return total, nil
	}
}
