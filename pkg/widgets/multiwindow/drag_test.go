package multiwindow

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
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
