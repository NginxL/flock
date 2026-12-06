package worktree

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func startFinishedSetup(t *testing.T, manager *Manager, path, site string) {
	t.Helper()
	started := make(chan struct{})
	manager.Start(path, site, func(context.Context, io.Writer, func(string)) error {
		close(started)
		return nil
	}, nil)
	<-started
}

func TestForgetRemovedDeletesSetupLog(t *testing.T) {
	root := t.TempDir()
	manager := NewManager(root)
	path := filepath.Join(t.TempDir(), "acme-feature")
	site := "feature-acme"
	startFinishedSetup(t, manager, path, site)

	logPath := manager.LogPath(site)
	if _, err := os.Stat(logPath); err != nil {
		t.Fatalf("setup log was not created: %v", err)
	}
	if err := manager.ForgetRemoved(path); err != nil {
		t.Fatalf("ForgetRemoved: %v", err)
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatalf("setup log remains after ForgetRemoved: %v", err)
	}
	if err := manager.ForgetRemoved(path); err != nil {
		t.Fatalf("second ForgetRemoved should be idempotent: %v", err)
	}
}

func TestForgetRetainsSetupLog(t *testing.T) {
	root := t.TempDir()
	manager := NewManager(root)
	path := filepath.Join(t.TempDir(), "acme-feature")
	site := "feature-acme"
	startFinishedSetup(t, manager, path, site)

	manager.Forget(path)
	if _, err := os.Stat(manager.LogPath(site)); err != nil {
		t.Fatalf("Forget should retain the setup log: %v", err)
	}
}
