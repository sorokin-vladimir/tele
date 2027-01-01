package core

import (
	"go.uber.org/zap"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/priority"
	"github.com/sorokin-vladimir/tele/internal/store"
)

// rereadBatch is how many chats one messages.getPeerDialogs call asks about.
// Telegram documents no limit; this is what the official Android client sends.
const rereadBatch = 100

// rereadReadState reads again, after a reconnect, the read state the update
// stream can lose. A channel's read marker carries the channel's pts without
// taking a place in its sequence, and gotd drops one that comes ahead of the
// posts it covers; the catch-up never brings it back. So every channel and
// supergroup with something unread has its read pointer asked for again, and a
// forum its first page of topics, where its badge is counted from. A private
// chat's or basic group's markers take their place in the account's sequence,
// so the catch-up replays them (#449).
func (o *Owner) rereadReadState() {
	if o.client == nil {
		return
	}
	var peers []domain.Peer
	var forums []domain.Chat
	for _, chat := range o.state.Store().Chats() {
		inChannelSequence := chat.Peer.IsChannel() || chat.Peer.IsSuperGroup()
		if !inChannelSequence || !hasUnread(chat) {
			continue
		}
		if chat.IsForum {
			forums = append(forums, chat)
			continue
		}
		peers = append(peers, chat.Peer)
	}
	ctx := priority.InBackground(o.ctx)
	if len(forums) > 0 {
		o.spawn(func() { o.loadForumTopics(ctx, forums) })
	}
	if len(peers) == 0 {
		return
	}
	o.spawn(func() {
		for start := 0; start < len(peers); start += rereadBatch {
			batch := peers[start:min(start+rereadBatch, len(peers))]
			dialogs, err := o.client.GetPeerDialogs(ctx, batch)
			if err != nil {
				o.log.Warn("reading read state again failed", zap.Int("chats", len(batch)), zap.Error(err))
				continue
			}
			for i := range dialogs {
				select {
				case o.dialogs <- store.Event{Kind: store.EventReadStateLoaded, ChatID: dialogs[i].ID, Chat: &dialogs[i]}:
				case <-o.ctx.Done():
					return
				}
			}
		}
	})
}

// hasUnread reports whether a chat shows anything unread: messages, mentions
// or reactions.
func hasUnread(c domain.Chat) bool {
	return c.UnreadCount > 0 || c.UnreadMentionsCount > 0 || c.UnreadReactionsCount > 0
}

// readStateLoaded applies a read pointer read again after a reconnect, the way
// a read marker is applied: it only moves forward, and the unread count follows
// from the messages the store holds, so messages the catch-up brings later are
// counted by the same rule (#449).
func (o *Owner) readStateLoaded(evt store.Event) {
	if evt.Chat == nil {
		return
	}
	before, _ := o.state.Store().GetChat(evt.ChatID)
	_, moved := o.state.ApplyReadInbox(evt.ChatID, evt.Chat.ReadInboxMaxID)
	if !moved {
		return
	}
	after, _ := o.state.Store().GetChat(evt.ChatID)
	o.log.Info("read state read again",
		zap.Int64("chat", evt.ChatID),
		zap.Int("pointer_before", before.ReadInboxMaxID),
		zap.Int("max_id", evt.Chat.ReadInboxMaxID),
		zap.Int("unread_before", before.UnreadCount),
		zap.Int("unread_after", after.UnreadCount))
}
