package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestRotatingBackupKeepsNewestAndLeavesOtherEntries(t *testing.T) {
	a, _ := newTestApp(t, nil)
	ctx := context.Background()
	parent := t.TempDir()
	if err := os.Mkdir(filepath.Join(parent, "manual"), 0o750); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)
	var written []string
	for day := range 3 {
		dest, err := RotatingBackup(ctx, a.DB, a.Cfg.DataDir, parent, start.AddDate(0, 0, day), 2)
		if err != nil {
			t.Fatal(err)
		}
		written = append(written, dest)
	}

	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want := []string{"20261202T020000Z", "20261203T020000Z", "manual"}
	if !slices.Equal(names, want) {
		t.Fatalf("entries = %v, want %v", names, want)
	}
	if _, err := os.Stat(filepath.Join(written[2], "mahlzeit.db")); err != nil {
		t.Fatalf("newest backup has no database: %v", err)
	}
}

func TestRotatingBackupRefusesSameSecond(t *testing.T) {
	a, _ := newTestApp(t, nil)
	ctx := context.Background()
	parent := t.TempDir()
	now := time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)
	if _, err := RotatingBackup(ctx, a.DB, a.Cfg.DataDir, parent, now, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := RotatingBackup(ctx, a.DB, a.Cfg.DataDir, parent, now, 1); err == nil {
		t.Fatal("second backup into the same directory succeeded")
	}
}
