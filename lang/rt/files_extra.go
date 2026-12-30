package rt

import (
	"time"
)

// ReadBytes reads a file as bytes.
func (h File) ReadBytes() IO[Bytes] {
	return func(env Env) (Bytes, any) {
		u, e := h.Read()(env)
		return Bytes{string(u.data)}, e
	}
}

// WriteBytes and AppendBytes write binary data.
func (h File) WriteBytes(data Bytes) IO[Unit]  { return h.Write(data.s) }
func (h File) AppendBytes(data Bytes) IO[Unit] { return h.Append(data.s) }

// MakeDirectory creates a directory and its parents.
func MakeDirectory(path string) IO[Unit] {
	return func(env Env) (Unit, any) {
		root, err := sandbox()
		if err == nil {
			err = root.MkdirAll(path, 0o755)
		}
		if err != nil {
			return Unit{}, fileError(err)
		}
		return Unit{}, nil
	}
}

// RenameFile moves a file, the way to replace one atomically.
func RenameFile(from, to string) IO[Unit] {
	return func(env Env) (Unit, any) {
		root, err := sandbox()
		if err == nil {
			err = root.Rename(from, to)
		}
		if err != nil {
			return Unit{}, fileError(err)
		}
		return Unit{}, nil
	}
}

// FileSize is a file's length.
func FileSize(path string) IO[Int] {
	return func(env Env) (Int, any) {
		root, err := sandbox()
		if err != nil {
			return 0, fileError(err)
		}
		info, err := root.Stat(path)
		if err != nil {
			return 0, fileError(err)
		}
		return Int(info.Size()), nil
	}
}

// ModifiedAt is a file's last change.
func ModifiedAt(path string) IO[Instant] {
	return func(env Env) (Instant, any) {
		root, err := sandbox()
		if err != nil {
			return Instant{}, fileError(err)
		}
		info, err := root.Stat(path)
		if err != nil {
			return Instant{}, fileError(err)
		}
		return Instant{info.ModTime().Round(0).In(time.UTC)}, nil
	}
}
