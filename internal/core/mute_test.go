package core

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
)

// How mute state reaches the store, and what it silences. A chat is muted by
// its own notify settings (muted here or on another device) or, when it has
// none, by the account's default settings for its kind.

// A mute set on another device silences the chat, like the mute set in tele.
func TestMuteEvent_SilencesTheChat(t *testing.T) {
	n := &mockNotifier{}
	o, st := newTestOwnerNotified(t, n)
	st.SetChat(domain.Chat{ID: 2, Title: "Bob"})

	o.handleEvent(store.Event{Kind: store.EventMuteUpdate, ChatID: 2, Muted: true, MuteOwn: true})
	c, ok := st.GetChat(2)
	require.True(t, ok)
	assert.True(t, c.IsMuted, "mute event must set the flag")
	assert.True(t, c.MuteOwn, "the mute is the peer's own setting")

	o.handleEvent(store.Event{Kind: store.EventNewMessage,
		Message: domain.Message{ChatID: 2, ID: 1, Text: "hey", Date: time.Now()}})
	assert.Len(t, n.calls, 0, "muted chat must not notify")
}

func TestInAppMute_SilencesTheChat(t *testing.T) {
	n := &mockNotifier{}
	o, s := newOwnerWithClient(t, &stubClient{})
	o.notifier = n
	o.cfg.Store(notifyConfig(true, true))
	st := s.Store()
	st.SetChat(domain.Chat{ID: 2, Title: "Bob", Peer: domain.Peer{ID: 2, Type: domain.PeerUser}})

	require.NoError(t, o.SetMuted(context.Background(), domain.HistoryKey{ChatID: 2}, true))
	c, ok := st.GetChat(2)
	require.True(t, ok)
	assert.True(t, c.IsMuted, "SetMuted must set the flag")

	o.handleEvent(store.Event{Kind: store.EventNewMessage,
		Message: domain.Message{ChatID: 2, ID: 1, Text: "hey", Date: time.Now()}})
	assert.Len(t, n.calls, 0, "muted chat must not notify")
}

// The account's defaults mute a kind of chats. A chat of that kind that
// carries no notify settings of its own is muted by them, even though the
// update stream never said a word about that chat (#263).
func TestScopeMute_ReachChatWithoutOwnSettings(t *testing.T) {
	n := &mockNotifier{}
	o, s := newOwnerWithClient(t, &stubClient{})
	o.notifier = n
	o.cfg.Store(notifyConfig(true, true))
	st := s.Store()
	st.SetChat(domain.Chat{ID: 2, Title: "Dev", Peer: domain.Peer{ID: 2, Type: domain.PeerSuperGroup}})
	st.SetChat(domain.Chat{ID: 3, Title: "Ada", Peer: domain.Peer{ID: 3, Type: domain.PeerUser}})

	o.handleEvent(store.Event{Kind: store.EventNotifyScope, Scope: domain.NotifyScopeChats, Muted: true})
	muted, ok := st.GetChat(2)
	require.True(t, ok)
	assert.True(t, muted.IsMuted, "a group chat without own settings follows the muted chats scope")
	assert.False(t, muted.MuteOwn)
	alive, ok := st.GetChat(3)
	require.True(t, ok)
	assert.False(t, alive.IsMuted, "a private chat follows its own scope")

	for _, e := range []store.Event{
		{Kind: store.EventNewMessage, Message: domain.Message{ChatID: 2, ID: 1, Text: "hey", Date: time.Now()}},
		{Kind: store.EventNewMessage, Message: domain.Message{ChatID: 3, ID: 2, Text: "hello", Date: time.Now()}},
	} {
		o.handleEvent(e)
	}
	assert.Len(t, n.calls, 1, "the muted chat must not notify")
	assert.Contains(t, n.calls[0].body, "hello", "the unmuted chat does")
}

// A chat that carries its own notify settings keeps them whatever the account
// defaults say: it was muted or unmuted here or on another device, on purpose.
func TestScopeMute_SkipsChatWithOwnSettings(t *testing.T) {
	n := &mockNotifier{}
	o, s := newOwnerWithClient(t, &stubClient{})
	o.notifier = n
	o.cfg.Store(notifyConfig(true, true))
	st := s.Store()
	st.SetChat(domain.Chat{ID: 2, Title: "Ch", Peer: domain.Peer{ID: 2, Type: domain.PeerChannel}, IsMuted: false, MuteOwn: true})

	o.handleEvent(store.Event{Kind: store.EventNotifyScope, Scope: domain.NotifyScopeBroadcasts, Muted: true})
	c, ok := st.GetChat(2)
	require.True(t, ok)
	assert.False(t, c.IsMuted, "the chat's own unmute survives the muted scope")

	o.handleEvent(store.Event{Kind: store.EventNewMessage,
		Message: domain.Message{ChatID: 2, ID: 1, Text: "hey", Date: time.Now()}})
	assert.Len(t, n.calls, 1, "the chat keeps its own unmute")
}

// The scope going unmuted lets the chats that follow it speak again.
func TestScopeMute_LiftedUnmutesFollowingChats(t *testing.T) {
	n := &mockNotifier{}
	o, s := newOwnerWithClient(t, &stubClient{})
	o.notifier = n
	o.cfg.Store(notifyConfig(true, true))
	st := s.Store()
	st.SetChat(domain.Chat{ID: 2, Title: "Ch", Peer: domain.Peer{ID: 2, Type: domain.PeerChannel}})

	o.handleEvent(store.Event{Kind: store.EventNotifyScope, Scope: domain.NotifyScopeBroadcasts, Muted: true})
	o.handleEvent(store.Event{Kind: store.EventNotifyScope, Scope: domain.NotifyScopeBroadcasts, Muted: false})

	c, ok := st.GetChat(2)
	require.True(t, ok)
	assert.False(t, c.IsMuted, "the unmuted scope unmutes the chat")

	o.handleEvent(store.Event{Kind: store.EventNewMessage,
		Message: domain.Message{ChatID: 2, ID: 1, Text: "hey", Date: time.Now()}})
	assert.Len(t, n.calls, 1, "the chat speaks again")
}
