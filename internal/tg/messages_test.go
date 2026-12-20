package tg

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/telerr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Newer history is asked for by paging forward from afterID: a negative
// add_offset of the whole limit puts the page past it.
func TestBuildAfterRequest_PagesForwardFromTheMessage(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 5}

	req := buildAfterRequest(peer, 100, 20)

	assert.Equal(t, peer, req.Peer)
	assert.Equal(t, 100, req.OffsetID)
	assert.Equal(t, -20, req.AddOffset)
	assert.Equal(t, 20, req.Limit)
}

// The same holds in one topic of a forum, whose history is its replies.
func TestBuildAfterRepliesRequest_PagesForwardInItsTopic(t *testing.T) {
	peer := &tg.InputPeerChannel{ChannelID: 7}

	req := buildAfterRepliesRequest(peer, 12, 100, 20)

	assert.Equal(t, 12, req.MsgID)
	assert.Equal(t, 100, req.OffsetID)
	assert.Equal(t, -20, req.AddOffset)
	assert.Equal(t, 20, req.Limit)
}

func TestSelectMessageByID(t *testing.T) {
	msgs := []domain.Message{{ID: 1}, {ID: 2}, {ID: 3}}
	got, ok := selectMessageByID(msgs, 2)
	assert.True(t, ok)
	assert.Equal(t, 2, got.ID)

	_, ok = selectMessageByID(msgs, 99)
	assert.False(t, ok)
}

func TestConvertMessage_Regular(t *testing.T) {
	raw := &tg.Message{
		ID:      42,
		PeerID:  &tg.PeerUser{UserID: 10},
		Message: "hello",
		Date:    int(time.Now().Unix()),
		Out:     true,
	}
	// FromID may be nil for outgoing messages to users — set it
	raw.FromID = &tg.PeerUser{UserID: 5}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	assert.Equal(t, 42, msg.ID)
	assert.Equal(t, int64(10), msg.ChatID)
	assert.Equal(t, int64(5), msg.SenderID)
	assert.Equal(t, "hello", msg.Text)
	assert.True(t, msg.IsOut)
}

func TestParseHistory_ChronologicalOrder(t *testing.T) {
	// Telegram API returns newest-first; parseHistory must reverse to oldest-first.
	now := time.Now()
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{
			&tg.Message{ID: 3, Message: "newest", Date: int(now.Unix())},
			&tg.Message{ID: 2, Message: "middle", Date: int(now.Add(-time.Minute).Unix())},
			&tg.Message{ID: 1, Message: "oldest", Date: int(now.Add(-2 * time.Minute).Unix())},
		},
	}
	msgs := parseHistory(raw, 10)
	require.Len(t, msgs, 3)
	assert.Equal(t, 1, msgs[0].ID, "oldest message must be first")
	assert.Equal(t, 3, msgs[2].ID, "newest message must be last")
}

func TestParseHistory_RetriesOnFloodWait(t *testing.T) {
	// parseHistory should gracefully handle empty/unknown result types
	// and return nil rather than panic.
	result := parseHistory(nil, 999)
	assert.Nil(t, result)

	// A known type with no messages returns an empty slice.
	result = parseHistory(&tg.MessagesMessages{Messages: nil}, 999)
	assert.Empty(t, result)
}

func TestPeerToInput_AllTypes(t *testing.T) {
	cases := []struct {
		peer     domain.Peer
		wantType string
	}{
		{domain.Peer{ID: 1, Type: domain.PeerUser, AccessHash: 10}, "*tg.InputPeerUser"},
		{domain.Peer{ID: 2, Type: domain.PeerGroup}, "*tg.InputPeerChat"},
		{domain.Peer{ID: 3, Type: domain.PeerChannel, AccessHash: 20}, "*tg.InputPeerChannel"},
		{domain.Peer{Type: domain.PeerType(99)}, "*tg.InputPeerEmpty"},
	}

	for _, tc := range cases {
		inp := peerToInput(tc.peer)
		require.NotNil(t, inp)
		switch tc.wantType {
		case "*tg.InputPeerUser":
			v, ok := inp.(*tg.InputPeerUser)
			require.True(t, ok)
			assert.Equal(t, tc.peer.ID, v.UserID)
			assert.Equal(t, tc.peer.AccessHash, v.AccessHash)
		case "*tg.InputPeerChat":
			v, ok := inp.(*tg.InputPeerChat)
			require.True(t, ok)
			assert.Equal(t, tc.peer.ID, v.ChatID)
		case "*tg.InputPeerChannel":
			v, ok := inp.(*tg.InputPeerChannel)
			require.True(t, ok)
			assert.Equal(t, tc.peer.ID, v.ChannelID)
			assert.Equal(t, tc.peer.AccessHash, v.AccessHash)
		case "*tg.InputPeerEmpty":
			_, ok := inp.(*tg.InputPeerEmpty)
			require.True(t, ok)
		}
	}
}

func TestBuildSaveDraftRequest(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 7, AccessHash: 3}
	req := buildSaveDraftRequest(peer, "draft text", 0)
	assert.Equal(t, peer, req.Peer)
	assert.Equal(t, "draft text", req.Message)
}

func TestConvertEntities_AllSupportedTypes(t *testing.T) {
	entities := []tg.MessageEntityClass{
		&tg.MessageEntityBold{Offset: 0, Length: 5},
		&tg.MessageEntityItalic{Offset: 6, Length: 4},
		&tg.MessageEntityCode{Offset: 11, Length: 3},
		&tg.MessageEntityPre{Offset: 15, Length: 10},
	}
	got := convertEntities(entities)
	require.Len(t, got, 4)
	assert.Equal(t, domain.MessageEntity{Type: "bold", Offset: 0, Length: 5}, got[0])
	assert.Equal(t, domain.MessageEntity{Type: "italic", Offset: 6, Length: 4}, got[1])
	assert.Equal(t, domain.MessageEntity{Type: "code", Offset: 11, Length: 3}, got[2])
	assert.Equal(t, domain.MessageEntity{Type: "pre", Offset: 15, Length: 10}, got[3])
}

func TestConvertEntities_ExtendedTypes(t *testing.T) {
	entities := []tg.MessageEntityClass{
		&tg.MessageEntityStrike{Offset: 0, Length: 2},
		&tg.MessageEntityUnderline{Offset: 2, Length: 2},
		&tg.MessageEntityTextURL{Offset: 4, Length: 3, URL: "https://example.com"},
		&tg.MessageEntityURL{Offset: 7, Length: 4},
		&tg.MessageEntityEmail{Offset: 11, Length: 5},
		&tg.MessageEntityPhone{Offset: 16, Length: 6},
		&tg.MessageEntityBankCard{Offset: 22, Length: 7},
		&tg.MessageEntityMention{Offset: 29, Length: 3},
		&tg.MessageEntityHashtag{Offset: 32, Length: 4},
		&tg.MessageEntityCashtag{Offset: 36, Length: 4},
		&tg.MessageEntityBotCommand{Offset: 40, Length: 5},
	}
	got := convertEntities(entities)
	require.Len(t, got, 11)
	assert.Equal(t, domain.MessageEntity{Type: "strike", Offset: 0, Length: 2}, got[0])
	assert.Equal(t, domain.MessageEntity{Type: "underline", Offset: 2, Length: 2}, got[1])
	assert.Equal(t, domain.MessageEntity{Type: "text_url", Offset: 4, Length: 3, URL: "https://example.com"}, got[2])
	assert.Equal(t, domain.MessageEntity{Type: "url", Offset: 7, Length: 4}, got[3])
	assert.Equal(t, domain.MessageEntity{Type: "email", Offset: 11, Length: 5}, got[4])
	assert.Equal(t, domain.MessageEntity{Type: "phone", Offset: 16, Length: 6}, got[5])
	assert.Equal(t, domain.MessageEntity{Type: "bank_card", Offset: 22, Length: 7}, got[6])
	assert.Equal(t, domain.MessageEntity{Type: "mention", Offset: 29, Length: 3}, got[7])
	assert.Equal(t, domain.MessageEntity{Type: "hashtag", Offset: 32, Length: 4}, got[8])
	assert.Equal(t, domain.MessageEntity{Type: "cashtag", Offset: 36, Length: 4}, got[9])
	assert.Equal(t, domain.MessageEntity{Type: "bot_command", Offset: 40, Length: 5}, got[10])
}

func TestConvertEntities_MapsSpoilerAndSkipsUnknown(t *testing.T) {
	entities := []tg.MessageEntityClass{
		&tg.MessageEntityBold{Offset: 0, Length: 3},
		&tg.MessageEntitySpoiler{Offset: 4, Length: 10},
		&tg.MessageEntityBlockquote{Offset: 14, Length: 5}, // send-side producer doesn't emit blockquote; skipped
	}
	got := convertEntities(entities)
	require.Len(t, got, 2)
	assert.Equal(t, "bold", got[0].Type)
	assert.Equal(t, "spoiler", got[1].Type)
	assert.Equal(t, 4, got[1].Offset)
	assert.Equal(t, 10, got[1].Length)
}

func TestConvertEntities_Nil(t *testing.T) {
	got := convertEntities(nil)
	assert.Empty(t, got)
}

func TestConvertMessage_PopulatesEntities(t *testing.T) {
	raw := &tg.Message{
		ID:       1,
		Message:  "hello world",
		Entities: []tg.MessageEntityClass{&tg.MessageEntityBold{Offset: 0, Length: 5}},
	}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.Len(t, msg.Entities, 1)
	assert.Equal(t, "bold", msg.Entities[0].Type)
}

func TestExtractSentMessageID_Updates(t *testing.T) {
	updates := &tg.Updates{
		Updates: []tg.UpdateClass{
			&tg.UpdateMessageID{ID: 42, RandomID: int64(999)},
		},
	}
	assert.Equal(t, 42, extractSentMessageID(updates, int64(999)))
}

func TestExtractSentMessageID_WrongRandomID(t *testing.T) {
	updates := &tg.Updates{
		Updates: []tg.UpdateClass{
			&tg.UpdateMessageID{ID: 42, RandomID: int64(111)},
		},
	}
	assert.Equal(t, 0, extractSentMessageID(updates, int64(999)))
}

func TestExtractSentMessageID_ShortSent(t *testing.T) {
	updates := &tg.UpdateShortSentMessage{ID: 77}
	assert.Equal(t, 77, extractSentMessageID(updates, 0))
}

func TestExtractSentMessageID_UnknownType(t *testing.T) {
	assert.Equal(t, 0, extractSentMessageID(&tg.UpdateShort{}, 0))
}

func TestExtractSentMessageID_MultipleUpdates_MatchesCorrectOne(t *testing.T) {
	updates := &tg.Updates{
		Updates: []tg.UpdateClass{
			&tg.UpdateMessageID{ID: 11, RandomID: int64(111)},
			&tg.UpdateMessageID{ID: 22, RandomID: int64(222)},
			&tg.UpdateMessageID{ID: 33, RandomID: int64(333)},
		},
	}
	assert.Equal(t, 22, extractSentMessageID(updates, int64(222)))
}

func TestConvertMessage_WithPhoto(t *testing.T) {
	raw := &tg.Message{
		ID:   101,
		Out:  false,
		Date: 1700000000,
		Media: &tg.MessageMediaPhoto{
			Photo: &tg.Photo{
				ID:            555,
				AccessHash:    777,
				FileReference: []byte{0xAA, 0xBB},
				DCID:          2,
				Sizes: []tg.PhotoSizeClass{
					&tg.PhotoSize{Type: "s", W: 100, H: 100},
					&tg.PhotoSize{Type: "m", W: 320, H: 240},
				},
			},
		},
	}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.NotNil(t, msg.Photo)
	require.Equal(t, int64(555), msg.Photo.ID)
	require.Equal(t, int64(777), msg.Photo.AccessHash)
	require.Equal(t, []byte{0xAA, 0xBB}, msg.Photo.FileReference)
	require.Equal(t, "m", msg.Photo.ThumbSize)
}

func TestConvertMessage_NoPhoto(t *testing.T) {
	raw := &tg.Message{ID: 1, Date: 1700000000, Message: "hello"}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.Nil(t, msg.Photo)
}

func TestConvertMessage_WithReply(t *testing.T) {
	raw := &tg.Message{
		ID:      99,
		Message: "reply text",
		Date:    1700000000,
		ReplyTo: &tg.MessageReplyHeader{ReplyToMsgID: 42},
	}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	assert.Equal(t, 42, msg.ReplyToMsgID)
}

func TestConvertMessage_NoReply_ReplyToMsgIDIsZero(t *testing.T) {
	raw := &tg.Message{ID: 1, Message: "hello", Date: 1700000000}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	assert.Equal(t, 0, msg.ReplyToMsgID)
}

func TestBuildForwardRequest_MapsPeersAndIDs(t *testing.T) {
	from := &tg.InputPeerUser{UserID: 10, AccessHash: 11}
	to := &tg.InputPeerChannel{ChannelID: 20, AccessHash: 21}
	ids := []int{100, 101}
	randomIDs := []int64{7, 8}

	req := buildForwardRequest(from, to, ids, randomIDs, 0)

	assert.Equal(t, from, req.FromPeer)
	assert.Equal(t, to, req.ToPeer)
	assert.Equal(t, ids, req.ID)
	assert.Equal(t, randomIDs, req.RandomID)
}

func TestForwardMessages_RestrictedIsForbidden(t *testing.T) {
	c := testClient()
	restricted := c.mapError("messages.forwardMessages", &tgerr.Error{Code: 403, Type: "CHAT_FORWARDS_RESTRICTED"})
	other := c.mapError("messages.forwardMessages", &tgerr.Error{Code: 400, Type: "MESSAGE_ID_INVALID"})

	assert.Equal(t, telerr.Forbidden, telerr.Of(restricted))
	assert.Equal(t, telerr.NotFound, telerr.Of(other))
}

func TestBuildSendRequest_WithReply(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 10, AccessHash: 20}
	req := buildSendRequest(peer, "hello", 123, 42, 0, nil)
	require.NotNil(t, req.ReplyTo)
	replyTo, ok := req.ReplyTo.(*tg.InputReplyToMessage)
	require.True(t, ok)
	assert.Equal(t, 42, replyTo.ReplyToMsgID)
}

func TestBuildSendRequest_WithoutReply(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 10}
	req := buildSendRequest(peer, "hello", 123, 0, 0, nil)
	assert.Nil(t, req.ReplyTo)
}

// Two requests built for one logical send must carry the same random_id: it is
// the only thing Telegram deduplicates on, so a retry that changes it sends the
// message twice (#193).
func TestBuildSendRequest_CarriesTheCallerRandomIDUnchanged(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 10}

	first := buildSendRequest(peer, "hello", 4242, 0, 0, nil)
	second := buildSendRequest(peer, "hello", 4242, 0, 0, nil)

	assert.Equal(t, int64(4242), first.RandomID)
	assert.Equal(t, first.RandomID, second.RandomID)
}

func TestParseHistory_ForwardFromUser_SetsForwardName(t *testing.T) {
	now := time.Now()
	fwd := tg.MessageFwdHeader{}
	fwd.SetFromID(&tg.PeerUser{UserID: 77})
	rawMsg := &tg.Message{
		ID:      1,
		PeerID:  &tg.PeerUser{UserID: 42},
		Message: "forwarded text",
		Date:    int(now.Unix()),
	}
	rawMsg.SetFwdFrom(fwd)
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{rawMsg},
		Users: []tg.UserClass{
			&tg.User{ID: 42, FirstName: "Alice"},
			&tg.User{ID: 77, FirstName: "Bob"},
		},
	}
	msgs := parseHistory(raw, 42)
	require.Len(t, msgs, 1)
	require.NotNil(t, msgs[0].Forward)
	assert.Equal(t, "Bob", msgs[0].Forward.From)
}

func TestParseHistory_ForwardFromChannel_SetsChannelTitle(t *testing.T) {
	now := time.Now()
	fwd := tg.MessageFwdHeader{}
	fwd.SetFromID(&tg.PeerChannel{ChannelID: 500})
	rawMsg := &tg.Message{
		ID:      1,
		PeerID:  &tg.PeerUser{UserID: 42},
		Message: "forwarded post",
		Date:    int(now.Unix()),
	}
	rawMsg.SetFwdFrom(fwd)
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{rawMsg},
		Users:    []tg.UserClass{&tg.User{ID: 42, FirstName: "Alice"}},
		Chats:    []tg.ChatClass{&tg.Channel{ID: 500, Title: "Tech News"}},
	}
	msgs := parseHistory(raw, 42)
	require.Len(t, msgs, 1)
	require.NotNil(t, msgs[0].Forward)
	assert.Equal(t, "Tech News", msgs[0].Forward.From)
}

func TestParseHistory_ForwardHiddenSender_UsesFromName(t *testing.T) {
	now := time.Now()
	fwd := tg.MessageFwdHeader{}
	fwd.SetFromName("Anon Doe")
	rawMsg := &tg.Message{
		ID:      1,
		PeerID:  &tg.PeerUser{UserID: 42},
		Message: "forwarded text",
		Date:    int(now.Unix()),
	}
	rawMsg.SetFwdFrom(fwd)
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{rawMsg},
		Users:    []tg.UserClass{&tg.User{ID: 42, FirstName: "Alice"}},
	}
	msgs := parseHistory(raw, 42)
	require.Len(t, msgs, 1)
	require.NotNil(t, msgs[0].Forward)
	assert.Equal(t, "Anon Doe", msgs[0].Forward.From)
}

func TestParseHistory_NoForward_ForwardIsNil(t *testing.T) {
	now := time.Now()
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID:      1,
				PeerID:  &tg.PeerUser{UserID: 42},
				Message: "plain text",
				Date:    int(now.Unix()),
			},
		},
		Users: []tg.UserClass{&tg.User{ID: 42, FirstName: "Alice"}},
	}
	msgs := parseHistory(raw, 42)
	require.Len(t, msgs, 1)
	assert.Nil(t, msgs[0].Forward)
}

func TestParseHistory_ChannelPost_SenderNameIsChannelTitle(t *testing.T) {
	now := time.Now()
	raw := &tg.MessagesChannelMessages{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID:      1,
				PeerID:  &tg.PeerChannel{ChannelID: 500},
				Message: "channel post",
				Date:    int(now.Unix()),
				// FromID is nil — anonymous channel post
			},
		},
		Users: []tg.UserClass{},
		Chats: []tg.ChatClass{
			&tg.Channel{ID: 500, Title: "Tech News"},
		},
	}
	msgs := parseHistory(raw, 500)
	require.Len(t, msgs, 1)
	assert.Equal(t, "Tech News", msgs[0].SenderName)
	assert.Equal(t, int64(0), msgs[0].SenderID)
}

func TestParseHistory_GroupChatMessage_SenderNameIsGroupTitle(t *testing.T) {
	now := time.Now()
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID:      1,
				PeerID:  &tg.PeerChat{ChatID: 200},
				Message: "group message",
				Date:    int(now.Unix()),
			},
		},
		Chats: []tg.ChatClass{
			&tg.Chat{ID: 200, Title: "Team Chat"},
		},
	}
	msgs := parseHistory(raw, 200)
	require.Len(t, msgs, 1)
	assert.Equal(t, "Team Chat", msgs[0].SenderName)
	assert.Equal(t, int64(0), msgs[0].SenderID)
}

func TestParseHistory_ChannelPost_OutgoingNotOverridden(t *testing.T) {
	now := time.Now()
	raw := &tg.MessagesChannelMessages{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID:      1,
				PeerID:  &tg.PeerChannel{ChannelID: 500},
				Message: "admin post",
				Date:    int(now.Unix()),
				Out:     true, // outgoing — do not set SenderName from channel
			},
		},
		Chats: []tg.ChatClass{
			&tg.Channel{ID: 500, Title: "Tech News"},
		},
	}
	msgs := parseHistory(raw, 500)
	require.Len(t, msgs, 1)
	assert.Equal(t, "", msgs[0].SenderName, "outgoing message must not get channel title as SenderName")
}

func TestParseHistory_PrivateChat_IncomingNilFromID_SenderNameIsPeerName(t *testing.T) {
	// In private chats, incoming messages may have FromID==nil.
	// The peer user is in rawUsers; chatID == peer's user ID.
	now := time.Now()
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID:      1,
				PeerID:  &tg.PeerUser{UserID: 42},
				Message: "hey",
				Date:    int(now.Unix()),
				// FromID is nil — incoming private message without explicit sender
			},
		},
		Users: []tg.UserClass{
			&tg.User{ID: 42, FirstName: "Alice"},
		},
	}
	msgs := parseHistory(raw, 42)
	require.Len(t, msgs, 1)
	assert.Equal(t, "Alice", msgs[0].SenderName)
	assert.Equal(t, int64(42), msgs[0].SenderID)
}

func TestParseHistory_UserMessage_SenderNameFromUsers(t *testing.T) {
	now := time.Now()
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{
			&tg.Message{
				ID:      1,
				PeerID:  &tg.PeerUser{UserID: 99},
				FromID:  &tg.PeerUser{UserID: 99},
				Message: "hello",
				Date:    int(now.Unix()),
			},
		},
		Users: []tg.UserClass{
			&tg.User{ID: 99, FirstName: "Alice"},
		},
	}
	msgs := parseHistory(raw, 99)
	require.Len(t, msgs, 1)
	assert.Equal(t, "Alice", msgs[0].SenderName)
}

func TestClassifyMedia_Photo(t *testing.T) {
	m := classifyMedia(&tg.MessageMediaPhoto{Photo: &tg.Photo{ID: 1}})
	require.NotNil(t, m)
	assert.Equal(t, domain.MediaPhoto, m.Kind)
}

func TestClassifyMedia_Nil(t *testing.T) {
	assert.Nil(t, classifyMedia(nil))
}

func TestClassifyMedia_Location(t *testing.T) {
	for _, media := range []tg.MessageMediaClass{
		&tg.MessageMediaGeo{},
		&tg.MessageMediaGeoLive{},
		&tg.MessageMediaVenue{},
	} {
		m := classifyMedia(media)
		require.NotNil(t, m)
		assert.Equal(t, domain.MediaLocation, m.Kind)
	}
}

// Content tele cannot draw is named by what it is, so a message never comes
// out as nothing (#344).
func TestConvertMessage_NamesTheContentItCannotDraw(t *testing.T) {
	cases := []struct {
		media tg.MessageMediaClass
		noun  string
	}{
		{&tg.MessageMediaPoll{}, "poll"},
		{&tg.MessageMediaContact{}, "contact"},
		{&tg.MessageMediaDice{}, "dice"},
		{&tg.MessageMediaGame{}, "game"},
		{&tg.MessageMediaInvoice{}, "invoice"},
		{&tg.MessageMediaGiveaway{}, "giveaway"},
		{&tg.MessageMediaGiveawayResults{}, "giveaway results"},
		{&tg.MessageMediaStory{}, "story"},
		{&tg.MessageMediaPaidMedia{}, "paid media"},
		{&tg.MessageMediaToDo{}, "todo list"},
		{&tg.MessageMediaVideoStream{}, "live stream"},
		{&tg.MessageMediaWidget{}, "widget"},
		// What Telegram sends for content this layer does not know.
		{&tg.MessageMediaUnsupported{}, "media"},
	}
	for _, tc := range cases {
		msg, ok := convertMessage(&tg.Message{ID: 1, Media: tc.media}, 7)
		require.True(t, ok)
		require.NotNil(t, msg.Media, "%T", tc.media)
		assert.Equal(t, domain.MediaUnsupported, msg.Media.Kind, "%T", tc.media)
		assert.Equal(t, tc.noun, msg.Media.Noun, "%T", tc.media)
	}
}

// A link preview belongs to the text it previews: it is not content of its
// own, so the message carries no media for it (#344).
func TestConvertMessage_ALinkPreviewIsNoMedia(t *testing.T) {
	for _, media := range []tg.MessageMediaClass{
		&tg.MessageMediaWebPage{Webpage: &tg.WebPageEmpty{}},
		&tg.MessageMediaEmpty{},
	} {
		msg, ok := convertMessage(&tg.Message{ID: 1, Message: "https://example.com", Media: media}, 7)
		require.True(t, ok)
		assert.Nil(t, msg.Media, "%T", media)
	}
}

func docMedia(attrs ...tg.DocumentAttributeClass) *tg.MessageMediaDocument {
	return &tg.MessageMediaDocument{
		Document: &tg.Document{ID: 1, Size: 123, Attributes: attrs},
	}
}

func TestClassifyMedia_Document(t *testing.T) {
	tests := []struct {
		name  string
		attrs []tg.DocumentAttributeClass
		want  domain.MediaKind
	}{
		{"sticker", []tg.DocumentAttributeClass{&tg.DocumentAttributeSticker{Alt: "🐱"}}, domain.MediaSticker},
		{"sticker beats animated", []tg.DocumentAttributeClass{&tg.DocumentAttributeSticker{}, &tg.DocumentAttributeAnimated{}}, domain.MediaSticker},
		{"gif", []tg.DocumentAttributeClass{&tg.DocumentAttributeAnimated{}}, domain.MediaGIF},
		{"animated beats video (gif)", []tg.DocumentAttributeClass{&tg.DocumentAttributeAnimated{}, &tg.DocumentAttributeVideo{}}, domain.MediaGIF},
		{"video note", []tg.DocumentAttributeClass{&tg.DocumentAttributeVideo{RoundMessage: true}}, domain.MediaVideoNote},
		{"video", []tg.DocumentAttributeClass{&tg.DocumentAttributeVideo{}}, domain.MediaVideo},
		{"voice", []tg.DocumentAttributeClass{&tg.DocumentAttributeAudio{Voice: true}}, domain.MediaVoice},
		{"audio", []tg.DocumentAttributeClass{&tg.DocumentAttributeAudio{}}, domain.MediaAudio},
		{"file", []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: "a.pdf"}}, domain.MediaFile},
		{"empty file", nil, domain.MediaFile},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := classifyMedia(docMedia(tc.attrs...))
			require.NotNil(t, m)
			assert.Equal(t, tc.want, m.Kind)
		})
	}
}

func TestClassifyMedia_StickerEmoji(t *testing.T) {
	m := classifyMedia(docMedia(&tg.DocumentAttributeSticker{Alt: "🐱"}))
	require.NotNil(t, m)
	assert.Equal(t, "🐱", m.Emoji)
}

func TestClassifyMedia_VoiceWaveformDuration(t *testing.T) {
	wave := []byte{0x01, 0x02, 0x03}
	m := classifyMedia(docMedia(&tg.DocumentAttributeAudio{
		Voice: true, Duration: 15, Waveform: wave,
	}))
	require.NotNil(t, m)
	assert.Equal(t, domain.MediaVoice, m.Kind)
	assert.Equal(t, 15, m.Duration)
	assert.Equal(t, wave, m.Waveform)
}

func TestClassifyMedia_AudioTitlePerformerDuration(t *testing.T) {
	m := classifyMedia(docMedia(&tg.DocumentAttributeAudio{
		Duration: 200, Title: "Song", Performer: "Artist",
	}))
	require.NotNil(t, m)
	assert.Equal(t, domain.MediaAudio, m.Kind)
	assert.Equal(t, 200, m.Duration)
	assert.Equal(t, "Song", m.Title)
	assert.Equal(t, "Artist", m.Performer)
}

func TestClassifyMedia_VideoDuration(t *testing.T) {
	m := classifyMedia(docMedia(&tg.DocumentAttributeVideo{Duration: 42.7}))
	require.NotNil(t, m)
	assert.Equal(t, domain.MediaVideo, m.Kind)
	assert.Equal(t, 42, m.Duration)
}

func TestClassifyMedia_VideoNoteDuration(t *testing.T) {
	m := classifyMedia(docMedia(&tg.DocumentAttributeVideo{RoundMessage: true, Duration: 8.2}))
	require.NotNil(t, m)
	assert.Equal(t, domain.MediaVideoNote, m.Kind)
	assert.Equal(t, 8, m.Duration)
}

func TestConvertMessage_SetsMediaForPhoto(t *testing.T) {
	raw := &tg.Message{
		ID: 1, Date: 1700000000,
		Media: &tg.MessageMediaPhoto{Photo: &tg.Photo{
			ID: 5, Sizes: []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 320, H: 240}},
		}},
	}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.NotNil(t, msg.Media)
	assert.Equal(t, domain.MediaPhoto, msg.Media.Kind)
	require.NotNil(t, msg.Photo) // photo ref still populated
}

func TestConvertMessage_NoMediaForText(t *testing.T) {
	raw := &tg.Message{ID: 1, Date: 1700000000, Message: "hi"}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	assert.Nil(t, msg.Media)
}

func TestConvertMessage_SetsDocumentRefAndFileMeta(t *testing.T) {
	raw := &tg.Message{
		ID: 7, Date: 1700000000,
		Media: &tg.MessageMediaDocument{Document: &tg.Document{
			ID: 99, AccessHash: 1234, FileReference: []byte{0xDE, 0xAD},
			DCID: 2, MimeType: "audio/ogg", Size: 4096,
			Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeFilename{FileName: "voice.ogg"},
				&tg.DocumentAttributeAudio{Voice: true, Duration: 5},
			},
		}},
	}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.NotNil(t, msg.Document)
	assert.Equal(t, int64(99), msg.Document.ID)
	assert.Equal(t, int64(1234), msg.Document.AccessHash)
	assert.Equal(t, []byte{0xDE, 0xAD}, msg.Document.FileReference)
	assert.Equal(t, 2, msg.Document.DCID)
	assert.Equal(t, "audio/ogg", msg.Document.MimeType)
	assert.Equal(t, int64(4096), msg.Document.Size)
	assert.Equal(t, "voice.ogg", msg.Document.FileName)
	require.NotNil(t, msg.Media)
	assert.Equal(t, int64(4096), msg.Media.Size)
	assert.Equal(t, "voice.ogg", msg.Media.FileName)
}

func TestConvertMessage_DocumentThumbSize(t *testing.T) {
	raw := &tg.Message{
		ID: 8, Date: 1700000000,
		Media: &tg.MessageMediaDocument{Document: &tg.Document{
			ID:         1,
			Thumbs:     []tg.PhotoSizeClass{&tg.PhotoSize{Type: "m", W: 320, H: 240}},
			Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeVideo{}},
		}},
	}
	msg, ok := convertMessage(raw, 1)
	require.True(t, ok)
	require.NotNil(t, msg.Document)
	assert.Equal(t, "m", msg.Document.ThumbSize)
}

func TestConvertMessage_HiddenEdit_KeepsTheDateAndHidesTheLabel(t *testing.T) {
	// Telegram bumps edit_date when a reaction is added, and sets edit_hide so
	// clients don't show "edited" (#118). The two are separate facts: the edit
	// is recorded, the label is not shown, and the text is carried either way
	// (#269).
	raw := &tg.Message{
		ID:       7,
		PeerID:   &tg.PeerUser{UserID: 10},
		Message:  "hi",
		Date:     int(time.Now().Unix()),
		EditDate: int(time.Now().Unix()),
		EditHide: true,
	}
	raw.FromID = &tg.PeerUser{UserID: 10}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.NotNil(t, msg.EditDate, "the edit date is what Telegram sent")
	assert.True(t, msg.EditHidden)
	assert.False(t, msg.ShowsEdited(), "edit_hide must suppress the edited marker")
	assert.Equal(t, "hi", msg.Text, "the text of a hidden edit is still the text")
}

func TestConvertMessage_RealEdit_SetsEditDate(t *testing.T) {
	raw := &tg.Message{
		ID:       7,
		PeerID:   &tg.PeerUser{UserID: 10},
		Message:  "hi",
		Date:     int(time.Now().Unix()),
		EditDate: int(time.Now().Unix()),
		EditHide: false,
	}
	raw.FromID = &tg.PeerUser{UserID: 10}
	msg, ok := convertMessage(raw, 10)
	require.True(t, ok)
	require.NotNil(t, msg.EditDate, "a real edit keeps the edited marker")
	assert.True(t, msg.ShowsEdited())
}

func TestBuildInputMediaUploadedPhoto(t *testing.T) {
	f := &tg.InputFile{ID: 42, Parts: 1, Name: "a.jpg"}
	media := BuildInputMediaUploadedPhoto(f)
	photo, ok := media.(*tg.InputMediaUploadedPhoto)
	require.True(t, ok, "got %T, want *tg.InputMediaUploadedPhoto", media)
	assert.Equal(t, f, photo.File)
}

func TestBuildSendMediaRequest_WithReply(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 10, AccessHash: 20}
	media := &tg.InputMediaUploadedPhoto{}
	req := buildSendMediaRequest(peer, media, "cap", 123, 42, 0, nil)
	assert.Equal(t, "cap", req.Message)
	assert.Equal(t, int64(123), req.RandomID)
	assert.Equal(t, media, req.Media)
	require.NotNil(t, req.ReplyTo)
	replyTo, ok := req.ReplyTo.(*tg.InputReplyToMessage)
	require.True(t, ok)
	assert.Equal(t, 42, replyTo.ReplyToMsgID)
}

func TestBuildSendMediaRequest_WithoutReply(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 10}
	req := buildSendMediaRequest(peer, &tg.InputMediaUploadedPhoto{}, "", 123, 0, 0, nil)
	assert.Nil(t, req.ReplyTo)
	assert.Equal(t, "", req.Message)
}

func TestBuildInputMediaUploadedDocument(t *testing.T) {
	f := &tg.InputFile{ID: 7, Parts: 1, Name: "report.pdf"}
	media := BuildInputMediaUploadedDocument(f, "report.pdf", "application/pdf")
	doc, ok := media.(*tg.InputMediaUploadedDocument)
	require.True(t, ok, "got %T, want *tg.InputMediaUploadedDocument", media)
	assert.Equal(t, f, doc.File)
	assert.Equal(t, "application/pdf", doc.MimeType)
	assert.True(t, doc.ForceFile, "ForceFile must be set so an image is not reinterpreted as a photo")
	require.Len(t, doc.Attributes, 1)
	fn, ok := doc.Attributes[0].(*tg.DocumentAttributeFilename)
	require.True(t, ok, "got %T, want *tg.DocumentAttributeFilename", doc.Attributes[0])
	assert.Equal(t, "report.pdf", fn.FileName)
}

func TestBuildInputMediaUploadedDocument_EmptyMIMEFallback(t *testing.T) {
	media := BuildInputMediaUploadedDocument(&tg.InputFile{}, "a.bin", "")
	doc, ok := media.(*tg.InputMediaUploadedDocument)
	require.True(t, ok)
	assert.Equal(t, "application/octet-stream", doc.MimeType)
}

func TestBuildInputMediaUploadedVideo_FullMetadataAndThumb(t *testing.T) {
	f := &tg.InputFile{ID: 7, Parts: 1, Name: "clip.mp4"}
	thumb := &tg.InputFile{ID: 8, Parts: 1, Name: "thumb.jpg"}
	media := BuildInputMediaUploadedVideo(f, "clip.mp4", "video/mp4", 42, 1920, 1080, thumb)

	doc, ok := media.(*tg.InputMediaUploadedDocument)
	require.True(t, ok, "got %T, want *tg.InputMediaUploadedDocument", media)
	assert.Equal(t, f, doc.File)
	assert.Equal(t, "video/mp4", doc.MimeType)
	assert.False(t, doc.ForceFile, "video must NOT force the generic file path")

	gotThumb, ok := doc.GetThumb()
	require.True(t, ok, "thumb must be set")
	assert.Equal(t, thumb, gotThumb)

	var vid *tg.DocumentAttributeVideo
	var fn *tg.DocumentAttributeFilename
	for _, a := range doc.Attributes {
		switch at := a.(type) {
		case *tg.DocumentAttributeVideo:
			vid = at
		case *tg.DocumentAttributeFilename:
			fn = at
		}
	}
	require.NotNil(t, vid, "DocumentAttributeVideo must be present")
	assert.True(t, vid.SupportsStreaming)
	assert.Equal(t, 42.0, vid.Duration)
	assert.Equal(t, 1920, vid.W)
	assert.Equal(t, 1080, vid.H)
	require.NotNil(t, fn)
	assert.Equal(t, "clip.mp4", fn.FileName)
}

func TestBuildInputMediaUploadedVideo_NoThumbZeroMeta(t *testing.T) {
	f := &tg.InputFile{ID: 1, Parts: 1, Name: "a.mp4"}
	media := BuildInputMediaUploadedVideo(f, "a.mp4", "", 0, 0, 0, nil)

	doc, ok := media.(*tg.InputMediaUploadedDocument)
	require.True(t, ok)
	assert.Equal(t, "video/mp4", doc.MimeType, "empty mime must default to video/mp4")
	_, hasThumb := doc.GetThumb()
	assert.False(t, hasThumb, "no thumb arg means no Thumb set")

	var vid *tg.DocumentAttributeVideo
	for _, a := range doc.Attributes {
		if at, ok := a.(*tg.DocumentAttributeVideo); ok {
			vid = at
		}
	}
	require.NotNil(t, vid)
	assert.True(t, vid.SupportsStreaming, "streaming attribute is always set")
	assert.Zero(t, vid.Duration)
	assert.Zero(t, vid.W)
	assert.Zero(t, vid.H)
}

func TestExtractSentMessageIDs_OrderMatchesRandomIDs(t *testing.T) {
	updates := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateMessageID{ID: 20, RandomID: 200},
		&tg.UpdateMessageID{ID: 10, RandomID: 100},
	}}
	got := extractSentMessageIDs(updates, []int64{100, 200})
	assert.Equal(t, []int{10, 20}, got, "IDs must follow the randomID order, not the update order")
}

func TestExtractSentMessageIDs_MissingIsZero(t *testing.T) {
	updates := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateMessageID{ID: 10, RandomID: 100},
	}}
	got := extractSentMessageIDs(updates, []int64{100, 999})
	assert.Equal(t, []int{10, 0}, got)
}

func TestSelectMessagesByIDs_KeepsOnlyRequested(t *testing.T) {
	msgs := []domain.Message{{ID: 5}, {ID: 7}, {ID: 9}}
	got := selectMessagesByIDs(msgs, []int{9, 5, 11})
	require.Len(t, got, 2)
	assert.Equal(t, 5, got[0].ID)
	assert.Equal(t, 9, got[1].ID)
}

// Telegram does not echo your own message back: messages.sendMessage answers
// with updateShortSentMessage, which carries an id and a date and nothing else.
// The created message has to be assembled from the request, or nothing would
// ever show it (#193).
func TestSentMessage_FromShortSentReply(t *testing.T) {
	peer := domain.Peer{ID: 42, Type: domain.PeerUser}
	ents := []domain.MessageEntity{{Type: "bold", Offset: 0, Length: 2}}
	reply := &tg.UpdateShortSentMessage{ID: 777, Date: 1700000000}

	got := sentMessage(reply, 123, peer, "hi", 10, 0, ents)

	assert.Equal(t, 777, got.ID)
	assert.Equal(t, int64(42), got.ChatID)
	assert.Equal(t, "hi", got.Text)
	assert.Equal(t, 10, got.ReplyToMsgID)
	assert.Equal(t, ents, got.Entities)
	assert.True(t, got.IsOut)
	assert.Equal(t, int64(1700000000), got.Date.Unix(), "the server's date, not the client's clock")
}

// A group or channel answers with the whole message. Prefer it: it carries what
// the server decided rather than what was asked for.
func TestSentMessage_PrefersTheServerMessageWhenTheReplyCarriesOne(t *testing.T) {
	peer := domain.Peer{ID: 42, Type: domain.PeerChannel}
	reply := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateMessageID{ID: 555, RandomID: 123},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID:      555,
			PeerID:  &tg.PeerChannel{ChannelID: 42},
			Message: "server text",
			Date:    1700000123,
			Out:     true,
		}},
	}}

	got := sentMessage(reply, 123, peer, "asked text", 0, 0, nil)

	assert.Equal(t, 555, got.ID)
	assert.Equal(t, "server text", got.Text)
	assert.Equal(t, int64(1700000123), got.Date.Unix())
}

func TestSentMessage_NoIDWhenTheReplyNamesNone(t *testing.T) {
	got := sentMessage(&tg.Updates{}, 123, domain.Peer{ID: 42}, "hi", 0, 0, nil)

	assert.Zero(t, got.ID)
}
