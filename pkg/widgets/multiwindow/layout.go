package multiwindow

import "fyne.io/fyne/v2"

type multiWinLayout struct {
	mw       *MultipleWindows
	viewport fyne.Size
}

func (m *multiWinLayout) Layout(objects []fyne.CanvasObject, _ fyne.Size) {
	for _, w := range objects { // update the windows so they have real size
		// not Size.Max: its Vector2 arg escapes to the heap on every layout pass
		minSize, size := w.MinSize(), w.Size()
		height := max(minSize.Height, size.Height)
		if m.mw != nil && minSize.Height == m.mw.maxWindowHeight() {
			height = minSize.Height // the content scrolls, keep all of the window in view
		}
		w.Resize(fyne.NewSize(max(minSize.Width, size.Width), height))
	}
	if m.mw != nil {
		if size := m.mw.content.Size(); size != m.viewport {
			m.viewport = size
			for _, w := range m.mw.windows {
				if !w.minimized {
					w.Move(m.mw.confine(w.Position(), w.Size()))
				}
			}
		}
		m.mw.layoutTray() // keep minimized windows docked to the bottom on resize
	}
}

func (m *multiWinLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.Size{Width: 700, Height: 400}
}
