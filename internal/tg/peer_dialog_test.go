package tg

import (
	"context"
	"math"
	"sync"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/telerr"
)

// peerDialogsInvoker answers messages.getPeerDialogs with answer and remembers
// every request it was asked.
type peerDialogsInvoker struct {
	mu     sync.Mutex
	answer *tg.MessagesPeerDialogs
	asked  []*tg.MessagesGetPeerDialogsRequest
}

func (p *peerDialogsInvoker) Invoke(_ context.Context, input bin.Encoder, output bin.Decoder) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	req, ok := input.(*tg.MessagesGetPeerDialogsRequest)
	if !ok {
		return nil
	}
	p.asked = append(p.asked, req)
	var b bin.Buffer
	if err := p.answer.Encode(&b); err != nil {
		return err
	}
	return output.Decode(&b)
}

func clientWithPeerDialogs(answer *tg.MessagesPeerDialogs) (*GotdClient, *peerDialogsInvoker) {
	inv := &peerDialogsInvoker{answer: answer}
	c := testClient()
	c.api = tg.NewClient(inv)
	return c, inv
}

// A chat first met in an update carries no counters, mute or folder. One
// dialog asked for by its address brings them, read the way a row of the
// dialog list is read, so the chat ends up as the next dialog list would have
// it (#379).
func TestGetPeerDialog_ReadsTheChatAsTheDialogListWould(t *testing.T) {
	answer := &tg.MessagesPeerDialogs{
		Dialogs: []tg.DialogClass{&tg.Dialog{
			Peer:            &tg.PeerUser{UserID: 5},
			TopMessage:      12,
			ReadInboxMaxID:  9,
			ReadOutboxMaxID: 8,
			UnreadCount:     3,
			NotifySettings:  tg.PeerNotifySettings{MuteUntil: math.MaxInt32},
		}},
		Messages: []tg.MessageClass{&tg.Message{ID: 12, PeerID: &tg.PeerUser{UserID: 5}, Date: 1000}},
		Users:    []tg.UserClass{&tg.User{ID: 5, AccessHash: 55, FirstName: "Stranger"}},
	}
	answer.Dialogs[0].(*tg.Dialog).SetFolderID(1)
	c, inv := clientWithPeerDialogs(answer)

	chat, err := c.GetPeerDialog(context.Background(),
		domain.Peer{ID: 5, Type: domain.PeerUser, AccessHash: 55})

	require.NoError(t, err)
	require.Len(t, inv.asked, 1)
	assert.Equal(t, []tg.InputDialogPeerClass{
		&tg.InputDialogPeer{Peer: &tg.InputPeerUser{UserID: 5, AccessHash: 55}},
	}, inv.asked[0].Peers)
	assert.Equal(t, "Stranger", chat.Title)
	assert.Equal(t, 3, chat.UnreadCount)
	assert.Equal(t, 9, chat.ReadInboxMaxID)
	assert.Equal(t, 8, chat.ReadOutboxMaxID)
	assert.Equal(t, 12, chat.TopMessageID)
	assert.True(t, chat.IsArchived)
	assert.True(t, chat.IsMuted)
}

// An answer with no dialog for the peer says nothing about it: the caller keeps
// what it had rather than taking an empty chat for the truth.
func TestGetPeerDialog_NoDialogInTheAnswerIsPeerNotFound(t *testing.T) {
	c, _ := clientWithPeerDialogs(&tg.MessagesPeerDialogs{})

	_, err := c.GetPeerDialog(context.Background(),
		domain.Peer{ID: 5, Type: domain.PeerUser, AccessHash: 55})

	assert.Equal(t, telerr.PeerNotFound, telerr.Of(err))
}
