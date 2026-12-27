# Keybindings

## Global

| Key                       | Action          |
| ------------------------- | --------------- |
| `0`                       | Focus folders   |
| `1` / `h` / `←`           | Focus chat list |
| `2` / `l` / `→`           | Focus chat      |
| `q` / `Ctrl+Q` / `Ctrl+C` | Quit            |
| `?`                       | Keyboard shortcuts |
| `,`                       | Settings        |
| `/`                       | Search chats (in the chat pane, `/` searches its messages) |
| `g /`                     | Search the messages of every chat |
| `g L`                     | Log out         |

`g L` asks first, naming what goes with the account: the session, the local history, cached media and avatars, and any messages still waiting to be sent.

On the login screen only `Ctrl+Q` and `Ctrl+C` quit, at every step, including while tele is still connecting.
A bare `q` is typed into the field.
A quit you rebind works there only if it uses `ctrl` or `alt`.

**Folder pane**

| Key                 | Action                      |
| ------------------- | --------------------------- |
| `j` / `↓`           | Move to the next folder     |
| `k` / `↑`           | Move to the previous folder |
| `G`                 | Open the last folder        |
| `g g`               | Open All Chats              |
| `Enter`             | Open the selected folder    |

`G` and `g g` keep focus in the folder pane.
Clicking a folder opens it and focuses the chat list, just like `Enter`.
Clicking below the folders only focuses the pane.

## Chat list

| Key                 | Action                     |
| ------------------- | -------------------------- |
| `j` / `↓`           | Next chat                  |
| `k` / `↑`           | Previous chat              |
| `G`                 | Last chat                  |
| `Ctrl+D` / `Ctrl+U` | Scroll half-page down / up |
| `Enter`             | Open chat, or a forum's topic list |
| `/`                 | Search chats               |
| `P`                 | Profile of the person (private chats only) |

## Forum topics

A forum's topics fill the chat list pane while it is open.
The chat list keys move through them.

| Key       | Action                                   |
| --------- | ---------------------------------------- |
| `Enter`   | Open topic                               |
| `Space`   | Topic menu: mark as read, mute / unmute  |
| `Esc`     | Back to the chat list                    |

## Chat (normal mode)

| Key       | Action                         |
| --------- | ------------------------------ |
| `j`       | Select next (newer) message    |
| `k`       | Select previous (older) message|
| `Ctrl+J` / `↓` | Scroll down               |
| `Ctrl+K` / `↑` | Scroll up                 |
| `gg`      | Scroll to top                  |
| `G`       | Scroll to bottom; far back after a jump, back to the newest messages |
| `/`       | Search this chat's messages, or this topic's in a forum |
| `i` / `a` | Compose message (insert mode)  |
| `r`       | Reply to message               |
| `t`       | React to message               |
| `e`       | Edit own message               |
| `d`       | Delete own message             |
| `f`       | Forward message to another chat|
| `u`       | Attach a file to send          |
| `x`       | Cancel staged upload / clear reply or edit |
| `s`       | Download the selected file     |
| `y`       | Copy the selected message's text |
| `V`       | Visual mode: select a range of messages (see below) |
| `m`       | Visual mode: select messages one by one (see below) |
| `g`       | Jump to original (for replies), however old |
| `o`       | Open / view media: photo in the OS viewer, video inline (Kitty + ffmpeg) or in the system player |
| `O`       | Open the selected video in the external player |
| `p`       | Play voice message (in-app)    |
| `P`       | Profile of the selected message's author, or of the person in a private chat |
| `Space`   | Context menu                   |
| `Enter`   | Retry a failed send (when one is selected) |

A message that could not be sent stays in the chat, marked `✕` in its bottom border; selecting it names the reason in the status bar.
`Enter` queues it again, and `Space` opens a short menu offering Retry and Discard.
`x` is unaffected: it still clears a staged reply, edit or upload, never a queued send.

`V` starts Visual mode with a range from the focused message, and the status bar shows `VISUAL`.
`j` and `k`, `G` and `g g`, `ctrl+d` and `ctrl+u` stretch the range, and at the top of what is loaded older messages load and the range keeps going.
`m` starts Visual mode with only the focused message selected.
In Visual mode `m` adds or removes the focused message.
On a range being stretched, `m` fixes the range into the selection, the focused message included, and `j` and `k` then only move the cursor.
`V` in Visual mode fixes the range being stretched, or starts a new one that adds to the selection.
An album counts as one message.

`y` copies the text of a range to the clipboard as Telegram sent it, oldest first, with a blank line between messages.
Messages without text, such as a photo with no caption, are skipped.
`Y` copies the range with the time and name of every message, the way `tele show` prints it, with your own name on your messages.
A reply line is kept only when the message replied to is loaded in the chat.
A selection with gaps is copied with names by `y` and `Y` alike, so that the gaps show.
`Space` opens a menu with the copies the selection offers.

`Esc`, `Ctrl+C` or `Ctrl+Q` leaves Visual mode and clears the selection, and other keys do nothing.
A quit you rebind leaves it only if it uses `ctrl` or `alt`.
Switching chats or moving focus out of the chat pane leaves Visual mode too.
A message deleted while you select, in the selection or outside it, leaves the rest where it was.

`g` on a reply opens its original however far back it is, highlighted.
From there, moving up or down loads more history, until it meets the newest messages.
Whenever you are scrolled up, far back or not, messages from others that arrive below the screen are counted at the bottom, as `↓ 3 new · G`, and stay unread until you reach them; `G` takes you there.
When the original was deleted, the chat opens where it was and the status bar says "This message is gone".

## Message search

`/` in the chat pane opens a window that asks Telegram which messages hold a text, in the open chat (in a forum, the open topic).
`g /` opens it on every chat of the main list.
The answer covers the whole history, not only what tele has stored.

| Key            | Action                                                        |
| -------------- | ------------------------------------------------------------- |
| typing         | Edit the query                                                |
| `Enter`        | Search for the query; once it is searched, open the selected result |
| `↓` / `Ctrl+J` | Next result                                                   |
| `↑` / `Ctrl+K` | Previous result                                               |
| `Tab`          | Switch between the open chat and every chat                   |
| `Esc`          | Close                                                         |

The query goes to Telegram on `Enter`, not as you type: each search counts against Telegram's rate limit.
`Tab` with a query already searched searches it in the other scope at once.
More results load as you get near the end of the list.
`Enter` on a result opens its chat (in a forum, its topic) at the message, highlighted.

The window remembers its query, results and selection: for a chat until you open another chat, for every chat until you quit.
Opened again, the query is selected: typing replaces it, `Backspace` clears it, `→` or `End` keeps it to edit, and `Enter` opens the selected result.

## Compose (insert mode)

| Key      | Action                                            |
| -------- | ------------------------------------------------- |
| `Enter`  | Send message                                      |
| `Ctrl+T` | Toggle send-as type for a staged attachment       |
| `Esc`    | Unfocus the composer (keeps reply / edit / attachment) |

## Chat menu (on a chat-list row, `Space`)

| Key     | Action                  |
| ------- | ----------------------- |
| `r`     | Mark read               |
| `u`     | Mark unread             |
| `m`     | Mute / unmute           |
| `f`     | Add to folder           |
| `a`     | Archive / unarchive     |
| `P`     | Profile (private chats only) |
| `Esc`   | Close menu              |

## Profile overlay (`P`, or `Profile` in either context menu)

| Key     | Action                                      |
| ------- | ------------------------------------------- |
| `j`/`k` | Move between actions                        |
| `o`     | Open the chat with this person               |
| `m`     | Mute / unmute (only when a chat exists)     |
| `y`     | Copy the username                            |
| `Esc`   | Close                                       |

The overlay opens on whatever is known at once and fills in the rest when Telegram answers.
Mute is absent for someone you have never messaged: there is no chat to mute, and a guessed state would be worse than none.

## Customizing keybindings

Override default keys in the `keybindings:` section of `~/.config/tele/config.yml`.
The generated config already lists **every action with its current default keys**, commented out: uncomment a line and change the key(s).
Bindings are grouped by **context**, then by **action**:

```yaml
keybindings:
  chat:
    reply: "R" # a single key
    go_top: ["g g", "gg"] # several keys for one action
  chatlist:
    confirm: "l"
```

- **Replace semantics:** the keys you list become the _only_ keys for that action in that context.
  Actions you don't mention keep their defaults.
- **Chords:** a multi-key sequence is written as space-separated key tokens: `"g g"` means press `g` then `g`.
  Tokens use the terminal key names (`ctrl+d`, `enter`, `esc`, `space`, `up`, ...).
- **Conflicts** (an unknown action/context, an empty key, a key reused for two actions, or a single key that shadows a chord) are logged as warnings on startup and skipped or applied last-wins; a bad section never crashes the app.

**Contexts:** `global`, `folders`, `chatlist`, `chat`, `composer`, `search`, `context_menu`, `delete_submenu`, `chat_menu`, `folder_submenu`, `filepicker`.

## Configurable actions

These are the action names usable as YAML keys in the `keybindings:` section (grouped by `context`).

### Focus & app - context `global`

| Action          | Description                |
| --------------- | -------------------------- |
| `focus_folders` | Focus the folders sidebar  |
| `focus_chatlist`| Focus the chat list        |
| `focus_chat`    | Focus the chat pane        |
| `focus_prev`    | Focus the previous pane    |
| `focus_next`    | Focus the next pane        |
| `quit`          | Quit the app               |
| `log_out`       | Log out of this account    |
| `chat_search`   | Find a chat by name        |
| `message_search_all` | Search the messages of every chat |

> `chat_search` used to be called `search`, and a config that binds `search` keeps working.

> With `ui.confirm_quit` on, every quit binding asks first: `y` or `enter` quits, `n`, `esc` or `q` cancels, and a modifier quit binding (`ctrl+c`, `ctrl+q`) pressed again quits without asking.

### Navigation & scrolling - contexts `folders`, `chatlist`, `chat`, `context_menu`, `delete_submenu`, `search`

| Action             | Description                          |
| ------------------ | ------------------------------------ |
| `up`               | Move selection up / scroll up        |
| `down`             | Move selection down / scroll down    |
| `go_top`           | Jump to the top (first / oldest)     |
| `go_bottom`        | Jump to the bottom (last / newest)   |
| `scroll_half_down` | Scroll half a page down              |
| `scroll_half_up`   | Scroll half a page up                |
| `cursor_down`      | Move the active-message cursor to the next (newer) bubble |
| `cursor_up`        | Move the active-message cursor to the previous (older) bubble |
| `confirm`          | Confirm / open the selected item     |

### Chat & messages - context `chat`

| Action              | Description                              |
| ------------------- | ---------------------------------------- |
| `insert`            | Enter insert mode (focus the composer)   |
| `normal`            | Leave insert mode / close the chat       |
| `message_search`    | Search the open chat's messages          |
| `open_context_menu` | Open the message context menu            |
| `open_in_viewer`    | Open / view the selected media: photo in the OS viewer, video inline or in the system player |
| `open_external`     | Open the selected video in the external player |
| `play_voice`        | Play the selected voice message in-app    |
| `reply`             | Reply to the selected message            |
| `react`             | React to the selected message            |
| `edit`              | Edit the selected (own) message          |
| `forward`           | Forward the selected message to another chat |
| `attach`            | Stage a file from disk to send           |
| `cancel_upload`     | Cancel a staged upload / clear an active reply or edit |
| `download_file`     | Download the selected file to the Downloads folder |
| `visual_select`     | Start Visual mode with a range, or in it fix the range or start another |
| `visual_mark`       | Start Visual mode with the focused message, or in it add or remove the focused message |
| `copy_with_names`   | In Visual mode, copy the selection with times and names |
| `show_profile`      | Show the profile of the message's author, or of the person in a private chat |

### Context menu - contexts `context_menu`, `delete_submenu`

| Action             | Description                           |
| ------------------ | ------------------------------------- |
| `cancel`           | Dismiss the current menu or picker; in `chatlist`, leave a forum's topic list |
| `react`            | React to the selected message         |
| `play_voice`       | Play the selected voice message       |
| `edit`             | Edit the selected message             |
| `delete`           | Delete the selected message           |
| `delete_revoke`    | Delete for everyone                   |
| `delete_me`        | Delete only for me                    |
| `jump_to_original` | Jump to the original (replied-to) message |
| `show_profile`     | Show the message author's profile     |

### Search windows - context `search`

| Action         | Description                                          |
| -------------- | ---------------------------------------------------- |
| `confirm`      | Search, or open the selected result                  |
| `cancel`       | Close the window                                     |
| `toggle_scope` | Switch a message search between the open chat and every chat |

### Composer - context `composer`

| Action           | Description                                  |
| ---------------- | -------------------------------------------- |
| `confirm`        | Send the message                             |
| `normal`         | Unfocus the composer (keeps reply/edit/attachment) |
| `toggle_send_as` | Toggle the send-as type for a staged attachment |

### Chat-list menu - contexts `chat_menu`, `folder_submenu`

| Action          | Description                          |
| --------------- | ------------------------------------ |
| `mark_read`     | Mark the selected chat as read       |
| `mark_unread`   | Mark the selected chat as unread     |
| `mute`          | Mute the selected chat               |
| `unmute`        | Unmute the selected chat             |
| `add_to_folder` | Add the chat to a folder             |
| `archive`       | Archive the selected chat            |
| `unarchive`     | Unarchive the selected chat          |
| `show_profile`  | Show the profile of a private chat's person |

### Profile overlay - context `profile`

| Action          | Description                            |
| --------------- | -------------------------------------- |
| `open_chat`     | Open the chat with this person         |
| `mute`          | Mute or unmute the chat with them      |
| `copy_username` | Copy the username to the clipboard     |
| `cancel`        | Close the overlay                      |

### File picker - context `filepicker`

| Action    | Description                       |
| --------- | --------------------------------- |
| `up`      | Move selection up                 |
| `down`    | Move selection down               |
| `confirm` | Pick the highlighted file         |
| `cancel`  | Dismiss the file picker           |

> Key tokens use the terminal names: letters/digits as-is (`r`, `G`, `2`), modifiers like `ctrl+d`, and named keys `enter`, `esc`, `space`, `up`, `down`, `left`, `right`.

> **Keyboard layout:** letter bindings also fire on the **same physical key** under a Russian (ЙЦУКЕН) layout: `r`/Reply works whether the key types `r` or `к`.
> Bindings are still written with Latin keys; no duplication needed.
> (Only the Russian layout is mapped today.)
