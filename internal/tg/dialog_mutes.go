package tg

import (
	"context"
	"sync"
	"time"

	"github.com/gotd/td/tg"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"go.uber.org/zap"
)

type notifyCategory int

const (
	notifyUsers notifyCategory = iota
	notifyGroups
	notifyChannels
)

func categoryForPeer(peer domain.Peer) notifyCategory {
	switch {
	case peer.IsChannel():
		return notifyChannels
	case peer.IsGroup():
		return notifyGroups
	default:
		return notifyUsers
	}
}

type dialogMute struct {
	category notifyCategory
	until    int
	explicit bool
}

// dialogMutes resolves the distinction between an explicit unmute and a chat
// inheriting its notification category. Telegram uses an absent mute_until
// for inheritance and an explicit zero for an unmute.
type dialogMutes struct {
	mu       sync.Mutex
	defaults [3]int
	peers    map[int64]dialogMute
}

func (m *dialogMutes) remember(peer domain.Peer, settings tg.PeerNotifySettings, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.setPeer(peer.ID, categoryForPeer(peer), settings, now)
}

func (m *dialogMutes) updatePeer(peer tg.PeerClass, entities tg.Entities, settings tg.PeerNotifySettings, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := peerIDFromPeer(peer)
	entry, known := m.peers[id]
	if !known {
		switch p := peer.(type) {
		case *tg.PeerChat:
			entry.category = notifyGroups
		case *tg.PeerChannel:
			entry.category = notifyChannels
			if channel := entities.Channels[p.ChannelID]; channel != nil && channel.Megagroup {
				entry.category = notifyGroups
			}
		}
	}
	return m.setPeer(id, entry.category, settings, now)
}

// setPeer runs with the mute settings locked.
func (m *dialogMutes) setPeer(id int64, category notifyCategory, settings tg.PeerNotifySettings, now time.Time) bool {
	until, explicit := settings.GetMuteUntil()
	if m.peers == nil {
		m.peers = make(map[int64]dialogMute)
	}
	m.peers[id] = dialogMute{category: category, until: until, explicit: explicit}
	if !explicit {
		until = m.defaults[category]
	}
	return mutedUntil(until, now)
}

func (m *dialogMutes) setDefault(category notifyCategory, settings tg.PeerNotifySettings, now time.Time) (bool, []int64) {
	until, _ := settings.GetMuteUntil()
	m.mu.Lock()
	defer m.mu.Unlock()
	wasMuted := mutedUntil(m.defaults[category], now)
	m.defaults[category] = until
	muted := mutedUntil(until, now)
	var changed []int64
	if wasMuted != muted {
		for id, entry := range m.peers {
			if entry.category == category && !entry.explicit {
				changed = append(changed, id)
			}
		}
	}
	return muted, changed
}

func (c *GotdClient) loadMuteDefaults(ctx context.Context, api *tg.Client) {
	sources := []struct {
		category notifyCategory
		peer     tg.InputNotifyPeerClass
	}{
		{notifyUsers, &tg.InputNotifyUsers{}},
		{notifyGroups, &tg.InputNotifyChats{}},
		{notifyChannels, &tg.InputNotifyBroadcasts{}},
	}
	for _, source := range sources {
		err := WithRetry(ctx, func() error {
			settings, err := api.AccountGetNotifySettings(ctx, source.peer)
			if err == nil {
				c.dialogMutes.setDefault(source.category, *settings, c.telegramNow())
			}
			return err
		})
		if err != nil {
			c.log.Warn("notification defaults load failed", zap.Error(err))
		}
	}
}
