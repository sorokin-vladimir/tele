package screens_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/core/project"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

func TestChatList_WalkDownToLastRow(t *testing.T) {
	m := screens.NewChatListModel()
	m.SetSize(40, 6)
	m.SetWindow(0, 10, rowsFor(1, 10))

	// Walk to the penultimate row, scroll there, then reach the last row.
	for i, start := range []int{0, 0, 0, 0, 0, 1, 2, 3, 4, 4} {
		if i > 0 {
			m.Update(keys.ActionMsg{Action: keys.ActionDown})
		}
		assert.Equal(t, start, m.ScrollInfo().Offset, "cursor %d", i)
		assert.Equal(t, i-start, m.CursorViewportRow(), "cursor %d", i)
		row, ok := m.ChatAtViewportRow(0)
		require.True(t, ok)
		assert.Equal(t, int64(start+1), row.ID)
	}
}

func TestTopicList_WalkUpToFirstRow(t *testing.T) {
	rows := make([]project.TopicRow, 10)
	for i := range rows {
		rows[i].ID = i + 1
	}
	m := topicList(rows...)
	m.SetSize(40, 6)
	m.Update(keys.ActionMsg{Action: keys.ActionGoBottom})

	// Reversing direction leaves the window still until the second row.
	for step, start := range []int{4, 4, 4, 4, 4, 3, 2, 1, 0, 0} {
		if step > 0 {
			m.Update(keys.ActionMsg{Action: keys.ActionUp})
		}
		cursor := len(rows) - 1 - step
		assert.Equal(t, start, m.ScrollInfo().Offset, "cursor %d", cursor)
		assert.Equal(t, cursor-start, m.CursorViewportRow(), "cursor %d", cursor)
		idx, ok := m.TopicIndexAtViewportRow(0)
		require.True(t, ok)
		assert.Equal(t, start, idx)
	}
}

func TestChatList_WindowRequestCoversVisibleRows(t *testing.T) {
	const total = 100
	m := screens.NewChatListModel()
	m.SetSize(40, 6)
	m.SetWindow(0, total, rowsFor(1, 18))
	check := func() {
		t.Helper()
		start := m.ScrollInfo().Offset
		offset, limit, changed := m.WindowRequest()
		require.LessOrEqual(t, offset, start)
		require.GreaterOrEqual(t, offset+limit, start+m.Height())
		if changed {
			m.SetWindow(offset, total, rowsFor(int64(offset+1), int64(min(total, offset+limit))))
		}
		for row := range m.Height() {
			chat, ok := m.ChatAtViewportRow(row)
			require.True(t, ok, "missing row %d at offset %d", row, start)
			assert.Equal(t, int64(start+row+1), chat.ID)
		}
		_, _, changed = m.WindowRequest()
		assert.False(t, changed)
	}

	check()
	for _, action := range []keys.Action{keys.ActionGoBottom, keys.ActionScrollHalfUp, keys.ActionUp, keys.ActionScrollHalfDown} {
		m.Update(keys.ActionMsg{Action: action})
		check()
	}
	m.SetSize(40, 12)
	check()
	m.SetSize(40, 3)
	check()
	m.Update(keys.ActionMsg{Action: keys.ActionGoTop})
	check()
	assert.Zero(t, m.ScrollInfo().Offset)
}
