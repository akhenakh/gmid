package ui

import (
	"testing"

	"github.com/akhenakh/gmid/internal/song"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

func TestQuitCombo(t *testing.T) {
	primary := PrimaryMod()
	if !isQuitCombo(KeyCombo{Key: KeyQ, Mod: primary}) {
		t.Fatal("quit combo not recognized")
	}
	if isQuitCombo(KeyCombo{Key: KeyQ}) {
		t.Fatal("bare Q must not quit")
	}
	if isQuitCombo(KeyCombo{Key: KeyW, Mod: primary}) {
		t.Fatal("other keys must not quit")
	}
}

// TestSpacePausesInPlaceAndIgnoresFocusedButton guards the transport shortcut:
// Space must pause and resume at the same position, not activate a focused
// button such as Stop or Back to start and rewind the song.
func TestSpacePausesInPlaceAndIgnoresFocusedButton(t *testing.T) {
	a := newAddApp(t)
	a.Song = &song.Song{DurationSec: 100}
	a.Transport.Time = 12
	a.Transport.Playing = true
	Install(false)

	scope := new(int)
	clicked := false
	frame := func(key KeyCode) {
		resetShortcutFrame(key)
		RunFrameFn(func() {
			ModAttrs(NoAnimate)
			ContainerWithKey(scope, Attrs(Viewport), func() {
				if Button(NoIcon, "Stop") {
					clicked = true
				}
				HandleShortcuts(a)
			})
		})
	}

	frame(0)
	frame(KeyTab) // focus the Stop button
	frame(0)
	frame(KeySpace) // pause
	if a.Transport.Playing {
		t.Fatal("Space did not pause")
	}
	if a.Transport.Time != 12 {
		t.Fatalf("pause moved playhead to %g, want 12", a.Transport.Time)
	}
	if clicked {
		t.Fatal("Space activated the focused Stop button")
	}

	frame(0) // key-up: a stale button latch must not fire now either
	if clicked || a.Transport.Playing || a.Transport.Time != 12 {
		t.Fatalf("after key-up: clicked=%v playing=%v time=%g", clicked, a.Transport.Playing, a.Transport.Time)
	}

	frame(KeySpace) // resume
	if !a.Transport.Playing {
		t.Fatal("Space did not resume")
	}
	if a.Transport.Time != 12 {
		t.Fatalf("resume moved playhead to %g, want 12", a.Transport.Time)
	}
	if clicked {
		t.Fatal("Space activated the focused Stop button on resume")
	}
	GetFrameInput().Key = 0
	GetInputState().DownKeys = nil
}

func resetShortcutFrame(key KeyCode) {
	GetHost().WindowSize = Vec2{800, 600}
	GetInputState().MousePoint = Vec2{-1e5, -1e5}
	GetInputState().Modifiers = 0
	GetFrameInput().Mouse = 0
	GetFrameInput().Scroll = Vec2{}
	GetFrameInput().Motion = Vec2{}
	GetFrameInput().Key = key
	GetFrameInput().Text = ""
	if key == 0 {
		GetInputState().DownKeys = nil
	} else {
		GetInputState().DownKeys = []KeyCode{key}
	}
}
