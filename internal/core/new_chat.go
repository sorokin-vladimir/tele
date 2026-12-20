package core

import (
	"go.uber.org/zap"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/priority"
	"github.com/sorokin-vladimir/tele/internal/store"
)

// meetChat adds the chat of a new message the account has no row for, as the
// update described it, and asks Telegram once for its dialog: the counters,
// mute and folder no update carries. The next dialog list would bring the
// same chat; this brings it with its first message, without reading that list
// (#379).
//
// A chat the update gave no usable entity for stays unknown until the next
// dialog list, as before: there is no address to ask with.
func (o *Owner) meetChat(evt store.Event) {
	if evt.Kind != store.EventNewMessage {
		return
	}
	id := evt.Message.ChatID
	if _, known := o.state.Store().GetChat(id); known {
		return
	}
	if evt.Chat == nil {
		o.log.Info("a message for an unknown chat came with no usable entity",
			zap.Int64("chat_id", id))
		return
	}
	chat := *evt.Chat
	o.state.SetDialogs([]domain.Chat{chat})
	if o.client == nil {
		return
	}
	// Notifications wait only on a question actually asked: one no answer will
	// ever come to would hold this chat's notifications for good.
	o.newChats[id] = nil
	o.spawn(func() {
		answer := store.Event{Kind: store.EventDialogLoaded, ChatID: id}
		if dialog, err := o.client.GetPeerDialog(o.ctx, chat.Peer); err != nil {
			o.log.Warn("reading a new chat's dialog failed",
				zap.Int64("chat_id", id), zap.Error(err))
		} else {
			answer.Chat = &dialog
		}
		select {
		case o.dialogs <- answer:
		case <-o.ctx.Done():
		}
	})
}

// dialogLoaded applies Telegram's answer about a chat first met in an update
// and decides, one by one, the notifications its messages were waiting on.
// With no answer the chat stays as its update described it, which is how
// those messages are judged; the next dialog list corrects the rest.
func (o *Owner) dialogLoaded(evt store.Event) {
	held, waiting := o.newChats[evt.ChatID]
	if !waiting {
		return
	}
	delete(o.newChats, evt.ChatID)
	if evt.Chat != nil {
		o.state.ApplyDialog(*evt.Chat)
		if evt.Chat.IsForum {
			// What the dialog list's forums get after it, this one gets now:
			// the first page of topics its badge is counted from.
			chats := []domain.Chat{*evt.Chat}
			o.spawn(func() { o.loadForumTopics(priority.InBackground(o.ctx), chats) })
		}
	}
	for _, m := range held {
		o.notify(m, o.focus.showing)
	}
}
