package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
)

func private(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("mission state: %w", err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() || info.Mode().Perm()&0o077 != 0 {
		return errors.New("mission state must be owner-private")
	}
	if directory && !info.IsDir() {
		return errors.New("expected mission directory")
	}
	if !directory && (!info.Mode().IsRegular() || stat.Nlink != 1) {
		return errors.New("expected private journal file")
	}
	return nil
}

func journalPath(root, id string, create bool) (string, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) != root || !regexp.MustCompile("^[0-9a-f]{32}$").MatchString(id) {
		return "", errors.New("invalid mission root or ID")
	}

	if create {
		if err := os.MkdirAll(root, 0o700); err != nil {
			return "", fmt.Errorf("create mission root: %w", err)
		}
	}
	if err := private(root, true); err != nil {
		return "", err
	}
	dir := filepath.Join(root, id)
	path := filepath.Join(dir, "journal.db")
	if create {
		if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
			return "", errors.New("mission directory already exists or inaccessible")
		}
		return path, nil
	}
	if err := private(dir, true); err != nil {
		return "", err
	}
	return path, private(path, false)
}

func publish(path string, initDB func(string) error) error {
	dir := filepath.Dir(path)
	root := filepath.Dir(dir)
	stage, err := os.MkdirTemp(root, ".journal-*")
	if err != nil {
		return fmt.Errorf("stage mission: %w", err)
	}
	defer os.RemoveAll(stage)
	temp := filepath.Join(stage, filepath.Base(path))
	f, err := os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // #nosec G304 -- Private staging directory and fixed journal filename.
	if err != nil {
		return fmt.Errorf("stage journal: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close staged journal: %w", err)
	}
	if err := initDB(temp); err != nil {
		return err
	}
	if err := syncDir(stage); err != nil {
		return err
	}
	if err := os.Rename(stage, dir); err != nil {
		return fmt.Errorf("publish mission: %w", err)
	}
	return syncDir(root)
}

func syncDir(path string) error {
	d, err := os.Open(path) // #nosec G304 -- Sync only a verified private mission directory.
	if err != nil {
		return fmt.Errorf("open mission directory: %w", err)
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return fmt.Errorf("sync mission directory: %w", err)
	}
	return nil
}
