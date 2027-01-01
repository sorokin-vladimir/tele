package core

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
)

func superGroup(id int64) domain.Chat {
	return domain.Chat{ID: id, Title: "Group",
		Peer: domain.Peer{ID: id, Type: domain.PeerSuperGroup, AccessHash: id * 10}}
}

// storeMessages puts incoming messages with ids from..to into chat, each one
// counted unread as it lands.
func storeMessages(t *testing.T, st store.Store, chatID int64, from, to int) {
	t.Helper()
	for id := from; id <= to; id++ {
		store.ApplyIncomingMessage(st, domain.Message{ID: id, ChatID: chatID, SenderID: 3, Date: time.Now()})
	}
}

// Many unread channels are asked about a hundred at a time, one call after
// another, so no single call grows with the account (#449).
func TestReconnect_AsksAHundredChatsPerCall(t *testing.T) {
	conn := newDialogConn()
	_, events, st := newChatOwner(t, conn, &recordingNotifier{})
	for id := int64(1); id <= 150; id++ {
		st.SetChat(superGroup(id))
		storeMessages(t, st, id, 1, 1)
	}

	events <- store.Event{Kind: store.EventReconnected}

	require.Eventually(t, func() bool { return len(conn.batchesAsked()) == 2 },
		time.Second, 5*time.Millisecond)
	assert.Len(t, conn.batchesAsked()[0], 100)
	assert.Len(t, conn.batchesAsked()[1], 50)
}

// A forum's badge is counted from its topics, which a dialog does not carry,
// so an unread forum has its first page of topics read again instead (#449).
func TestReconnect_AForumReadsItsTopicsAgain(t *testing.T) {
	conn := newDialogConn()
	_, events, st := newChatOwner(t, conn, &recordingNotifier{})
	forum := superGroup(50)
	forum.IsForum = true
	forum.UnreadCount = 4
	st.SetChat(forum)

	events <- store.Event{Kind: store.EventReconnected}

	require.Eventually(t, func() bool { return len(conn.topicPagesRead()) == 1 },
		time.Second, 5*time.Millisecond)
	assert.Equal(t, []int64{50}, conn.topicPagesRead())
	assert.Empty(t, conn.batchesAsked())
}

// A pointer read again is applied as a read marker is: it never moves back, so
// an answer older than what the store already knows changes nothing (#449).
func TestReconnect_AnOlderPointerChangesNothing(t *testing.T) {
	conn := newDialogConn()
	_, events, st := newChatOwner(t, conn, &recordingNotifier{})
	chat := superGroup(8)
	chat.ReadInboxMaxID = 5
	st.SetChat(chat)
	storeMessages(t, st, 8, 6, 7)
	older := chat
	older.ReadInboxMaxID = 3
	conn.dialogs = map[int64]domain.Chat{8: older}

	events <- store.Event{Kind: store.EventReconnected}

	require.Eventually(t, func() bool { return len(conn.batchesAsked()) == 1 },
		time.Second, 5*time.Millisecond)
	// The answer reaches the update loop on its own channel, with nothing to
	// wait on, so the store is watched for a while instead.
	assert.Never(t, func() bool {
		c, _ := st.GetChat(8)
		return c.ReadInboxMaxID != 5 || c.UnreadCount != 2
	}, 200*time.Millisecond, 5*time.Millisecond)
}

// gotd can drop a channel's read marker that comes ahead of the posts it
// covers, and the catch-up after a reconnect never brings it back. So after a
// reconnect the read pointer of every channel and supergroup with unread
// messages is read again and applied as a read marker would be. Chats whose
// markers the catch-up does replay, and channels with nothing unread, are not
// asked about (#449).
func TestReconnect_ReadsTheReadStateOfUnreadChannelsAgain(t *testing.T) {
	conn := newDialogConn()
	_, events, st := newChatOwner(t, conn, &recordingNotifier{})
	unread := superGroup(8)
	st.SetChat(unread)
	storeMessages(t, st, 8, 1, 3)
	readAlready := superGroup(9)
	st.SetChat(readAlready)
	person := domain.Chat{ID: 5, Peer: domain.Peer{ID: 5, Type: domain.PeerUser, AccessHash: 50}}
	st.SetChat(person)
	storeMessages(t, st, 5, 1, 2)
	readElsewhere := unread
	readElsewhere.ReadInboxMaxID = 3
	conn.dialogs = map[int64]domain.Chat{8: readElsewhere}

	events <- store.Event{Kind: store.EventReconnected}

	require.Eventually(t, func() bool {
		c, _ := st.GetChat(8)
		return c.UnreadCount == 0 && c.ReadInboxMaxID == 3
	}, time.Second, 5*time.Millisecond)
	assert.Equal(t, [][]domain.Peer{{unread.Peer}}, conn.batchesAsked())
	c, _ := st.GetChat(5)
	assert.Equal(t, 2, c.UnreadCount, "a private chat's read markers come with the catch-up")
}
