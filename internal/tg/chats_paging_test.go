package tg

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dialogsInvoker answers messages.getDialogs with its pages in turn and
// remembers every request it was asked.
type dialogsInvoker struct {
	mu    sync.Mutex
	pages []tg.MessagesDialogsClass
	asked []*tg.MessagesGetDialogsRequest
}

func (d *dialogsInvoker) Invoke(_ context.Context, input bin.Encoder, output bin.Decoder) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	req, ok := input.(*tg.MessagesGetDialogsRequest)
	if !ok {
		return nil
	}
	d.asked = append(d.asked, req)
	page := d.pages[len(d.asked)-1]
	var b bin.Buffer
	if err := page.Encode(&b); err != nil {
		return err
	}
	return output.Decode(&b)
}

func clientWithDialogs(pages ...tg.MessagesDialogsClass) (*GotdClient, *dialogsInvoker) {
	inv := &dialogsInvoker{pages: pages}
	c := testClient()
	c.api = tg.NewClient(inv)
	return c, inv
}

// A call, a member joining, a pin: a dialog can end with a service message.
// When one ends a page, it is where the next page starts, like any other
// message, so the chats after it are still loaded (#426).
func TestGetDialogs_AServiceMessageAtThePageEndStillLeadsToTheNextPage(t *testing.T) {
	first := &tg.MessagesDialogsSlice{
		Count:   2,
		Dialogs: []tg.DialogClass{&tg.Dialog{Peer: &tg.PeerUser{UserID: 1}, TopMessage: 10}},
		Messages: []tg.MessageClass{&tg.MessageService{
			ID: 10, PeerID: &tg.PeerUser{UserID: 1}, Date: 2000,
			Action: &tg.MessageActionPhoneCall{},
		}},
		Users: []tg.UserClass{&tg.User{ID: 1, AccessHash: 11, FirstName: "Caller"}},
	}
	second := &tg.MessagesDialogsSlice{
		Count:    2,
		Dialogs:  []tg.DialogClass{&tg.Dialog{Peer: &tg.PeerUser{UserID: 2}, TopMessage: 9}},
		Messages: []tg.MessageClass{&tg.Message{ID: 9, PeerID: &tg.PeerUser{UserID: 2}, Date: 1000}},
		Users:    []tg.UserClass{&tg.User{ID: 2, AccessHash: 22, FirstName: "Older"}},
	}
	c, inv := clientWithDialogs(first, second)

	chats, err := c.GetDialogs(context.Background())

	require.NoError(t, err)
	require.Len(t, inv.asked, 2)
	assert.Equal(t, 2000, inv.asked[1].OffsetDate)
	assert.Equal(t, 10, inv.asked[1].OffsetID)
	assert.Equal(t, &tg.InputPeerUser{UserID: 1, AccessHash: 11}, inv.asked[1].OffsetPeer)
	titles := make([]string, 0, len(chats))
	for _, ch := range chats {
		titles = append(titles, ch.Title)
	}
	assert.ElementsMatch(t, []string{"Caller", "Older"}, titles)
}

// A chat whose last message is a call is dated by that call, and takes its
// place in the list by it, not at the bottom (#426).
func TestGetDialogs_AChatEndingWithAServiceMessageIsDatedByIt(t *testing.T) {
	page := &tg.MessagesDialogs{
		Dialogs: []tg.DialogClass{
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 2}, TopMessage: 9},
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 1}, TopMessage: 10},
		},
		Messages: []tg.MessageClass{
			&tg.Message{ID: 9, PeerID: &tg.PeerUser{UserID: 2}, Date: 1000},
			&tg.MessageService{
				ID: 10, PeerID: &tg.PeerUser{UserID: 1}, Date: 2000,
				Action: &tg.MessageActionPhoneCall{},
			},
		},
		Users: []tg.UserClass{
			&tg.User{ID: 1, AccessHash: 11, FirstName: "Caller"},
			&tg.User{ID: 2, AccessHash: 22, FirstName: "Older"},
		},
	}
	c, _ := clientWithDialogs(page)

	chats, err := c.GetDialogs(context.Background())

	require.NoError(t, err)
	require.Len(t, chats, 2)
	assert.Equal(t, "Caller", chats[0].Title)
	assert.Equal(t, time.Unix(2000, 0), chats[0].LastMessage.Date)
	assert.Equal(t, "Older", chats[1].Title)
}
