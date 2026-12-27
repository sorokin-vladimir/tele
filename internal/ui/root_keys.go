package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

// globalAction carries out an action bound in the global context, and reports
// whether action was one. It is asked twice for every key: once for a single
// key bound globally, and again for whatever a pane's matcher finished, since
// a global chord such as g L is completed by the matcher of the pane it was
// typed in and would otherwise be handed to that pane, which ignores it (#297).
func (m RootModel) globalAction(action keys.Action) (tea.Model, tea.Cmd, bool) {
	if m.vimState.Mode == keys.ModeVisual && visualIgnores(action) {
		return m, nil, true
	}
	switch action {
	case keys.ActionFocusChatList:
		next, cmd := m.focusPane(FocusChatList)
		return next, cmd, true
	case keys.ActionFocusChat:
		next, cmd := m.focusPane(FocusChat)
		return next, cmd, true
	case keys.ActionFocusPrev:
		next, cmd := m.focusPrev()
		return next, cmd, true
	case keys.ActionFocusNext:
		next, cmd := m.focusNext()
		return next, cmd, true
	case keys.ActionFocusFolders:
		if m.folderBar != nil && m.folderBar.HasFolders() {
			next, cmd := m.focusPane(FocusFolders)
			return next, cmd, true
		}
		return m, nil, true
	case keys.ActionQuit:
		// The window holding the host takes the others with it, so with any
		// attached it asks whatever confirm_quit says (#208).
		if others := m.otherWindows(); others > 0 {
			question := fmt.Sprintf("Quit tele? %d other windows on this account will close too.", others)
			if others == 1 {
				question = "Quit tele? 1 other window on this account will close too."
			}
			m.confirmQuit = components.NewConfirmModal("Quit", question, m.width, m.height)
			return m, nil, true
		}
		if m.cfg != nil && m.cfg.UI.ConfirmQuit {
			m.confirmQuit = components.NewConfirmModal("Quit", "Quit tele?", m.width, m.height)
			return m, nil, true
		}
		return m, tea.Quit, true
	case keys.ActionDismissToast:
		m.toasts.DismissTop()
		return m, nil, true
	case keys.ActionShowHelp:
		m.help = components.NewHelpModal(m.keyMap, m.width, m.height)
		return m, nil, true
	case keys.ActionShowSettings:
		next, cmd := m.openSettings()
		return next, cmd, true
	case keys.ActionLogOut:
		next, cmd := m.askLogOut()
		return next, cmd, true
	case keys.ActionReloadConfig, keys.ActionReloadThemes:
		next, cmd := m.reloadFromDisk()
		return next, cmd, true
	case keys.ActionChatSearch, keys.ActionSearch:
		next, cmd := m.openSearch()
		return next, cmd, true
	case keys.ActionMessageSearch:
		next, cmd := m.openMessageSearch(false)
		return next, cmd, true
	case keys.ActionMessageSearchAll:
		next, cmd := m.openMessageSearch(true)
		return next, cmd, true
	}
	return m, nil, false
}

func (m RootModel) handleMainKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.statusBar.SetStatus("")
	// A log out confirmation owns all keys while it is open (#297).
	if next, cmd, handled := m.handleLogOutKey(msg); handled {
		return next, cmd
	}
	// The quit confirmation owns all keys while it is open. Its own keys win,
	// even when one of them is also bound to quit: y or enter quits, n, esc or q
	// cancels. A quit binding with a modifier (ctrl+c and ctrl+q by default) is
	// the escape hatch and quits without asking; a plain key never does, so
	// rebinding quit to a bare key cannot defeat the confirmation.
	if m.confirmQuit != nil {
		newModal, res := m.confirmQuit.Update(msg)
		switch res {
		case components.ConfirmYes:
			m.confirmQuit = nil
			return m, tea.Quit
		case components.ConfirmNo:
			m.confirmQuit = nil
			return m, nil
		}
		m.confirmQuit = newModal
		if msg.Mod&(tea.ModCtrl|tea.ModAlt) != 0 &&
			m.keyMap.Resolve(keys.ContextGlobal, keys.NormalizeKey(msg.String())) == keys.ActionQuit {
			m.confirmQuit = nil
			return m, tea.Quit
		}
		return m, nil
	}
	// While the help modal is open it owns all keys.
	if m.help != nil {
		newHelp, open := m.help.Update(msg)
		if !open {
			m.help = nil
			return m, nil
		}
		m.help = newHelp
		return m, nil
	}
	// The settings overlay owns all keys while it is open, like the help modal:
	// both are references you scroll and close.
	if m.settings != nil {
		newSettings, res := m.settings.Update(msg)
		if !res.Open {
			m.settings = nil
			return m, nil
		}
		m.settings = newSettings
		if res.Changed {
			// The overlay wrote to the file and refreshed itself. Making the
			// running app agree is this side's job, and it is the same path a
			// reload takes.
			return m.applySettingChange()
		}
		return m, nil
	}
	// The profile is exclusive too: it closed the menu it was opened from, and
	// nothing draws over it but a toast.
	if m.profile != nil {
		newProfile, cmd := m.profile.Update(msg)
		m.profile = newProfile
		return m, cmd
	}
	if m.reactionPicker != nil {
		newPicker, cmd := m.reactionPicker.Update(msg)
		m.reactionPicker = newPicker
		return m, cmd
	}
	if m.openPicker != nil {
		newPicker, cmd := m.openPicker.Update(msg)
		m.openPicker = newPicker
		return m, cmd
	}
	// While context menu is open, route all keys to it.
	if m.contextMenu != nil {
		newCM, cmd := m.contextMenu.Update(msg)
		m.contextMenu = newCM
		return m, cmd
	}
	if m.chatMenu != nil {
		newCM, cmd := m.chatMenu.Update(msg)
		m.chatMenu = newCM
		return m, cmd
	}

	keyStr := msg.String()
	if m.verbose {
		m.statusBar.SetLastKey(keyStr)
	}

	// While the photo modal is open it owns all keys.
	if m.photoViewer != nil {
		return m.handlePhotoModalKey(keyStr)
	}

	// While the video modal is open it owns all keys.
	if m.videoPlayer != nil {
		return m.handleVideoPlayerKey(keyStr)
	}

	if m.searchModel != nil {
		if keyStr == "ctrl+v" {
			return m, readClipboardCmd()
		}
		newSearch, cmd := m.searchModel.Update(msg)
		m.searchModel = newSearch
		return m, cmd
	}

	// While the message search window is open it owns all keys (#349).
	if m.messageSearch != nil {
		_, cmd := m.messageSearch.Update(msg)
		return m, cmd
	}

	// While the file picker is open it owns all keys.
	if m.filePicker != nil {
		if keyStr == "ctrl+v" {
			return m, readClipboardCmd()
		}
		newPicker, cmd := m.filePicker.Update(msg)
		m.filePicker = newPicker
		return m, cmd
	}

	// In insert mode, bypass global bindings and pass key directly to chat/composer
	if m.focus == FocusChat && m.vimState.Mode == keys.ModeInsert {
		// While the mention popup is open it owns navigation/selection keys.
		// ctrl+j/ctrl+k move the cursor without leaving insert mode, where plain
		// j/k must stay literal text.
		if m.mentionPopup != nil {
			switch keys.NormalizeKey(keyStr) {
			case "up", "down", "ctrl+j", "ctrl+k", "enter", "tab", "esc":
				newPopup, cmd := m.mentionPopup.Update(msg)
				m.mentionPopup = newPopup
				return m, cmd
			}
		}
		// Normalize so the toggle fires on the same physical key under non-Latin
		// layouts (e.g. Russian ЙЦУКЕН), like the other bindings.
		if keys.NormalizeKey(keyStr) == "ctrl+t" && len(m.pendingAttachments) > 0 {
			return m.toggleSendAs()
		}
		if keyStr == "esc" {
			// esc only leaves insert mode; a staged attachment is kept (drop it
			// explicitly with the cancel key in normal mode).
			m.vimState.Mode = keys.ModeNormal
			m.statusBar.SetMode(keys.ModeNormal)
			newPane, cmd := m.chat.Update(keys.ActionMsg{Action: keys.ActionNormal})
			m.chat = newPane.(*screens.ChatModel)
			return m, cmd
		}
		if m.keyMap.Resolve(keys.ContextComposer, keys.NormalizeKey(keyStr)) == keys.ActionPasteImage {
			// In the composer, a clipboard image is staged as a photo; anything
			// else falls back to the text paste (#163). Resolved through the keymap
			// so a rebound paste key still works.
			return m, readClipboardForComposerCmd(m.tmpDir)
		}
		newPane, cmd := m.chat.Update(msg)
		m.chat = newPane.(*screens.ChatModel)
		mentionCmd := m.syncMentionPopup()
		return m, tea.Batch(cmd, mentionCmd, m.markReadCmd())
	}

	if m.vimState.Mode == keys.ModeVisual && m.isModifiedQuit(msg) {
		m.matcher.Reset()
		m.endVisual()
		return m, nil
	}

	// Global bindings take priority, unless the focused context explicitly binds
	// the key — a context-specific override (e.g. chatlist "confirm: l") must win
	// over a conflicting global binding (issue #132).
	// A key finishing a chord is the chord's, not a global binding of its own:
	// after g, / is g / and not /. The context resolves global chords too.
	if !m.matcher.Pending() && !m.matcher.ContextOwns(m.focusedContext(), keyStr) {
		if next, cmd, ok := m.globalAction(m.keyMap.Resolve(keys.ContextGlobal, keyStr)); ok {
			return next, cmd
		}
	}

	if m.focus == FocusFolders {
		action, res := m.matcher.Resolve(keys.ContextFolders, keyStr)
		if res == keys.MatchPending {
			return m, nil
		}
		if next, cmd, ok := m.globalAction(action); ok {
			return next, cmd
		}
		if action != keys.ActionNone {
			newPane, cmd := m.folderBar.Update(keys.ActionMsg{Action: action})
			m.folderBar = newPane.(*screens.FoldersModel)
			return m, cmd
		}
		return m, nil
	}

	if m.focus == FocusChatList && m.forum != nil {
		// A forum's topic list fills the pane: the same keys move through it,
		// Enter opens a topic and Esc goes back to the chat list (#275).
		action, res := m.matcher.Resolve(keys.ContextChatList, keyStr)
		if res == keys.MatchPending {
			return m, nil
		}
		if next, cmd, ok := m.globalAction(action); ok {
			return next, cmd
		}
		if action == keys.ActionOpenContextMenu {
			return m.openTopicMenu()
		}
		if action != keys.ActionNone && action != keys.ActionShowProfile {
			return m.updateChatListPane(action)
		}
		return m, nil
	}

	if m.focus == FocusChatList {
		action, res := m.matcher.Resolve(keys.ContextChatList, keyStr)
		if res == keys.MatchPending {
			return m, nil
		}
		if next, cmd, ok := m.globalAction(action); ok {
			return next, cmd
		}
		if action == keys.ActionShowProfile {
			return m.openProfile(m.profileTargetUserID())
		}
		if action == keys.ActionOpenContextMenu {
			return m.openChatMenu()
		}
		if action != keys.ActionNone {
			return m.updateChatListPane(action)
		}
		return m, nil
	}

	// Chat pane: resolve through the matcher (supports chords).
	action, res := m.matcher.Resolve(keys.ContextChat, keyStr)
	if res == keys.MatchPending {
		return m, nil
	}
	if next, cmd, ok := m.globalAction(action); ok {
		return next, cmd
	}
	if m.chat != nil {
		if next, cmd, handled := m.visualAction(action); handled {
			return next, cmd
		}
	}
	// Mode is a consequence of the resolved action.
	switch action {
	case keys.ActionInsert:
		m.vimState.Mode = keys.ModeInsert
	case keys.ActionNormal:
		m.vimState.Mode = keys.ModeNormal
	}
	m.statusBar.SetMode(m.vimState.Mode)

	// Esc in normal mode: close active chat and return to chatlist.
	if action == keys.ActionNormal && m.focus == FocusChat {
		// Persist the draft of the chat being closed before tearing it down (#62).
		draftFlush := m.flushCurrentDraftCmd()
		m.chat.ClearPendingAction()
		m.chat.Close()
		m.chat.SetMessages(nil)
		m.chatMsgs = nil
		m.currentChatID, m.currentTopicID = 0, 0
		if m.owner != nil {
			// The owner cannot see the screen: leaving a chat has to be reported
			// as explicitly as entering one, or it stays silenced (#192).
			m.owner.SetFocus(domain.HistoryKey{})
		}
		m.chatList.SetActiveByID(0)
		if m.forum != nil {
			m.forum.SetActive(0)
		}
		if m.owner != nil && m.chatSub != 0 {
			m.owner.Unsubscribe(m.chatSub)
			m.chatSub = 0
		}
		result, cmd := m.focusPane(FocusChatList)
		return result, tea.Batch(draftFlush, cmd)
	}

	// ActionOpenInViewer (o) opens the message's content. A message can hold
	// several openable targets (media plus links): one opens directly, several
	// present a picker. Media opens in the in-app modal (external-player fallback
	// when Kitty+ffmpeg are unavailable); links open in the default browser.
	if action == keys.ActionOpenInViewer && m.focus == FocusChat {
		return m.handleOpen()
	}

	// ActionOpenExternal (O) opens media in the OS default app: photos in the
	// image viewer, videos in the external player.
	if action == keys.ActionOpenExternal && m.focus == FocusChat {
		if photoID := m.chat.SelectedMessagePhotoID(); photoID != 0 {
			return m.openPhotoExternal(photoID)
		}
		if _, ok := m.chat.SelectedMessageVideo(); ok {
			return m.startDocumentOpen(m.chat.SelectedMessageID(), m.selectedDownloadLabel())
		}
		return m, nil
	}

	if action == keys.ActionDownloadFile && m.focus == FocusChat {
		return m.handleDownloadSelected()
	}

	// ActionCopyMessage (y) copies the focused message's text to the clipboard.
	// Media-only messages (no caption) carry no text and are a no-op.
	if action == keys.ActionCopyMessage && m.focus == FocusChat {
		if text, ok := m.chat.SelectedMessageText(); ok {
			return m, copyToClipboardCmd(text)
		}
		return m, nil
	}

	if action == keys.ActionPlayVoice && m.focus == FocusChat {
		return m.handlePlayVoice()
	}

	if action == keys.ActionOpenContextMenu && m.focus == FocusChat {
		if m.chat != nil {
			// A queued send gets its own short menu: none of the message
			// actions apply to something that was never sent (#193).
			if entry, ok := m.chat.SelectedOutboxEntry(); ok {
				failed := entry.State == domain.OutboxFailed
				m.contextMenu = components.NewOutboxContextMenu(entry.Ref, failed, m.keyMap)
				return m, nil
			}
			msgID := m.chat.SelectedMessageID()
			isOut := m.chat.SelectedMessageIsOut()
			if msgID != 0 && m.chat.SelectedMessageIsService() {
				m.contextMenu = components.NewServiceContextMenu(msgID, m.chat.SelectedMessageSenderID(), m.keyMap)
				return m, nil
			}
			if msgID != 0 {
				replyToMsgID := m.chat.SelectedMessageReplyToMsgID()
				mediaKind, hasMedia := m.chat.SelectedMessageMediaKind()
				_, hasText := m.chat.SelectedMessageText()
				openTargets := m.chat.SelectedMessageOpenTargets()
				senderID := m.chat.SelectedMessageSenderID()
				m.contextMenu = components.NewContextMenu(msgID, isOut, senderID, replyToMsgID, mediaKind, hasMedia, hasText, openTargets, m.keyMap)
			}
		}
		return m, nil
	}

	// The author of the selected message, falling back to the person on the
	// other side of a private chat when the selection names nobody else.
	if action == keys.ActionShowProfile && m.focus == FocusChat {
		return m.openProfile(m.profileTargetUserID())
	}

	if action == keys.ActionAttach && m.focus == FocusChat {
		return m.openFilePicker()
	}

	if action == keys.ActionCancelUpload && m.focus == FocusChat {
		return m.handleCancelUpload()
	}

	// A service message is recorded, not written: nothing replies to it,
	// edits, reacts to or forwards it (#344).
	if m.focus == FocusChat && m.chat != nil && m.chat.SelectedMessageIsService() {
		switch action {
		case keys.ActionReply, keys.ActionEdit, keys.ActionReact, keys.ActionForward:
			return m, nil
		}
	}

	if action == keys.ActionReply && m.focus == FocusChat {
		if m.chat != nil {
			return m, m.activateReply(m.chat.SelectedMessageID())
		}
		return m, nil
	}

	if action == keys.ActionEdit && m.focus == FocusChat {
		if m.chat != nil && m.chat.SelectedMessageIsOut() {
			return m, m.activateEdit(m.chat.SelectedMessageID())
		}
		return m, nil
	}

	if action == keys.ActionReact && m.focus == FocusChat {
		if m.chat != nil {
			return m.openReactionPicker(m.chat.SelectedMessageID()), nil
		}
		return m, nil
	}

	if action == keys.ActionForward && m.focus == FocusChat {
		if m.chat != nil {
			return m.openForwardPicker(m.chat.SelectedMessageID())
		}
		return m, nil
	}

	if action == keys.ActionConfirm && m.focus == FocusChat {
		// enter was already bound in the chat pane with no handler behind it
		// (internal/ui/keys/keys.go): an inert binding whose meaning — activate
		// the selected item — is exactly retrying a failed send. Reply keeps a
		// clean r, with no shift-variant beside it (#193).
		if m.chat != nil && m.owner != nil {
			if entry, ok := m.chat.SelectedOutboxEntry(); ok && entry.State == domain.OutboxFailed {
				owner, ref := m.owner, entry.Ref
				return m, func() tea.Msg {
					if err := owner.RetryOutbox(ref); err != nil {
						return errStatus("retry", err)
					}
					return nil
				}
			}
		}
		return m, nil
	}

	if action != keys.ActionNone {
		before := m.chat.SelectedMessageID()
		newPane, cmd := m.chat.Update(keys.ActionMsg{Action: action})
		m.chat = newPane.(*screens.ChatModel)
		var gifCmd tea.Cmd
		if m.chat.SelectedMessageID() != before {
			m, gifCmd = m.reconcileGifAnim()
		}
		m.showOutboxReason()
		// Scrolling down to the newest message clears what was counted below.
		m.showNewCount()
		return m, tea.Batch(cmd, m.markReadCmd(), gifCmd)
	}

	return m, nil
}

// updateChatListPane sends an action to the list currently shown in the middle pane.
func (m RootModel) updateChatListPane(action keys.Action) (tea.Model, tea.Cmd) {
	if m.forum != nil {
		newPane, cmd := m.forum.Update(keys.ActionMsg{Action: action})
		m.forum = newPane.(*screens.TopicListModel)
		m.syncTopicListWindow()
		return m, cmd
	}
	newPane, cmd := m.chatList.Update(keys.ActionMsg{Action: action})
	m.chatList = newPane.(*screens.ChatListModel)
	// The cursor may have moved toward an edge of the window the client
	// holds; ask for the next one before it gets there.
	m.syncChatListWindow()
	return m, cmd
}
