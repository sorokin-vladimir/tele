package tg

import (
	"context"
	"sync/atomic"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"

	"github.com/sorokin-vladimir/tele/internal/store"
)

// reconnectResync forces an updates.Manager catch-up (getDifference) on every
// primary-connection (re)establishment except the very first one.
//
// Why (#173): updates.Manager only re-syncs on startup, on a pts/qts/seq gap
// detected from an incoming update, or on its 15-minute idle timer. That idle
// timer is a time.Timer on the monotonic clock, which does not advance while
// macOS is suspended, so after sleep/wake it stays frozen and no getDifference
// runs until up to 15 minutes later. Meanwhile the transport reconnects without
// notifying the manager, so the chat list (counters, ordering, notifications)
// stays stale. Forcing a catch-up on reconnect closes that window immediately.
//
// The initial connect is skipped because updates.Manager already runs its own
// startup difference when it starts; forcing there would be redundant.
type reconnectResync struct {
	// force triggers a full catch-up (getDifference). It must not block the
	// caller, since onConnectionState runs synchronously in gotd's connection
	// lifecycle.
	force func()
	// seenReady records whether the initial Ready has already been observed.
	seenReady atomic.Bool
	// link is told whether the link is up on every change, nil when nobody
	// listens. It must not block either.
	link func(up bool)
}

// updatesHandler is the part of updates.Manager a reconnect needs.
type updatesHandler interface {
	Handle(ctx context.Context, u tg.UpdatesClass) error
}

// catchUpAfterReconnect asks for the difference, the manager's own "you are
// too far behind" signal, and tells the owner the link came back. The
// difference does not always carry a channel's read marker, so the owner reads
// that state again itself (#449). Handle only queues the catch-up; the owner's
// re-read does not depend on it having finished.
func (c *GotdClient) catchUpAfterReconnect(ctx context.Context, m updatesHandler) {
	c.log.Info("reconnected, forcing updates catch-up")
	if err := m.Handle(ctx, &tg.UpdatesTooLong{}); err != nil {
		c.log.Warn("forced updates catch-up after reconnect failed", zap.Error(err))
	}
	select {
	case c.mustDeliver <- store.Event{Kind: store.EventReconnected}:
	case <-ctx.Done():
	}
}

// onConnectionState is wired to telegram.Options.OnConnectionState. It tells
// whether the link is up, and forces a resync on every Ready after the first.
func (r *reconnectResync) onConnectionState(s telegram.ConnectionState) {
	if r.link != nil {
		r.link(s == telegram.ConnectionStateReady)
	}
	if s != telegram.ConnectionStateReady {
		return
	}
	if !r.seenReady.Swap(true) {
		// First Ready is the initial connect; the manager does its own startup
		// difference, so skip to avoid a redundant getDifference.
		return
	}
	r.force()
}
