package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

func rootWithFolders(t *testing.T, width int) RootModel {
	t.Helper()
	m := newSizedRoot(t, width, 24)
	m.setFolders([]domain.FolderFilter{{ID: 7, Title: "Work"}, {ID: 9, Title: "Family"}})
	return m
}

// Deliver the selection as Bubble Tea does, so the test checks the open
// folder as well as the cursor in the sidebar.
func openFolderWith(t *testing.T, m RootModel, input tea.Msg) RootModel {
	t.Helper()
	next, cmd := m.Update(input)
	require.NotNil(t, cmd)
	msg := cmd()
	require.IsType(t, screens.FolderSelectedMsg{}, msg)
	next, _ = next.Update(msg)
	return next.(RootModel)
}

func TestFolders_JumpOpensLastThenFirst(t *testing.T) {
	m := rootWithFolders(t, 80)
	next, _ := m.Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	m = openFolderWith(t, next.(RootModel), tea.KeyPressMsg{Code: 'G', Text: "G"})
	assert.Equal(t, 2, m.folderBar.Cursor())
	assert.Equal(t, 9, m.activeFolder)
	require.Equal(t, FocusFolders, m.focus)

	g := tea.KeyPressMsg{Code: 'g', Text: "g"}
	next, cmd := m.Update(g)
	require.Nil(t, cmd)
	assert.Equal(t, 9, next.(RootModel).activeFolder)
	m = openFolderWith(t, next.(RootModel), g)
	assert.Zero(t, m.folderBar.Cursor())
	assert.Zero(t, m.activeFolder)
	assert.Nil(t, m.folderBar.SelectedFilter())
}

func TestFolders_ReboundJumpIncludesArchive(t *testing.T) {
	m := rootWithFolders(t, 120)
	m.folderBar.SetArchivePresent(true)
	km, warns := keys.MergeOverrides(keys.DefaultKeyMap(), map[string]map[string][]string{
		"folders": {"go_bottom": {"B"}},
	})
	require.Empty(t, warns)
	next, _ := m.WithKeyMap(km).Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	m = openFolderWith(t, next.(RootModel), tea.KeyPressMsg{Code: 'B', Text: "B"})
	assert.Equal(t, domain.ArchiveFolderID, m.activeFolder)
}

func TestFolders_ClickOpensRowAndBlankSpaceOnlyFocuses(t *testing.T) {
	for _, width := range []int{80, 120} {
		m := rootWithFolders(t, width)
		click := func(y int) tea.MouseClickMsg {
			return tea.MouseClickMsg(tea.Mouse{X: 3, Y: y, Button: tea.MouseLeft})
		}
		// The top border is y=0 and All Chats is y=1.
		m = openFolderWith(t, m, click(2))
		assert.Equal(t, 1, m.folderBar.Cursor())
		assert.Equal(t, 7, m.activeFolder)
		require.Equal(t, FocusChatList, m.focus)

		next, cmd := m.Update(click(4))
		require.Nil(t, cmd)
		m = next.(RootModel)
		assert.Equal(t, FocusFolders, m.focus)
		assert.Equal(t, 1, m.folderBar.Cursor())
		assert.Equal(t, 7, m.activeFolder)

		m = openFolderWith(t, m, click(1))
		assert.Zero(t, m.activeFolder)
	}
}

func TestFolders_ClickThroughHelpDoesNotOpenFolder(t *testing.T) {
	m := rootWithFolders(t, 80)
	next, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	m = next.(RootModel)
	require.NotNil(t, m.help)

	next, cmd := m.Update(tea.MouseClickMsg(tea.Mouse{X: 15, Y: 2, Button: tea.MouseLeft}))
	assert.Nil(t, cmd)
	assert.Equal(t, FocusChatList, next.(RootModel).focus)
	assert.Zero(t, next.(RootModel).folderBar.Cursor())
}

func TestFolders_LateJumpCannotUndoNewerSelection(t *testing.T) {
	m := rootWithFolders(t, 80)
	next, _ := m.Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	next, last := next.Update(tea.KeyPressMsg{Code: 'G', Text: "G"})
	require.NotNil(t, last)
	g := tea.KeyPressMsg{Code: 'g', Text: "g"}
	next, _ = next.Update(g)
	m = openFolderWith(t, next.(RootModel), g)

	// Bubble Tea can deliver the earlier command after the later one.
	next, _ = m.Update(last())
	m = next.(RootModel)
	assert.Zero(t, m.activeFolder)
	assert.Nil(t, m.folderBar.SelectedFilter())
}
