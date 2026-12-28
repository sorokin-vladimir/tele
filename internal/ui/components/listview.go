package components

// ListView is a dumb vertical list selector. It owns the cursor for a list of
// `count` items and the scroll window, which follows the cursor at render time.
// It knows nothing about item content: rows are produced by a caller-supplied
// render function. wrap controls whether cursor movement wraps at the ends.
type ListView struct {
	cursor     int
	count      int
	wrap       bool
	selectable func(i int) bool // nil => every row is selectable
	// offset is the first row the window showed last; it moves only when the
	// cursor goes past scrollMargin rows from an edge of it.
	offset int
}

// scrollMargin is how many rows stay between the cursor and an edge of the
// window while there is more of the list past that edge: the cursor walks to
// the second-to-last row going down, the second going up, and then the list
// moves.
const scrollMargin = 1

// NewListView creates a list selector. wrap enables wrap-around movement.
func NewListView(wrap bool) *ListView {
	return &ListView{wrap: wrap}
}

func (l *ListView) Cursor() int { return l.cursor }

// SetSelectable sets the predicate marking a row navigable. nil restores the
// default (all rows selectable). Set before SetCount so clamping respects it.
func (l *ListView) SetSelectable(fn func(i int) bool) { l.selectable = fn }

func (l *ListView) isSelectable(i int) bool {
	if i < 0 || i >= l.count {
		return false
	}
	if l.selectable == nil {
		return true
	}
	return l.selectable(i)
}

// SetCount records the item count and clamps the cursor to the nearest
// selectable index within [0,count).
func (l *ListView) SetCount(count int) {
	l.count = count
	if count == 0 {
		l.cursor = 0
		return
	}
	if l.cursor >= count {
		l.cursor = count - 1
	}
	if l.cursor < 0 {
		l.cursor = 0
	}
	l.cursor = l.nearestSelectable(l.cursor)
}

// SetCursor places the cursor at i (clamped to [0,count)); if i is not
// selectable the nearest selectable row is chosen.
func (l *ListView) SetCursor(i int) {
	if l.count == 0 {
		l.cursor = 0
		return
	}
	if i < 0 {
		i = 0
	}
	if i >= l.count {
		i = l.count - 1
	}
	l.cursor = l.nearestSelectable(i)
}

// nearestSelectable returns the closest selectable index to i (scanning forward
// then backward). Falls back to i when none qualify.
func (l *ListView) nearestSelectable(i int) int {
	if l.isSelectable(i) {
		return i
	}
	for d := 1; d < l.count; d++ {
		if j := i + d; j < l.count && l.isSelectable(j) {
			return j
		}
		if j := i - d; j >= 0 && l.isSelectable(j) {
			return j
		}
	}
	return i
}

// MoveDown/MoveUp advance the cursor to the next/previous selectable row,
// honoring wrap. No-op when there is no other selectable row.
func (l *ListView) MoveDown() { l.move(1) }
func (l *ListView) MoveUp()   { l.move(-1) }

func (l *ListView) move(dir int) {
	if l.count == 0 {
		return
	}
	if l.wrap {
		for d := 1; d < l.count; d++ {
			next := ((l.cursor+dir*d)%l.count + l.count) % l.count
			if l.isSelectable(next) {
				l.cursor = next
				return
			}
		}
		return
	}
	for next := l.cursor + dir; next >= 0 && next < l.count; next += dir {
		if l.isSelectable(next) {
			l.cursor = next
			return
		}
	}
}

// WindowOffset moves the first visible row only when the cursor passes the
// margin at either edge. At the ends of the list the cursor can reach the
// first or last row.
func WindowOffset(offset, cursor, count, maxRows int) int {
	if count <= maxRows || maxRows <= 0 {
		return 0
	}
	margin := scrollMargin
	if maxRows < 2*margin+1 {
		margin = 0 // too few rows to keep a margin on both sides
	}
	if top := cursor - margin; top < offset {
		offset = top
	}
	if bottom := cursor + margin - maxRows + 1; bottom > offset {
		offset = bottom
	}
	return max(0, min(offset, count-maxRows))
}

func (l *ListView) windowOffset(maxRows int) int {
	l.offset = WindowOffset(l.offset, l.cursor, l.count, maxRows)
	return l.offset
}

// Render returns the rows of the visible window (length <= maxRows).
// rowFn renders item i; selected is true when i == cursor.
func (l *ListView) Render(maxRows int, rowFn func(i int, selected bool) string) []string {
	if l.count == 0 || maxRows <= 0 {
		return nil
	}
	offset := l.windowOffset(maxRows)
	rows := make([]string, 0, maxRows)
	for i := offset; i < l.count && i < offset+maxRows; i++ {
		rows = append(rows, rowFn(i, i == l.cursor))
	}
	return rows
}

// visibleRows returns how many rows a window of maxRows actually shows.
func (l *ListView) visibleRows(maxRows int) int {
	if maxRows <= 0 {
		return 0
	}
	if l.count < maxRows {
		return l.count
	}
	return maxRows
}

// ScrollInfo describes the current scroll window for a maxRows viewport, in the
// units RenderBox's scrollbar expects.
func (l *ListView) ScrollInfo(maxRows int) ScrollInfo {
	return ScrollInfo{Total: l.count, Visible: l.visibleRows(maxRows), Offset: l.windowOffset(maxRows)}
}

// Scrollbar builds a *Scrollbar to hand to RenderBox: a track of the visible
// rows starting at trackTop (the box-content row index of the first list row).
// The thumb is hidden automatically when the content fits.
func (l *ListView) Scrollbar(maxRows, trackTop int) *Scrollbar {
	return &Scrollbar{Info: l.ScrollInfo(maxRows), TrackTop: trackTop, TrackLen: l.visibleRows(maxRows)}
}
