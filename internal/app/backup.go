package app

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Backup writes a consistent copy of the database (VACUUM INTO) and the
// stored originals and exports to dest. Files are always written before the
// rows referencing them, so copying the database first and the files second
// yields a complete set even while the server runs.
func Backup(ctx context.Context, db *sql.DB, dataDir, dest string) error {
	if _, err := os.Stat(filepath.Join(dest, "mahlzeit.db")); err == nil {
		return errors.New(dest + " already contains a backup")
	}
	if err := os.MkdirAll(dest, 0o750); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, filepath.Join(dest, "mahlzeit.db")); err != nil {
		return err
	}
	for _, area := range []string{"files", "exports"} {
		if err := copyTree(filepath.Join(dataDir, area), filepath.Join(dest, area)); err != nil {
			return err
		}
	}
	return nil
}

// rotatedBackupLayout names rotated backups so that name order is time order.
const rotatedBackupLayout = "20060102T150405Z"

// RotatingBackup writes a backup to parent/<UTC time> and then deletes all
// but the newest keep rotated backups in parent. Other entries in parent stay.
func RotatingBackup(ctx context.Context, db *sql.DB, dataDir, parent string, now time.Time, keep int) (string, error) {
	if keep < 1 {
		return "", errors.New("keep must be at least 1")
	}
	dest := filepath.Join(parent, now.UTC().Format(rotatedBackupLayout))
	if err := Backup(ctx, db, dataDir, dest); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		return dest, err
	}
	for _, name := range staleBackups(entries, keep) {
		if err := os.RemoveAll(filepath.Join(parent, name)); err != nil {
			return dest, err
		}
	}
	return dest, nil
}

func staleBackups(entries []fs.DirEntry, keep int) []string {
	var names []string
	for _, e := range entries {
		if _, err := time.Parse(rotatedBackupLayout, e.Name()); err == nil && e.IsDir() {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names[:max(len(names)-keep, 0)]
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}
