package multiwindow

import "fyne.io/fyne/v2"

type multiWinLayout struct {
	mw *MultipleWindows
}

func (m *multiWinLayout) Layout(_ []fyne.CanvasObject, _ fyne.Size) {
	for _, w := range m.mw.windows { // update the windows so they have real size
		// not Size.Max: its Vector2 arg escapes to the heap on every layout pass
		minSize, size := w.MinSize(), fyne.NewSize(w.Size().Width, w.wantHeight)
		if w.fills && !w.minimized {
			size = m.mw.content.Size()
		}
		w.Resize(fyne.NewSize(max(minSize.Width, size.Width), max(minSize.Height, size.Height)))
	}
	m.mw.layoutTray() // keep minimized windows docked to the bottom on resize
}

func (m *multiWinLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.Size{Width: 700, Height: 400}
}
