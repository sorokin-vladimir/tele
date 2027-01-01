package core

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/sorokin-vladimir/tele/internal/core/state"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
	internaltg "github.com/sorokin-vladimir/tele/internal/tg"
)

// dialogAnswer is what one GetPeerDialog call comes back with.
type dialogAnswer struct {
	chat domain.Chat
	err  error
}

// dialogConn answers GetPeerDialog with whatever the test sends on answers, so
// a test decides when Telegram's answer arrives, and records every address it
// was asked about.
type dialogConn struct {
	*stubConn
	answers chan dialogAnswer

	mu    sync.Mutex
	asked []domain.Peer
	// topicsOf is every forum whose first page of topics was read.
	topicsOf []int64

	// dialogs is what GetPeerDialogs answers for each chat it holds, batchErr
	// what it fails with instead; batches records every call's addresses.
	dialogs  map[int64]domain.Chat
	batchErr error
	batches  [][]domain.Peer
}

func (c *dialogConn) GetPeerDialogs(_ context.Context, peers []domain.Peer) ([]domain.Chat, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.batches = append(c.batches, append([]domain.Peer(nil), peers...))
	if c.batchErr != nil {
		return nil, c.batchErr
	}
	var out []domain.Chat
	for _, p := range peers {
		if d, ok := c.dialogs[p.ID]; ok {
			out = append(out, d)
		}
	}
	return out, nil
}

func (c *dialogConn) batchesAsked() [][]domain.Peer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([][]domain.Peer(nil), c.batches...)
}

func newDialogConn() *dialogConn {
	return &dialogConn{stubConn: &stubConn{}, answers: make(chan dialogAnswer, 4)}
}

func (c *dialogConn) GetPeerDialog(ctx context.Context, peer domain.Peer) (domain.Chat, error) {
	c.mu.Lock()
	c.asked = append(c.asked, peer)
	c.mu.Unlock()
	select {
	case a := <-c.answers:
		return a.chat, a.err
	case <-ctx.Done():
		return domain.Chat{}, ctx.Err()
	}
}

// GetForumTopics records which forum's first page was read, answering none.
func (c *dialogConn) GetForumTopics(_ context.Context, peer domain.Peer, _ internaltg.TopicsOffset, _ int) (internaltg.ForumTopicsPage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.topicsOf = append(c.topicsOf, peer.ID)
	return internaltg.ForumTopicsPage{}, nil
}

func (c *dialogConn) GetForumTopicsByID(context.Context, domain.Peer, []int) (internaltg.ForumTopicsPage, error) {
	return internaltg.ForumTopicsPage{}, nil
}

func (c *dialogConn) topicPagesRead() []int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]int64(nil), c.topicsOf...)
}

func (c *dialogConn) askedPeers() []domain.Peer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]domain.Peer(nil), c.asked...)
}

// recordingNotifier remembers every desktop notification it was handed.
type recordingNotifier struct {
	mu     sync.Mutex
	titles []string
}

func (n *recordingNotifier) Notify(title, _ string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.titles = append(n.titles, title)
	return nil
}

func (n *recordingNotifier) notified() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.titles...)
}

// newChatOwner runs an owner's update loop over conn, fed through the returned
// channel, with desktop notifications going to n.
func newChatOwner(t *testing.T, conn *dialogConn, n Notifier) (*Owner, chan store.Event, store.Store) {
	t.Helper()
	st := store.NewMemory()
	o := New(notifyConfig(true, false), zap.NewNop(), state.New(st), conn, n)
	events := make(chan store.Event, 8)
	o.events = events
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		o.cancel()
	})
	go o.RunUpdates(ctx)
	return o, events, st
}

var stranger = domain.Chat{
	ID: 99, Title: "Stranger",
	Peer: domain.Peer{ID: 99, Type: domain.PeerUser, AccessHash: 990},
}

// strangerWrites is a message from stranger, as the dispatcher delivers it:
// with the chat its update described.
func strangerWrites(id int, text string) store.Event {
	chat := stranger
	return store.Event{
		Kind: store.EventNewMessage,
		Message: domain.Message{ID: id, ChatID: stranger.ID, SenderID: stranger.ID,
			Text: text, Date: time.Now()},
		Chat: &chat,
	}
}

// Telegram can archive and mute a new chat from someone who is not a contact.
// The update does not say so; the dialog does. So the first message waits for
// the dialog before anyone is told about it, and then tells nobody (#379).
func TestNewChat_ArchivedAndMutedByTelegramRaisesNoNotification(t *testing.T) {
	conn := newDialogConn()
	n := &recordingNotifier{}
	_, events, st := newChatOwner(t, conn, n)

	events <- strangerWrites(1, "hi")
	require.Eventually(t, func() bool { return len(conn.askedPeers()) == 1 },
		time.Second, 5*time.Millisecond)
	dialog := stranger
	dialog.UnreadCount, dialog.IsArchived, dialog.IsMuted = 1, true, true
	conn.answers <- dialogAnswer{chat: dialog}

	require.Eventually(t, func() bool {
		c, _ := st.GetChat(stranger.ID)
		return c.IsArchived && c.IsMuted
	}, time.Second, 5*time.Millisecond)
	assert.Empty(t, n.notified())
}

// A new chat Telegram leaves alone notifies like any other, once its dialog
// says it may: not before, so nothing is shown that the dialog would have
// silenced (#379).
func TestNewChat_NotifiesOnceItsDialogIsAnswered(t *testing.T) {
	conn := newDialogConn()
	n := &recordingNotifier{}
	_, events, st := newChatOwner(t, conn, n)

	events <- strangerWrites(1, "hi")
	require.Eventually(t, func() bool { return len(conn.askedPeers()) == 1 },
		time.Second, 5*time.Millisecond)
	_, ok := st.GetChat(stranger.ID)
	require.True(t, ok)
	assert.Empty(t, n.notified(), "nothing is shown before the dialog is answered")

	dialog := stranger
	dialog.UnreadCount = 1
	conn.answers <- dialogAnswer{chat: dialog}

	require.Eventually(t, func() bool { return len(n.notified()) == 1 },
		time.Second, 5*time.Millisecond)
	assert.Equal(t, []string{"Stranger"}, n.notified())
}

// With no answer about the dialog, the chat is judged as its update described
// it: neither muted nor archived. A failed call must not swallow the message
// (#379).
func TestNewChat_ADialogThatCannotBeReadStillNotifies(t *testing.T) {
	conn := newDialogConn()
	n := &recordingNotifier{}
	_, events, _ := newChatOwner(t, conn, n)

	events <- strangerWrites(1, "hi")
	require.Eventually(t, func() bool { return len(conn.askedPeers()) == 1 },
		time.Second, 5*time.Millisecond)
	conn.answers <- dialogAnswer{err: errors.New("network down")}

	require.Eventually(t, func() bool { return len(n.notified()) == 1 },
		time.Second, 5*time.Millisecond)
}

// Messages that come before the dialog is answered join the one question
// already asked, and each is decided once the answer is in (#379).
func TestNewChat_MessagesBeforeTheAnswerShareOneQuestion(t *testing.T) {
	conn := newDialogConn()
	n := &recordingNotifier{}
	_, events, st := newChatOwner(t, conn, n)

	events <- strangerWrites(1, "hi")
	events <- strangerWrites(2, "are you there")
	require.Eventually(t, func() bool {
		c, _ := st.GetChat(stranger.ID)
		return c.UnreadCount == 2
	}, time.Second, 5*time.Millisecond)
	dialog := stranger
	dialog.UnreadCount = 2
	conn.answers <- dialogAnswer{chat: dialog}

	require.Eventually(t, func() bool { return len(n.notified()) == 2 },
		time.Second, 5*time.Millisecond)
	assert.Len(t, conn.askedPeers(), 1)
}

// An update describes a chat without its counters, mute or folder, so a chat
// the account already has keeps what it has, and nothing is asked about it.
func TestNewChat_AKnownChatIsNotReplacedByItsUpdate(t *testing.T) {
	conn := newDialogConn()
	_, events, st := newChatOwner(t, conn, &recordingNotifier{})
	known := stranger
	known.Title, known.IsMuted = "Known", true
	st.SetChat(known)

	events <- strangerWrites(1, "hi")

	require.Eventually(t, func() bool {
		c, _ := st.GetChat(stranger.ID)
		return c.UnreadCount == 1
	}, time.Second, 5*time.Millisecond)
	c, _ := st.GetChat(stranger.ID)
	assert.Equal(t, "Known", c.Title)
	assert.True(t, c.IsMuted)
	assert.Empty(t, conn.askedPeers())
}

// The dialog list is followed by the first page of every forum's topics, which
// is what a forum's badge is counted from. A forum first met in an update gets
// the same, once its dialog is in (#379).
func TestNewChat_AForumReadsItsFirstPageOfTopics(t *testing.T) {
	conn := newDialogConn()
	_, events, _ := newChatOwner(t, conn, &recordingNotifier{})
	forum := domain.Chat{ID: 50, Title: "Forum", IsForum: true,
		Peer: domain.Peer{ID: 50, Type: domain.PeerSuperGroup, AccessHash: 500}}

	chat := forum
	events <- store.Event{
		Kind:    store.EventNewMessage,
		Message: domain.Message{ID: 1, ChatID: forum.ID, SenderID: 3, Text: "hi", Date: time.Now()},
		Chat:    &chat,
	}
	require.Eventually(t, func() bool { return len(conn.askedPeers()) == 1 },
		time.Second, 5*time.Millisecond)
	assert.Empty(t, conn.topicPagesRead(), "topics wait for the dialog")
	conn.answers <- dialogAnswer{chat: forum}

	require.Eventually(t, func() bool { return len(conn.topicPagesRead()) == 1 },
		time.Second, 5*time.Millisecond)
	assert.Equal(t, []int64{forum.ID}, conn.topicPagesRead())
}

// A chat the account has no row for appears with its first message, and its
// counters, mute and folder are asked for once, by its address (#379).
func TestNewChat_AppearsWithItsFirstMessageAndIsAskedForOnce(t *testing.T) {
	conn := newDialogConn()
	_, events, st := newChatOwner(t, conn, &recordingNotifier{})

	events <- strangerWrites(1, "hi")

	require.Eventually(t, func() bool {
		c, ok := st.GetChat(stranger.ID)
		return ok && c.UnreadCount == 1
	}, time.Second, 5*time.Millisecond)
	c, _ := st.GetChat(stranger.ID)
	assert.Equal(t, "Stranger", c.Title)
	require.Eventually(t, func() bool { return len(conn.askedPeers()) == 1 },
		time.Second, 5*time.Millisecond)
	assert.Equal(t, stranger.Peer, conn.askedPeers()[0])
}
