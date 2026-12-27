package screens

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/layout"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// FolderSelectedMsg is emitted when the user confirms a folder selection.
// Filter is nil when "All Chats" is selected.
type FolderSelectedMsg struct {
	selection uint64
	Filter    *domain.FolderFilter
	KeepFocus bool // Jump keys leave focus in the folder pane for the next move.
}

var allChatsFilter = domain.FolderFilter{ID: 0, Title: "All Chats"}

var archiveFilter = domain.FolderFilter{ID: domain.ArchiveFolderID, Title: "Archive"}

type FoldersModel struct {
	folders      []domain.FolderFilter // computed: [AllChats] + realFolders + (Archive?)
	realFolders  []domain.FolderFilter
	showArchive  bool
	cursor       int
	activeIdx    int
	selection    uint64
	width        int
	height       int
	focused      bool
	unreadCounts map[int]int
}

func NewFoldersModel() *FoldersModel {
	m := &FoldersModel{unreadCounts: make(map[int]int)}
	m.rebuild()
	return m
}

func (m *FoldersModel) SetFolders(folders []domain.FolderFilter) {
	m.realFolders = folders
	m.rebuild()
}

// SetArchivePresent shows or hides the Archive virtual folder entry. The
// Archive entry appears only while at least one archived chat exists, so an
// empty Archive is never drawn.
func (m *FoldersModel) SetArchivePresent(present bool) {
	if m.showArchive == present {
		return
	}
	m.showArchive = present
	m.rebuild()
}

// rebuild recomputes the folder list (All Chats, real folders, optional
// Archive) while preserving the cursor and active selection by filter ID.
func (m *FoldersModel) rebuild() {
	cursorID := m.idAt(m.cursor)
	activeID := m.idAt(m.activeIdx)

	folders := make([]domain.FolderFilter, 0, len(m.realFolders)+2)
	folders = append(folders, allChatsFilter)
	folders = append(folders, m.realFolders...)
	if m.showArchive {
		folders = append(folders, archiveFilter)
	}
	m.folders = folders

	m.cursor = m.indexOfID(cursorID)
	m.activeIdx = m.indexOfID(activeID)
}

func (m *FoldersModel) idAt(idx int) int {
	if idx >= 0 && idx < len(m.folders) {
		return m.folders[idx].ID
	}
	return 0
}

func (m *FoldersModel) indexOfID(id int) int {
	for i, f := range m.folders {
		if f.ID == id {
			return i
		}
	}
	return 0 // fall back to All Chats
}

func (m *FoldersModel) SetFocused(focused bool)            { m.focused = focused }
func (m *FoldersModel) Focused() bool                      { return m.focused }
func (m *FoldersModel) SetSize(width, height int)          { m.width = width; m.height = height }
func (m *FoldersModel) SetUnreadCounts(counts map[int]int) { m.unreadCounts = counts }
func (m *FoldersModel) Cursor() int                        { return m.cursor }

// ScrollInfo reports the folders pane scroll position. The folders view does
// not currently clip/scroll, so Offset is always 0; the indicator is shown only
// if the list overflows the pane height (rare).
func (m *FoldersModel) ScrollInfo() components.ScrollInfo {
	return components.ScrollInfo{Total: len(m.folders), Visible: m.height, Offset: 0}
}
func (m *FoldersModel) Folders() []domain.FolderFilter { return m.folders }
func (m *FoldersModel) Context() keys.Context          { return keys.ContextFolders }

// SelectedFilter returns the currently active filter. Nil means All Chats.
func (m *FoldersModel) SelectedFilter() *domain.FolderFilter {
	if m.activeIdx == 0 {
		return nil
	}
	f := m.folders[m.activeIdx]
	return &f
}

func (m *FoldersModel) HasFolders() bool {
	return len(m.folders) > 1
}

func (m *FoldersModel) Init() tea.Cmd { return nil }

func (m FoldersModel) Update(msg tea.Msg) (layout.Pane, tea.Cmd) {
	if !m.focused {
		return &m, nil
	}
	action, ok := msg.(keys.ActionMsg)
	if !ok {
		return &m, nil
	}
	switch action.Action {
	case keys.ActionDown:
		if m.cursor < len(m.folders)-1 {
			m.cursor++
		}
	case keys.ActionUp:
		if m.cursor > 0 {
			m.cursor--
		}
	case keys.ActionGoTop:
		m.cursor = 0
		return &m, m.open(true)
	case keys.ActionGoBottom:
		m.cursor = len(m.folders) - 1
		return &m, m.open(true)
	case keys.ActionConfirm:
		return &m, m.open(false)
	}
	return &m, nil
}

// OpenAtRow opens the folder under a click. Each folder occupies one content
// row, starting with All Chats. Blank space below the list has no action.
func (m *FoldersModel) OpenAtRow(row int) tea.Cmd {
	if row < 0 || row >= len(m.folders) {
		return nil
	}
	m.cursor = row
	return m.open(false)
}

func (m *FoldersModel) open(keepFocus bool) tea.Cmd {
	m.activeIdx = m.cursor
	m.selection++
	msg := FolderSelectedMsg{Filter: m.SelectedFilter(), KeepFocus: keepFocus, selection: m.selection}
	return func() tea.Msg { return msg }
}

// Superseded reports whether a newer selection was made while the command
// was in flight. Direct requests have no sequence number.
func (msg FolderSelectedMsg) Superseded(m *FoldersModel) bool {
	return msg.selection != 0 && msg.selection != m.selection
}

func (m FoldersModel) View() string {
	var lines []string
	for i, f := range m.folders {
		label := m.formatEntry(f, i == m.activeIdx)
		// formatEntry returns plain text, so the whole label can be styled at
		// once: there is no inner run whose reset would cut the colour short.
		style := theme.S().Body
		if i == m.cursor && m.focused {
			style = theme.S().SelectedFolder
		} else if i == m.activeIdx {
			style = theme.S().BodyBold
		}
		lines = append(lines, style.Render(label))
	}
	return joinLines(lines)
}

func (m FoldersModel) formatEntry(f domain.FolderFilter, active bool) string {
	badge := ""
	if f.ID != 0 {
		if n, ok := m.unreadCounts[f.ID]; ok && n > 0 {
			if n > 99 {
				badge = "[99+]"
			} else {
				badge = fmt.Sprintf("[%d]", n)
			}
		}
	}
	prefix := "  "
	if active {
		prefix = "▶ "
	}
	nameWidth := m.width - lipgloss.Width(prefix) - lipgloss.Width(badge)
	if badge != "" {
		nameWidth-- // reserve 1 col for separator space
	}
	if nameWidth < 1 {
		nameWidth = 1
	}
	name := components.TruncateText(f.Title, nameWidth)
	line := prefix + padRight(name, nameWidth)
	if badge != "" {
		line += " " + badge
	}
	return line
}

func padRight(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	for i := w; i < width; i++ {
		s += " "
	}
	return s
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}
