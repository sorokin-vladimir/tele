package screens

import (
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
)

// rowList is a window onto a list the core owns: the chat list, or a forum's
// topic list. The core owns order and filtering and hands over a slice around
// what is on screen; cursor indexes the whole list, so it stays meaningful when
// the window moves under it. What a row is and how it is drawn belongs to the
// list that embeds this one (#275).
type rowList[R any] struct {
	rows      []R
	offset    int // index of rows[0] in the whole list
	viewStart int // first visible row, independent of the window sent by the core
	total     int // length of the whole list
	cursor    int // index into the whole list, not into rows
	// reqOffset/reqLimit are the last window asked for, so a repeated request
	// for the same window is silent. Zero limit means nothing asked for yet.
	reqOffset int
	reqLimit  int
	// activeID is the open row, held by id rather than index so it survives a
	// window that no longer contains it.
	activeID      int64
	width, height int
	focused       bool

	// highlightID is the row currently flashed because something arrived in
	// it; highlightStep counts down to 0 (none). Tracked by id so the highlight
	// survives a window reset.
	highlightID   int64
	highlightStep int

	// idOf names a row.
	idOf func(R) int64
}

// SetWindow replaces the window with the contents of a Reset delta. The cursor
// follows the row it was on, which is what makes a Reset — emitted on every
// reorder — non-disruptive.
//
// When the cursor sits outside the window being replaced, there is no row to
// follow and the numeric position is kept instead. That case is not exotic: a
// jump to the end of the list moves the cursor first and only then asks for the
// window around it, so the arriving window is precisely the one the cursor is
// no longer inside.
func (m *rowList[R]) SetWindow(offset, total int, rows []R) {
	cursorID := int64(0)
	if r, ok := m.rowAt(m.cursor); ok {
		cursorID = m.idOf(r)
	}

	m.rows = rows
	m.offset = offset
	m.total = total

	if cursorID != 0 {
		for i, r := range rows {
			if m.idOf(r) == cursorID {
				m.cursor = offset + i
				break
			}
		}
	}
	m.SetCursor(m.cursor)
}

// SetRow replaces one row in place, from a Row delta. The row is found by id: a
// Row is only emitted while the window's order is unchanged, so the id is
// unambiguous and no index travels on the wire.
func (m *rowList[R]) SetRow(row R) {
	for i := range m.rows {
		if m.idOf(m.rows[i]) == m.idOf(row) {
			m.rows[i] = row
			return
		}
	}
}

// rowAt returns the row at a whole-list index, translating through the window.
// ok is false when the index falls outside the window the core has sent.
func (m *rowList[R]) rowAt(i int) (R, bool) {
	j := i - m.offset
	if j < 0 || j >= len(m.rows) {
		var zero R
		return zero, false
	}
	return m.rows[j], true
}

func (m *rowList[R]) SetSize(width, height int) {
	m.width, m.height = width, height
	m.followCursor()
}

// The owner request, drawing, scrollbar and mouse hit testing all use the
// same viewport, even if several moves arrive between frames.
func (m *rowList[R]) followCursor() {
	m.viewStart = components.WindowOffset(m.viewStart, m.cursor, m.total, m.height)
}

// WindowRequest reports the window the model wants for its current scroll
// position: the visible rows plus one screen of overscan either side, so
// ordinary scrolling never waits on a round trip. changed is false when this is
// the window it last asked for, which keeps a quiet list quiet.
//
// It compares against the last request rather than against the window it holds,
// because at the end of the list the core legitimately returns fewer rows than
// asked for and a held-window comparison would ask again forever.
func (m *rowList[R]) WindowRequest() (offset, limit int, changed bool) {
	h := m.height
	if h <= 0 {
		h = 1
	}
	offset = m.viewStart - h
	if offset < 0 {
		offset = 0
	}
	limit = 3 * h
	if offset == m.reqOffset && limit == m.reqLimit {
		return offset, limit, false
	}
	m.reqOffset, m.reqLimit = offset, limit
	return offset, limit, true
}

// highlight starts a fade highlight on the row with the given id.
func (m *rowList[R]) highlight(id int64) {
	m.highlightID = id
	m.highlightStep = components.HighlightInitialStep
}

// StepHighlight advances the row highlight fade by one step. Returns true while
// still active; clears the highlight and returns false at 0. No-op (false) when
// no highlight is active.
func (m *rowList[R]) StepHighlight() bool {
	if m.highlightStep <= 0 {
		return false
	}
	m.highlightStep--
	if m.highlightStep <= 0 {
		m.highlightID = 0
		return false
	}
	return true
}

// HighlightStep returns the current row fade step (0 when none).
func (m *rowList[R]) HighlightStep() int { return m.highlightStep }

func (m *rowList[R]) Cursor() int { return m.cursor }

// Rows returns the window's rows. For assertions and for the mouse mapping;
// callers must not assume it is the whole list.
func (m *rowList[R]) Rows() []R { return m.rows }

// Total is the length of the whole list, which the window is a slice of.
func (m *rowList[R]) Total() int { return m.total }

// ActiveIdx is the whole-list index of the open row, or -1 when it is outside
// the window (or nothing is open).
func (m *rowList[R]) ActiveIdx() int {
	if m.activeID == 0 {
		return -1
	}
	for i, r := range m.rows {
		if m.idOf(r) == m.activeID {
			return m.offset + i
		}
	}
	return -1
}

// SetActive marks a row as the open one. It does not touch the cursor: the
// window is replaced on every reorder, and dragging the cursor back to the open
// row each time would pin it there for as long as it is open.
func (m *rowList[R]) SetActive(id int64) { m.activeID = id }

// SetActiveByID marks a row as the open one and moves the cursor onto it. For
// the moment it is opened, where the cursor should follow.
func (m *rowList[R]) SetActiveByID(id int64) {
	m.activeID = id
	m.SetCursorByID(id)
}

func (m *rowList[R]) SetCursorByID(id int64) {
	for i, r := range m.rows {
		if m.idOf(r) == id {
			m.SetCursor(m.offset + i)
			return
		}
	}
}

func (m *rowList[R]) Focused() bool     { return m.focused }
func (m *rowList[R]) SetFocused(f bool) { m.focused = f }

// Height returns the pane's content height in rows.
func (m *rowList[R]) Height() int { return m.height }

// ScrollInfo reports the scroll position for the pane scrollbar. It reflects
// the whole list, not the window: the scrollbar is the user's sense of how much
// there is.
func (m *rowList[R]) ScrollInfo() components.ScrollInfo {
	if m.height <= 0 {
		return components.ScrollInfo{Total: m.total, Visible: m.total, Offset: 0}
	}
	return components.ScrollInfo{Total: m.total, Visible: m.height, Offset: m.viewStart}
}

// CursorViewportRow returns the cursor's row index within the visible viewport.
func (m *rowList[R]) CursorViewportRow() int {
	if m.height <= 0 {
		return m.cursor
	}
	return m.cursor - m.viewStart
}

// SetCursor moves the selection to a whole-list index, clamped to the list.
func (m *rowList[R]) SetCursor(i int) {
	m.cursor = max(0, min(i, m.total-1))
	m.followCursor()
}

// rowAtViewportRow maps a content row (0-based, within the visible viewport) to
// a row. ok is false when the viewport row holds none: past the end of the
// list, or inside a window the core has not sent yet.
func (m *rowList[R]) rowAtViewportRow(row int) (R, bool) {
	var zero R
	if row < 0 || m.total == 0 {
		return zero, false
	}
	visible := m.height
	if visible <= 0 {
		visible = m.total
	}
	if row >= visible {
		return zero, false
	}
	return m.rowAt(m.viewStart + row)
}

// indexAtViewportRow maps a viewport row to a whole-list index, for callers
// that move the cursor rather than read the row.
func (m *rowList[R]) indexAtViewportRow(row int) (int, bool) {
	if row < 0 || m.total == 0 {
		return 0, false
	}
	visible := m.height
	if visible <= 0 {
		visible = m.total
	}
	if row >= visible {
		return 0, false
	}
	idx := m.viewStart + row
	if idx >= m.total {
		return 0, false
	}
	return idx, true
}

// move applies a navigation action to the cursor and reports whether it was
// one. Confirming is the embedding list's own business.
func (m *rowList[R]) move(action keys.Action) bool {
	switch action {
	case keys.ActionDown:
		m.SetCursor(m.cursor + 1)
	case keys.ActionUp:
		m.SetCursor(m.cursor - 1)
	case keys.ActionGoTop:
		m.SetCursor(0)
	case keys.ActionGoBottom:
		m.SetCursor(m.total - 1)
	case keys.ActionScrollHalfDown:
		m.SetCursor(m.cursor + m.halfStep())
	case keys.ActionScrollHalfUp:
		m.SetCursor(m.cursor - m.halfStep())
	default:
		return false
	}
	return true
}

func (m *rowList[R]) halfStep() int {
	step := m.height * 2 / 3
	if step < 1 {
		step = 1
	}
	return step
}

// visibleRange is the whole-list index range drawn in the viewport.
func (m *rowList[R]) visibleRange() (start, end int) {
	visible := m.height
	if visible <= 0 {
		visible = m.total
	}
	start = m.viewStart
	end = min(start+visible, m.total)
	return start, end
}
