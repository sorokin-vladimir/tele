package tg

import (
	"context"

	"github.com/gotd/td/tg"
	"go.uber.org/zap"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/telerr"
)

// GetPeerDialog asks Telegram for the one dialog peer addresses: its counters,
// read pointers, mute and folder, read the way a row of the dialog list is
// read. It is how a chat first met in an update learns what the next dialog
// list would say about it, without reading that list (#379). A peer Telegram
// has no dialog for is PeerNotFound.
func (c *GotdClient) GetPeerDialog(ctx context.Context, peer domain.Peer) (domain.Chat, error) {
	chats, err := c.GetPeerDialogs(ctx, []domain.Peer{peer})
	if err != nil {
		return domain.Chat{}, err
	}
	for _, chat := range chats {
		if chat.ID == peer.ID {
			return chat, nil
		}
	}
	return domain.Chat{}, &telerr.Error{Kind: telerr.PeerNotFound, Op: "fetch dialog"}
}

// GetPeerDialogs asks Telegram for the dialogs of every peer in one call, each
// read as a row of the dialog list. A peer Telegram has no dialog for is left
// out of the answer. It is how read state that the update stream lost is read
// again without reading the whole dialog list (#449).
func (c *GotdClient) GetPeerDialogs(ctx context.Context, peers []domain.Peer) ([]domain.Chat, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return nil, err
	}
	asked := make([]tg.InputDialogPeerClass, 0, len(peers))
	for _, p := range peers {
		asked = append(asked, &tg.InputDialogPeer{Peer: peerToInput(p)})
	}
	var res *tg.MessagesPeerDialogs
	err = WithRetry(ctx, func() error {
		var err error
		res, err = api.MessagesGetPeerDialogs(ctx, asked)
		return err
	})
	if err != nil {
		c.log.Error("fetching dialogs failed", zap.Int("peers", len(peers)), zap.Error(err))
		return nil, err
	}
	return c.parseDialogs(&tg.MessagesDialogs{
		Dialogs: res.Dialogs, Messages: res.Messages, Chats: res.Chats, Users: res.Users,
	}), nil
}
