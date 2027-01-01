package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/akhenakh/gmid/internal/app"
	importer "github.com/akhenakh/gmid/internal/import"
	"github.com/akhenakh/gmid/internal/library"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// LibraryWindow is the browsable song library.
func LibraryWindow(a *app.App) {
	if a.Lib != nil && !a.Lib.Scanned() && !a.UI.LibScanning {
		a.RefreshLibrary()
	}
	Modal(900, func() { a.UI.LibraryOpen = false }, func() {
		ModAttrs(Pad(18), Gap(10))
		Container(Attrs(Row, CrossMid, ExpandAcross()), func() {
			Container(Attrs(Gap(0)), func() {
				Label("Library", FontSize(20), FontWeight(WeightBold), TextColorVec(ColText))
				SelectableCaption(a.Prefs.LibraryFolder)
			})
			FlexSpacer()
			if a.UI.LibScanning {
				SpinnerExt(SpinnerAttrs{Size: 14, Color: ColAmber, Label: "Scanning…"})
			}
			if CtrlButton(IcoRefreshCw, "Refresh", true) {
				a.RefreshLibrary()
			}
			if CtrlButton(IcoFolderPlus, "Add to library…", true) {
				a.OpenLibraryAdd()
			}
			if CtrlButton(IcoFolderOpen, "Open a file…", true) {
				a.UI.FileBrowserOpen = true
			}
			if IconButton(IcoX, "Close (Esc)", true) {
				a.UI.LibraryOpen = false
			}
		})
		Container(Attrs(Row, CrossMid, Gap(8), ExpandAcross()), func() {
			NextAccessLabel("Search library")
			SearchInput(&a.UI.LibQuery, "Search library…")
			Caption("fuzzy search")
		})
		HDivider()
		Container(Attrs(Viewport, FixHeight(440)), func() {
			ScrollOnInput()
			ScrollBars()
			entries := a.SearchLibrary(a.UI.LibQuery)
			stars := a.FavouriteEntries()
			if a.UI.LibQuery == "" && len(stars) > 0 {
				SectionTitle("STARRED")
				for _, e := range stars {
					libraryRow(a, e)
				}
				HDivider()
				SectionTitle("ALL SONGS")
			}
			if len(entries) == 0 {
				Caption("No songs found in this folder.")
			}
			for _, e := range entries {
				libraryRow(a, e)
			}
		})
		HDivider()
		Container(Attrs(Row, Gap(8), CrossMid), func() {
			Caption(fmt.Sprintf("%d songs", len(a.SearchLibrary(a.UI.LibQuery))))
			FlexSpacer()
			SectionTitle("DEMO")
			for _, path := range a.DemoFiles() {
				if CtrlButton(IcoPlay, demoLabel(path), true) {
					a.UI.LibraryOpen = false
					if err := a.LoadFile(path); err != nil {
						a.Notify(err.Error())
					}
				}
			}
		})
	})
}

// LibraryAddWindow browses for a score to copy into the library. It runs as
// its own top-level modal — the library closes while it is open — so Escape and
// scrim clicks dismiss only this dialog, and both accept and cancel return to
// the library.
func LibraryAddWindow(a *app.App) {
	if !a.UI.LibAddOpen {
		if a.UI.LibAddReturn {
			a.UI.LibAddReturn = false
			a.UI.LibraryOpen = true
		}
		return
	}
	a.UI.LibAddReturn = true
	attrs := FileBrowserAttrs{
		Title: "Add a song to the library",
		Width: 680,
		Files: true,
		Start: a.UI.LibAddStart,
		Exts:  importer.SupportedExtensions(),
	}
	if FileBrowserModal(&a.UI.LibAddOpen, &a.UI.LibAddSelection, attrs) {
		path := a.UI.LibAddSelection
		a.UI.LibAddSelection = ""
		a.UI.LibAddReturn = false
		a.UI.LibraryOpen = true
		a.AddFileToLibrary(path)
	}
}

func demoLabel(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if i := strings.LastIndex(base, " - "); i >= 0 {
		return base[i+3:]
	}
	return base
}

func loadLibraryEntry(a *app.App, path string) {
	a.UI.LibraryOpen = false
	if err := a.LoadFile(path); err != nil {
		a.Notify(err.Error())
	}
}

func libraryRow(a *app.App, e library.Entry) {
	ContainerWithKey(e.Path, Attrs(Row, CrossMid, ExpandAcross(), Gap(8),
		Pad2(5, 6), Corners(6), BackgroundVec(ColPanel), BorderWidth(1),
		BorderColorVec(Alpha(ColBorder, .55))), func() {
		starred := a.IsStarred(e.Path)
		star := IcoStarOff
		if starred {
			star = IcoStar
		}
		if CtrlButton(star, "", true) {
			a.ToggleStar(e.Path)
		}
		ContextMenu(func() {
			if MenuItemWith("Open", MenuItemAttrs{Icon: IcoPlay}) {
				loadLibraryEntry(a, e.Path)
			}
			if MenuItemWith("Starred", MenuItemAttrs{Kind: MenuItemCheck, Checked: starred}) {
				a.ToggleStar(e.Path)
			}
			MenuSeparator()
			if MenuItemWith("Add to library…", MenuItemAttrs{Icon: IcoFolderPlus}) {
				a.OpenLibraryAdd()
			}
		})
		Container(Attrs(Grow(1), Gap(0), Cursor(CursorPointer)), func() {
			ProcessButtonEvents(false)
			if IsHovered() {
				ModAttrs(BackgroundVec(ColPanel2))
			}
			if IsClicked() {
				loadLibraryEntry(a, e.Path)
			}
			Container(Attrs(Row, CrossMid, Gap(6)), func() {
				Label(e.Name, FontSize(12), TextColorVec(ColText), MaxLines(1), TextEllipsis())
				if e.Suspect && a.Prefs.TempoWarnings {
					StatusDot(ColAmber, 6)
					Caption("tempo")
				}
			})
			meta := fmt.Sprintf("%.0f BPM · %d tracks · %d notes", e.BPM, e.Tracks, e.Notes)
			if e.Error != "" {
				meta = e.Error
			}
			Label(meta, FontSize(11), TextColorVec(ColTextMute), MaxLines(1), TextEllipsis())
		})
		Caption(formatDuration(e.Duration))
	})
}
