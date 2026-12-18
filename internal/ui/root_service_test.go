package ui_test

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui"
)

// rootOnAServiceMessage opens a chat whose only message is a service message
// of our own, with the cursor on it.
func rootOnAServiceMessage(t *testing.T) ui.RootModel {
	t.Helper()
	m, st := newRootWithOpenChat(t)
	st.AppendMessage(domain.Message{
		ID: 10, ChatID: 1, IsOut: true, Date: time.Now(),
		Service: &domain.ServiceAction{Kind: domain.ServicePin},
	})
	newM, _ := applyHistory(t, m, st, 1)
	return newM.(ui.RootModel)
}

func press(m ui.RootModel, r rune) (ui.RootModel, tea.Cmd) {
	newM, cmd := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	return newM.(ui.RootModel), cmd
}

// A service message is recorded, not written: the keys that reply to, edit,
// react to or forward a message do nothing on it (#344).
func TestRoot_MessageKeysDoNothingOnAServiceMessage(t *testing.T) {
	cases := map[rune]func(ui.RootModel) bool{
		'r': func(m ui.RootModel) bool { return m.Chat().ReplyToMsgID() != 0 },
		'e': func(m ui.RootModel) bool { return m.Chat().EditMsgID() != 0 },
		't': func(m ui.RootModel) bool { return m.ReactionPickerOpen() },
		'f': func(m ui.RootModel) bool { return m.SearchActive() },
	}
	for key, acted := range cases {
		m, _ := press(rootOnAServiceMessage(t), key)
		assert.False(t, acted(m), "%c", key)
	}
}

// The menu on a service message is the service one: its reply key does
// nothing and the menu stays open (#344).
func TestRoot_TheMenuOnAServiceMessageOffersNoReply(t *testing.T) {
	m := rootOnAServiceMessage(t)

	m, _ = press(m, ' ')
	require.True(t, m.ContextMenuOpen())
	m, cmd := press(m, 'r')
	assert.Nil(t, cmd)
	assert.True(t, m.ContextMenuOpen())
}
