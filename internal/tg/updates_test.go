package tg

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/gotd/td/telegram/updates"
	"github.com/gotd/td/tg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
)

func newTestDispatcher(t *testing.T, suppress func(int) bool) (*tg.UpdateDispatcher, chan store.Event, chan store.Event) {
	t.Helper()
	mustDeliver := make(chan store.Event, 4)
	droppable := make(chan store.Event, 4)
	d := tg.NewUpdateDispatcher()
	setupDispatcher(&d, mustDeliver, droppable, zap.NewNop(), suppress, newNameCache(), time.Now)
	return &d, mustDeliver, droppable
}

func noSuppress(int) bool { return false }

func TestSetupDispatcher_NewMessage(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      7,
		PeerID:  &tg.PeerUser{UserID: 99},
		Message: "test update",
		Date:    int(time.Now().Unix()),
	}
	update := &tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
		Users:   nil,
		Chats:   nil,
	})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
		assert.Equal(t, "test update", evt.Message.Text)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_ServiceMessageIgnored(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	svcMsg := &tg.MessageService{ID: 1}
	update := &tg.UpdateNewMessage{Message: svcMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
	})
	require.NoError(t, err)

	select {
	case <-mustDeliver:
		t.Fatal("unexpected event for service message")
	case <-time.After(100 * time.Millisecond):
		// expected: no event
	}
}

func TestSetupDispatcher_SuppressesID(t *testing.T) {
	suppressed := map[int]bool{7: true}
	dispatcher, mustDeliver, _ := newTestDispatcher(t, func(id int) bool {
		return suppressed[id]
	})

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      7,
		PeerID:  &tg.PeerUser{UserID: 1},
		Message: "echo",
		Date:    int(time.Now().Unix()),
	}
	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{&tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}},
	})
	require.NoError(t, err)

	select {
	case <-mustDeliver:
		t.Fatal("suppressed message must not reach events channel")
	case <-time.After(100 * time.Millisecond):
		// expected: no event
	}
}

func TestSetupDispatcher_SuppressesID_ConsumeOnce(t *testing.T) {
	suppressed := map[int]bool{7: true}
	dispatcher, mustDeliver, _ := newTestDispatcher(t, func(id int) bool {
		if suppressed[id] {
			delete(suppressed, id)
			return true
		}
		return false
	})

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      7,
		PeerID:  &tg.PeerUser{UserID: 1},
		Message: "echo",
		Date:    int(time.Now().Unix()),
	}
	handle := func() {
		_ = dispatcher.Handle(ctx, &tg.Updates{
			Updates: []tg.UpdateClass{&tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}},
		})
	}

	// First delivery: suppressed
	handle()
	select {
	case <-mustDeliver:
		t.Fatal("first delivery must be suppressed")
	case <-time.After(50 * time.Millisecond):
	}

	// Second delivery of the same ID: must pass through
	handle()
	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
	case <-time.After(time.Second):
		t.Fatal("second delivery must not be suppressed")
	}
}

func TestSetupDispatcher_UserStatusOnline_EmitsPresenceEvent(t *testing.T) {
	dispatcher, _, droppable := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	upd := &tg.UpdateUserStatus{
		UserID: 42,
		Status: &tg.UserStatusOnline{},
	}
	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{upd},
	})
	require.NoError(t, err)

	select {
	case evt := <-droppable:
		assert.Equal(t, store.EventUserPresence, evt.Kind)
		assert.Equal(t, int64(42), evt.ChatID)
		assert.True(t, evt.Online)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_UserStatusOffline_EmitsPresenceEvent(t *testing.T) {
	dispatcher, _, droppable := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	upd := &tg.UpdateUserStatus{
		UserID: 42,
		Status: &tg.UserStatusOffline{},
	}
	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{upd},
	})
	require.NoError(t, err)

	select {
	case evt := <-droppable:
		assert.Equal(t, store.EventUserPresence, evt.Kind)
		assert.Equal(t, int64(42), evt.ChatID)
		assert.False(t, evt.Online)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_PrivateMessage_NilFromID_SenderNameIsPeerName(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      20,
		PeerID:  &tg.PeerUser{UserID: 42},
		Message: "hello",
		Date:    int(time.Now().Unix()),
		// FromID is nil — incoming private message without explicit sender
	}
	update := &tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
		Users:   []tg.UserClass{&tg.User{ID: 42, FirstName: "Alice"}},
	})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
		assert.Equal(t, "Alice", evt.Message.SenderName)
		assert.Equal(t, int64(42), evt.Message.SenderID)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_ForwardedMessage_SetsForwardName(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	fwd := tg.MessageFwdHeader{}
	fwd.SetFromID(&tg.PeerUser{UserID: 77})
	rawMsg := &tg.Message{
		ID:      30,
		PeerID:  &tg.PeerUser{UserID: 42},
		FromID:  &tg.PeerUser{UserID: 42},
		Message: "forwarded",
		Date:    int(time.Now().Unix()),
	}
	rawMsg.SetFwdFrom(fwd)
	update := &tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
		Users: []tg.UserClass{
			&tg.User{ID: 42, FirstName: "Alice"},
			&tg.User{ID: 77, FirstName: "Bob"},
		},
	})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
		require.NotNil(t, evt.Message.Forward)
		assert.Equal(t, "Bob", evt.Message.Forward.From)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

// A supergroup live update sometimes omits the sender's User entity. The name
// seen in an earlier update from that sender must be reused instead of leaving
// SenderName empty (renders "?"). Reproduces #161.
func TestSetupDispatcher_ChannelMessage_MissingSenderEntity_ResolvesFromCache(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)
	ctx := context.Background()

	// First message carries the sender's User entity — seeds the name cache.
	msg1 := &tg.Message{
		ID:      101,
		PeerID:  &tg.PeerChannel{ChannelID: 500},
		FromID:  &tg.PeerUser{UserID: 42},
		Message: "first",
		Date:    int(time.Now().Unix()),
	}
	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{&tg.UpdateNewChannelMessage{Message: msg1, Pts: 1, PtsCount: 1}},
		Users:   []tg.UserClass{&tg.User{ID: 42, FirstName: "Igor", LastName: "Bloom"}},
	})
	require.NoError(t, err)
	select {
	case evt := <-mustDeliver:
		require.Equal(t, "Igor Bloom", evt.Message.SenderName)
	case <-time.After(time.Second):
		t.Fatal("no event received for first message")
	}

	// Second message from the same sender omits the User entity in this update.
	msg2 := &tg.Message{
		ID:      102,
		PeerID:  &tg.PeerChannel{ChannelID: 500},
		FromID:  &tg.PeerUser{UserID: 42},
		Message: "second",
		Date:    int(time.Now().Unix()),
	}
	err = dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{&tg.UpdateNewChannelMessage{Message: msg2, Pts: 2, PtsCount: 1}},
		Users:   nil, // sender entity absent — the #161 condition
	})
	require.NoError(t, err)
	select {
	case evt := <-mustDeliver:
		assert.Equal(t, "Igor Bloom", evt.Message.SenderName,
			"missing sender entity must resolve from the name cache, not render empty")
	case <-time.After(time.Second):
		t.Fatal("no event received for second message")
	}
}

func TestSetupDispatcher_NewChannelMessage_SenderNameIsChannelTitle(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      10,
		PeerID:  &tg.PeerChannel{ChannelID: 500},
		Message: "breaking news",
		Date:    int(time.Now().Unix()),
		// FromID is nil — anonymous channel post
	}
	update := &tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
		Chats:   []tg.ChatClass{&tg.Channel{ID: 500, Title: "Tech News"}},
	})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
		assert.Equal(t, "Tech News", evt.Message.SenderName)
		assert.Equal(t, int64(0), evt.Message.SenderID)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_GroupChatMessage_SenderNameIsChatTitle(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      15,
		PeerID:  &tg.PeerChat{ChatID: 456},
		Message: "group message",
		Date:    int(time.Now().Unix()),
		// FromID is nil — anonymous group message
	}
	update := &tg.UpdateNewMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
		Chats:   []tg.ChatClass{&tg.Chat{ID: 456, Title: "Team Chat"}},
	})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
		assert.Equal(t, "Team Chat", evt.Message.SenderName)
		assert.Equal(t, int64(0), evt.Message.SenderID)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_NewChannelMessage_EmitsEvent(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      11,
		PeerID:  &tg.PeerChannel{ChannelID: 600},
		Message: "supergroup message",
		Date:    int(time.Now().Unix()),
		// FromID is nil — anonymous channel post
	}
	update := &tg.UpdateNewChannelMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
		Chats:   []tg.ChatClass{&tg.Channel{ID: 600, Title: "Supergroup"}},
	})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNewMessage, evt.Kind)
		assert.Equal(t, "supergroup message", evt.Message.Text)
		assert.Equal(t, int64(600), evt.Message.ChatID)
		assert.Equal(t, "Supergroup", evt.Message.SenderName)
		assert.Equal(t, int64(0), evt.Message.SenderID)
	case <-time.After(time.Second):
		t.Fatal("no event received for channel message")
	}
}

func TestSetupDispatcher_NewChannelMessage_Suppressed(t *testing.T) {
	suppressed := map[int]bool{12: true}
	dispatcher, mustDeliver, _ := newTestDispatcher(t, func(id int) bool {
		return suppressed[id]
	})

	ctx := context.Background()
	rawMsg := &tg.Message{
		ID:      12,
		PeerID:  &tg.PeerChannel{ChannelID: 600},
		Message: "echo",
		Date:    int(time.Now().Unix()),
	}
	update := &tg.UpdateNewChannelMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(ctx, &tg.Updates{
		Updates: []tg.UpdateClass{update},
	})
	require.NoError(t, err)

	select {
	case <-mustDeliver:
		t.Fatal("suppressed channel message must not reach events channel")
	case <-time.After(100 * time.Millisecond):
		// expected: no event
	}
}

func TestSetupDispatcher_NotifySettings_Muted_EmitsMuteEvent(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	var settings tg.PeerNotifySettings
	settings.SetMuteUntil(2147483647) // math.MaxInt32: muted indefinitely
	upd := &tg.UpdateNotifySettings{
		Peer:           &tg.NotifyPeer{Peer: &tg.PeerChannel{ChannelID: 500}},
		NotifySettings: settings,
	}
	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{upd}})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventMuteUpdate, evt.Kind)
		assert.Equal(t, int64(500), evt.ChatID)
		assert.True(t, evt.Muted)
		assert.True(t, evt.MuteOwn, "the update is about the peer's own notify settings")
	case <-time.After(time.Second):
		t.Fatal("no mute event received")
	}
}

func TestSetupDispatcher_NotifySettings_Unmuted_EmitsMuteEvent(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	var settings tg.PeerNotifySettings
	settings.SetMuteUntil(0)
	upd := &tg.UpdateNotifySettings{
		Peer:           &tg.NotifyPeer{Peer: &tg.PeerUser{UserID: 42}},
		NotifySettings: settings,
	}
	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{upd}})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventMuteUpdate, evt.Kind)
		assert.Equal(t, int64(42), evt.ChatID)
		assert.False(t, evt.Muted)
		assert.True(t, evt.MuteOwn, "the update is about the peer's own notify settings")
	case <-time.After(time.Second):
		t.Fatal("no mute event received")
	}
}

func TestSetupDispatcher_NotifySettings_ScopeChange_EmitsScopeEvent(t *testing.T) {
	tests := []struct {
		peer  tg.NotifyPeerClass
		scope domain.NotifyScope
	}{
		{&tg.NotifyUsers{}, domain.NotifyScopeUsers},
		{&tg.NotifyChats{}, domain.NotifyScopeChats},
		{&tg.NotifyBroadcasts{}, domain.NotifyScopeBroadcasts},
	}
	for _, tc := range tests {
		dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

		var settings tg.PeerNotifySettings
		settings.SetMuteUntil(2147483647)
		upd := &tg.UpdateNotifySettings{Peer: tc.peer, NotifySettings: settings}
		err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{upd}})
		require.NoError(t, err)

		select {
		case evt := <-mustDeliver:
			assert.Equal(t, store.EventNotifyScope, evt.Kind, "the account's default settings are their own update")
			assert.Equal(t, tc.scope, evt.Scope)
			assert.True(t, evt.Muted)
			assert.Equal(t, int64(0), evt.ChatID, "the scope is not about one chat")
		case <-time.After(time.Second):
			t.Fatal("no scope event received")
		}
	}
}

func TestSetupDispatcher_NotifySettings_ScopeUnmuted_EmitsScopeEvent(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	upd := &tg.UpdateNotifySettings{Peer: &tg.NotifyChats{}, NotifySettings: tg.PeerNotifySettings{}}
	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{upd}})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventNotifyScope, evt.Kind)
		assert.Equal(t, domain.NotifyScopeChats, evt.Scope)
		assert.False(t, evt.Muted, "the scope has no mute_until: it is unmuted")
	case <-time.After(time.Second):
		t.Fatal("no scope event received")
	}
}

// Stand: the real gotd updates manager delivering a per-peer mute update the
// way the server does (updateShort), then a message. The mute must reach the
// store: this is the path through the engine, not just the dispatcher.
func TestStand_MuteUpdateThenMessage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	mustDeliver := make(chan store.Event, 32)
	droppable := make(chan store.Event, 32)
	dispatcher := tg.NewUpdateDispatcher()
	setupDispatcher(&dispatcher, mustDeliver, droppable, zap.NewNop(),
		func(int) bool { return false }, newNameCache(), time.Now)

	api := &standAPI{}
	manager := updates.New(updates.Config{Handler: dispatcher})
	started := make(chan struct{})
	go func() {
		_ = manager.Run(ctx, api, 1, updates.AuthOptions{
			OnStart: func(context.Context) { close(started) },
		})
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("manager never started")
	}

	var settings tg.PeerNotifySettings
	settings.SetMuteUntil(2147483647) // math.MaxInt32: muted indefinitely
	require.NoError(t, manager.Handle(ctx, &tg.UpdateShort{
		Update: &tg.UpdateNotifySettings{
			Peer:           &tg.NotifyPeer{Peer: &tg.PeerChannel{ChannelID: 500}},
			NotifySettings: settings,
		},
		Date: int(time.Now().Unix()),
	}))

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventMuteUpdate, evt.Kind)
		assert.Equal(t, int64(500), evt.ChatID)
		assert.True(t, evt.Muted)
		assert.True(t, evt.MuteOwn, "the update is about the peer's own notify settings")
	case <-time.After(2 * time.Second):
		t.Fatal("no mute event")
	}
}

func TestSetupDispatcher_EditMessage_EmitsEditEvent(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	editDate := int(time.Now().Unix())
	rawMsg := &tg.Message{
		ID:       7,
		PeerID:   &tg.PeerUser{UserID: 99},
		Message:  "edited text",
		Date:     int(time.Now().Unix()),
		EditDate: editDate,
	}
	update := &tg.UpdateEditMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{update}})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventEditMessage, evt.Kind)
		assert.Equal(t, 7, evt.Message.ID)
		assert.Equal(t, int64(99), evt.Message.ChatID)
		assert.Equal(t, "edited text", evt.Message.Text)
		require.NotNil(t, evt.Message.EditDate)
	case <-time.After(time.Second):
		t.Fatal("no edit event received")
	}
}

func TestSetupDispatcher_EditChannelMessage_EmitsEditEvent(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	rawMsg := &tg.Message{
		ID:       11,
		PeerID:   &tg.PeerChannel{ChannelID: 600},
		Message:  "edited channel post",
		Date:     int(time.Now().Unix()),
		EditDate: int(time.Now().Unix()),
	}
	update := &tg.UpdateEditChannelMessage{Message: rawMsg, Pts: 1, PtsCount: 1}

	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{update}})
	require.NoError(t, err)

	select {
	case evt := <-mustDeliver:
		assert.Equal(t, store.EventEditMessage, evt.Kind)
		assert.Equal(t, 11, evt.Message.ID)
		assert.Equal(t, int64(600), evt.Message.ChatID)
		assert.Equal(t, "edited channel post", evt.Message.Text)
	case <-time.After(time.Second):
		t.Fatal("no edit event received for channel message")
	}
}

func TestSetupDispatcher_EditServiceMessageIgnored(t *testing.T) {
	dispatcher, mustDeliver, _ := newTestDispatcher(t, noSuppress)

	update := &tg.UpdateEditMessage{Message: &tg.MessageService{ID: 1}, Pts: 1, PtsCount: 1}
	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{update}})
	require.NoError(t, err)

	select {
	case <-mustDeliver:
		t.Fatal("unexpected event for edited service message")
	case <-time.After(100 * time.Millisecond):
		// expected: no event
	}
}

func TestConvertTypingAction_Typing(t *testing.T) {
	assert.Equal(t, domain.TypingActionTyping, convertTypingAction(&tg.SendMessageTypingAction{}))
}

func TestConvertTypingAction_UploadPhoto(t *testing.T) {
	assert.Equal(t, domain.TypingActionUploadPhoto, convertTypingAction(&tg.SendMessageUploadPhotoAction{}))
}

func TestConvertTypingAction_Cancel(t *testing.T) {
	assert.Equal(t, domain.TypingActionCancel, convertTypingAction(&tg.SendMessageCancelAction{}))
}

func TestConvertTypingAction_Unknown(t *testing.T) {
	assert.Equal(t, domain.TypingActionUnknown, convertTypingAction(&tg.SendMessageGamePlayAction{}))
}

func TestSetupDispatcher_UserTyping_EmitsTypingEvent(t *testing.T) {
	dispatcher, _, droppable := newTestDispatcher(t, noSuppress)

	upd := &tg.UpdateUserTyping{
		UserID: 55,
		Action: &tg.SendMessageTypingAction{},
	}
	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{upd}})
	require.NoError(t, err)

	select {
	case evt := <-droppable:
		assert.Equal(t, store.EventTyping, evt.Kind)
		assert.Equal(t, int64(55), evt.ChatID)
		assert.Equal(t, domain.TypingActionTyping, evt.TypingAction)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestSetupDispatcher_ChatUserTyping_EmitsTypingEvent(t *testing.T) {
	dispatcher, _, droppable := newTestDispatcher(t, noSuppress)

	upd := &tg.UpdateChatUserTyping{
		ChatID: 100,
		Action: &tg.SendMessageUploadPhotoAction{},
	}
	err := dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{upd}})
	require.NoError(t, err)

	select {
	case evt := <-droppable:
		assert.Equal(t, store.EventTyping, evt.Kind)
		assert.Equal(t, int64(100), evt.ChatID)
		assert.Equal(t, domain.TypingActionUploadPhoto, evt.TypingAction)
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
}

func TestExtractPeerID(t *testing.T) {
	cases := []struct {
		name   string
		raw    tg.MessageClass
		wantID int64
	}{
		{
			name:   "PeerUser",
			raw:    &tg.Message{PeerID: &tg.PeerUser{UserID: 42}},
			wantID: 42,
		},
		{
			name:   "PeerChat",
			raw:    &tg.Message{PeerID: &tg.PeerChat{ChatID: 100}},
			wantID: 100,
		},
		{
			name:   "PeerChannel",
			raw:    &tg.Message{PeerID: &tg.PeerChannel{ChannelID: 200}},
			wantID: 200,
		},
		{
			name:   "ServiceMessage",
			raw:    &tg.MessageService{ID: 1},
			wantID: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractPeerID(tc.raw)
			assert.Equal(t, tc.wantID, got)
		})
	}
}

func TestIsPeerUser(t *testing.T) {
	cases := []struct {
		name string
		raw  tg.MessageClass
		want bool
	}{
		{
			name: "PeerUser",
			raw:  &tg.Message{PeerID: &tg.PeerUser{UserID: 42}},
			want: true,
		},
		{
			name: "PeerChat",
			raw:  &tg.Message{PeerID: &tg.PeerChat{ChatID: 100}},
			want: false,
		},
		{
			name: "PeerChannel",
			raw:  &tg.Message{PeerID: &tg.PeerChannel{ChannelID: 200}},
			want: false,
		},
		{
			name: "ServiceMessage",
			raw:  &tg.MessageService{ID: 1},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, isPeerUser(tc.raw))
		})
	}
}
