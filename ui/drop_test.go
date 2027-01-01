package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/akhenakh/gmid/internal/app"

	shirei "go.hasen.dev/shirei"
)

func waitLibraryIdle(a *app.App) {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var scanning bool
		shirei.WithFrameLock(func() { scanning = a.UI.LibScanning })
		if !scanning {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func setDroppedFiles(t *testing.T, files []string) {
	t.Helper()
	shirei.GetFrameInput().DroppedFiles = files
	t.Cleanup(func() { shirei.GetFrameInput().DroppedFiles = nil })
}

func TestDroppedFileOpensSong(t *testing.T) {
	a := newAddApp(t)
	src := filepath.Join("..", "assets", "demo", "Scott Joplin - Entertainer.mid")
	setDroppedFiles(t, []string{src})

	handleDroppedFiles(a)

	if a.Song == nil {
		t.Fatal("dropped supported file did not load")
	}
}

func TestDroppedUnsupportedFileNotifies(t *testing.T) {
	a := newAddApp(t)
	src := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	setDroppedFiles(t, []string{src})

	handleDroppedFiles(a)

	if a.Song != nil {
		t.Fatal("unsupported drop should not load a song")
	}
	if !strings.Contains(a.UI.Toast, "unsupported file type") {
		t.Fatalf("toast = %q, want unsupported file type", a.UI.Toast)
	}
}

func TestDroppedFileInLibraryAddsSong(t *testing.T) {
	a := newAddApp(t)
	a.UI.LibAddOpen = true
	a.UI.LibAddReturn = true
	src := filepath.Join(t.TempDir(), "dropped.mid")
	if err := os.WriteFile(src, []byte("MThd"), 0o644); err != nil {
		t.Fatal(err)
	}
	setDroppedFiles(t, []string{src})

	handleDroppedFiles(a)
	waitLibraryIdle(a)

	if a.UI.LibAddOpen {
		t.Fatal("dropping a file should close the add picker")
	}
	if !a.UI.LibraryOpen {
		t.Fatal("library should reopen after accepting a dropped file")
	}
	if _, err := os.Stat(filepath.Join(a.Prefs.LibraryFolder, "dropped.mid")); err != nil {
		t.Fatalf("dropped file was not copied into the library: %v", err)
	}
}
