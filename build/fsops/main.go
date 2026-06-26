package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 3 {
		fatal("usage: go run ./build/fsops <mkdir|rm|cpdir> <args...>")
	}

	cmd := os.Args[1]
	switch cmd {
	case "mkdir":
		if len(os.Args) != 3 {
			fatal("usage: go run ./build/fsops mkdir <path>")
		}
		must(os.MkdirAll(os.Args[2], 0o755))
	case "rm":
		if len(os.Args) != 3 {
			fatal("usage: go run ./build/fsops rm <path>")
		}
		must(os.RemoveAll(os.Args[2]))
	case "cpdir":
		if len(os.Args) != 4 {
			fatal("usage: go run ./build/fsops cpdir <src> <dst>")
		}
		must(copyDir(os.Args[2], os.Args[3]))
	default:
		fatal("unknown command: " + cmd)
	}
}

func copyDir(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("source is not a directory: %s", src)
	}

	if err := os.RemoveAll(dst); err != nil {
		return err
	}

	return filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := dst
		if rel != "." {
			target = filepath.Join(dst, rel)
		}

		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func must(err error) {
	if err != nil {
		fatal(err.Error())
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
