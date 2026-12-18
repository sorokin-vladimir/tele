package components

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// CloseContextMenuMsg is emitted when the context menu closes without an action.
type CloseContextMenuMsg struct{}

// DeleteMsgRequest is emitted when the user confirms deletion.
type DeleteMsgRequest struct {
	MsgID  int
	Revoke bool
}

// RetryOutboxRequest and DiscardOutboxRequest address a queued send by its ref.
// An entry has no message ID: it was never sent (#193).
type RetryOutboxRequest struct {
	Ref string
}

type DiscardOutboxRequest struct {
	Ref string
}

// JumpToMsgRequest is emitted when the user selects "Jump to original".
type JumpToMsgRequest struct {
	MsgID int
}

// ReplyMsgRequest is emitted when the user activates reply for a message.
type ReplyMsgRequest struct {
	MsgID int
}

// ForwardMsgRequest is emitted when the user activates forward for a message.
type ForwardMsgRequest struct {
	MsgID int
}

// ReactMsgRequest is emitted when the user opens the reaction picker for a message.
type ReactMsgRequest struct {
	MsgID int
}

// EditMsgRequest is emitted when the user activates edit for a message.
type EditMsgRequest struct {
	MsgID int
}

// OpenInViewerRequest is emitted when the user selects "Open in app" for a
// media message (the in-app modal).
type OpenInViewerRequest struct{}

// OpenExternalRequest is emitted when the user selects "Open externally" for a
// photo or video message.
type OpenExternalRequest struct{}

// PlayVoiceRequest is emitted when the user selects "Play" for a voice message.
type PlayVoiceRequest struct{}

// DownloadFileRequest is emitted when the user selects "Download" for a generic
// file message.
type DownloadFileRequest struct{}

// CopyMsgRequest is emitted when the user selects "Copy" for a message that has
// copyable text. The root copies the currently selected message's text.
type CopyMsgRequest struct{}

// CopySelectionRequest is emitted when the user picks a copy from the menu of a
// Visual mode selection.
type CopySelectionRequest struct {
	WithNames bool
}

type menuState int

const (
	stateMain menuState = iota
	stateDeleteSub
)

type menuItem struct {
	label  string
	action keys.Action
	// Chat-menu-only fields (ignored by the message menu).
	separator bool // non-navigable divider row
	isFolder  bool // folder-picker entry in the add-to-folder submenu
	filterID  int  // folder id for isFolder entries
}

// ContextMenu is a keyboard-navigable context menu overlaid on the chat view.
type ContextMenu struct {
	items []menuItem
	list  *ListView
	state menuState
	msgID int
	isOut bool
	// senderID is who wrote the message, 0 when the menu has no author to
	// offer a profile for (an outgoing message, or a sender the message does
	// not name).
	senderID     int64
	replyToMsgID int
	mediaKind    domain.MediaKind
	hasMedia     bool
	hasText      bool
	openTargets  []OpenTarget
	keyMap       keys.KeyMap
	// outboxRef addresses a queued send instead of a message. A message menu
	// leaves it empty; an entry has no ID to be addressed by (#193).
	outboxRef string
	selection bool
	// service marks a service message's menu, which offers only what a
	// service message allows (#344).
	service bool
}

// NewContextMenu builds the chat message context menu. mediaKind is the kind of
// the selected message's media and hasMedia reports whether the message carries
// any media (when false, mediaKind is ignored and no media actions are shown).
// hasText reports whether the message has copyable text (drives the Copy entry).
// openTargets are the message's openable items (media plus links); they drive the
// single unified "Open" entry.
// senderID is the message's author, and drives the Profile entry; 0 leaves it out.
func NewContextMenu(msgID int, isOut bool, senderID int64, replyToMsgID int, mediaKind domain.MediaKind, hasMedia bool, hasText bool, openTargets []OpenTarget, km keys.KeyMap) *ContextMenu {
	cm := &ContextMenu{
		msgID:        msgID,
		isOut:        isOut,
		senderID:     senderID,
		replyToMsgID: replyToMsgID,
		mediaKind:    mediaKind,
		hasMedia:     hasMedia,
		hasText:      hasText,
		openTargets:  openTargets,
		keyMap:       km,
		list:         NewListView(true),
	}
	cm.setItems(cm.mainMenu())
	return cm
}

// NewServiceContextMenu builds the menu of a service message: a call, a pin,
// someone joining. It is recorded rather than written, so it can be copied and
// deleted but never replied to, reacted to, forwarded or edited; senderID
// drives the Profile entry as in the message menu (#344).
func NewServiceContextMenu(msgID int, senderID int64, km keys.KeyMap) *ContextMenu {
	cm := &ContextMenu{
		msgID:    msgID,
		senderID: senderID,
		hasText:  true,
		service:  true,
		keyMap:   km,
		list:     NewListView(true),
	}
	cm.setItems(cm.mainMenu())
	return cm
}

// mainMenu is the menu's first level, the one Esc returns to from the delete
// choice.
func (cm *ContextMenu) mainMenu() []menuItem {
	if cm.service {
		items := []menuItem{{label: "Copy text", action: keys.ActionCopyMessage}}
		if cm.senderID != 0 {
			items = append(items, menuItem{label: "Profile", action: keys.ActionShowProfile})
		}
		return append(items, menuItem{label: "Delete", action: keys.ActionDelete})
	}
	return mainItems(cm.isOut, cm.senderID != 0, cm.replyToMsgID != 0, cm.mediaKind, cm.hasMedia, cm.hasText, cm.openTargets)
}

// NewOutboxContextMenu builds the menu for a queued send. Two items, because an
// entry is not a message: nothing else in the message menu applies to it.
//
// Discard lives here rather than on a key of its own for the same reason
// deleting a message does — destructive actions stay behind the menu (#193).
func NewOutboxContextMenu(ref string, failed bool, km keys.KeyMap) *ContextMenu {
	cm := &ContextMenu{
		outboxRef: ref,
		keyMap:    km,
		list:      NewListView(true),
	}
	var items []menuItem
	// Retrying something already on its way would only reset its backoff.
	if failed {
		items = append(items, menuItem{label: "Retry send", action: keys.ActionConfirm})
	}
	items = append(items, menuItem{label: "Discard", action: keys.ActionDelete})
	cm.setItems(items)
	return cm
}

// NewSelectionContextMenu builds the menu of a Visual mode selection: the
// actions that work on several messages at once.
func NewSelectionContextMenu(withNames bool, km keys.KeyMap) *ContextMenu {
	cm := &ContextMenu{selection: true, keyMap: km, list: NewListView(true)}
	items := []menuItem{{label: "Copy", action: keys.ActionCopyMessage}}
	if withNames {
		items = append(items, menuItem{label: "Copy with names", action: keys.ActionCopyWithNames})
	}
	cm.setItems(items)
	return cm
}

// OutboxRef is the queued send this menu addresses, or "" for a message menu.
func (cm *ContextMenu) OutboxRef() string { return cm.outboxRef }

// setItems swaps the menu items and re-seeds the list: non-navigable rows
// (ActionNone separators) are skipped and the cursor resets to the first
// selectable row.
func (cm *ContextMenu) setItems(items []menuItem) {
	cm.items = items
	cm.list.SetSelectable(func(i int) bool { return items[i].action != keys.ActionNone })
	cm.list.SetCount(len(items))
	cm.list.SetCursor(0)
}

func (cm *ContextMenu) Cursor() int { return cm.list.Cursor() }

func mainItems(isOut bool, hasSender bool, isReply bool, mediaKind domain.MediaKind, hasMedia bool, hasText bool, openTargets []OpenTarget) []menuItem {
	var items []menuItem
	if isReply {
		items = append(items, menuItem{label: "Jump to original", action: keys.ActionJumpToOriginal})
	}
	items = append(items,
		menuItem{label: "Reply", action: keys.ActionReply},
		menuItem{label: "React", action: keys.ActionReact},
		menuItem{label: "Forward", action: keys.ActionForward},
	)
	if hasText {
		items = append(items, menuItem{label: "Copy text", action: keys.ActionCopyMessage})
	}
	if len(openTargets) > 0 {
		items = append(items, menuItem{label: openItemLabel(openTargets), action: keys.ActionOpenInViewer})
	}
	if isOut {
		items = append(items, menuItem{label: "Edit", action: keys.ActionEdit})
	}
	if hasMedia {
		items = append(items, mediaItems(mediaKind)...)
	}
	// Profile goes below the message actions and above Delete: it is about the
	// author rather than the message, and putting it first would move every
	// familiar row down by one.
	if hasSender {
		items = append(items, menuItem{label: "Profile", action: keys.ActionShowProfile})
	}
	items = append(items, menuItem{label: "Delete", action: keys.ActionDelete})
	return items
}

// openItemLabel names the unified Open entry: a single target is spelled out
// (Open photo/video/link); several collapse to a plain "Open" that leads to the
// picker.
func openItemLabel(targets []OpenTarget) string {
	if len(targets) != 1 {
		return "Open"
	}
	switch targets[0].Kind {
	case OpenTargetPhoto:
		return "Open photo"
	case OpenTargetVideo:
		return "Open video"
	case OpenTargetLink:
		return "Open link"
	}
	return "Open"
}

// mediaItems returns the secondary media actions for a message of the given kind:
// external open for photo and video, playback for voice, and download for every
// downloadable kind. The primary in-app open is handled by the unified Open
// entry. Stickers and non-file media (location, etc.) get no media actions.
func mediaItems(kind domain.MediaKind) []menuItem {
	switch kind {
	case domain.MediaPhoto:
		return []menuItem{
			{label: "Open photo externally", action: keys.ActionOpenExternal},
			{label: "save photo (download)", action: keys.ActionDownloadFile},
		}
	case domain.MediaVideo, domain.MediaVideoNote:
		return []menuItem{
			{label: "Open video externally", action: keys.ActionOpenExternal},
			{label: "save video (download)", action: keys.ActionDownloadFile},
		}
	case domain.MediaVoice:
		return []menuItem{
			{label: "Play voice", action: keys.ActionPlayVoice},
			{label: "save voice (download)", action: keys.ActionDownloadFile},
		}
	case domain.MediaAudio:
		return []menuItem{{label: "save audio (download)", action: keys.ActionDownloadFile}}
	case domain.MediaGIF:
		return []menuItem{{label: "save GIF (download)", action: keys.ActionDownloadFile}}
	case domain.MediaFile:
		return []menuItem{{label: "save file (download)", action: keys.ActionDownloadFile}}
	default:
		return nil
	}
}

func deleteSubItems() []menuItem {
	return []menuItem{
		{label: "For everyone", action: keys.ActionDeleteRevoke},
		{label: "For me", action: keys.ActionDeleteMe},
		{label: "─────────", action: keys.ActionNone}, // separator
		{label: "Cancel", action: keys.ActionCancel},
	}
}

func (cm *ContextMenu) activeContext() keys.Context {
	if cm.state == stateDeleteSub {
		return keys.ContextDeleteSubMenu
	}
	return keys.ContextContextMenu
}

func (cm *ContextMenu) moveDown() { cm.list.MoveDown() }
func (cm *ContextMenu) moveUp()   { cm.list.MoveUp() }

func (cm *ContextMenu) Update(msg tea.Msg) (*ContextMenu, tea.Cmd) {
	kp, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return cm, nil
	}

	ctx := cm.activeContext()
	action := cm.keyMap.Resolve(ctx, kp.String())

	switch action {
	case keys.ActionDown:
		cm.moveDown()
		return cm, nil
	case keys.ActionUp:
		cm.moveUp()
		return cm, nil
	case keys.ActionCancel:
		if cm.state == stateDeleteSub {
			cm.state = stateMain
			cm.setItems(cm.mainMenu())
			return cm, nil
		}
		return nil, func() tea.Msg { return CloseContextMenuMsg{} }
	case keys.ActionConfirm:
		return cm.execute()
	}

	// direct item key: find the item whose action matches and execute
	if action != keys.ActionNone {
		for i, item := range cm.items {
			if item.action == action {
				cm.list.SetCursor(i)
				return cm.execute()
			}
		}
	}

	return cm, nil
}

func (cm *ContextMenu) execute() (*ContextMenu, tea.Cmd) {
	action := cm.items[cm.list.Cursor()].action
	if cm.outboxRef != "" {
		return cm.executeOutbox(action)
	}
	if cm.selection {
		withNames := action == keys.ActionCopyWithNames
		return nil, func() tea.Msg { return CopySelectionRequest{WithNames: withNames} }
	}
	switch action {
	case keys.ActionJumpToOriginal:
		replyToMsgID := cm.replyToMsgID
		return nil, func() tea.Msg { return JumpToMsgRequest{MsgID: replyToMsgID} }
	case keys.ActionReply:
		msgID := cm.msgID
		return nil, func() tea.Msg { return ReplyMsgRequest{MsgID: msgID} }
	case keys.ActionEdit:
		msgID := cm.msgID
		return nil, func() tea.Msg { return EditMsgRequest{MsgID: msgID} }
	case keys.ActionReact:
		msgID := cm.msgID
		return nil, func() tea.Msg { return ReactMsgRequest{MsgID: msgID} }
	case keys.ActionForward:
		msgID := cm.msgID
		return nil, func() tea.Msg { return ForwardMsgRequest{MsgID: msgID} }
	case keys.ActionCancel:
		return nil, func() tea.Msg { return CloseContextMenuMsg{} }
	case keys.ActionDelete:
		cm.state = stateDeleteSub
		cm.setItems(deleteSubItems())
		return cm, nil
	case keys.ActionDeleteMe:
		msgID := cm.msgID
		return nil, func() tea.Msg { return DeleteMsgRequest{MsgID: msgID, Revoke: false} }
	case keys.ActionDeleteRevoke:
		msgID := cm.msgID
		return nil, func() tea.Msg { return DeleteMsgRequest{MsgID: msgID, Revoke: true} }
	case keys.ActionOpenInViewer:
		return nil, func() tea.Msg { return OpenInViewerRequest{} }
	case keys.ActionOpenExternal:
		return nil, func() tea.Msg { return OpenExternalRequest{} }
	case keys.ActionDownloadFile:
		return nil, func() tea.Msg { return DownloadFileRequest{} }
	case keys.ActionCopyMessage:
		return nil, func() tea.Msg { return CopyMsgRequest{} }
	case keys.ActionPlayVoice:
		return nil, func() tea.Msg { return PlayVoiceRequest{} }
	case keys.ActionShowProfile:
		senderID := cm.senderID
		return nil, func() tea.Msg { return OpenProfileRequest{UserID: senderID} }
	}
	return cm, nil
}

// executeOutbox resolves a queued send's menu. Separate from the message
// actions because none of them apply: an entry has no ID to address, and
// discarding it asks no "for everyone?" question — it was never sent.
func (cm *ContextMenu) executeOutbox(action keys.Action) (*ContextMenu, tea.Cmd) {
	ref := cm.outboxRef
	switch action {
	case keys.ActionConfirm:
		return nil, func() tea.Msg { return RetryOutboxRequest{Ref: ref} }
	case keys.ActionDelete:
		return nil, func() tea.Msg { return DiscardOutboxRequest{Ref: ref} }
	}
	return nil, func() tea.Msg { return CloseContextMenuMsg{} }
}

func (cm *ContextMenu) View() string {
	b := lipgloss.RoundedBorder()
	ctx := cm.activeContext()

	// Menu item labels carry the hotkey accented in place, matching the
	// status-bar hint style (btop rules via hintLayout). The selected row stays
	// plain so its highlight background keeps full contrast.
	base := theme.NewStyle().Background(OverlayMenuBg()).Foreground(theme.T().TextOnSurface)
	accent := theme.NewStyle().Background(OverlayMenuBg()).Foreground(theme.T().AccentOnSurface)
	rows := make([]string, len(cm.items))
	for i, item := range cm.items {
		if item.action == keys.ActionNone {
			rows[i] = "  " + item.label
			continue
		}
		k := cm.keyMap.KeyFor(ctx, item.action)
		text, spans := hintLayout(k, item.label)
		if i == cm.list.Cursor() {
			rows[i] = "  " + text
		} else {
			rows[i] = "  " + applyAccent(text, spans, base, accent)
		}
	}

	// build bottom nav hint (status-bar style)
	down := cm.keyMap.KeyFor(ctx, keys.ActionDown)
	up := cm.keyMap.KeyFor(ctx, keys.ActionUp)
	confirm := cm.keyMap.KeyFor(ctx, keys.ActionConfirm)
	cancel := cm.keyMap.KeyFor(ctx, keys.ActionCancel)
	hint := OverlayHint([][2]string{
		{down + "/" + up, DescribeShort(ctx, keys.ActionDown)},
		{confirm, DescribeShort(ctx, keys.ActionConfirm)},
		{cancel, DescribeShort(ctx, keys.ActionCancel)},
	}, OverlayMenuBg())

	// compute inner width: max of content width+padding and hint minimum
	innerW := 0
	for _, r := range rows {
		if w := lipgloss.Width(r); w > innerW {
			innerW = w
		}
	}
	innerW++ // right padding
	// RenderBox needs fillW>=2, so innerW must be >= hintW+2 (one border char each side)
	if hintW := lipgloss.Width(" " + hint + " "); hintW+2 > innerW {
		innerW = hintW + 2
	}

	// apply per-row backgrounds (selected vs normal)
	for i := range rows {
		if i == cm.list.Cursor() && cm.items[i].action != keys.ActionNone {
			rows[i] = theme.S().MenuSelected.Width(innerW).Render(rows[i])
		} else {
			rows[i] = theme.S().MenuBg.Width(innerW).Render(rows[i])
		}
	}

	outerW := innerW + 2
	outerH := len(rows) + 2
	box := RenderBox(strings.Join(rows, "\n"), "", "", hint, "", b, nil, outerW, outerH)

	// apply background to border rows (top, bottom) so the entire box shares the bg
	lines := strings.Split(box, "\n")
	for i, l := range lines {
		lines[i] = theme.S().MenuBg.Render(l)
	}
	return strings.Join(lines, "\n")
}
