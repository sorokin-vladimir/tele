package tg

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestDialogMutes_OnlyUnsetMuteInheritsCategory(t *testing.T) {
	var mutes dialogMutes
	now := time.Now()
	var muted, unmuted tg.PeerNotifySettings
	muted.SetMuteUntil(math.MaxInt32)
	unmuted.SetMuteUntil(0)
	mutes.setDefault(notifyChannels, muted, now)

	require.True(t, mutes.remember(domain.Peer{ID: 1, Type: domain.PeerChannel}, tg.PeerNotifySettings{}, now))
	require.False(t, mutes.remember(domain.Peer{ID: 2, Type: domain.PeerChannel}, unmuted, now))
	require.False(t, mutes.remember(domain.Peer{ID: 3, Type: domain.PeerSuperGroup}, tg.PeerNotifySettings{}, now))
	require.True(t, mutes.remember(domain.Peer{ID: 4, Type: domain.PeerSuperGroup}, muted, now))

	// Resetting a per-chat setting restores inheritance.
	require.True(t, mutes.updatePeer(&tg.PeerChannel{ChannelID: 2}, tg.Entities{}, tg.PeerNotifySettings{}, now))
}

func TestNotifySettings_CategoryUpdateChangesOnlyInheritedChats(t *testing.T) {
	var mutes dialogMutes
	now := time.Now()
	var muted, unmuted tg.PeerNotifySettings
	muted.SetMuteUntil(math.MaxInt32)
	unmuted.SetMuteUntil(0)
	mutes.remember(domain.Peer{ID: 1, Type: domain.PeerChannel}, tg.PeerNotifySettings{}, now)
	mutes.remember(domain.Peer{ID: 2, Type: domain.PeerChannel}, unmuted, now)
	mutes.remember(domain.Peer{ID: 3, Type: domain.PeerSuperGroup}, tg.PeerNotifySettings{}, now)
	events := make(chan store.Event, 4)
	dispatcher := tg.NewUpdateDispatcher()
	setupDispatcher(&dispatcher, events, nil, zap.NewNop(), noSuppress, newNameCache(), func() time.Time { return now }, &mutes)

	for _, test := range []struct {
		settings  tg.PeerNotifySettings
		wantMuted bool
	}{{muted, true}, {unmuted, false}} {
		require.NoError(t, dispatcher.Handle(context.Background(), &tg.Updates{Updates: []tg.UpdateClass{
			&tg.UpdateNotifySettings{Peer: &tg.NotifyBroadcasts{}, NotifySettings: test.settings},
		}}))
		require.Len(t, events, 1)
		require.Equal(t, store.Event{Kind: store.EventMuteUpdate, ChatID: 1, Muted: test.wantMuted}, <-events)
	}
}
