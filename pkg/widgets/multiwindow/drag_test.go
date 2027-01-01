package multiwindow

import (
	"encoding/json"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/roffe/txlogger/pkg/widgets/mapviewer"
)

// Dragging a window past the viewport edge and back must leave it under the
// cursor: the clamp absorbs the overshoot instead of drifting the grab point.
func TestDragClampNoDrift(t *testing.T) {
	test.NewTempApp(t)

	m := NewMultipleWindows()
	m.LockViewport = true
	win := test.NewTempWindow(t, m)
	win.Resize(fyne.NewSize(800, 600))

	w := NewInnerWindow("a", widget.NewLabel("a"))
	m.Add(w, fyne.NewPos(100, 100))
	title := test.TempWidgetRenderer(t, w).(*innerWindowRenderer).title

	// Press at x=150, then drag left in steps, 190 units in total: 90 past the edge.
	x := float32(150)
	for _, to := range []float32{140, 50, -40} {
		title.Dragged(&fyne.DragEvent{
			PointEvent: fyne.PointEvent{AbsolutePosition: fyne.NewPos(to, 110)},
			Dragged:    fyne.Delta{DX: to - x},
		})
		x = to
	}
	if got := w.Position().X; got != 0 {
		t.Fatalf("overshoot not clamped: x = %v, want 0", got)
	}

	title.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{AbsolutePosition: fyne.NewPos(150, 110)},
		Dragged:    fyne.Delta{DX: 150 - x},
	})
	title.DragEnd()
	if got := w.Position().X; got != 100 {
		t.Fatalf("window drifted off the cursor: x = %v, want 100", got)
	}
}

// A window taller than the viewport must stay at the top when dragged, so its
// title bar remains reachable.
func TestDragClampOversizedWindow(t *testing.T) {
	test.NewTempApp(t)

	m := NewMultipleWindows()
	m.LockViewport = true
	win := test.NewTempWindow(t, m)
	win.Resize(fyne.NewSize(800, 600))

	w := NewInnerWindow("a", widget.NewLabel("a"))
	m.Add(w)
	w.Resize(fyne.NewSize(1000, 900))
	title := test.TempWidgetRenderer(t, w).(*innerWindowRenderer).title

	title.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{AbsolutePosition: fyne.NewPos(60, 60)},
		Dragged:    fyne.Delta{DX: 10, DY: 10},
	})
	if got := w.Position(); got != fyne.NewPos(0, 0) {
		t.Fatalf("oversized window left the viewport origin: %v", got)
	}
}

type fixedMin struct {
	widget.Label
	min fyne.Size
}

func (f *fixedMin) MinSize() fyne.Size { return f.min }

func newLockedViewport(t *testing.T, contentMin fyne.Size) (fyne.Window, *MultipleWindows, *InnerWindow) {
	t.Helper()
	test.NewTempApp(t)

	m := NewMultipleWindows()
	m.LockViewport = true
	win := test.NewTempWindow(t, m)
	win.Resize(fyne.NewSize(1000, 800))

	content := &fixedMin{min: contentMin}
	content.ExtendBaseWidget(content)
	w := NewInnerWindow("a", content)
	m.Add(w)
	return win, m, w
}

func TestViewportShrinkKeepsWindowReachable(t *testing.T) {
	win, m, w := newLockedViewport(t, fyne.NewSize(300, 200))
	w.Move(fyne.NewPos(600, 500))

	win.Resize(fyne.NewSize(800, 450))
	want := m.content.Size().Subtract(w.Size())
	if got := w.Position(); got != fyne.NewPos(want.Width, want.Height) {
		t.Fatalf("position after shrink = %v, want %v", got, want)
	}

	pos := w.Position()
	m.content.Resize(fyne.NewSize(0, 0)) // minimizing on Windows reports an empty viewport
	if got := w.Position(); got != pos {
		t.Fatalf("empty viewport moved the window to %v, want %v", got, pos)
	}
}

func TestWideWindowCanSlideToCloseButton(t *testing.T) {
	win, m, w := newLockedViewport(t, fyne.NewSize(1200, 200))
	r := test.TempWidgetRenderer(t, w).(*innerWindowRenderer)

	r.title.Dragged(&fyne.DragEvent{
		PointEvent: fyne.PointEvent{AbsolutePosition: fyne.NewPos(100, 10)},
		Dragged:    fyne.Delta{DX: -600},
	})
	r.title.DragEnd()
	if got, want := w.Position().X, m.content.Size().Width-w.Size().Width; got != want {
		t.Fatalf("x = %v, want %v", got, want)
	}

	btn := r.buttons[2].b
	center := fyne.CurrentApp().Driver().AbsolutePositionForObject(btn).AddXY(btn.Size().Width/2, btn.Size().Height/2)
	test.TapCanvas(win.Canvas(), center)
	if len(m.Windows()) != 0 {
		t.Fatal("close button not reachable")
	}
}

func TestTallWindowTitleStaysVisible(t *testing.T) {
	_, m, w := newLockedViewport(t, fyne.NewSize(300, 1000))

	m.Arrange(&FloatingArranger{})
	if got := w.Position().Y; got != 0 {
		t.Fatalf("floating arrange: y = %v, want 0", got)
	}

	saved := []WindowProperties{{Title: "a", Ratios: WindowRatio{Y: -0.5, W: 0.5, H: 1.5}}}
	if err := m.LoadLayout(saved); err != nil {
		t.Fatal(err)
	}
	if got := w.Position().Y; got != 0 {
		t.Fatalf("restored layout: y = %v, want 0", got)
	}
}

// A window opened at a fixed size must not reach below the viewport, and gets
// its height back when there is room for it.
func TestFixedSizeWindowFitsViewport(t *testing.T) {
	win, m, w := newLockedViewport(t, fyne.NewSize(200, 100))
	win.Resize(fyne.NewSize(1000, 450))

	w.Move(fyne.NewPos(30, 30))
	w.Resize(fyne.NewSize(300, 550))
	if got, limit := w.Position().Y+w.Size().Height, m.content.Size().Height; w.Position().Y != 0 || got != limit {
		t.Fatalf("window spans y = %v to %v, want 0 to %v", w.Position().Y, got, limit)
	}

	win.Resize(fyne.NewSize(1000, 800))
	if got := w.Size(); got != fyne.NewSize(300, 550) {
		t.Fatalf("size in a larger viewport = %v, want 300x550", got)
	}
}

func TestMaximizedWindowFollowsViewport(t *testing.T) {
	win, m, w := newLockedViewport(t, fyne.NewSize(200, 100))
	w.Move(fyne.NewPos(30, 30))
	w.Resize(fyne.NewSize(300, 250))
	fills := func(when string) {
		t.Helper()
		if w.Position() != fyne.NewPos(0, 0) || w.Size() != m.content.Size() {
			t.Fatalf("%s: window at %v %v does not fill %v", when, w.Position(), w.Size(), m.content.Size())
		}
	}

	w.OnMaximized()
	fills("maximized")
	win.Resize(fyne.NewSize(800, 500))
	fills("smaller viewport")
	win.Resize(fyne.NewSize(1400, 900))
	fills("larger viewport")

	w.OnMinimized()
	win.Resize(fyne.NewSize(900, 600))
	if w.Size().Width != minimizedWidth {
		t.Fatalf("minimized window is %v wide", w.Size().Width)
	}
	w.OnMinimized()
	fills("restored from the tray")

	saved, err := m.JsonLayout()
	if err != nil {
		t.Fatal(err)
	}
	var layout []WindowProperties
	if err := json.Unmarshal(saved, &layout); err != nil {
		t.Fatal(err)
	}

	w.OnMaximized()
	if w.Position() != fyne.NewPos(30, 30) || w.Size() != fyne.NewSize(300, 250) {
		t.Fatalf("restored to %v %v", w.Position(), w.Size())
	}

	if err := m.LoadLayout(layout); err != nil {
		t.Fatal(err)
	}
	win.Resize(fyne.NewSize(1100, 700))
	fills("loaded from a layout")

	m.Arrange(&GridArranger{})
	size := w.Size()
	win.Resize(fyne.NewSize(1200, 800))
	if w.Size() != size {
		t.Fatalf("grid window went from %v to %v", size, w.Size())
	}
}

func TestTallMapScrollsToLastRow(t *testing.T) {
	const rows = 64
	test.NewTempApp(t)
	m := NewMultipleWindows()
	m.LockViewport = true
	win := test.NewTempWindow(t, m)
	win.Resize(fyne.NewSize(800, 450))

	mv, err := mapviewer.New(&mapviewer.Config{
		XData: []float64{0, 1, 2},
		YData: make([]float64, rows),
		ZData: make([]float64, 3*rows),
	})
	if err != nil {
		t.Fatal(err)
	}
	w := NewInnerWindow("map", mv)
	m.Add(w)
	r := test.TempWidgetRenderer(t, w).(*innerWindowRenderer)

	viewport := m.content.Size()
	if w.Position().Y != 0 || w.Size().Height != viewport.Height {
		t.Fatalf("window at %v %v does not fill the viewport height %v", w.Position(), w.Size(), viewport)
	}
	if !r.scrolling {
		t.Fatal("tall map does not scroll")
	}

	r.scroll.ScrollToBottom()
	driver := fyne.CurrentApp().Driver()
	bottom := driver.AbsolutePositionForObject(mv).Y + mv.Size().Height
	if limit := driver.AbsolutePositionForObject(m).Y + viewport.Height; bottom > limit {
		t.Fatalf("map ends at y=%v, below the viewport at %v", bottom, limit)
	}

	mv.SelectedY = rows - 1
	mv.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(mv.Size().Width/2, mv.Size().Height-10)},
		Button:     desktop.MouseButtonPrimary,
	})
	if mv.SelectedY != 0 {
		t.Fatalf("clicking the last row selected row %d", mv.SelectedY)
	}

	w.OnMinimized()
	if r.scrolling || w.Size().Height >= viewport.Height {
		t.Fatalf("minimized window still scrolls, size %v", w.Size())
	}
	w.OnMinimized()

	win.Resize(fyne.NewSize(800, 1800))
	if r.scrolling || w.Size().Height <= viewport.Height || mv.Size().Height < mv.MinSize().Height {
		t.Fatalf("window did not grow back to fit the map: window %v, map %v", w.Size(), mv.Size())
	}
}
