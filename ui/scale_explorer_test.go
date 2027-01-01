package ui

import (
	"testing"

	"github.com/akhenakh/gmid/internal/theory"

	shirei "go.hasen.dev/shirei"
)

func TestScaleExplorerShowsAllScales(t *testing.T) {
	a := newAddApp(t)
	a.UI.ScaleExplorerOpen = true
	Install(false)

	shirei.GetHost().WindowSize = shirei.Vec2{1440, 900}
	shirei.RunFrameFn(func() { ScaleExplorer(a) })

	for _, sc := range theory.Scales {
		node, ok := shirei.QueryContainer("scale-" + sc.ID)
		if !ok {
			t.Fatalf("scale button %q not found", sc.ID)
		}
		if node.Rect.Size[0] <= 0 || node.Rect.Size[1] <= 0 {
			t.Fatalf("scale %q has empty rect: %+v", sc.ID, node.Rect)
		}
		if node.Rect.Size[0]+0.5 < node.Bounds.Size[0] || node.Rect.Size[1]+0.5 < node.Bounds.Size[1] {
			t.Fatalf("scale %q is clipped: bounds=%+v rect=%+v", sc.ID, node.Bounds, node.Rect)
		}
		if node.Rect.Origin[0]+node.Rect.Size[0] > 1440.5 || node.Rect.Origin[1]+node.Rect.Size[1] > 900.5 {
			t.Fatalf("scale %q lies outside the window: %+v", sc.ID, node.Rect)
		}
	}
}
