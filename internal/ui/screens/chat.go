package screens

import (
	"fmt"
	"image"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/imagecache"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/layout"
	"github.com/sorokin-vladimir/tele/internal/ui/media"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// The composer's requests name the chat they were made in. Each reaches the
// root after the command that built it has run, by which time another chat may
// be open; the request still belongs to the one it was typed into (#278).
type SendMsgRequest struct {
	// TopicID is the forum topic the message was typed in, 0 outside a forum.
	TopicID      int
	ChatID       int64
	Text         string
	ReplyToMsgID int
	Entities     []domain.MessageEntity
}

// SendMediaRequest is emitted when enter is pressed with a staged attachment.
// It carries no file details; the root fills those from its pendingAttachment.
type SendMediaRequest struct {
	TopicID      int
	ChatID       int64
	Caption      string
	ReplyToMsgID int
	Entities     []domain.MessageEntity
}

type EditSendRequest struct {
	ChatID   int64
	MsgID    int
	Text     string
	Entities []domain.MessageEntity
}

type SetTypingRequest struct {
	TopicID int
	ChatID  int64
	Action  domain.TypingAction
}

type LoadMoreMsg struct {
	ChatID   int64
	OffsetID int
}

// LoadNewerMsg says the bottom of the window was reached. The root widens the
// window down when its run does not end at the tail, and ignores it otherwise
// (#347).
type LoadNewerMsg struct {
	ChatID int64
}

// GoToLatestMsg says go_bottom was pressed. Away from the tail the root takes
// the window back to the newest messages; on the tail run the scroll is all
// there is to do (#347).
type GoToLatestMsg struct {
	ChatID int64
}

type ChatModel struct {
	// header is the open chat's rendered state, from the chat:<id> projection.
	// A zero ChatID means no chat is open.
	header          ChatHeader
	msgList         *components.MessageList
	composer        *components.Composer
	width           int
	height          int
	focused         bool
	composerFocused bool
	replyToMsgID    int
	editMsgID       int
	spinner         components.Spinner
	loading         bool
	// hostAway is set while the host is away: Enter then sends nothing.
	hostAway     bool
	loadErr      string
	logo         components.LogoLoader
	typingBase   string
	typingDots   components.TypingDots
	lastTypingAt time.Time
	// drafts holds the unsent composer text for chats that are not currently
	// open, keyed by history. The open chat's draft lives in the composer
	// itself; it is flushed here on switch-away and restored on switch-to (#62).
	drafts map[domain.HistoryKey]string

	// keyMap is the active key map, used to surface the live "write" binding in
	// the composer placeholder. replyName is the reply target's sender name, used
	// for the "Reply to <name>…" placeholder.
	keyMap    keys.KeyMap
	replyName string

	// newCount is how many arrived messages are below the screen: landed at the
	// tail while the window is far back, or arrived while the screen was
	// scrolled up. Above zero it takes a line above the composer (#347).
	newCount int
}

// SetNewCount sets how many arrived messages are below the screen; zero takes
// the line away.
func (m *ChatModel) SetNewCount(n int) {
	if n == m.newCount {
		return
	}
	m.newCount = n
	m.syncMsgListHeight()
}

// NewCount is how many arrived messages the pane counts below the screen.
func (m *ChatModel) NewCount() int { return m.newCount }

// AtBottom reports whether the newest message of the window is on screen.
func (m *ChatModel) AtBottom() bool { return m.msgList.AtBottom() }

// newLine is the line counting what landed at the tail, right-aligned and
// naming the key that goes there. The padding carries the canvas (#227).
func (m *ChatModel) newLine() string {
	label := fmt.Sprintf("↓ %d new", m.newCount)
	if key := m.keyMap.KeyFor(keys.ContextChat, keys.ActionGoBottom); key != "" {
		label += " · " + key
	}
	label += " "
	return theme.PadTo(lipgloss.Width(label), m.width) + theme.S().UnreadSeparator.Render(label)
}

func NewChatModel(width, height int) *ChatModel {
	composer := components.NewComposer(width)
	listH := height - composer.VisualHeight()
	if listH < 1 {
		listH = 1
	}
	ml := components.NewMessageList(listH, width)
	ml.SetShowIndicator(true)
	logo := components.NewLogoLoader(width)
	return &ChatModel{
		msgList:  ml,
		composer: composer,
		width:    width,
		height:   height,
		logo:     logo,
		drafts:   make(map[domain.HistoryKey]string),
	}
}

// SetLoading shows or hides the loading spinner in the chat pane.
func (m *ChatModel) SetLoading(v bool) { m.loading = v }

// SetHostAway says whether the host is away, waited for after it went. While
// it is, Enter sends nothing and keeps the composer as it is (#210).
func (m *ChatModel) SetHostAway(v bool) { m.hostAway = v }

// NotSentWhileAwayMsg says Enter was pressed while the host was away: nothing
// was sent, and what was typed is still in the composer.
type NotSentWhileAwayMsg struct{}

// IsLoading reports whether the chat pane is currently showing its loading
// spinner (drives the spinner tick loop, issue #147).
func (m *ChatModel) IsLoading() bool { return m.loading }

// ShowingLogo reports whether the chat pane is rendering the idle splash logo:
// no chat open and no buffered messages, matching View's logo branch. Drives the
// logo tick loop (issue #147).
func (m *ChatModel) ShowingLogo() bool {
	return !m.loading && m.loadErr == "" && m.header.ChatID == 0 && m.msgList.Count() == 0
}

// SetLoadError shows an inline error in the chat pane (e.g. when history fails
// to load). Empty string clears it.
func (m *ChatModel) SetLoadError(s string) { m.loadErr = s }

// TickSpinner advances the spinner frame. Called by root on SpinnerTickMsg.
func (m *ChatModel) TickSpinner() { m.spinner.Tick() }

// TickLogo advances the chat-pane idle logo. Called by root on LogoTickMsg.
func (m *ChatModel) TickLogo() { m.logo.Tick() }

// ChatHeader is the per-chat state the pane renders around the message window.
// It comes from the chat:<id> projection, so the pane holds no domain chat and
// reads no store.
type ChatHeader struct {
	ChatID          int64
	TopicID         int
	Title           string
	IsUser          bool
	IsGroup         bool
	Online          bool
	ReadOutboxMaxID int
}

// SetHeader applies the projection's per-chat state. A switch to a different
// chat flushes the outgoing draft and restores the incoming one; re-applying the
// same chat (a data refresh, e.g. presence) leaves the composer untouched so it
// cannot clobber text the user is currently typing (#62).
func (m *ChatModel) SetHeader(h ChatHeader) {
	changed := h.ChatID != m.header.ChatID || h.TopicID != m.header.TopicID
	if changed {
		m.saveDraft(m.history(), m.composer.Value())
		m.typingBase = ""
		m.lastTypingAt = time.Time{}
	}

	m.header = h
	m.msgList.SetIsGroup(h.IsGroup)
	m.msgList.SetOutboxReadMaxID(h.ReadOutboxMaxID)

	if changed {
		m.composer.SetValue(m.drafts[domain.HistoryKey{ChatID: h.ChatID, TopicID: h.TopicID}])
		m.syncMsgListHeight()
	}
}

// Close clears the pane when no chat is open.
func (m *ChatModel) Close() {
	m.saveDraft(m.history(), m.composer.Value())
	m.header = ChatHeader{}
	m.typingBase = ""
	m.lastTypingAt = time.Time{}
	m.msgList.SetIsGroup(false)
	m.msgList.SetOutboxReadMaxID(0)
	m.composer.SetValue("")
	m.syncMsgListHeight()
}

// PeerOnline reports the open chat's presence, for the pane-title dot.
func (m *ChatModel) PeerOnline() bool { return m.header.IsUser && m.header.Online }

// IsGroup reports whether the open chat is a group or a channel, the only
// chats with members to mention. It is false until the chat's header arrives
// and for a person the owner holds no dialog with.
func (m *ChatModel) IsGroup() bool { return m.header.IsGroup }

// SeedDraft pre-loads a server-known draft for a chat into the session cache,
// but only when the session has no draft of its own for that peer — a newer
// local edit (already typed and flushed on switch-away) must never be clobbered
// by a stale server value (#62). Empty text is ignored. The seeded value is
// applied to the composer the next time the chat is opened via SetChat.
func (m *ChatModel) SeedDraft(h domain.HistoryKey, text string) {
	if h.ChatID == 0 || text == "" {
		return
	}
	if _, exists := m.drafts[h]; exists {
		return
	}
	m.drafts[h] = text
}

// saveDraft stores unsent composer text for a history - a chat, or a forum
// topic, each with its own draft (#275). Empty text removes the entry so the
// map does not accumulate stale keys. No chat is never persisted.
func (m *ChatModel) saveDraft(h domain.HistoryKey, text string) {
	if h.ChatID == 0 {
		return
	}
	if text == "" {
		delete(m.drafts, h)
		return
	}
	m.drafts[h] = text
}

// history names what the pane shows: a chat, or one topic of a forum.
func (m *ChatModel) history() domain.HistoryKey {
	return domain.HistoryKey{ChatID: m.header.ChatID, TopicID: m.header.TopicID}
}

// HeaderTitle is what the pane's header calls the open history.
func (m *ChatModel) HeaderTitle() string               { return m.header.Title }
func (m *ChatModel) SetMessages(msgs []domain.Message) { m.msgList.SetMessages(msgs) }

// SetOutbox replaces the queued sends drawn below the window (#193).
func (m *ChatModel) SetOutbox(entries []domain.OutboxEntry) { m.msgList.SetOutbox(entries) }

// SetUploadProgress forwards a queued media send's upload advance to the pane.
func (m *ChatModel) SetUploadProgress(ref string, part, parts int, frac float64) {
	m.msgList.SetUploadProgress(ref, part, parts, frac)
}

// Outbox returns the queued sends currently drawn.
func (m *ChatModel) Outbox() []domain.OutboxEntry { return m.msgList.Outbox() }

// SelectedOutboxRef is the queued send under the cursor, or "" when a message
// is selected. While it is set, SelectedMessageID reports 0.
func (m *ChatModel) SelectedOutboxRef() string { return m.msgList.SelectedOutboxRef() }

// SelectedOutboxEntry is the queued send under the cursor; ok is false when a
// message is selected.
func (m *ChatModel) SelectedOutboxEntry() (domain.OutboxEntry, bool) {
	return m.msgList.SelectedOutboxEntry()
}
func (m *ChatModel) SetMessagesKeepScroll(msgs []domain.Message) {
	m.msgList.SetMessagesKeepScroll(msgs)
}
func (m *ChatModel) RemoveMessage(id int)                    { m.msgList.RemoveMessage(id) }
func (m *ChatModel) PrependMessages(older []domain.Message)  { m.msgList.PrependMessages(older) }
func (m *ChatModel) SetImage(photoID int64, img image.Image) { m.msgList.SetImage(photoID, img) }
func (m *ChatModel) SetVoicePlayback(docID int64, progress float64, posSecs int) {
	m.msgList.SetVoicePlayback(docID, progress, posSecs)
}

func (m *ChatModel) SetGifLoading(docID int64, spinner string) {
	m.msgList.SetGifLoading(docID, spinner)
}
func (m *ChatModel) SetKnownImages(cache *imagecache.Cache) { m.msgList.SetKnownImages(cache) }
func (m *ChatModel) SetRenderer(r media.Renderer)           { m.msgList.SetRenderer(r) }
func (m *ChatModel) VisiblePhotoIDs() []int64               { return m.msgList.VisiblePhotoIDs() }
func (m *ChatModel) PhotoContentCols() int                  { return m.msgList.PhotoContentCols() }
func (m *ChatModel) PhotoBox(imgW, imgH int) (int, int)     { return m.msgList.PhotoBox(imgW, imgH) }
func (m *ChatModel) MediaBoxForID(id int64, imgW, imgH int) (int, int) {
	return m.msgList.MediaBoxForID(id, imgW, imgH)
}
func (m *ChatModel) PhotoViewHeight() int         { return m.msgList.ViewHeight() }
func (m *ChatModel) SetMaxMediaPx(px int)         { m.msgList.SetMaxMediaPx(px) }
func (m *ChatModel) MaxMediaPx() int              { return m.msgList.MaxMediaPx() }
func (m *ChatModel) SetDateFormat(layout string)  { m.msgList.SetDateFormat(layout) }
func (m *ChatModel) DateFormat() string           { return m.msgList.DateFormat() }
func (m *ChatModel) SetImageMode(mode media.Mode) { m.msgList.SetImageMode(mode) }
func (m *ChatModel) SetOutboxReadMaxID(id int)    { m.msgList.SetOutboxReadMaxID(id) }
func (m *ChatModel) SetInboxReadMaxID(id int)     { m.msgList.SetInboxReadMaxID(id) }
func (m *ChatModel) InboxReadMaxID() int          { return m.msgList.InboxReadMaxID() }
func (m *ChatModel) ScrollToFirstUnread(readMaxID int) bool {
	return m.msgList.ScrollToFirstUnread(readMaxID)
}
func (m *ChatModel) VisibleReadMaxID() int { return m.msgList.VisibleReadMaxID() }
func (m *ChatModel) ComposerFocused() bool { return m.composerFocused }
func (m *ChatModel) ComposerValue() string { return m.composer.Value() }
func (m *ChatModel) ComposerHeight() int   { return m.composer.VisualHeight() }

// ComposerMentionQuery reports the active @mention token left of the cursor.
func (m *ChatModel) ComposerMentionQuery() (string, bool) { return m.composer.MentionQuery() }

// ApplyComposerMention inserts the chosen member as a mention in the composer.
func (m *ChatModel) ApplyComposerMention(member domain.ChatMember) { m.composer.ApplyMention(member) }

func (m *ChatModel) SelectedMessageID() int { return m.msgList.SelectedMessageID() }
func (m *ChatModel) SelectedMessageText() (string, bool) {
	return m.msgList.SelectedMessageText()
}
func (m *ChatModel) StartVisualRange() bool            { return m.msgList.StartVisualRange() }
func (m *ChatModel) StartVisualMark() bool             { return m.msgList.StartVisualMark() }
func (m *ChatModel) FixOrStartVisualRange()            { m.msgList.FixOrStartVisualRange() }
func (m *ChatModel) FixRangeOrToggleMark()             { m.msgList.FixRangeOrToggleMark() }
func (m *ChatModel) ClearVisual()                      { m.msgList.ClearVisual() }
func (m *ChatModel) InVisual() bool                    { return m.msgList.InVisual() }
func (m *ChatModel) VisualSelection() []domain.Message { return m.msgList.VisualSelection() }
func (m *ChatModel) VisualHasGaps() bool               { return m.msgList.VisualHasGaps() }
func (m *ChatModel) SelectedMessageOpenTargets() []components.OpenTarget {
	return m.msgList.SelectedMessageOpenTargets()
}
func (m *ChatModel) SelectedGroupMedia() []components.GroupMediaRef {
	return m.msgList.SelectedGroupMedia()
}
func (m *ChatModel) SelectedMessageIsOut() bool     { return m.msgList.SelectedMessageIsOut() }
func (m *ChatModel) SelectedMessageIsService() bool { return m.msgList.SelectedMessageIsService() }
func (m *ChatModel) SelectedMessageSenderID() int64 { return m.msgList.SelectedMessageSenderID() }

// PeerUserID is the person on the other side of an open private chat, 0 for a
// group, a channel or no chat. It is the chat-header entry point to a profile.
func (m *ChatModel) PeerUserID() int64 {
	if !m.header.IsUser {
		return 0
	}
	return m.header.ChatID
}
func (m *ChatModel) SelectedMessageReplyToMsgID() int { return m.msgList.SelectedMessageReplyToMsgID() }
func (m *ChatModel) SelectedMessagePhotoID() int64    { return m.msgList.SelectedMessagePhotoID() }
func (m *ChatModel) SelectedMessageVideo() (domain.DocumentRef, bool) {
	return m.msgList.SelectedMessageVideo()
}
func (m *ChatModel) SelectedMessageVoice() (domain.DocumentRef, bool) {
	return m.msgList.SelectedMessageVoice()
}

func (m *ChatModel) SelectedMessageGIF() (domain.DocumentRef, bool) {
	return m.msgList.SelectedMessageGIF()
}

func (m *ChatModel) SelectedMessagePhoto() (domain.PhotoRef, bool) {
	return m.msgList.SelectedMessagePhoto()
}

func (m *ChatModel) SelectedMessageMediaKind() (domain.MediaKind, bool) {
	return m.msgList.SelectedMessageMediaKind()
}

func (m *ChatModel) SelectedMessageDownloadDoc() (domain.DocumentRef, domain.MediaKind, bool) {
	return m.msgList.SelectedMessageDownloadDoc()
}

// SelectedBubbleRect returns the selected message bubble's rectangle from the
// last View(), in coordinates local to the message list's output.
func (m *ChatModel) SelectedBubbleRect() (components.Rect, bool) {
	return m.msgList.SelectedBubbleRect()
}

// MessageListHeight is the number of rows the message list occupies, used to
// bound where a menu anchored to a bubble may be placed.
func (m *ChatModel) MessageListHeight() int { return m.msgList.ViewHeight() }

// ScrollInfo reports the message list's scroll position for the pane scrollbar.
func (m *ChatModel) ScrollInfo() components.ScrollInfo { return m.msgList.ScrollInfo() }
func (m *ChatModel) ScrollToMessage(id int) bool       { return m.msgList.ScrollToMessage(id) }

// HighlightMessage flashes the given message id in the list (jump-to highlight).
func (m *ChatModel) HighlightMessage(id int) { m.msgList.HighlightMessage(id) }

// HighlightMessageError flashes the given message id red (optimistic-action
// rollback highlight).
func (m *ChatModel) HighlightMessageError(id int) { m.msgList.HighlightMessageError(id) }

// HighlightKind reports the kind of the active list highlight (info vs error).
func (m *ChatModel) HighlightKind() components.HighlightKind { return m.msgList.HighlightKind() }

// StepHighlight advances the jump-to highlight fade; true while still active.
func (m *ChatModel) StepHighlight() bool { return m.msgList.StepHighlight() }

// HighlightedMsgID returns the currently highlighted message id (0 when none).
func (m *ChatModel) HighlightedMsgID() int { return m.msgList.HighlightedMsgID() }

// HighlightStep returns the current jump-to highlight fade step (0 when none).
func (m *ChatModel) HighlightStep() int { return m.msgList.HighlightStep() }
func (m *ChatModel) ReplyToMsgID() int  { return m.replyToMsgID }
func (m *ChatModel) EditMsgID() int     { return m.editMsgID }

// SetTypingLabel sets the active typing label and resets the animation frame.
func (m *ChatModel) SetTypingLabel(base string) {
	m.typingBase = base
	m.typingDots = components.TypingDots{}
}

// ClearTypingLabel removes the typing indicator.
func (m *ChatModel) ClearTypingLabel() { m.typingBase = "" }

// IsTyping reports whether a typing indicator is currently active.
func (m *ChatModel) IsTyping() bool { return m.typingBase != "" }

// TickTypingDots advances the dots animation by one frame.
func (m *ChatModel) TickTypingDots() { m.typingDots.Tick() }

// TypingLabel returns the animated typing label, or "" if no typing is active.
//
// The label is painted here because this is where it is composed: RenderBox
// frames it with its own spaces and takes the suffix already styled, the way
// the online dot beside it arrives (#260). Body is what the pane title next to
// it uses, so the two read as one line.
func (m *ChatModel) TypingLabel() string {
	label := m.typingDots.View(m.typingBase)
	if label == "" {
		return ""
	}
	return theme.S().Body.Render(label)
}

// SetKeyMap gives the chat model the active key map so the composer placeholder
// can show the live "write" binding. Refreshes the placeholder immediately.
func (m *ChatModel) SetKeyMap(km keys.KeyMap) {
	m.keyMap = km
	m.refreshPlaceholder()
}

// ComposerPlaceholder returns the composer's current placeholder text (test accessor).
func (m *ChatModel) ComposerPlaceholder() string { return m.composer.Placeholder() }

// refreshPlaceholder recomputes the composer placeholder from the current focus
// and reply/edit/attachment state and pushes it to the composer.
//
//   - blurred + empty -> action hint "Press <write-key> to write…"
//   - focused + empty -> context text: edit > reply > attachment > default
func (m *ChatModel) refreshPlaceholder() {
	var ph string
	if m.composerFocused {
		switch {
		case m.editMsgID != 0:
			ph = "Edit message…"
		case m.replyToMsgID != 0:
			if m.replyName != "" {
				ph = "Reply to " + m.replyName + "…"
			} else {
				ph = "Reply…"
			}
		case m.composer.HasAttachment():
			ph = "Add a caption…"
		default:
			ph = "Message"
		}
	} else {
		if key := m.keyMap.KeyFor(keys.ContextChat, keys.ActionInsert); key != "" {
			ph = "Press " + key + " to write…"
		} else {
			ph = "Message"
		}
	}
	m.composer.SetPlaceholder(ph)
}

func (m *ChatModel) clearPendingAction() {
	if m.editMsgID != 0 {
		m.composer.Reset()
	} else {
		m.composer.ClearReplyPreview()
	}
	m.replyToMsgID = 0
	m.editMsgID = 0
	m.replyName = ""
	m.refreshPlaceholder()
}

// ClearPendingAction clears any active reply (or future forward) state.
func (m *ChatModel) ClearPendingAction() {
	m.clearPendingAction()
	m.syncMsgListHeight()
}

// SetEdit activates edit mode. Clears any existing pending action first.
func (m *ChatModel) SetEdit(msgID int, preview string) {
	m.clearPendingAction()
	m.editMsgID = msgID
	m.composer.SetReplyPreview(preview)
	m.refreshPlaceholder()
	m.syncMsgListHeight()
}

// SetReply activates reply mode. Clears any existing pending action first.
func (m *ChatModel) SetReply(msgID int, preview, senderName string) {
	m.clearPendingAction()
	m.replyToMsgID = msgID
	m.replyName = senderName
	m.composer.SetReplyPreview(preview)
	m.refreshPlaceholder()
	m.syncMsgListHeight()
}

// SetAttachment stages a file as a chip in the composer (#106). nativeKind is the
// detected media kind (Photo/Video) labeling the non-file option; sendAs is the
// current selection. toggleable shows the Photo|Video / File affordance
// (image/video only).
// ComposerOverLimit reports whether the draft exceeds what Telegram accepts.
func (m *ChatModel) ComposerOverLimit() bool { return m.composer.OverLimit() }

// ComposerFlashActive and ComposerFlashSerial expose the composer's limit-flash
// state (test accessors).
func (m *ChatModel) ComposerFlashActive() bool { return m.composer.FlashActive() }
func (m *ChatModel) ComposerFlashSerial() int  { return m.composer.FlashSerialForTest() }

func (m *ChatModel) SetAttachment(name string, size int64, nativeKind, sendAs domain.MediaKind, toggleable bool) {
	m.SetAttachments([]components.AttachmentChip{
		{Name: name, Size: size, Kind: nativeKind, SendAs: sendAs},
	}, toggleable)
}

// SetAttachments stages several files as chips in the composer (#130).
// toggleable shows the album-wide Send as affordance.
func (m *ChatModel) SetAttachments(items []components.AttachmentChip, toggleable bool) {
	m.composer.SetAttachments(items, toggleable)
	m.refreshPlaceholder()
	m.syncMsgListHeight()
}

func (m *ChatModel) ClearAttachment() {
	m.composer.ClearAttachment()
	m.refreshPlaceholder()
	m.syncMsgListHeight()
}

func (m *ChatModel) HasAttachment() bool { return m.composer.HasAttachment() }

// FocusComposer focuses the composer and switches to insert mode.
// Returns a blink Cmd that must be returned from the parent Update.
func (m *ChatModel) FocusComposer() tea.Cmd {
	m.composerFocused = true
	m.refreshPlaceholder()
	m.msgList.SetShowIndicator(false)
	return m.composer.Focus()
}

func (m *ChatModel) Context() keys.Context { return keys.ContextChat }
func (m *ChatModel) Focused() bool         { return m.focused }
func (m *ChatModel) SetFocused(f bool)     { m.focused = f }
func (m *ChatModel) SetComposerValue(v string) {
	m.composer.SetValue(v)
	m.syncMsgListHeight()
}

// SetComposerSource prefills the composer for an edit, markers included.
func (m *ChatModel) SetComposerSource(text string, entities []domain.MessageEntity) {
	m.composer.SetSource(text, entities)
	m.syncMsgListHeight()
}

func (m *ChatModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.logo.SetWidth(width)
	m.composer.SetWidth(width)
	m.syncMsgListHeight()
}

func (m *ChatModel) syncMsgListHeight() {
	listH := m.height - m.composer.VisualHeight()
	if m.newCount > 0 {
		listH--
	}
	if listH < 1 {
		listH = 1
	}
	m.msgList.SetSize(m.width, listH)
}

func (m *ChatModel) Title() string {
	if m.header.ChatID == 0 {
		return "(no chat)"
	}
	return m.header.Title
}

func (m *ChatModel) Init() tea.Cmd { return m.composer.Init() }

// loadNewer says the bottom of the window was reached, for a chat with
// messages; the root decides whether there is anything newer to ask for.
func (m *ChatModel) loadNewer() tea.Cmd {
	if m.header.ChatID == 0 || m.msgList.Count() == 0 {
		return nil
	}
	chatID := m.header.ChatID
	return func() tea.Msg { return LoadNewerMsg{ChatID: chatID} }
}

func (m *ChatModel) Update(msg tea.Msg) (layout.Pane, tea.Cmd) {
	switch msg := msg.(type) {
	case keys.ActionMsg:
		if m.composerFocused {
			if msg.Action == keys.ActionNormal {
				// esc only unfocuses the composer; any reply/edit (and staged
				// attachment) is kept. Removing the extra is the explicit job of
				// the cancel key (x). See item C.
				m.composerFocused = false
				m.refreshPlaceholder()
				m.composer.Blur()
				m.msgList.SetShowIndicator(true)
				if !m.lastTypingAt.IsZero() && m.header.ChatID != 0 {
					chatID, topicID := m.header.ChatID, m.header.TopicID
					m.lastTypingAt = time.Time{}
					return m, func() tea.Msg {
						return SetTypingRequest{ChatID: chatID, TopicID: topicID, Action: domain.TypingActionCancel}
					}
				}
			}
			return m, nil
		}
		switch msg.Action {
		case keys.ActionDown:
			atBottom := m.msgList.AtBottom()
			m.msgList.ScrollDown()
			if atBottom {
				return m, m.loadNewer()
			}
		case keys.ActionUp:
			atTop := m.msgList.AtTop()
			m.msgList.ScrollUp()
			if atTop && m.header.ChatID != 0 && m.msgList.Count() > 0 {
				chatID := m.header.ChatID
				offsetID := m.msgList.OldestID()
				return m, func() tea.Msg { return LoadMoreMsg{ChatID: chatID, OffsetID: offsetID} }
			}
		case keys.ActionGoTop:
			m.msgList.ScrollToTop()
			if m.msgList.InVisual() {
				m.msgList.CursorToOldest()
			}
			if m.header.ChatID != 0 && m.msgList.Count() > 0 {
				chatID := m.header.ChatID
				offsetID := m.msgList.OldestID()
				return m, func() tea.Msg { return LoadMoreMsg{ChatID: chatID, OffsetID: offsetID} }
			}
		case keys.ActionGoBottom:
			m.msgList.ScrollToBottom()
			if m.msgList.InVisual() {
				return m, m.loadNewer()
			}
			if m.header.ChatID != 0 {
				chatID := m.header.ChatID
				return m, func() tea.Msg { return GoToLatestMsg{ChatID: chatID} }
			}
		case keys.ActionScrollHalfDown:
			n := m.msgList.ViewHeight() * 2 / 3
			if n < 1 {
				n = 1
			}
			if m.msgList.InVisual() {
				if m.msgList.CursorDownByLines(n) {
					return m, m.loadNewer()
				}
				return m, nil
			}
			m.msgList.ScrollDownBy(n)
			if m.msgList.AtBottom() {
				return m, m.loadNewer()
			}
		case keys.ActionScrollHalfUp:
			n := m.msgList.ViewHeight() * 2 / 3
			if n < 1 {
				n = 1
			}
			if m.msgList.InVisual() {
				if m.msgList.CursorUpByLines(n) && m.header.ChatID != 0 && m.msgList.Count() > 0 {
					chatID := m.header.ChatID
					offsetID := m.msgList.OldestID()
					return m, func() tea.Msg { return LoadMoreMsg{ChatID: chatID, OffsetID: offsetID} }
				}
				return m, nil
			}
			m.msgList.ScrollUpBy(n)
			if m.msgList.AtTop() && m.header.ChatID != 0 && m.msgList.Count() > 0 {
				chatID := m.header.ChatID
				offsetID := m.msgList.OldestID()
				return m, func() tea.Msg { return LoadMoreMsg{ChatID: chatID, OffsetID: offsetID} }
			}
		case keys.ActionCursorUp:
			atOldest := m.msgList.CursorUp()
			if atOldest && m.header.ChatID != 0 && m.msgList.Count() > 0 {
				chatID := m.header.ChatID
				offsetID := m.msgList.OldestID()
				return m, func() tea.Msg { return LoadMoreMsg{ChatID: chatID, OffsetID: offsetID} }
			}
		case keys.ActionCursorDown:
			if m.msgList.CursorDown() {
				return m, m.loadNewer()
			}
		case keys.ActionInsert:
			m.composerFocused = true
			m.refreshPlaceholder()
			focusCmd := m.composer.Focus()
			m.msgList.SetShowIndicator(false)
			return m, focusCmd
		}
		return m, nil

	case components.ComposerFlashOffMsg:
		// The flash decays on a timer, so this must reach the composer even if
		// focus has moved on since the rejection (#126).
		newC, cmd := m.composer.Update(msg)
		m.composer = newC
		return m, cmd

	case tea.PasteMsg:
		if m.composerFocused {
			newC, cmd := m.composer.Update(msg)
			m.composer = newC
			m.syncMsgListHeight()
			return m, cmd
		}

	case tea.KeyPressMsg:
		if m.composerFocused {
			// With the host away nothing reaches it: what was typed stays, to
			// be sent once the host is back (#210).
			if msg.Code == tea.KeyEnter && msg.Mod == 0 && m.hostAway {
				return m, func() tea.Msg { return NotSentWhileAwayMsg{} }
			}
			// An over-limit draft would be rejected by Telegram (4096 for a
			// message, 1024 for a caption). Refuse locally and keep the draft so
			// the user can trim it (#126).
			if msg.Code == tea.KeyEnter && msg.Mod == 0 && m.composer.OverLimit() {
				return m, m.composer.SignalLimit(components.ComposerLimitOver)
			}
			if msg.Code == tea.KeyEnter && msg.Mod == 0 && m.composer.HasAttachment() {
				// ResolveEntities trims surrounding whitespace/blank lines (#154)
				// and parses the caption's markup, exactly as the text path does.
				caption, entities := m.composer.ResolveEntities()
				replyID := m.replyToMsgID
				m.clearPendingAction()
				m.composer.Reset()
				m.composer.ClearAttachment()
				m.syncMsgListHeight()
				m.lastTypingAt = time.Time{}
				if m.header.ChatID == 0 {
					return m, nil
				}
				chatID, topicID := m.header.ChatID, m.header.TopicID
				return m, func() tea.Msg {
					return SendMediaRequest{ChatID: chatID, TopicID: topicID, Caption: caption, ReplyToMsgID: replyID, Entities: entities}
				}
			}
			if msg.Code == tea.KeyEnter && msg.Mod == 0 {
				// ResolveEntities trims surrounding whitespace/blank lines (like the
				// former TrimSpace) and resolves any inserted @mentions into
				// mention_name entities; a message empty after trimming is dropped
				// by the text != "" guard below (#154).
				text, entities := m.composer.ResolveEntities()
				replyID := m.replyToMsgID
				editID := m.editMsgID
				wasTyping := !m.lastTypingAt.IsZero()
				m.clearPendingAction()
				m.composer.Reset()
				m.syncMsgListHeight()
				m.lastTypingAt = time.Time{}
				if m.header.ChatID != 0 && text != "" {
					chatID, topicID := m.header.ChatID, m.header.TopicID
					var sendCmd tea.Cmd
					if editID != 0 {
						sendCmd = func() tea.Msg {
							return EditSendRequest{ChatID: chatID, MsgID: editID, Text: text, Entities: entities}
						}
					} else {
						sendCmd = func() tea.Msg {
							return SendMsgRequest{ChatID: chatID, TopicID: topicID, Text: text, ReplyToMsgID: replyID, Entities: entities}
						}
					}
					if wasTyping {
						cancelCmd := func() tea.Msg {
							return SetTypingRequest{ChatID: chatID, TopicID: topicID, Action: domain.TypingActionCancel}
						}
						return m, tea.Batch(sendCmd, cancelCmd)
					}
					return m, sendCmd
				}
				return m, nil
			}
			newC, cmd := m.composer.Update(msg)
			m.composer = newC
			m.syncMsgListHeight()
			if m.header.ChatID != 0 && time.Since(m.lastTypingAt) >= 4*time.Second {
				chatID, topicID := m.header.ChatID, m.header.TopicID
				m.lastTypingAt = time.Now()
				typingCmd := func() tea.Msg {
					return SetTypingRequest{ChatID: chatID, TopicID: topicID, Action: domain.TypingActionTyping}
				}
				if cmd != nil {
					return m, tea.Batch(cmd, typingCmd)
				}
				return m, typingCmd
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m *ChatModel) View() string {
	if m.loading {
		listH := m.height - m.composer.VisualHeight()
		if listH < 1 {
			listH = 1
		}
		return lipgloss.Place(m.width, listH, lipgloss.Center, lipgloss.Center,
			theme.S().Body.Render(m.spinner.View()+" Loading..."),
			lipgloss.WithWhitespaceStyle(theme.NewStyle()))
	}
	if m.loadErr != "" {
		listH := m.height - m.composer.VisualHeight()
		if listH < 1 {
			listH = 1
		}
		style := theme.NewStyle().Foreground(theme.T().StatusError)
		return lipgloss.Place(m.width, listH, lipgloss.Center, lipgloss.Center,
			style.Render(m.loadErr), lipgloss.WithWhitespaceStyle(theme.NewStyle()))
	}
	if m.header.ChatID == 0 && m.msgList.Count() == 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			m.logo.View(), lipgloss.WithWhitespaceStyle(theme.NewStyle()))
	}
	if m.newCount > 0 {
		return m.msgList.View() + "\n" + m.newLine() + "\n" + m.composer.View()
	}
	return m.msgList.View() + "\n" + m.composer.View()
}
