package ui

import (
	"sync/atomic"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/sorokin-vladimir/tele/internal/ui/media"
)

// A command may still be encoding when the viewer closes or changes photo.
type modalPaint struct {
	cancelled atomic.Bool
	waiting   bool
}

type modalRaster struct {
	paint *modalPaint
	data  string
}

func (r modalRaster) String() string {
	if r.paint.cancelled.Load() {
		return ""
	}
	return r.data
}

// Request cell dimensions only on a viewer transition. The reply lets us
// queue the raster on a later flush than the frame containing the viewer.
// Without a reply, the ordinary block-art view stays visible.
func (m *RootModel) updateSixel(before *photoViewer, msg tea.Msg) tea.Cmd {
	pv := m.photoViewer
	if ev, ok := msg.(uv.CellSizeEvent); ok {
		p := m.sixel
		if pv == nil || pv.img == nil || p == nil || !p.waiting || ev.Width <= 0 || ev.Height <= 0 {
			return nil
		}
		p.waiting = false
		cw, ch := float64(ev.Width), float64(ev.Height)
		img := pv.img
		b := img.Bounds()
		cols, rows := m.modalBoxAtAspect(b.Dx(), b.Dy(), 0, ch/cw)
		if cols != pv.cols || rows != pv.rows {
			pv.cols, pv.rows = cols, rows
			p.waiting = true
			return tea.Raw("\x1b[16t")
		}
		if cols+2 > m.width || rows+2 > m.height {
			return nil
		}
		top, left := m.photoOrigin(cols+2, rows+2)
		return func() tea.Msg {
			if p.cancelled.Load() {
				return nil
			}
			seq, err := media.SixelSeq(img, cols, rows, cw, ch)
			if err != nil || p.cancelled.Load() {
				return nil
			}
			return tea.RawMsg{Msg: modalRaster{p, media.PositionSixel(top+2, left+2, seq)}}
		}
	}
	_, resize := msg.(tea.WindowSizeMsg)
	full, loaded := msg.(FullPhotoReadyMsg)
	replaced := loaded && pv != nil && full.PhotoID == pv.photoID
	if before == pv && !resize && !replaced {
		return nil
	}
	if m.sixel != nil {
		m.sixel.cancelled.Store(true)
		m.sixel = nil
	}
	if pv == nil || pv.img == nil {
		return nil
	}
	b := pv.img.Bounds()
	pv.cols, pv.rows = m.modalImageBox(b.Dx(), b.Dy(), 0)
	m.sixel = &modalPaint{waiting: true}
	return tea.Raw("\x1b[16t")
}
