package ui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/ui/media"
)

func TestSixelPhotoViewer(t *testing.T) {
	m := newSizedModel(t)
	m.imageMode = media.ModeSixel
	pv := &photoViewer{img: solidImage(32, 16)}
	m.photoViewer = pv
	query := m.updateSixel(nil, nil)
	require.Equal(t, "\x1b[16t", query().(tea.RawMsg).Msg)
	require.Nil(t, m.updateSixel(pv, tea.FocusMsg{}))
	reply := uv.CellSizeEvent{Width: 8, Height: 16}
	encode := m.updateSixel(pv, reply)
	if m.sixel.waiting {
		encode = m.updateSixel(pv, reply)
	}
	require.NotNil(t, encode)
	require.Nil(t, m.updateSixel(pv, reply))
	data := encode().(tea.RawMsg).Msg
	top, left := m.photoOrigin(pv.cols+2, pv.rows+2)
	require.Contains(t, fmt.Sprint(data), fmt.Sprintf("\x1b[%d;%dH", top+2, left+2))
	require.NotNil(t, m.updateSixel(pv, tea.WindowSizeMsg{Width: 80, Height: 30}))
	require.Empty(t, fmt.Sprint(data))
	require.Nil(t, encode())
	m.photoViewer = nil
	require.Nil(t, m.updateSixel(pv, nil))
	require.Nil(t, m.updateSixel(nil, reply))
}
