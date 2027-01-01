package ui

import (
	"fmt"

	"github.com/akhenakh/gmid/internal/app"
	"github.com/akhenakh/gmid/internal/theory"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// PlaybackEditorModal edits tracks without touching the original file.
func PlaybackEditorModal(a *app.App) {
	Modal(900, func() { a.UI.PlaybackEditorOpen = false }, func() {
		ModAttrs(Pad(16), Gap(10))
		Container(Attrs(Row, CrossMid, ExpandAcross()), func() {
			Container(Attrs(Gap(0)), func() {
				Label("MIDI Playback Editor", FontSize(20), FontWeight(WeightBold), TextColorVec(ColText))
				Caption("Exclude, rename, recolour, reassign, merge or split tracks. Saves a new version.")
			})
			FlexSpacer()
			if IconButton(IcoX, "Close (Esc)", true) {
				a.UI.PlaybackEditorOpen = false
			}
		})
		HDivider()
		tracks, notes := 0, 0
		if a.Song != nil {
			tracks, notes = len(a.Song.Tracks), a.Song.NoteCount
		}
		viewportH := float32(80)
		if tracks > 0 {
			viewportH = 24 + float32(tracks)*68
			if viewportH > 430 {
				viewportH = 430
			}
		}
		Container(Attrs(Viewport, FixHeight(viewportH)), func() {
			ScrollOnInput()
			ScrollBars()
			if a.Song == nil {
				Caption("No song loaded")
				return
			}
			for i := range a.Song.Tracks {
				playbackEditorRow(a, i)
			}
		})
		HDivider()
		Container(Attrs(Row, Gap(8), ExpandAcross(), CrossMid), func() {
			Caption(fmt.Sprintf("%d tracks · %d notes", tracks, notes))
			FlexSpacer()
			if Button(IcoArchive, "Save as new version") {
				path, err := a.SaveVersion("playback-editor", "Edited tracks in the Playback Editor")
				if err == nil && path != "" {
					a.UI.PlaybackEditorOpen = false
					if err := a.LoadFile(path); err != nil {
						a.Notify(err.Error())
					}
				}
			}
			if Button(NoIcon, "Done") {
				a.UI.PlaybackEditorOpen = false
			}
		})
	})
}

func playbackEditorRow(a *app.App, i int) {
	t := &a.Song.Tracks[i]
	ContainerWithKey(t, Attrs(Gap(2), ExpandAcross(), Pad2(6, 4),
		Corners(6), BackgroundVec(ColPanel), BorderWidth(1),
		BorderColorVec(Alpha(TrackColor(t.Color), .4))), func() {
		Container(Attrs(Row, CrossMid, ExpandAcross(), Gap(8)), func() {
			StatusDot(TrackColor(t.Color), 10)
			Container(Attrs(FixWidth(210)), func() {
				TextInput(&t.Name)
			})
			Container(Attrs(Row, CrossMid, Gap(6)), func() {
				prog := t.Program
				if SpinBoxExt(&prog, SpinBoxAttrs[int]{
					Min: 0, Max: 127, Step: 1, MinWidth: 80, FixedWidth: true, Compact: true,
				}) {
					t.Program = prog
					t.GMName = theory.GMName(prog)
					t.Group = theory.GMGroupOf(prog, t.IsDrum)
				}
				Container(Attrs(FixWidth(150), MainAlign(AlignMiddle)), func() {
					Label(t.GMName, FontSize(11), TextColorVec(ColTextDim), MaxLines(1), TextEllipsis())
				})
			})
			color := TrackColor(t.Color)
			if ColorPickerButtonExt(&color, ColorPickerButtonAttrs{
				ColorPickerAttrs: ColorPickerAttrs{Presets: trackPaletteVecs, NoAlpha: true},
				SwatchOnly:       true,
			}) {
				t.Color = Hex(color)
			}
			AttachTooltip(GetLastId(), "Track colour")
			Caption("Exclude")
			ToggleSwitch(&t.Excluded)
			if i > 0 {
				if CtrlButton(IcoGitMerge, "Merge into previous", true) {
					a.MergeTrack(i)
				}
			}
			if theory.IsKeyboardGroup(t.Group) {
				if CtrlButton(IcoScissors, "Split hands", true) {
					a.SplitHands(i)
				}
			}
		})
		CaptionAt(18, fmt.Sprintf("%s · ch %d", t.GMName, t.Channel+1))
	})
}

// CaptionAt indents a caption under a row so it aligns past the leading swatch.
func CaptionAt(indent float32, text string) {
	Container(Attrs(Pad2(0, indent)), func() {
		Caption(text)
	})
}
