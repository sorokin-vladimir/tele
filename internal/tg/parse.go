package tg

import (
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"github.com/sorokin-vladimir/tele/internal/domain"
)

func buildNameMap(users []tg.UserClass) map[int64]string {
	m := make(map[int64]string, len(users))
	for _, u := range users {
		user, ok := u.(*tg.User)
		if !ok {
			continue
		}
		name := strings.TrimSpace(user.FirstName + " " + user.LastName)
		if name == "" {
			name = fmt.Sprintf("User %d", user.ID)
		}
		m[user.ID] = name
	}
	return m
}

func channelTitle(ch *tg.Channel) string {
	if ch.Title != "" {
		return ch.Title
	}
	return fmt.Sprintf("Channel %d", ch.ID)
}

func groupTitle(chat *tg.Chat) string {
	if chat.Title != "" {
		return chat.Title
	}
	return fmt.Sprintf("Chat %d", chat.ID)
}

func buildChatNameMap(chats []tg.ChatClass) map[int64]string {
	m := make(map[int64]string, len(chats))
	for _, c := range chats {
		switch v := c.(type) {
		case *tg.Channel:
			m[v.ID] = channelTitle(v)
		case *tg.Chat:
			m[v.ID] = groupTitle(v)
		}
	}
	return m
}

// forwardInfo builds forward display info from a message's forward header.
// resolve maps an origin peer id to a display name; it may return "" when the
// peer is not present in the entity set. Resolution order: origin peer name,
// then the saved FromName (hidden senders), then the channel post author.
func forwardInfo(fwd tg.MessageFwdHeader, resolve func(int64) string) *domain.ForwardInfo {
	from := ""
	if id, ok := fwd.GetFromID(); ok {
		from = resolve(peerIDFromPeer(id))
	}
	if from == "" {
		if name, ok := fwd.GetFromName(); ok {
			from = name
		}
	}
	if from == "" {
		if author, ok := fwd.GetPostAuthor(); ok {
			from = author
		}
	}
	return &domain.ForwardInfo{From: from}
}

// selectMessageByID returns the message with the given id from a parsed slice.
func selectMessageByID(msgs []domain.Message, id int) (domain.Message, bool) {
	for _, m := range msgs {
		if m.ID == id {
			return m, true
		}
	}
	return domain.Message{}, false
}

func parseHistory(result tg.MessagesMessagesClass, chatID int64) []domain.Message {
	rawMsgs, rawUsers, rawChats, ok := unpackMessages(result)
	if !ok {
		return nil
	}
	out := convertMessages(rawMsgs, rawUsers, rawChats, func(tg.MessageClass) int64 { return chatID })
	// Telegram API returns newest-first; reverse to chronological order.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// unpackMessages is the messages, users and chats of an answer that lists
// messages, whichever of its shapes it came in; false for any other answer.
func unpackMessages(result tg.MessagesMessagesClass) ([]tg.MessageClass, []tg.UserClass, []tg.ChatClass, bool) {
	switch v := result.(type) {
	case *tg.MessagesMessages:
		return v.Messages, v.Users, v.Chats, true
	case *tg.MessagesMessagesSlice:
		return v.Messages, v.Users, v.Chats, true
	case *tg.MessagesChannelMessages:
		return v.Messages, v.Users, v.Chats, true
	}
	return nil, nil, nil, false
}

// convertMessages converts rawMsgs in the order given, each in the chat chatOf
// names for it, with its sender and forward named from the users and chats
// the answer carried.
func convertMessages(rawMsgs []tg.MessageClass, rawUsers []tg.UserClass, rawChats []tg.ChatClass, chatOf func(tg.MessageClass) int64) []domain.Message {
	nameMap := buildNameMap(rawUsers)
	chatNameMap := buildChatNameMap(rawChats)

	out := make([]domain.Message, 0, len(rawMsgs))
	for _, raw := range rawMsgs {
		chatID := chatOf(raw)
		if msg, ok := convertMessage(raw, chatID); ok {
			msg.SenderName = nameMap[msg.SenderID]
			if msg.SenderName == "" && msg.SenderID == 0 && !msg.IsOut {
				// nil FromID: sender is the chat peer (private chat → user)
				// or the chat entity itself (channel/group anonymous post)
				if isPeerUser(raw) {
					msg.SenderID = chatID
				}
				if name := nameMap[chatID]; name != "" {
					msg.SenderName = name
				} else {
					msg.SenderName = chatNameMap[chatID]
				}
			}
			nameServiceUsers(&msg, func(id int64) string { return nameMap[id] })
			if m, ok := raw.(*tg.Message); ok {
				if fwd, ok := m.GetFwdFrom(); ok {
					msg.Forward = forwardInfo(fwd, func(id int64) string {
						if name := nameMap[id]; name != "" {
							return name
						}
						return chatNameMap[id]
					})
				}
			}
			out = append(out, msg)
		}
	}
	return out
}

// largestPhotoSize returns the PhotoSize type with the greatest pixel area, or
// "" when none is a concrete PhotoSize.
func largestPhotoSize(sizes []tg.PhotoSizeClass) string {
	best := ""
	bestArea := 0
	for _, s := range sizes {
		if ps, ok := s.(*tg.PhotoSize); ok {
			if ps.W*ps.H > bestArea {
				bestArea = ps.W * ps.H
				best = ps.Type
			}
		}
	}
	return best
}

// pickFullThumbSize returns the largest available PhotoSize type for full-quality download.
func pickFullThumbSize(sizes []tg.PhotoSizeClass) string {
	return largestPhotoSize(sizes)
}

// pickThumbSize returns the best thumb type string for inline display.
// Prefers "m" (320px), then largest available PhotoSize by area.
func pickThumbSize(sizes []tg.PhotoSizeClass) string {
	for _, s := range sizes {
		if ps, ok := s.(*tg.PhotoSize); ok && ps.Type == "m" {
			return "m"
		}
	}
	return largestPhotoSize(sizes)
}

// classifyMedia maps a Telegram media object to a display-level MediaRef.
// Returns nil when there is no media to show.
func classifyMedia(media tg.MessageMediaClass) *domain.MediaRef {
	switch m := media.(type) {
	case *tg.MessageMediaPhoto:
		return &domain.MediaRef{Kind: domain.MediaPhoto}
	case *tg.MessageMediaDocument:
		return classifyDocument(m)
	case *tg.MessageMediaGeo, *tg.MessageMediaGeoLive, *tg.MessageMediaVenue:
		return &domain.MediaRef{Kind: domain.MediaLocation}
	case nil, *tg.MessageMediaEmpty:
		return nil
	case *tg.MessageMediaWebPage:
		// A link preview belongs to the text it previews: the link is there to
		// read, and the preview is not content of its own (#344).
		return nil
	default:
		return unsupportedMedia(unsupportedNouns[media.TypeID()])
	}
}

// unsupportedNouns names the content tele cannot draw, by constructor. A
// constructor missing here is still named, as "media" (#344).
var unsupportedNouns = map[uint32]string{
	tg.MessageMediaPollTypeID:            "poll",
	tg.MessageMediaContactTypeID:         "contact",
	tg.MessageMediaDiceTypeID:            "dice",
	tg.MessageMediaGameTypeID:            "game",
	tg.MessageMediaInvoiceTypeID:         "invoice",
	tg.MessageMediaGiveawayTypeID:        "giveaway",
	tg.MessageMediaGiveawayResultsTypeID: "giveaway results",
	tg.MessageMediaStoryTypeID:           "story",
	tg.MessageMediaPaidMediaTypeID:       "paid media",
	tg.MessageMediaToDoTypeID:            "todo list",
	tg.MessageMediaVideoStreamTypeID:     "live stream",
	tg.MessageMediaWidgetTypeID:          "widget",
}

// unsupportedMedia is content tele cannot draw, named by noun, or as "media"
// when nobody named it.
func unsupportedMedia(noun string) *domain.MediaRef {
	if noun == "" {
		noun = "media"
	}
	return &domain.MediaRef{Kind: domain.MediaUnsupported, Noun: noun}
}

// classifyDocument inspects document attributes by strict priority to decide
// the media kind. A document can carry several attributes at once.
func classifyDocument(m *tg.MessageMediaDocument) *domain.MediaRef {
	doc, ok := m.Document.(*tg.Document)
	if !ok {
		return unsupportedMedia("")
	}
	var (
		sticker  *tg.DocumentAttributeSticker
		video    *tg.DocumentAttributeVideo
		audio    *tg.DocumentAttributeAudio
		animated bool
	)
	for _, a := range doc.Attributes {
		switch at := a.(type) {
		case *tg.DocumentAttributeSticker:
			sticker = at
		case *tg.DocumentAttributeVideo:
			video = at
		case *tg.DocumentAttributeAudio:
			audio = at
		case *tg.DocumentAttributeAnimated:
			animated = true
		}
	}
	switch {
	case sticker != nil:
		return &domain.MediaRef{Kind: domain.MediaSticker, Emoji: sticker.Alt}
	case animated:
		return &domain.MediaRef{Kind: domain.MediaGIF}
	case video != nil && video.RoundMessage:
		return &domain.MediaRef{Kind: domain.MediaVideoNote, Duration: int(video.Duration)}
	case video != nil:
		return &domain.MediaRef{Kind: domain.MediaVideo, Duration: int(video.Duration)}
	case audio != nil && audio.Voice:
		return &domain.MediaRef{
			Kind:     domain.MediaVoice,
			Duration: audio.Duration,
			Waveform: audio.Waveform,
		}
	case audio != nil:
		return &domain.MediaRef{
			Kind:      domain.MediaAudio,
			Duration:  audio.Duration,
			Title:     audio.Title,
			Performer: audio.Performer,
		}
	default:
		return &domain.MediaRef{Kind: domain.MediaFile}
	}
}

// buildDocumentRef builds a download-capable reference from a Telegram document,
// picking the best thumbnail PhotoSize and the filename attribute when present.
func buildDocumentRef(doc *tg.Document) *domain.DocumentRef {
	ref := &domain.DocumentRef{
		ID:            doc.ID,
		AccessHash:    doc.AccessHash,
		FileReference: doc.FileReference,
		DCID:          doc.DCID,
		MimeType:      doc.MimeType,
		Size:          doc.Size,
		ThumbSize:     pickThumbSize(doc.Thumbs),
	}
	for _, a := range doc.Attributes {
		if fn, ok := a.(*tg.DocumentAttributeFilename); ok {
			ref.FileName = fn.FileName
			break
		}
	}
	return ref
}

func convertMessage(raw tg.MessageClass, chatID int64) (domain.Message, bool) {
	switch msg := raw.(type) {
	case *tg.Message:
		return convertWrittenMessage(msg, chatID), true
	case *tg.MessageService:
		return convertServiceMessage(msg, chatID), true
	}
	return domain.Message{}, false
}

// replyPlace reads a reply header: the message replied to, and the topic the
// message is in.
func replyPlace(replyTo tg.MessageReplyHeaderClass) (replyToMsgID, topicID int) {
	hdr, ok := replyTo.(*tg.MessageReplyHeader)
	if !ok {
		return 0, 0
	}
	replyToMsgID = hdr.ReplyToMsgID
	// In a topic reply_to_msg_id names the topic itself unless top_id is
	// there to take that role, so a plain message in a topic is no reply.
	if hdr.ForumTopic {
		if hdr.ReplyToTopID != 0 {
			topicID = hdr.ReplyToTopID
		} else {
			topicID = hdr.ReplyToMsgID
			replyToMsgID = 0
		}
	}
	return replyToMsgID, topicID
}

func convertWrittenMessage(msg *tg.Message, chatID int64) domain.Message {
	senderID := int64(0)
	if from, ok := msg.FromID.(*tg.PeerUser); ok {
		senderID = from.UserID
	}
	out := domain.Message{
		ID:       msg.ID,
		ChatID:   chatID,
		SenderID: senderID,
		Text:     msg.Message,
		Date:     time.Unix(int64(msg.Date), 0),
		IsOut:    msg.Out,
		Entities: convertEntities(msg.Entities),
	}
	out.Mentioned = msg.Mentioned
	out.GroupedID = msg.GroupedID
	out.Media = classifyMedia(msg.Media)
	out.ReplyToMsgID, out.TopicID = replyPlace(msg.ReplyTo)
	// The two travel together and mean different things. edit_date is when the
	// message was last edited; edit_hide is Telegram asking that it be shown as
	// unmodified anyway, which it does for a reaction bump (#118) and for a bot
	// rewriting its own message. Carrying only the first cost us the text of
	// every hidden edit (#269), so both are kept and the label is decided from
	// the pair.
	if msg.EditDate != 0 {
		t := time.Unix(int64(msg.EditDate), 0)
		out.EditDate = &t
	}
	out.EditHidden = msg.EditHide
	if msg.Reactions.Results != nil {
		out.Reactions = convertReactions(msg.Reactions)
		out.HasUnreadReactions = reactionsHaveUnread(msg.Reactions)
	}
	if media, ok := msg.Media.(*tg.MessageMediaPhoto); ok {
		if photo, ok := media.Photo.(*tg.Photo); ok && len(photo.Sizes) > 0 {
			thumb := pickThumbSize(photo.Sizes)
			if thumb != "" {
				out.Photo = &domain.PhotoRef{
					ID:            photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: photo.FileReference,
					DCID:          photo.DCID,
					ThumbSize:     thumb,
					FullThumbSize: pickFullThumbSize(photo.Sizes),
				}
			}
		}
	}
	if media, ok := msg.Media.(*tg.MessageMediaDocument); ok {
		if doc, ok := media.Document.(*tg.Document); ok {
			out.Document = buildDocumentRef(doc)
			if out.Media != nil {
				out.Media.Size = doc.Size
				if out.Document.FileName != "" {
					out.Media.FileName = out.Document.FileName
				}
			}
		}
	}
	if rich, ok := msg.GetRichMessage(); ok {
		// A rich message carries structured blocks (tables, headings, …) in
		// addition to its plain text. Text stays populated — Telegram sends a
		// plain rendering too, and every snippet reads it — while Rich holds the
		// structure for the bubble to draw.
		out.Rich = convertRichMessage(&rich)
	}
	return out
}

// reactionsUnread reports whether any recent reaction on the message is flagged
// unread (a not-yet-viewed reaction on one of our messages). It returns nil when
// the reactions set carries no recent reactions list (a min set or a chat where
// recent reactions are not shown), so the read state cannot be determined.
func reactionsUnread(mr tg.MessageReactions) *bool {
	if mr.Min {
		return nil
	}
	recent, ok := mr.GetRecentReactions()
	if !ok {
		return nil
	}
	for _, r := range recent {
		if r.Unread {
			return new(true)
		}
	}
	return new(false)
}

// reactionsHaveUnread reports whether any recent reaction on the message is
// flagged unread (a not-yet-viewed reaction on one of our messages).
func reactionsHaveUnread(mr tg.MessageReactions) bool {
	u := reactionsUnread(mr)
	return u != nil && *u
}

// newestUnreadReaction returns the emoji and timestamp of the most recent unread
// reaction on the message that was not sent by us. ok is false when there is no
// such reaction. A custom-emoji reaction yields ok=true with an empty emoji (it
// has no unicode emoticon to display).
func newestUnreadReaction(mr tg.MessageReactions) (emoji string, date time.Time, ok bool) {
	var best *tg.MessagePeerReaction
	for i := range mr.RecentReactions {
		r := &mr.RecentReactions[i]
		if !r.Unread || r.My {
			continue
		}
		if best == nil || r.Date > best.Date {
			best = r
		}
	}
	if best == nil {
		return "", time.Time{}, false
	}
	date = time.Unix(int64(best.Date), 0)
	if e, isEmoji := best.Reaction.(*tg.ReactionEmoji); isEmoji {
		return domain.EmojiPresentation(e.Emoticon), date, true
	}
	return "", date, true
}

func convertReactions(mr tg.MessageReactions) []domain.Reaction {
	out := make([]domain.Reaction, 0, len(mr.Results))
	for _, rc := range mr.Results {
		emoji, ok := rc.Reaction.(*tg.ReactionEmoji)
		if !ok {
			continue
		}
		_, isChosen := rc.GetChosenOrder()
		out = append(out, domain.Reaction{
			Emoji:    domain.EmojiPresentation(emoji.Emoticon),
			Count:    rc.Count,
			IsChosen: isChosen,
		})
	}
	return out
}

func convertEntities(entities []tg.MessageEntityClass) []domain.MessageEntity {
	if len(entities) == 0 {
		return nil
	}
	out := make([]domain.MessageEntity, 0, len(entities))
	for _, e := range entities {
		switch v := e.(type) {
		case *tg.MessageEntityBold:
			out = append(out, domain.MessageEntity{Type: "bold", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityItalic:
			out = append(out, domain.MessageEntity{Type: "italic", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityCode:
			out = append(out, domain.MessageEntity{Type: "code", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityPre:
			out = append(out, domain.MessageEntity{Type: "pre", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityStrike:
			out = append(out, domain.MessageEntity{Type: "strike", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityUnderline:
			out = append(out, domain.MessageEntity{Type: "underline", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntitySpoiler:
			out = append(out, domain.MessageEntity{Type: "spoiler", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityTextURL:
			out = append(out, domain.MessageEntity{Type: "text_url", Offset: v.Offset, Length: v.Length, URL: v.URL})
		case *tg.MessageEntityURL:
			out = append(out, domain.MessageEntity{Type: "url", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityEmail:
			out = append(out, domain.MessageEntity{Type: "email", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityPhone:
			out = append(out, domain.MessageEntity{Type: "phone", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityBankCard:
			out = append(out, domain.MessageEntity{Type: "bank_card", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityMention:
			out = append(out, domain.MessageEntity{Type: "mention", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityMentionName:
			out = append(out, domain.MessageEntity{Type: "mention_name", Offset: v.Offset, Length: v.Length, UserID: v.UserID})
		case *tg.MessageEntityHashtag:
			out = append(out, domain.MessageEntity{Type: "hashtag", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityCashtag:
			out = append(out, domain.MessageEntity{Type: "cashtag", Offset: v.Offset, Length: v.Length})
		case *tg.MessageEntityBotCommand:
			out = append(out, domain.MessageEntity{Type: "bot_command", Offset: v.Offset, Length: v.Length})
		}
	}
	return out
}
