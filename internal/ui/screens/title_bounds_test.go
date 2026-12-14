package screens

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
	"github.com/stretchr/testify/require"
)

func TestTitlesStayWithinRow(t *testing.T) {
	for _, title := range []string{"2\U0000FE0F\U000020E3 " + strings.Repeat("Channel ", 10), "#\U0000FE0F\U000020E3 " + strings.Repeat("Folder ", 10), "Cafe\U00000301 " + strings.Repeat("title ", 10), strings.Repeat("中文", 20)} {
		for _, badge := range []string{"", "[99+]"} {
			for width := 12; width <= 40; width++ {
				t.Run(fmt.Sprintf("%q/%s/%d", title, badge, width), func(t *testing.T) {
					row := rowContent(title, badge, width, theme.S().Body, func(s string) string { return s })
					require.Equal(t, width, lipgloss.Width(row))
				})
			}
		}
	}
}

func TestFolderTitlesStayWithinRow(t *testing.T) {
	for width := 12; width <= 30; width++ {
		m := NewFoldersModel()
		m.SetSize(width, 10)
		m.SetUnreadCounts(map[int]int{1: 100})
		row := m.formatEntry(domain.FolderFilter{ID: 1, Title: "2\U0000FE0F\U000020E3 " + strings.Repeat("Folder ", 10)}, false)
		require.Equal(t, width, lipgloss.Width(row), "width %d", width)
	}
}
