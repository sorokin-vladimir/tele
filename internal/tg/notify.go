package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"
	"go.uber.org/zap"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
)

// The account's default notification settings: what a chat without settings of
// its own follows, as the official clients resolve them. They are named by
// scope — the settings for all private chats, all groups, or all channels —
// and arrive live as updateNotifySettings for that scope.
type NotifyDefaults struct {
	Scope domain.NotifyScope
	Muted bool
}

// GetNotifyDefaults reads the account's default notification settings, one
// call per scope. A failure in one scope is skipped: the store keeps the last
// state it heard, and a chat without settings of its own stays on it rather
// than snapping to unmuted on a failed read.
func (c *GotdClient) GetNotifyDefaults(ctx context.Context) ([]NotifyDefaults, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return nil, err
	}
	scopes := []struct {
		scope domain.NotifyScope
		peer  tg.InputNotifyPeerClass
	}{
		{domain.NotifyScopeUsers, &tg.InputNotifyUsers{}},
		{domain.NotifyScopeChats, &tg.InputNotifyChats{}},
		{domain.NotifyScopeBroadcasts, &tg.InputNotifyBroadcasts{}},
	}
	now := c.telegramNow()
	out := make([]NotifyDefaults, 0, len(scopes))
	for _, scope := range scopes {
		settings, err := scopeSettings(ctx, api, scope.peer)
		if err != nil {
			c.log.Warn("notify defaults read failed", zap.Int64("scope", int64(scope.scope)), zap.Error(err))
			continue
		}
		muted, _ := mutedFromSettings(settings, now)
		out = append(out, NotifyDefaults{Scope: scope.scope, Muted: muted})
	}
	return out, nil
}

func scopeSettings(ctx context.Context, api *tg.Client, peer tg.InputNotifyPeerClass) (tg.PeerNotifySettings, error) {
	var settings tg.PeerNotifySettings
	err := WithRetry(ctx, func() error {
		res, err := api.AccountGetNotifySettings(ctx, peer)
		if err != nil {
			return err
		}
		if res != nil {
			settings = *res
		}
		return nil
	})
	return settings, err
}

// notifyScope reports a change to the account's default notification settings
// for one scope.
func notifyScope(ctx context.Context, mustDeliver chan<- store.Event, scope domain.NotifyScope, settings tg.PeerNotifySettings, telegramNow func() time.Time) error {
	muted, _ := mutedFromSettings(settings, telegramNow())
	select {
	case mustDeliver <- store.Event{
		Kind:  store.EventNotifyScope,
		Scope: scope,
		Muted: muted,
	}:
	case <-ctx.Done():
	}
	return nil
}
