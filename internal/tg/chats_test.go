package tg

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertUser_ToChat(t *testing.T) {
	user := &tg.User{ID: 100, FirstName: "Alice", LastName: "B", AccessHash: 42}
	chat, ok := convertUser(user)
	require.True(t, ok)
	assert.Equal(t, int64(100), chat.ID)
	assert.Equal(t, "Alice B", chat.Title)
	assert.Equal(t, domain.PeerUser, chat.Peer.Type)
	assert.Equal(t, int64(42), chat.Peer.AccessHash)
}

func TestConvertChat_ToChat(t *testing.T) {
	c := &tg.Chat{ID: 200, Title: "My Group"}
	chat, ok := convertGroupChat(c)
	require.True(t, ok)
	assert.Equal(t, int64(200), chat.ID)
	assert.Equal(t, "My Group", chat.Title)
	assert.Equal(t, domain.PeerGroup, chat.Peer.Type)
}

func TestConvertChannel_ToChat(t *testing.T) {
	ch := &tg.Channel{ID: 300, Title: "News", AccessHash: 99}
	chat, ok := convertChannel(ch)
	require.True(t, ok)
	assert.Equal(t, int64(300), chat.ID)
	assert.Equal(t, domain.PeerChannel, chat.Peer.Type)
	assert.Equal(t, int64(99), chat.Peer.AccessHash)
}

func TestConvertChannel_Forum(t *testing.T) {
	forum, ok := convertChannel(&tg.Channel{ID: 301, Title: "Dev", Megagroup: true, Forum: true})
	require.True(t, ok)
	assert.True(t, forum.IsForum)

	group, ok := convertChannel(&tg.Channel{ID: 302, Title: "Chat", Megagroup: true})
	require.True(t, ok)
	assert.False(t, group.IsForum)
}

func TestConvertUser_Bot(t *testing.T) {
	user := &tg.User{ID: 101, FirstName: "MyBot", Bot: true, AccessHash: 55}
	chat, ok := convertUser(user)
	require.True(t, ok)
	assert.Equal(t, int64(101), chat.ID)
	assert.Equal(t, "MyBot", chat.Title)
	assert.Equal(t, domain.PeerUser, chat.Peer.Type)
	assert.Equal(t, int64(55), chat.Peer.AccessHash)
}

// A chat keeps its public username, without the @, so a command can name it by
// one and print it (#181).
func TestConvertUser_KeepsTheUsername(t *testing.T) {
	chat, ok := convertUser(&tg.User{ID: 100, FirstName: "Alice", Username: "alice"})
	require.True(t, ok)
	assert.Equal(t, "alice", chat.Username)
}

func TestConvertChannel_KeepsTheUsername(t *testing.T) {
	chat, ok := convertChannel(&tg.Channel{ID: 300, Title: "News", Username: "news"})
	require.True(t, ok)
	assert.Equal(t, "news", chat.Username)
}

func TestConvertUser_Self(t *testing.T) {
	user := &tg.User{ID: 1, FirstName: "Me", Self: true, AccessHash: 7}
	chat, ok := convertUser(user)
	require.True(t, ok)
	assert.Equal(t, "Saved Messages", chat.Title)
	assert.Equal(t, domain.PeerUser, chat.Peer.Type)
}

func TestConvertUser_BotForumView(t *testing.T) {
	chat, ok := convertUser(&tg.User{
		ID:           42,
		FirstName:    "TopicBot",
		Bot:          true,
		BotForumView: true,
	})
	require.True(t, ok)
	assert.True(t, chat.IsBot)
	assert.True(t, chat.IsForum)
}

func TestParseDialogs_IncludesBots(t *testing.T) {
	c := &GotdClient{}
	bot := &tg.User{ID: 42, FirstName: "CoolBot", Bot: true, AccessHash: 1}
	dialog := &tg.Dialog{
		Peer:       &tg.PeerUser{UserID: 42},
		TopMessage: 1,
	}
	msg := &tg.Message{ID: 1, Date: int(time.Now().Unix())}
	result := &tg.MessagesDialogs{
		Dialogs:  []tg.DialogClass{dialog},
		Messages: []tg.MessageClass{msg},
		Users:    []tg.UserClass{bot},
	}
	chats := c.parseDialogs(result)
	require.Len(t, chats, 1)
	assert.Equal(t, "CoolBot", chats[0].Title)
}

func TestParseDialogs_IncludesSavedMessages(t *testing.T) {
	c := &GotdClient{}
	self := &tg.User{ID: 1, FirstName: "Me", Self: true, AccessHash: 7}
	dialog := &tg.Dialog{
		Peer:       &tg.PeerUser{UserID: 1},
		TopMessage: 1,
	}
	msg := &tg.Message{ID: 1, Date: int(time.Now().Unix())}
	result := &tg.MessagesDialogs{
		Dialogs:  []tg.DialogClass{dialog},
		Messages: []tg.MessageClass{msg},
		Users:    []tg.UserClass{self},
	}
	chats := c.parseDialogs(result)
	require.Len(t, chats, 1)
	assert.Equal(t, "Saved Messages", chats[0].Title)
}

func TestParseDialogs_UnreadCount(t *testing.T) {
	c := &GotdClient{}
	user := &tg.User{ID: 7, FirstName: "Bob", AccessHash: 1}
	dialog := &tg.Dialog{
		Peer:        &tg.PeerUser{UserID: 7},
		TopMessage:  1,
		UnreadCount: 5,
	}
	msg := &tg.Message{ID: 1, Date: int(time.Now().Unix())}
	result := &tg.MessagesDialogs{
		Dialogs:  []tg.DialogClass{dialog},
		Messages: []tg.MessageClass{msg},
		Users:    []tg.UserClass{user},
	}
	chats := c.parseDialogs(result)
	require.Len(t, chats, 1)
	assert.Equal(t, 5, chats[0].UnreadCount)
}

func TestParseDialogs_UnreadReactionsCount(t *testing.T) {
	c := &GotdClient{}
	user := &tg.User{ID: 7, FirstName: "Bob", AccessHash: 1}
	dialog := &tg.Dialog{
		Peer:                 &tg.PeerUser{UserID: 7},
		TopMessage:           1,
		UnreadReactionsCount: 4,
	}
	msg := &tg.Message{ID: 1, Date: int(time.Now().Unix())}
	result := &tg.MessagesDialogs{
		Dialogs:  []tg.DialogClass{dialog},
		Messages: []tg.MessageClass{msg},
		Users:    []tg.UserClass{user},
	}
	chats := c.parseDialogs(result)
	require.Len(t, chats, 1)
	assert.Equal(t, 4, chats[0].UnreadReactionsCount)
}

func TestParseDialogs_ExtractsDraft(t *testing.T) {
	c := &GotdClient{}
	user := &tg.User{ID: 7, FirstName: "Bob", AccessHash: 1}
	dialog := &tg.Dialog{
		Peer:       &tg.PeerUser{UserID: 7},
		TopMessage: 1,
	}
	dialog.SetDraft(&tg.DraftMessage{Message: "half-written"})
	msg := &tg.Message{ID: 1, Date: int(time.Now().Unix())}
	result := &tg.MessagesDialogs{
		Dialogs:  []tg.DialogClass{dialog},
		Messages: []tg.MessageClass{msg},
		Users:    []tg.UserClass{user},
	}
	chats := c.parseDialogs(result)
	require.Len(t, chats, 1)
	assert.Equal(t, "half-written", chats[0].Draft)
}

func TestParseDialogs_EmptyDraft(t *testing.T) {
	c := &GotdClient{}
	user := &tg.User{ID: 7, FirstName: "Bob", AccessHash: 1}
	dialog := &tg.Dialog{Peer: &tg.PeerUser{UserID: 7}, TopMessage: 1}
	dialog.SetDraft(&tg.DraftMessageEmpty{})
	result := &tg.MessagesDialogs{
		Dialogs:  []tg.DialogClass{dialog},
		Messages: []tg.MessageClass{&tg.Message{ID: 1, Date: 1}},
		Users:    []tg.UserClass{user},
	}
	chats := c.parseDialogs(result)
	require.Len(t, chats, 1)
	assert.Equal(t, "", chats[0].Draft)
}

func TestParseDialogs_SetsArchivedFlag(t *testing.T) {
	c := &GotdClient{}
	user := &tg.User{ID: 7, FirstName: "Bob", AccessHash: 1}
	dialog := &tg.Dialog{
		Peer:       &tg.PeerUser{UserID: 7},
		TopMessage: 10,
	}
	dialog.SetFolderID(1) // archived dialog carries folder_id 1

	pinnedMain := &tg.Dialog{
		Peer:       &tg.PeerUser{UserID: 8},
		TopMessage: 11,
		Pinned:     true,
	}
	// A main-folder pinned dialog that the archive query also returns; it has
	// no folder_id and must not be marked archived.

	result := &tg.MessagesDialogs{
		Dialogs: []tg.DialogClass{dialog, pinnedMain},
		Messages: []tg.MessageClass{
			&tg.Message{ID: 10, Date: 1},
			&tg.Message{ID: 11, Date: 2},
		},
		Users: []tg.UserClass{
			user,
			&tg.User{ID: 8, FirstName: "Alice", AccessHash: 2},
		},
	}
	out := c.parseDialogs(result)
	require.Len(t, out, 2)

	byID := map[int64]domain.Chat{}
	for _, c := range out {
		byID[c.ID] = c
	}
	assert.True(t, byID[7].IsArchived, "folder_id 1 dialog is archived")
	assert.False(t, byID[8].IsArchived, "leaked pinned main dialog is not archived")
}

// mute_until is a date by Telegram's clock, so whether it has passed is judged
// by Telegram's clock too: a local clock five minutes fast must not end a mute
// that has a minute to run.
func TestMutedFromSettings_JudgesTheEndOfAMuteByTelegramsClock(t *testing.T) {
	telegramNow := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	var s tg.PeerNotifySettings
	s.SetMuteUntil(int(telegramNow.Add(time.Minute).Unix()))

	assert.True(t, mutedFromSettings(s, telegramNow), "a mute with a minute to run")
	assert.False(t, mutedFromSettings(s, telegramNow.Add(2*time.Minute)), "a mute that has run out")
}
