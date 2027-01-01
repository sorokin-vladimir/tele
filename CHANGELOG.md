# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

A human title for a release is written as an em-dash suffix on its heading,
e.g. `## [1.2.0] - 2026-06-11 - Archived folders & image layout fixes`.
Older releases are at <https://github.com/sorokin-vladimir/tele/releases>.

## [Unreleased]

### Fixed

- A new chat shows in the chat list as soon as its first message arrives,
  instead of after the next restart: someone writing to you for the first
  time, a chat you started on another device, a group you were added to, or a
  deleted chat someone writes to again. Its first message notifies only if
  Telegram has not archived or muted the chat. A channel you join is still
  shown only after a restart (#379, #433).
- A channel or group read on another device while tele was offline, for
  example while the computer slept, shows as read once tele is back online,
  instead of staying unread until the service restarted (#449).

## [2.1.10] - 2026-12-19

### Added

- Calls show in the chat as a bubble on the caller's side, such as
  `📞 Missed call` or `📹 Outgoing video call, 0:42`. Pins, people joining,
  leaving, added or removed, a new group name or photo, and other service
  messages show as a line in the middle of the chat. They can be copied and
  deleted, but not replied to, reacted to, forwarded or edited (#344, #427).
- `tele show --json` prints a service message with a `service` object: its
  kind, the words the chat shows for it, and how a call went. Media tele
  cannot show keeps kind `other` and adds `noun`, such as `poll`. `tele show`
  prints a service message without a sender column, since its text names who
  did it (#344, #427).

### Changed

- The first time each chat is opened after this update, its history is
  fetched from Telegram again, so the calls, pins and other service messages
  already in it show up. The chat list and read state are kept (#344).

### Fixed

- A chat whose last message is a call, a pin or another service message keeps
  its place in the chat list by that message's date, and the chats after it in
  the list are loaded too (#426).
- A message tele cannot draw, such as a poll, a game or a story, names what
  it is and says to open it in another client, instead of a nameless
  "📦 media" (#344).
- A message with a link preview no longer shows a "📦 media" line above its
  text (#344).

## [2.1.9] - 2026-12-18

### Fixed

- Titles and snippets with VS16 emoji, such as `⚙️`, are cut and padded by
  the same width rule, so their right borders stay aligned (#374).
- Long quotes, forward names and file names with keycap emoji, such as `2️⃣`,
  no longer push the right border out (#374).
- A message search match on part of an emoji highlights the whole emoji (#374).

## [2.1.8] - 2026-12-13

### Added

- Visual mode in a chat, to copy several messages: `V` selects a range from
  the focused message and `m` marks messages one by one. `y` copies their
  text, oldest first, and `Y` copies them with times and names the way
  `tele show` prints them. `Space` opens a menu with the same copies, and
  `Esc`, `Ctrl+C` or `Ctrl+Q` leaves (#361).

### Fixed

- Chat and folder titles with keycap emoji stay within their row width, leaving room for badges (#333).

## [2.1.7] - 2026-12-11

### Added

- On Linux, `tele` says once at start when the package manager still has a
  repository line from before the packages were signed, names the file, and
  links `docs/signed-packages.md` for what to put in its place (#342).

### Security

- The install script, piped from `curl` to `sh`, always downloads its helper
  library instead of running an `install-lib.sh` it finds in the current
  directory (#342).
- The README sets up the apt, dnf and zypper repositories with signature
  checks, and installs the Alpine package as a signed file. Lines added by
  the README before stop working in a later release (#342).
- Official builds are made with Go 1.26.12 and `golang.org/x/net` 0.65.0,
  which fix GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http`.

### Fixed

- The README's openSUSE instructions put the repository file where zypper
  reads it, `/etc/zypp/repos.d` (#342).

## [2.1.6] - 2026-12-02

### Security

- The install script checks the binary against the release's `checksums.txt`
  and refuses to install it on a mismatch, and checks `checksums.txt` against
  its signature when `cosign` is installed (#342).
- The `.rpm` and `.apk` packages are signed: the `.rpm` with the GPG key in
  `keys/tele.asc`, the `.apk` with the RSA key in `keys/tele.rsa.pub` (#342).

## [2.1.5] - 2026-12-02

### Fixed

- Message metadata stays within the bubble width, keeps reaction counts whole, and measures upload and album heights correctly (#334).
- A notice that asks a question, such as the offer to keep `tele` running as a
  service, is answered by `н` and `т` on the Russian layout, as by `y` and
  `n` (#357).
- A chat whose newest message was deleted while it was open, with nothing
  unread, lost its oldest loaded message each time a new one arrived (#387).
- A reaction read on another client clears the unread reaction marker from
  the chat list (#340).

## [2.1.4] - 2026-11-25

### Added

- `cli.list_limit` sets how many rows `tele chats` and `tele topics` print as
  text when no `--limit` is given (20 by default; 0 prints them all). `--all`
  lifts it for one run. When the list is cut short, a note on stderr says so
  (#329).
- Rich messages render their structure instead of collapsing to their plain
  text: paragraphs, headings, subtitles and footers, bulleted and numbered
  lists, block quotes and pull quotes, details, preformatted code, tables with
  bold header cells and bordered grids, dividers, bylines, related-article
  suggestions and channel references. A media block inside a rich message - a
  photo, video, audio, map or embed - shows as a labelled placeholder, since
  its bytes still come through the classic media pipeline, and details always
  render expanded, as a terminal has no collapse control (#308).

### Changed

- tele now runs on gotd v0.166.1, the library it talks to Telegram with.
  Recovering a gap in a busy supergroup, and the updates of a missed
  stretch, are gotd's own work now, so tele no longer carries its own
  workarounds for them (#352).
- A window and a service from before this release speak different versions
  of their protocol, so the newer one restarts the service, as it does after
  any upgrade (#352).
- On macOS, a desktop notification the terminal does not draw itself (one
  from the service, or from a terminal without notifications) is posted by
  tele's own process and shows as coming from Terminal. It used to go
  through `terminal-notifier` or `osascript`.

### Fixed

- A local clock minutes off no longer stops tele: it connects, and new
  messages still notify, because their age, the end of a mute and the life
  of a QR code are measured by Telegram's clock. The status bar no longer
  shows how far the clock is off (#352).
- An app key Telegram refuses outright ends the connection with "app key
  blocked" on the login screen, instead of connecting forever (#352).
- A call the host answered just before it went away, as a service
  restarting or a tele quitting does, could still report a network error:
  the answer and the end of the connection arrived together, and the end
  sometimes won. `tele send` could say it failed after the message was
  sent.
- A window moved while its history was still loading, such as scrolling up
  right after jumping to a message, is filled once that load ends. Before,
  the move was dropped and nothing more loaded until the next scroll.

## [2.1.3] - 2026-11-13

### Added

- `tele search TEXT` asks Telegram which messages hold a text, over the
  whole history: in one chat with `--chat`, one topic of a forum with
  `--topic`, or every chat of the main list. Each message comes with its
  id, chat and topic, as text or as `--json` (#348).
- `tele show --around ID` prints a message with the messages around it, so
  one `tele search` found can be read in its conversation (#348).
- Jump to original (`g`) opens the original of a reply however old it is,
  instead of saying "Not in buffer". Moving up or down from it loads more
  history (#347).
- Scrolled up in a chat, messages from others that arrive below the screen
  are counted at the bottom, as `↓ 3 new · G`, and `G` goes down to them
  (#347).
- Message search in a window: `/` in the chat pane asks Telegram which
  messages of the open chat (or topic) hold a text, `g /` asks every chat,
  and `Tab` switches between the two. Results show who wrote each message,
  when, and where the text is; `Enter` opens the chat at the message. More
  results load as you scroll, and the window remembers its last search
  (#349).

### Changed

- The local history keeps every stretch of a chat it fetched, not only the
  newest, and remembers where each one ends across restarts. What
  `tele show --before` and `tele show --around` fetch is kept as well, so
  asking again needs no network (#347).
- A long scrollback is held while you look at it and trimmed back to the
  newest 500 messages once you leave the chat, instead of staying as deep as
  you once scrolled (#347).
- Commands may only read by default: `cli.account_commands` is now `read`,
  so a script or an AI agent allowed to run `tele` cannot send or mark chats
  read until you set it to `all`. If you use `tele send` or
  `tele show --mark-read`, set `cli.account_commands: all` in the config of
  the `tele` holding the account. A refused command says what the setting is
  and what to set it to.
- A new message toast stays for 8 seconds instead of 5, so it is still there
  to open the chat after a click on the desktop notification brought the
  terminal forward.
- `/` in the chat pane searches the chat's messages; elsewhere it still
  finds a chat. The key action for finding a chat is now `chat_search`, and
  a config that binds `search` keeps working (#349).
- In the chat search, the forward picker, the menus and the file picker the
  cursor walks to the second-to-last row before the list scrolls, instead of
  staying in the middle.

### Fixed

- Reactions such as the red heart, the writing hand, the dove and the
  shrugging man are drawn as emoji, not as text symbols, and picking one
  again takes it back, also on messages stored by an earlier version (#294).

### Security

- Official builds are made with Go 1.26.11 and updated network, image and
  compression libraries, closing known vulnerabilities in the code tele
  calls.

## [2.1.2] - 2026-11-06

### Fixed

- `tele daemon install` over a running service on macOS and Windows waits
  for the old service to stop before it starts the new one. It used to fail
  with `Bootstrap failed: 5` on macOS, or start nothing on Windows, and leave
  the account with no host. `tele daemon uninstall` waits too, so an install
  right after it works (#327).
- Inline GIFs and the video player no longer blink or jump back and forth in
  Ghostty. Each frame replaced the picture on screen, which Ghostty draws as
  nothing until the new frame is decoded, and large frames were encoded
  several at a time and arrived out of order. A frame now loads off screen
  and is shown once it is ready, one frame at a time, and encodes about three
  times faster (#331).

## [2.1.1] - 2026-11-04

### Fixed

- tele connects again after a restart on networks where some of Telegram's
  addresses are unreachable. It used to dial a built-in list of addresses
  instead of the ones Telegram sent at login, and retry them forever (#312).

## [2.1.0] - 2026-11-02

### Added

- `tele chats` prints a chat's `@username` in its own column, between the id
  and the title, so the name a command takes is on screen. It is never cut
  short (#328).
- Logging in starts with a QR code to scan with Telegram on a phone, so a
  login no longer waits on a code that may not arrive. `p` turns to the phone
  number, and Esc goes back to the QR code from any step after it (#330).
- The log records each step of the login: how Telegram sent the code, how it
  would send the next one, and every refusal with Telegram's own error. Never
  the number, the code, the password or the QR code's token (#330).

### Fixed

- A reply quoting one contact in a private chat no longer changes colour from
  one message to the next: a message Telegram sends without its sender now
  counts as sent by the chat's user (#282, #316).

## [2.0.2] - 2026-10-26

### Fixed

- 2.0.1 was tagged but never released: the documentation tests compared paths
  with `\` on Windows and failed the release build. Everything listed under
  2.0.1 ships in this release.

## [2.0.1] - 2026-10-26

### Added

- Commands that act on the account, asking the `tele` that holds it:
  `tele chats` lists the chats, with `--unread`, `--archived`,
  `--folder ID` and `--limit`; `tele topics CHAT` lists a forum's topics, with
  `--limit`; `tele show CHAT`
  prints its newest messages, with `--topic`, `--limit`, `--before` and
  `--mark-read`, fetching what the local history lacks. Each prints JSON
  Lines with `--json`. [docs/cli.md](docs/cli.md) describes them (#181).
- A command names a chat by its id, its `@username` or `me`. A username that is
  not among your chats is asked of Telegram (#181).
- A command waits up to 30 seconds for the account to be ready, and exits 4
  when it is waiting for someone to log in (#181).
- `cli.name_width` (20 by default) is how many columns a command gives a name
  or title before cutting it short: a sender's in `tele show`, a chat's or a
  topic's in `tele chats` and `tele topics` (#181).
- `tele send CHAT [TEXT...]` sends a message, from the words given or from
  stdin, with its markup read as the composer reads it, and waits for it to
  go. It exits 6 when the message will not go and 75 when it is still queued;
  `--ref` keeps a retry from sending it twice, and `--no-wait` returns once it
  is queued (#181).
- `cli.account_commands` (`all`, `read` or `none`) says what commands may do
  with your chats, for a script or an AI agent you let run `tele`. What it
  does not allow exits 7. It is the setting of the `tele` holding the account,
  and `tele daemon status` shows it (#181).
- `tele help agents` prints how an AI agent should use the commands, from the
  binary, so it matches the `tele` installed. A `tele` skill points an agent
  there: a plugin for Claude Code and GitHub Copilot CLI, from this
  repository as their marketplace, and `npx skills add sorokin-vladimir/tele`
  for Codex, Cursor, Gemini CLI and other agents. The README says how for each
  (#323).

### Changed

- `tele` 2.0.1 and 2.0.0 speak different protocols: a 2.0.1 command or window
  restarts a 2.0.0 service on its own, and a 2.0.0 window has to be quit before
  a 2.0.1 one can join the account (#181).

## [2.0.0] - 2026-10-23 — One tele for the account, and a service to keep it

### Upgrading from 1.11

- A second `tele` on the same account no longer exits: it joins the first as
  another window and shares its connection.
- Once you are logged in, `tele` offers once to install itself as a service,
  so the account is held and notifications arrive with no window open. `n`
  keeps things as they were; `tele daemon install` does it later.
- Flags take two dashes, and the version and the theme tools are commands:
  `tele version`, `tele theme check`, `tele theme dump`. `-e` stays.
- 1.11 and 2.0 cannot hold the same account at once: quit 1.11 before
  starting 2.0.

### Added

- `tele daemon` holds the account with no window: it keeps the connection and
  delivers desktop notifications, and windows join it as they would join any
  other `tele`. It never joins another one; one already holding the account is
  named by its version and process id (#208).
- `tele daemon status` says how the `tele` holding the account is doing, a
  window's included: versions, what keeps it running, uptime, joined windows,
  the account, the link to Telegram, the last update and the messages waiting
  to be sent. It exits 3 when nothing answers (#208).
- `tele daemon --service`, for a service manager to run. It waits for a state
  directory another `tele` holds instead of exiting, and takes over when that
  one quits (#208).
- `tele daemon install` keeps `tele` running at every login as a service: a
  LaunchAgent on macOS, a systemd user unit on Linux, a Task Scheduler task on
  Windows. It runs `tele` as the `PATH` finds it, so an upgrade replaces what
  it starts, and refuses a `PATH` that finds another `tele` unless `--path`
  names one. There is one service per config file. `tele daemon uninstall`
  stops and removes it, leaving state and config alone (#182).
- `tele daemon status` warns when the installed service runs a command that is
  gone, or another version than yours (#182).
- Once logged in, a `tele` that holds the account asks once whether to install
  the service: `y` installs it, `n` or Esc leaves it, and the question names
  `tele daemon install` for later. It is not asked where installing could not
  succeed, nor when the service is installed already (#208).
- A window joined to a service waits for it through a restart: the status bar
  says it is reconnecting, Enter keeps the text instead of sending it, and the
  window carries on once the service is back. After thirty seconds, ninety on
  Windows, it gives up and points to `tele daemon status`. A service that was
  uninstalled is not waited for (#210, #182).
- A newer window restarts an older service on the version installed now, and
  an older window is told `tele` was updated. A `tele` that is not a service
  is never restarted from outside (#183).
- A log out, or a banned account, with no window open is told to the desktop
  once, whatever `ui.notifications.desktop` says (#211).
- `tele daemon status --json` prints the same answer as one JSON object, for
  scripts. [docs/cli.md](docs/cli.md) describes it, with the exit codes and
  the rules commands are named by (#213).
- `-c` is short for `--config` (#213).

### Changed

- **Breaking:** flags take two dashes. `-version`, `-config`, `-theme-dump`
  and `-theme-check` no longer work; use `--config`, and the commands below
  for the rest. `-e` stays, and is also `--debug` (#208).
- The version and the theme tools are commands: `tele version`,
  `tele theme check [NAME]` and `tele theme dump [NAME]`. `--version`,
  `--theme-check` and `--theme-dump` still work but are no longer offered.
  A command line `tele` cannot read exits 2 instead of 1 (#213).
- `tele daemon status` counts windows and commands apart, and says when
  Telegram asked `tele` to wait. A command asking `tele` something no longer
  counts as a window: a log out while one runs is still told to the desktop,
  and quitting a window does not count it among the windows it would close
  (#213, #212).
- Every call to Telegram, from every window joined to the same `tele`, comes
  out of one budget, spread out ahead of time instead of each call waiting on
  its own. A flood wait holds only the kind of call that earned it, so a wait
  on loading history no longer holds sending, and is not asked again until
  it is over. Work nobody waits on, such as eager full-size photos, yields to
  what you are doing. A wait something you are waiting on runs into is
  counted down in the status bar. Telegram does not publish its limits, so
  the budget is a guess: if `tele` often has you waiting, please report it
  (#212).
- The interface reaches the account only the way another process would:
  through one link that outlives a log out, with everything it is told -
  messages, notifications, progress, the login - on one stream in the order
  it happened (#309).
- The login is followed by tele itself rather than by the screen, so the
  step being asked, a clock that is off and a connection that failed are
  shown to whatever attaches, whenever it attaches. A login answer meant for
  a step that has already moved on is refused instead of being taken for the
  next one (#309).
- Folders arrive together with the chat list instead of on their own (#309).
- Logging out finishes any request still under way as cancelled, instead of
  letting it fail on whatever the log out closed under it. A request to end
  an account that has already ended no longer touches the next one (#309).
- Everything the interface asks of the account and is told by it crosses a
  local socket, after the two sides check that they speak the same protocol,
  even when they run in the same process: every `tele` starts by looking for
  the one that holds the state directory, and becomes it when there is none
  (#205, #206, #209, #208).
- A second `tele` on the same account no longer exits. It joins the first as
  another window, sharing its connection, and closes when the first one quits.
  The first one asks before quitting while others are joined to it, whatever
  `confirm_quit` says. A window whose `tele` went away says whether it quit or
  the connection broke, and prints what was typed but not sent when you quit
  it (#208, #210).
- The settings that belong to the connection - the app key, the state
  directory, the proxy, the cache sizes, how much history is fetched, desktop
  notifications - can be changed from any window, including one that joined
  another `tele`. The change is sent to the `tele` holding the connection,
  which writes it into its own config file and applies it; a window never
  writes one of these into its own file. `history_limit` is always the one
  the `tele` holding the connection reads (#208, #315).
- One of those read only at start is marked `[host restart]`: it takes hold
  when the `tele` holding the connection starts again, not when the window
  does (#315).
- Reloading the config from a window reloads the `tele` holding the
  connection too, and says in one notice what either found wrong. A warning
  about a setting is said once, by whichever side the setting belongs to
  (#315).
- Two `tele` processes changing settings in one config file at the same
  moment no longer lose one of the changes (#315).
- A window that joined another `tele` logs to `tele-client.log`, with its
  process id on every line (#208).
- A `tele` that cannot be joined - 1.11, an earlier 2.0 beta, or one speaking
  another protocol - is named, with its version or process id, instead of the
  new one waiting on it for ever (#208).
- One client answers a login at a time. An answer typed in another window is
  refused and says so, and a login whose window closed halfway starts again
  from the phone number, so nobody finishes it with a code they never saw
  (#211).
- What is typed to log in is kept out of the log at every level, and a test
  now holds it to that (#211).
- Mentioning someone found in a group's member list keeps working when the
  window has no address for them: the address is filled in by the `tele` that
  holds the connection, and a mention it has none for is sent as plain text
  (#208).

### Fixed

- On Windows, the default config file is read from and written to
  `~\.config\tele\config.yml` in the home directory, rather than under a
  directory named `~` in whichever directory tele was started from.

## [1.11.13] - 2026-10-13

### Fixed

- Long key bindings in the shortcuts overlay (`?`) are shown in full, such as
  `ctrl+d/ctrl+u`. The key column was capped at 10 characters and cut the rest
  off, and a binding with a multi-byte character could be cut in the middle of
  it (#291).
- The settings overlay (`,`) scrolls on past the last setting into the
  keybindings, with the cursor stopping on each binding. `j` used to stop at
  the last setting, and the keybindings could only be seen by moving the view
  away from the cursor (#303).

## [1.11.12] - 2026-10-12

### Fixed

- Stepping onto a message taller than the chat pane with `j` or `k` shows it
  from its first line, at the top of the pane; the rest is read with `↓`.
  `j` used to scroll past its first lines, and stepping off it could select
  the next message while it was still below the pane. A message taller than
  half the pane is shown whole when `k` steps onto it, instead of being cut
  off at the bottom edge (#306, #305).
- Selecting a folder, or opening a chat from search, a notification or a
  profile, while a forum's topics fill the middle pane gives that pane back to
  the chat list. The topics used to stay until `Esc`, with the folder's chats
  loaded underneath them. What is open in the chat pane stays open (#307,
  #300).

## [1.11.11] - 2026-10-12

### Added

- Log out, on `g L`. It asks first, naming the account and what goes with it -
  the session here and at Telegram, the local history, cached media and
  avatars, and any messages still waiting to be sent - and what stays: the
  config, the themes and the log. If Telegram cannot be reached, it says the
  session will stay in your devices list until it expires or is ended there,
  and asks whether to log out here anyway. The login screen follows at once,
  with no restart (#297). The settings tele reads at startup - the state
  directory, the proxy, the cache sizes, the image mode and the app key - keep
  the values it started with for whoever logs in next, whatever the config
  says by then (#239).
- Quitting can ask first. With `ui.confirm_quit` on (off by default), `q`,
  `ctrl+c` and `ctrl+q` open a confirmation: `y` or `enter` quits, `n`, `esc`
  or `q` cancels, and a modifier quit binding pressed again quits without
  asking.

### Changed

- A config that names only one of `telegram.api_id` and `telegram.api_hash`
  stops tele at startup and says to set both or neither. The missing half used
  to be taken from the key the build carries, which made a key nobody issued
  (#239).
- With no app key in the config, the settings overlay's API ID and API hash
  rows say which built-in key is in force, `built-in (official build)` or
  `built-in (published)`. They used to show the built-in key's id until the
  first setting was changed, and `0` and `not set` after it (#239).

### Fixed

- A session ended from another device, by Telegram, or by deleting the
  Telegram account takes you back to the login while tele runs, with the
  reason under the number field and how many unsent messages went with it.
  tele used to keep failing with `session expired` until it was restarted. A
  refusal from one of Telegram's media servers alone ends nothing: the session
  is checked on the main one first (#254, #297).
- Logging in again after a session was ended elsewhere starts with nothing of
  the previous account on disk. Its history and cached media used to stay in
  the local database next to the new account's, whoever logged in (#281, #297).
- A banned Telegram account, or a banned phone number, is named as such on the
  login screen, and no login is offered for that number; `Enter` logs in with
  another one. tele used to walk the person through number and code only to
  meet the same ban, which it then showed as an expired session or a raw
  Telegram error (#254, #297).
- Too many login attempts for a number ask for the number again with the
  reason, instead of ending the login on an expired session or a raw Telegram
  error (#254).
- A session Telegram invalidated because its key was used from two connections
  at once is removed with the account, and the login follows with the reason.
  It used to end on `session expired`, and every restart met the same dead
  session (#254, #297).
- A file attached to a reply no longer sits flush against the reply preview
  in the composer, and the attachment line takes the theme's background
  instead of showing the terminal's through it (#295).

## [1.11.10] - 2026-10-04

### Added

- Forum topics. A group with topics opens into its topic list in the chat list
  pane, `Esc` goes back to the chats, and each topic opens on its own with its
  own messages, unread count, draft and mute setting. The chat list badges a
  forum with how many of its topics are unread. A message, reply, file or
  forward sent from a topic lands in that topic, a notification names the
  topic it came from and opens it, and the topic on screen is the only one
  kept quiet. `Space` on a topic marks it read or mutes it (#275).
- Downloading a file, or opening a video or document in an outside app, shows
  how far it has got in the status bar, as `42% · 168/400 MB`, instead of a
  spinner alone. A photo, or a file whose size Telegram does not give, keeps
  the spinner (#204).

### Fixed

- Two changes arriving close together, such as a reaction and an edit to the
  same message or two new messages in a row, are shown in the order they
  happened. The older one could land last and stay on screen, or two messages
  could appear swapped, until something else touched the chat (#276).
- A chat or the chat list that missed an update while tele was busy catches up
  by itself a moment later. It used to stay out of date, and could keep
  showing a message that was not there or miss one that was, until the chat
  was reopened (#276).

## [1.11.9] - 2026-09-29

### Added

- A reaction Telegram accepts but does not keep is reported with a warning
  toast instead of disappearing without a word (#248).

### Changed

- The mention popup opens once the chat header shows the chat is a group,
  rather than as soon as the chat opens (#278).

### Fixed

- A reaction picked from the picker no longer vanishes a moment after it
  appears. In a group, Telegram's answer carries two copies of the change, one
  of them without the reaction, and whichever arrived last won; the copy that
  is only about reactions now decides. An edit that says nothing about
  reactions also leaves them alone instead of clearing them (#248).
- A message to someone you have no chat with yet - a person found by search,
  or one whose profile you opened from a group - is sent. It used to fail
  because tele did not know how to reach them; forwarding to such a person
  works too (#278).
- A draft left in a chat with someone found by search is saved to Telegram, as
  the official apps do, instead of being dropped (#278).
- A message, an edit, an attachment or the "typing…" notice goes to the chat it
  was typed in, even when another chat is opened right after `Enter` (#278).

## [1.11.8] - 2026-09-23

### Fixed

- Under a theme that paints the background, the "typing…" label in the chat
  pane title no longer leaves a hole in the border. Its cells carried no colour
  of the theme, so the terminal's own background showed through for as long as
  the other person was typing, and the animated dots made the gap flicker.
- The same in both panes while they load: "Loading…" in the chat pane and
  "Loading chats…" in the chat list are painted now, so the first seconds after
  launch look like the rest of the app.
- The first start after upgrading clears the local database, queued messages,
  media, and avatars once so stale state cannot leak into the new ownership
  model. Signing out and back in, even as the same user, starts with an empty
  account-owned cache (#263).
- The login screen can be left. `Ctrl+C` and `Ctrl+Q` quit at every step,
  including while tele is still connecting, where before no key did anything and
  the only way out was killing the process. A bare `q` stays a letter you can
  type into the phone or password field (#283).
- A connection or login that fails now says so. The error used to be held until
  tele exited, so the screen simply froze; it now appears on the login screen
  with the cause, the original error text to quote in a report, where the log
  is, and the key that quits. The login error screen itself had never been
  drawn at all - it showed "connecting..." instead. After login, a connection
  that ends for good raises an error toast that stays until you dismiss it
  (#283).
- A connection that takes longer than ten seconds no longer sits on
  "connecting..." with nothing else to go on. The screen says what is worth
  checking - network, proxy settings, system clock - where the log is and which
  key quits. The attempt itself carries on, so a network that comes back or a
  clock set right lets it through without a restart (#283).
- A system clock that is off no longer hangs tele without a word. Telegram's
  messages carry the time they were sent, and the library tele uses drops every
  one that looks more than five minutes old or thirty seconds early by the local
  clock, so a clock that was only a little behind was enough to wait forever.
  tele now notices, and says by how much and in which direction: on the
  connecting screen straight away, and after login in the status bar, until
  messages get through again. Setting the clock right is enough; no restart is
  needed (#277).
- A mistyped login code, 2FA password or phone number is asked for again, with
  the reason under the field, instead of ending the login. The field used to
  clear as if the value had been taken, and whatever was typed next went
  nowhere. An expired code gets a new one sent. Anything else Telegram refuses,
  including its own limit on repeated guesses, ends on the error screen (#285).
- Pasting into the login fields works: the terminal's paste (`cmd+v` on macOS,
  `ctrl+v` or `ctrl+shift+v` elsewhere) reaches the phone, code and password
  fields, where it used to be dropped. A pasted password is masked like a typed
  one. Spaces and line breaks around a number or a code are trimmed, so a copy
  that brings one along is not refused; a password is sent exactly as typed
  (#284).

## [1.11.7] - 2026-09-16

### Added

- A `proxy` section in the config: an MTProto proxy - the kind a `tg://proxy` or
  `t.me/proxy` link describes, plain, `dd` and fake-TLS `ee` secrets alike - or a
  SOCKS5 one with a username and password. It applies to `tele` alone rather than
  to every program in your shell, and every connection takes it, photos, voice
  notes and file downloads included. See the Proxy section of
  [docs/configuration.md](docs/configuration.md#proxy).
- A proxy tele cannot read or cannot reach now stops the start and says which key
  is wrong, in which file, and how to switch the proxy off on purpose. Every
  other setting falls back to its default when it is wrong; a route does not,
  because the value it would fall back to is a direct connection to Telegram -
  the one thing the section was written to avoid.

### Deprecated

- The `ALL_PROXY` environment variable. It is still read when `proxy.type` is
  `auto`, which is what an untouched config says, so nothing changes for you
  today; tele now says once at launch that it is in use. Move it into the
  `proxy` section, where it applies to tele alone and can describe an MTProto
  proxy as well.

## [1.11.6] - 2026-09-16

### Fixed

- A message that a bot rewrites in place now updates on screen. Telegram marks
  such an edit as one clients must show as unmodified, and tele read that as
  "the text did not change", so a bot streaming a long answer left its opening
  words on screen and nothing after them. Being edited and being labelled as
  edited are now two separate facts: the new text always lands, and the "edited"
  mark still stays off wherever Telegram asks for it.
- A message no longer sticks at an old version after a hiccup in the update
  stream. When events go missing, tele asks Telegram what it missed, and the
  answer was being fed back through the very queue the hiccup had jammed: the
  account caught up, the counters agreed, and the changes themselves were thrown
  away. A message rewritten while that was happening kept whatever it said
  beforehand, which is most visible with a bot that streams its reply. What the
  catch-up brings back is now applied directly, and a change that arrives twice
  or out of order is recognised and ignored rather than undoing a newer one.

## [1.11.5] - 2026-09-11

### Added

- iTerm2 3.7.0 and newer gets inline photos at full quality instead of block
  art. The README says which terminals `photos.mode: auto` draws images in, so
  choosing a terminal no longer means reading the source.

### Fixed

- A busy group no longer goes quiet for five minutes at a time. Telegram
  attaches a cooldown to every catch-up request, and the update library read it
  as a ban on asking again, discarding everything the group received until it
  ran out. Each catch-up armed a fresh cooldown, so an active supergroup
  alternated between five minutes of silence and a burst of backlog arriving at
  once. The cooldown is now ignored and the number of catch-up requests in
  flight is capped instead.
- Typing in the composer stays readable when the terminal switches between a
  light and a dark scheme. The text area held on to the colours of the scheme it
  started in, so a switch to light put dark text on a dark cursor line, and a
  theme with a light canvas of its own hit the same thing in reverse on the way
  back to dark. The composer now takes its palette from whatever is painted
  behind it rather than from the scheme that was in effect at startup.
- Photos draw in iTerm2. Every placeholder cell now names the image id in full,
  including the top byte the specification lets a sender leave out. iTerm2 read
  the missing byte as `0xff`, looked for an image nobody had sent, and left the
  photo as blank space.
- A photo is no longer drawn in place of one from an earlier run. The terminal
  keeps the images of a process that has exited and iTerm2 answers with the
  first one carrying the id it was asked for, so a second run in the same tab
  showed the pictures of the first. Numbering now starts somewhere random,
  which also keeps tele out of the way of other programs in that terminal.

## [1.11.4] - 2026-09-09

### Added

- The desktop notification and the in-app toast are switched separately:
  `ui.notifications.desktop` and `ui.notifications.toast`, both on. A
  notification daemon can only reach the first, so turning the second off was
  not possible from anywhere. With both off a new message still highlights its
  row and moves the chat up - that is the message arriving, not an
  interruption.
- `ui.toasts` is documented. The keys placing toasts in a corner and capping how
  many show at once have worked since 1.8.1 but appeared in neither the README
  nor `config.yml.example`, so the only way to find them was to read the source.

### Fixed

- Messages a busy group ran ahead of tele with now arrive. Once its recorded
  position falls too far behind, Telegram refuses to say what a chat missed and
  hands the problem back; nothing in tele ever asked for messages newer than the
  ones it held, so the update stream was the only thing that could fill the
  bottom of a chat and a range it missed was missed for good, with nothing on
  screen to say so. The hole is written down when it opens, survives a restart,
  and is fetched on its own. A chat you are reading is repaired while you read
  it, so it keeps filling even while its updates are stalled.
- A chat whose hole is wider than it could hold is reloaded rather than
  patched: the stored history is replaced by a fresh page, and scrolling up
  loads the rest back as it always did. Two ranges that do not meet are never
  drawn as one conversation.

### Changed

- A message edited while tele was not listening comes back with its current
  text when the history around it is fetched again. What the store already held
  used to win, which kept the older wording until the chat was reopened for some
  other reason.
- `ui.notification_preview` is now `ui.notifications.preview`, alongside the two
  switches. The old spelling is still read and tele says so once; nothing
  changes for you until you move the line. Its help said the setting was about
  desktop notifications - it applies to the toast as well, and has since 1.10,
  when both were given the same rendered text.

## [1.11.3] - 2026-09-08

### Added

- `tele` is in homebrew-core: `brew install tele` works without tapping
  anything first. The tap stays where it was and still carries the beta
  channel; the two builds differ in one way, described under App key in the
  README.

### Fixed

- `brew install tele` from homebrew-core now works out of the box. A build
  compiled from source used to exit at startup asking to go and register a
  Telegram application before it drew anything; it starts and reaches the login
  screen like every other build. The same applies to the Nix flake, the BSD
  ports and a plain `go build`.
- Telegram refusing the application rather than the session is now reported as
  that. It used to read as "session expired, sign in again", which sent people
  into a login that could not succeed and parked queued messages on a session
  that was never coming back.
- The Nix flake reports the version it was built from. It passed the version to
  a symbol that does not exist, which the linker ignores without complaint, so
  every flake build called itself `dev`.

## [1.11.2] - 2026-08-21

Entries marked *already in 1.11.1* went out in that release and were left out of
its notes. They are recorded here instead of being filed under a release nobody
will read again.

### Added

- `,` opens a settings overlay: everything tele can be configured with, in one
  place, changed without leaving the app. Eighteen settings across `telegram`,
  `ui`, `photos` and `avatars`, each with the widget that fits it - toggle,
  choice, number, byte size, free text - and each saying when it takes hold: at
  once, the next time the app does the thing it governs, or at the next start.
  An edit goes back into `config.yml` through a node round-trip, so comments,
  key order, formatting and keys tele knows nothing about all survive it: the
  file stays a first-class way to configure tele rather than becoming a shadow
  of the overlay. Previously changing anything but the theme meant leaving the
  app, and there was no way to find out what was configurable at all
  (#221, *already in 1.11.1*).

### Changed

- The profile overlay pads its content away from the frame instead of standing
  it against the border, and gives the avatar room to read as a picture beside
  the name rather than as one run with it. The avatar is drawn large by default
  (sixteen cells, fetched at Telegram's big size so it is a picture rather than
  an upscaled thumbnail) and falls back to the small size, and then to none, on
  a viewport that cannot hold it. How short the terminal is decides that as much
  as how narrow, and where not even a pictureless overlay fits, the profile says
  so rather than drawing a box with its top border and its keys off the screen
  (#236).
- The profile's actions moved from a list with a cursor inside the overlay to
  its bottom border, where every other overlay names its keys. Each action is
  its own letter, so `j`, `k` and `enter` are gone from the profile rather than
  bound to nothing (#236).

### Fixed

- A painted theme no longer shows holes where a label was drawn without one.
  Separators, the edited marker, reactions and the margin beside a selected
  message left cells that fell through to the terminal's own background, which
  is visible as a hole in any theme that claims the canvas (#227).
- The selection indicator now stands the same distance from a bubble whichever
  way the message went. It sat flush against an outgoing bubble, reading as part
  of its border, and one cell away from an incoming one (#228).
- Opening a chat left unvisited for a long time no longer paints a blank band
  above the newest messages, with the scrollbar reporting history that is not
  drawn. The messages were in the list all along - the viewport was anchored to
  a position that no longer existed, which is why moving the cursor one message
  repainted the lot (#225, *already in 1.11.1*).
- Sending a message no longer makes the chat pane blink. The queued bubble and
  the message Telegram confirmed both existed for a frame, so the pane drew the
  send twice and then took one away; the queued one is now gone by the time the
  real one is in the window (#226, *already in 1.11.1*).

## [1.11.1] - 2026-08-20

### Added

- The profile overlay shows the person's avatar, fetched and cached apart from
  chat media under its own budget (`avatars.disk_cache_size`, default 16 MB) so
  a scrolling session cannot evict the faces of the people you talk to. A
  changed picture is picked up because the cache key carries the avatar's id,
  with nothing to subscribe to and nothing to expire. Where the terminal cannot
  draw an image - and for a person with no avatar, or one their privacy settings
  withhold - the overlay shows a monogram in the same colour that person's name
  is drawn in elsewhere, in exactly the space a picture would occupy (#223).

## [1.11.0] - 2026-08-13

### Added

- A profile overlay for a person: name, username, bio and phone, with open
  chat, mute/unmute and copy username. `P` opens it on the author of the
  selected message, on the person in a private chat, and on a private chat-list
  row; both context menus grow a `Profile` entry. Opening the chat works for
  someone you have never messaged, landing on an empty chat ready to take a
  first message. Previously a name in tele led nowhere — every place that
  already held a user id was a dead end (#222).

- The eight ported palettes - Catppuccin Macchiato, Dracula, Gruvbox Dark, Nord,
  Tokyo Night (Night, Moon and Day) and Seoul256 Light - now ship inside the
  binary. `ui.theme: nord` works on a fresh install with no theme files at all,
  and a bundled theme is a legal `base:`. Previously they existed only in the
  repository, so anyone who installed tele from a package, a tarball or the
  releases page had the theming feature and none of the themes (#217).
- `tele --theme-check` now names where each theme in the chain came from -
  `nord (file) <- tele-dark (built-in)` - and says when a file of yours has
  taken the name of a bundled palette, which is invisible on screen (#217).

### Changed

- A theme file of yours replaces a bundled palette of the same name, rather than
  being ignored the way one named after a built-in is. `tele-dark` and
  `tele-light` remain reserved: `base: tele-dark` has to mean the same colours on
  every machine (#217).
- A send Telegram refused now says what was wrong with it, instead of reporting
  an internal error and a protocol constant: "not a file Telegram accepts as a
  photo", "message is too long", "image is too large or oddly shaped". The toast
  raised the moment it happens and the status bar that reminds you when the
  message is selected say the same phrase, and for a refusal the status bar now
  points at discard rather than retry - sending the same content again gets the
  same answer. The retry key still works; it is no longer what is recommended
  (#224).

### Fixed

- The newest messages in a chat can no longer become unreachable. In a chat
  whose last screenful carried links or other formatting, the pane could stop at
  an earlier message and refuse to go further: scrolling did nothing, nothing on
  screen said there was more, and neither reopening the chat nor restarting
  helped, because the arithmetic came out the same every time. Two things caused
  it and both are fixed. The line count a message was budgeted was computed at a
  different width than the one it was drawn at, so a bubble widened by a long
  sender name, a row of reactions or a timestamp - or narrowed by a ragged wrap -
  was measured as a bubble nobody draws. And when a frame ran out of room before
  the last message while the scroll position insisted it was already at the
  bottom, the rows dropped to fit were the newest ones; the frame now reaches the
  last message and trims from the top instead. Both are held in place by tests
  that compare every message's budgeted height against its drawn height across
  terminal widths, and that sweep the newest message for reachability across
  terminal sizes (#231).
- Bold text, links and code in a message with more than one paragraph no longer
  push the text around them. A formatted span was preceded by a long run of
  spaces, landing far to the right of the word before it, and the rows carrying
  one ended at the wrong column, so the bubble border came out ragged. The
  styling was applied to whole stretches of text at a time, and a stretch
  spanning a paragraph break was padded out to the width of its longest line
  before anything wrapped it - real spaces in the middle of the message, which
  then broke the lines in places the text itself never would. Formatting is now
  applied a line at a time and adds nothing to the text (#232).
- A photo whose file name carries no extension now sends. Anything saved by a
  browser or a downloader can arrive as bare bytes with a bare name, and
  Telegram reads a file's type off the name it is uploaded under, so it refused
  a perfectly good JPEG that tele had already recognized as one. The name the
  file goes up under now carries the extension for the type that was detected,
  while the name you picked - the one the recipient sees - is left exactly as it
  is. A name that already has an extension is believed, wrong or not, and a file
  whose type could not be detected goes as it always did (#230).
- A refused send no longer stops the chat it was sent to. Only the head of a
  chat's queue is ever attempted, which is what keeps a conversation in order,
  and a failed send used to hold that position - so one photo Telegram would not
  take (a JPEG whose filename carried no usable extension, for instance) left
  every message typed into that chat afterwards sitting in the queue
  indefinitely, and getting past it meant finding and discarding the refused
  message, or deleting rows from the local database by hand. A refusal is now
  taken out of the ordering entirely: it will never be attempted again without
  you, so it holds no place in the conversation. Messages composed after it go
  out and land in the chat above it, while it stays below the window waiting on
  your decision to retry or discard. A send waiting out a backoff still holds
  its place, because it is still going to happen (#224).

## [1.10.1] - 2026-08-08

### Added

- Themes can now be written by hand. A theme is a file in
  `~/.config/tele/themes/`, and `ui.theme` picks one for a dark terminal and one
  for a light one, as tele already switched between its own two. A theme sets
  only the colours it cares about and inherits the rest, so changing one colour
  is two lines and a colour tele adds later cannot break a file written before
  it. Nothing in a theme can stop tele starting: anything it cannot use is a
  warning and the rest of the file still applies. `tele --theme-dump` writes out
  a complete theme to start from, `tele --theme-check` explains what each slot
  ended up with. Full reference in `docs/themes.md` (#34).
- A theme can now set the body text - message text, chat titles, folder labels,
  search rows - which is the largest area of colour on screen and, until now,
  came from the terminal whatever the theme said. It is left to the terminal
  unless a theme claims it, so nothing changes for anyone who does not (#34).
- A theme can now paint the screen itself, with `background`. Until now a theme
  controlled the panels, bars and fills tele draws but never the field behind
  them, so installing a full palette changed noticeably less than it looked like
  it should. Both built-ins leave it unset, which is the terminal's own
  background exactly as before, so this costs nothing unless you ask for it.
  Setting it requires setting `text` too - a painted screen under a foreground
  tele does not own is unreadable in a way no theme can predict - and it ends
  terminal transparency, since a canvas paints the cells a transparent terminal
  shows your wallpaper through. `tele --theme-check` reports what your chain
  resolved to (#214).
- `tele --theme-check` now says what will not be readable. A theme that sets
  `background` gets everything drawn straight onto that canvas measured against
  it - every foreground token and every `sender_palette` entry - and anything
  below 3.0:1 is listed worst first, next to the theme in the chain that set it,
  so an inherited colour is told apart from one you wrote. This is the accident
  the light palette itself fell into: a light canvas on a chain rooted in
  `tele-dark` inherits a foreground tuned for black, and until a theme named its
  own canvas there was nothing to measure it against. On startup and on reload
  it is one toast per theme with a count, not one per token. Nothing is refused:
  the theme loads and renders as written, and the floor is deliberately the
  UI-component bar rather than the body-text one so that tokens meant to be
  quiet may stay quiet (#215).
- Ready-made themes ship in the repository, under `themes/`: Catppuccin
  Macchiato, Dracula, Gruvbox Dark, Nord, Tokyo Night in its Night, Moon and Day
  styles, and Seoul256 Light. Each one sets every token and claims the canvas,
  so copying it into `~/.config/tele/themes/` is the whole installation, and
  each is commented with the palette it came from and the few places it had to
  depart from it - usually a comment grey that a scheme uses for code and that
  is too quiet to carry interface text. All of them pass `--theme-check` clean.

### Changed

- The light palette has been tuned for a light terminal. It had been carried
  over from the dark one wherever a colour did not previously depend on the
  background, which left 36 of its 59 colours chosen for a dark screen: pale
  greens and yellows at barely 1.5:1 on white - sender names, the online dot,
  the edited marker - and code blocks drawn dark-on-light. The status bar stays
  dark on purpose. Three colours in the dark palette were too dim for the same
  reason and were lifted: the idle composer glyph, its character counter, and the
  "+N more" line under a full stack of notifications.
- Problems with your config now appear as a toast when tele opens. They went to
  the log and to the terminal a moment before the interface covered it over,
  which came to telling nobody. One describing something still broken returns
  every launch until it is fixed; one pointing at a line that no longer does
  anything is said once.
- `ui.theme: default` no longer names anything and is ignored. It named a
  dark/light pair, and a theme is now a single palette placed in a slot. You get
  the built-in pair either way; tele says so once so you can delete the line.
- Every colour the interface draws with now lives in one place, as groundwork
  for selectable themes. Colours are held as named roles - the accent, the
  selection fill, the read tick, the error tone - rather than being written into
  each component, and the light and dark variants are two complete palettes
  instead of a per-colour switch. Two things do look different: the selected
  row - in the chat list, context menus, the reaction picker, search, folders
  and the file picker - is now white on the blue fill instead of black, which
  was hard to read, and the status bar text is a little brighter. Beyond that
  the only change is that the eight basic terminal colours (the online dot,
  read ticks, sender-name colours, the edited marker) used to be taken from your
  terminal's own palette and are now fixed values, so on a terminal with a
  customised palette those particular colours will shift slightly.

## [1.10.0] - 2026-08-04

### Added

- A message you send now survives the app. Sending used to live entirely in the
  window that typed it: quitting mid-send lost the message silently, with no
  record that it was ever attempted, and a failure took the text with it. Sends
  are now queued on disk and driven by the app itself, so an unfinished one is
  picked up again on the next start. Where a send has got to shows in the
  bubble's bottom border, in the same place the delivery ticks appear once it
  lands: `⋯` waiting, `↻ 4s` waiting out a retry, `↑` on its way, `✓` delivered,
  `✓✓` read. A send that fails for a reason a retry cannot change - a chat you
  may not post in, a chat that no longer exists - is marked `✕` and stays in the
  conversation instead of vanishing; the reason is said once when it happens and
  again in the status bar whenever the message is selected. Press `Enter` to try
  again, or `Space` for a short menu offering Retry and Discard. Rate limits and network failures are retried on their own, for as
  long as it takes, because nobody lost the message and giving up on it is your
  decision rather than a timer's. Messages to one chat keep their order - a
  stuck one holds up that conversation and no other. This covers text messages;
  photos, files and albums are the entry below (#193).
- Photos, files and albums now go through that same queue. An unfinished upload
  used to live in the window that started it, so quitting mid-upload lost it
  with no record that it had been attempted. A media send is now queued on disk
  like any other, and one interrupted by a restart is picked up again - from the
  start of the file, because an upload cannot be resumed part-way. An album is
  one item in the queue rather than one per file: it appears as a single pending
  bubble naming what it holds and which file is going up - `3 photos 2/3` - and
  that is also how it looks once it lands, so nothing re-flows when it does.
  `x` on a pending send discards it and stops the upload there and then instead
  of waiting out the rest of the file. Two things follow from the album being
  one item. A file that will not upload now fails the whole album instead of
  sending the rest without it: an album arriving in an unknown composition is
  worse than one that waits for you. And a failed album holds up later messages
  to that chat until you retry or discard it, which is the rule text already
  follows (#195).
- One-time startup notices for changes that are easy to mistake for a bug. A
  notice appears once, before anything else including the login screen, and
  cannot be dismissed for seven seconds so it is actually read. Each is shown
  exactly once and only to the people it applies to (#197).

### Changed

- Account state - the Telegram session, the local database and a new instance
  lock - now lives in one place, `$XDG_STATE_HOME/tele` (usually
  `~/.local/state/tele`), instead of sitting next to the config file. Existing
  sessions and databases are moved there automatically on first run, so there is
  nothing to do and no need to log in again. The `telegram.session_file` config
  key still works and still keeps the session where it points, but it is
  deprecated and will be removed in the next release; use `state_dir` instead.
- A second `tele` on the same state directory now refuses to start and names the
  process already holding it. Two instances shared one session file and one
  database with no arbiter, quietly overwriting each other's unread counts, read
  pointers and Telegram update state, which surfaced later as missed or
  duplicated messages. It never worked; now it says so (#188).
- tele now identifies itself properly in Telegram's active-sessions list. A
  session used to be listed as `go1.26.0` running `tele app v0.160.0` - the Go
  toolchain the binary was built with and the version of an internal library,
  neither of which says which app or which machine it is. It now reports the
  machine's host name, tele's own version and the platform, so a session you do
  not recognise is one you can act on. Sessions created before this change keep
  their old labels: the values are recorded when a session is established, so
  log out and back in if you want an existing one relabelled (#200).
- The Telegram connection, the update loop and the notification decision now sit
  behind a single owner instead of being assembled inline at startup, and every
  state change an incoming update causes goes through one place. Nothing behaves
  differently and there is nothing to do: this is the groundwork for the
  connection becoming its own process, so that a terminal window, a second
  window and a command-line call can share one account without competing for the
  session (#190).
- The chat list and the open chat are now drawn from what the owner sends rather
  than read out of the database directly, and the owner sends only what is on
  screen. Ordering, folder filtering and history paging moved with it. Two
  visible consequences: a presence change for a chat far down the list no longer
  costs a redraw, where every one of them used to, and loading older history is
  now one request at a time from a single place instead of a guard the chat
  window kept for itself. Otherwise nothing looks different (#194).
- Failures now explain themselves. Where the status bar used to print whatever
  Telegram returned - `CHAT_SEND_MEDIA_FORBIDDEN`, `PEER_ID_INVALID` - it now
  says "not allowed in this chat", "chat unavailable", "too fast, retry in 12m".
  Every failure is classified once, at the point it leaves the Telegram layer,
  so how loudly it is reported follows what actually went wrong rather than
  which part of the app happened to catch it: the same rate limit used to be a
  quiet note when marking a chat read and a warning when downloading a photo
  (#191).
- Actions that cannot succeed now fail immediately. A message to a chat that is
  no longer reachable, or an action the chat forbids, used to be retried four
  times with a growing pause - about seven and a half seconds of waiting before
  the error appeared, for an answer that could not change. Only rate limits and
  transient network failures are retried now (#191).
- A long rate limit is now reported instead of waited out. When Telegram asks
  for a pause, tele sits it out silently only while the pauses for one action
  add up to 45 seconds; beyond that it stops and tells you how long the wait
  actually is. A FLOOD_WAIT of twelve minutes used to freeze the action for
  twelve minutes with nothing on screen to explain it, and because each pause
  also consumed a retry, a single action could sit through five of them in a row
  (#201).
- Sending media moved out of the window and behind the owner, and with it the
  last direct call the interface made to Telegram. Detecting what a file is,
  extracting a video's thumbnail, assembling an album and running the upload all
  happen in one place now, which is what lets a command-line send or a second
  window inherit them rather than reimplement them. Nothing looks different
  (#195, #198).
- Cached media is now stored per account and written straight to disk. Every
  account used to share one cache directory with no arbiter, so two accounts
  running at once evicted each other's files; each account now has its own
  directory under the system cache location. Downloads also stream to disk
  instead of being held in memory in full, which is what a large video used to
  cost. The old shared directory is deleted on first run - nothing to do, and
  the files are re-fetched as they are needed (#196).

### Fixed

- The highlight on the selected chat row now covers the whole row. On a row for
  someone who is online it ended just after the presence dot, leaving the name
  and everything past it unhighlighted, because the row was coloured by wrapping
  the finished line: the dot is its own coloured run and ends with a reset, and
  the highlight was lost from there on. Every piece of the row now takes the
  highlight itself (#214).
- Closing a chat no longer silences it. Leaving a chat with `Esc` used to leave
  the app believing you were still reading it, so new messages there arrived
  with no desktop notification and no in-app toast - silence that lasted until
  you happened to open some other chat. Notifications and toasts are also one
  decision now rather than two that happened to agree, so a banner and a toast
  can no longer disagree about the same message (#192).
- A reaction to one of your messages now reaches you where you are actually
  looking. It used to raise a desktop banner and nothing else, so with the
  terminal in front of you - the normal case - a reaction was silent, and you
  found out by scrolling back to the message. It now also pops a toast naming
  the reaction, which opens the chat when clicked. Nothing pops for a chat you
  already have open: the reaction is visible under the message (#203).
- Messages arriving in a chat that is open but not being read are no longer
  swallowed. Unread is now counted for every incoming message and cleared when
  the server confirms the read, rather than being skipped for whichever chat
  happens to be open. Previously, if the chat list held focus or the history was
  scrolled up, nothing counted the message and nothing marked it read, so it left
  no trace until the next full dialog sync. A side effect of counting first: the
  badge on the open chat now appears for the length of the read round trip
  (#189).
- A read receipt for a chat not opened in the current session no longer wipes its
  unread count. The count was recomputed by scanning messages held in memory, and
  messages load only when a chat is first opened, so the scan found nothing and
  settled on zero until the next dialog sync corrected it (#189).
- Reactions on a message that was edited earlier now appear straight away. They
  used to show up only after leaving the chat and coming back. Telegram delivers
  a reaction as an edit of the message, and for a message that already carried
  the "edited" label the client treated it as a text edit alone and threw the
  reactions away. Text and reactions arrive together and are now both applied
  (#199).
- Cancelling a download no longer reports it as a failure. Quitting or
  interrupting mid-download produced `download failed: context canceled`, an
  error message in answer to your own keypress (#191).
- Losing the connection is no longer treated as an unexpected error. A request
  the server never acknowledged, and a request cut off by a closed connection,
  were both classified as internal faults - which are not worth retrying, so
  the action was abandoned and reported as "unexpected error". Both are now
  what they are, a transient transport failure, and are waited out (#191, #193).
- An offline session no longer fills with toasts. Marking a chat read follows
  the cursor, so it runs on nearly every keypress; with the connection down,
  each one raised its own error. Work nobody asked for and cannot act on -
  marking read, clearing reaction and mention badges - now stays quiet about
  failures that repair themselves when the connection returns.
- A forwarded message now appears in the target chat straight away. Telegram
  does not push an echo for what this client itself did - the created message
  comes back only in the reply to the forward - so a forward stayed invisible
  until something unrelated forced a full resync, often not until the other side
  read it (#198).
- The "new messages" divider no longer drifts upward while you read. Opening a
  chat anchored the window on the first unread message, but the anchor kept
  following the read pointer, so the divider re-seated itself on whatever was
  unread by then and the view crept away from where the chat was opened. The
  anchor is now pinned for the life of the window (#202).
- An album is now marked read. Reading counted the album's first message only,
  and since the whole album renders as one bubble there was nothing left to
  scroll past to advance the pointer - so the remaining parts stayed unread
  indefinitely and the chat kept a badge that would not clear.
- Photos no longer stay blank when a chat opens on its first unread message. The
  window was already positioned, so the scroll was skipped - and skipping it
  also skipped the media fetch, leaving every picture and video poster in the
  chat empty until the reader scrolled far enough to trigger a redraw.
- Reopening a chat no longer produces a stack of toasts about expired file
  references. Telegram expires the references for stored media, and a chat
  restored from disk expires several at once; the app refreshes them by itself
  and the pictures appear regardless, so the warnings reported plumbing nobody
  could act on. Failures for media you asked for by hand are still reported.
- Two downloads of the same picture at once no longer corrupt it. Both wrote
  through one temporary file, so the second truncated what the first was still
  writing and then kept writing into the entry the first had already published.
  On Windows it failed outright instead. Each download now gets its own
  temporary file.
- Windows: a second instance can now name the process already holding the state
  directory. The lock covered the same bytes as the recorded process ID, and
  Windows byte-range locks are mandatory, so reading that ID failed in exactly
  the process that needed it - leaving the refusal with nothing to point at
  (#188).

## [1.9.1] - 2026-07-25

### Added

- Photo and video albums now render as one grouped message instead of a string of
  separate bubbles. Media sent together collapse into a single bubble laid out as
  a mosaic grid - two columns for up to four items, three for more, falling back
  to a vertical stack on narrow panes - with each preview cropped to fit its tile
  (whole subjects are kept; extreme aspect ratios letterbox rather than cut people
  off). Every tile is labelled `[n]` with its type and, for video, its duration.
  Open a specific item with `o` (the picker lists all parts), and once the viewer
  is open, page through the whole album with the arrow keys - across photos and
  videos - without reopening each one. Several files attached in one message are
  grouped as well (#178)
- Press `u` repeatedly to stage several files in the composer and send them as
  one grouped album. The chips list every staged file (collapsing to a summary
  from four files up), `x` removes the last one, and `Ctrl+T` switches the whole
  album between media and file sending. Each file gets its own progress bubble
  while the status bar counts the batch as a whole; the parts then collapse into
  a single album message. Mixing photos with documents, or staging more than ten
  files, splits the batch into separate albums automatically, and a file that
  fails to upload is left behind as a failed bubble instead of sinking the rest
  (#130)

## [1.9.0] - 2026-07-23

### Added

- Chats now open instantly on restart and stay usable offline. Recent message
  history is persisted to SQLite and rendered immediately on open, then
  reconciled with the network; downloaded inline images are cached on disk
  (bounded by `photos.disk_cache_size`, default 256 MB) so a reopened chat shows
  its pictures without re-downloading (#139, #174)
- Press `?` from any navigation pane to open a keyboard-shortcuts help modal: a
  scrollable, centered reference of every hotkey grouped by surface (Global,
  Chat list, Chat, Composer, menus, and more). Dismiss with `Esc` or `?`. The
  list is generated from the live keymap, so it always matches the actual
  bindings - including any you have overridden in config (#46)
- `tele` now builds and ships for FreeBSD, OpenBSD, and NetBSD. Every release
  includes BSD tarballs and raw binaries (amd64, plus arm64 on FreeBSD and
  OpenBSD), and CI cross-compiles all three to catch regressions. Audio playback
  uses the pure-Go PulseAudio/PipeWire client, and on FreeBSD desktop
  notifications use the terminal-native path where the system notifier is
  unavailable - both degrade gracefully when no server is present (#176)
- A one-line installer for any Unix - `curl -sL .../scripts/install.sh | sh` -
  that detects your OS and CPU architecture and downloads the matching binary.
  Pass `--beta` to install the latest prerelease as a coexisting `tele-beta`,
  `--version` to pin a specific tag, or set `PREFIX` to choose the install
  directory (#176)

### Changed

- Status-bar and overlay hints now draw their wording from a single source, so
  an action reads the same everywhere and hints stay in sync with the bindings
  across every pane, mode, and menu
- Inline-image render caches are now bounded by an LRU, so scrolling through many
  photos over a long session no longer grows memory without limit. Both the
  half-block and Kitty renderers share a single cache with one eviction policy
  (#97, #96)

### Fixed

- After the machine wakes from sleep, the chat list now catches up on its own.
  Unread counters, ordering, and notifications for anything that arrived while
  the machine was suspended are reconciled on reconnect, instead of staying
  stale until you restarted the app or opened each chat by hand (#173)
- Chat rows containing an inline image no longer stay full-color when a modal
  (search, context menu, help, etc.) dims the background. The image now fades
  out with the rest of the pane for the duration of the modal and reappears
  instantly on close, so the modal is the clear visual focus (#143)
- Opening a photo in the fullscreen viewer no longer briefly renders it at the
  previously viewed photo's size (Kitty). The modal's image placement is now
  torn down on close, so each photo opens at its own dimensions (#175)
- A rare inline-image transmit failure (Kitty) no longer leaves a permanently
  blank cell with no retry. The image now stays a placeholder box until a later
  repaint re-transmits it (#95)
- Switching chats now frees terminal-side Kitty image memory deterministically,
  deleting each image by id instead of an ambiguous delete-all that could leave
  stale or duplicate placements on some terminals (#94)

## [1.8.2] - 2026-07-18 - Reliable package publishing

### Fixed

- Release pipeline: a failure in a late package publisher (winget or snap) no
  longer aborts the Homebrew formula and Gemfury (deb/rpm) updates. Those
  channels are independent and now publish whenever the release itself builds,
  so an unrelated publisher error can no longer leave Homebrew and the deb/rpm
  repo a version behind

## [1.8.1] - 2026-07-17

### Added

- Mention group members with `@`. Typing `@` in the composer opens an
  autocomplete popup of chat participants (fetched on demand and cached per
  chat), filterable by name or username as you type. Navigate it with `↑/↓` or
  `ctrl+j`/`ctrl+k`, pick with Enter/Tab, dismiss with Esc; the list scrolls to
  keep the cursor visible. Selecting a member inserts the mention and sends the
  correct Telegram entity, including name-based mentions for users without a
  public username. Incoming mentions are highlighted in message bubbles, and
  mentions of you are highlighted distinctly (#49)
- Copy a message's text to the clipboard: press `y` on the focused bubble, or
  choose "Copy text" from its context menu. The action is offered only when the
  message actually has text - media-only messages (a photo or sticker with no
  caption) are skipped - and a status-bar "Copied" confirms. Works under
  non-Latin keyboard layouts (#166)
- Open links and media from the focused message with `o`. A message can expose
  several openable targets (its photo or video plus any links); a single target
  opens directly, while two or more present a picker that lists them (numbered,
  navigate with `j/k` or pick by digit). Links open in the default browser, and
  plain URLs and emails are now also wrapped as OSC 8 terminal hyperlinks so they
  are click-through where the terminal supports it. Also reachable from the
  context-menu "Open" entry (#165)
- Unread-mention indicator in the chat list: a chat with an unread @mention (or
  reply to you) is flagged next to its unread badge, cleared once you read it
  (#155)
- Unread-reaction indicators in the chat list, shown next to the unread badge
  when someone reacts to your messages; opening the chat marks the reactions as
  read. Incoming reactions also raise a desktop notification (#142)
- Privacy option to hide message text in desktop notifications, showing only the
  sender instead of the message body (#80)
- Native Linux packaging and reproducible builds: a Nix flake with a default
  package, app, and dev shell (`nix run` / `nix profile install`), plus prebuilt
  package formats and additional registries/distributions (#164, #52)

### Changed

- Chat-pane navigation keys swapped: `j`/`k` now move the per-message cursor
  (previously scroll), and `ctrl+j`/`ctrl+k` now scroll the message view
  (previously moved the cursor). Arrow keys are unchanged (`↑`/`↓` scroll), and
  the status-bar hints reflect the new bindings
- Context-menu clarity: entries now name their object ("Copy text",
  "save photo (download)", "open photo" vs "Open photo externally"); a single
  unified "Open" entry replaces the previous separate in-app open; and each
  item's hotkey letter is accent-highlighted in place like the status-bar hints,
  shown in the key's exact case so it reads as the actual keystroke (a lowercase
  key lowercases the letter, a Shift key keeps its capital)

### Fixed

- Incoming reactions from the other party now appear live in an open 1:1 chat
  instead of only showing up after a chat refresh. In private chats a reaction is
  delivered as a hidden edit (Telegram `edit_hide`), not as a separate reactions
  update; the edit handler discarded such edits to avoid a false "edited" label
  (#118) and, with them, the reactions they carried. The handler now applies the
  reactions from a hidden edit while still not marking the message edited (#160)
- Archived chats now appear in custom Telegram folders when the folder rules
  include them, including category matches such as groups (#167)
- The composer's attachment chip is truncated on narrow panes instead of
  overflowing the box border; the filename is ellipsized first to keep the
  "Send as" toggle readable (#162)
- Sent messages have surrounding whitespace and blank lines trimmed, so composer
  padding and stray leading/trailing lines are not sent; a message that is empty
  after trimming is dropped (#154)

## [1.8.0] - 2026-07-06

### Added

- Basic mouse support on the main screen: click a chat in the list to select and
  open it, click a pane to move focus into it, click inside the composer to start
  typing (and anywhere outside it to stop), and scroll the chat list or message
  view with the mouse wheel over whichever pane the cursor is on. Enabling mouse
  reporting means the terminal's own click-drag text selection is superseded
  while the app runs; overlay menus are not yet clickable (#84)
- Photos now open in an in-app modal viewer with `o` (and the chat context menu),
  matching videos. The modal shows the full-quality image (downloaded on demand),
  the sender on the top border, and the message date and time on the bottom-right.
  `O` still opens externally; `esc`/`q` close the modal. Renders via Kitty
  graphics where available and half-block art otherwise (#150)
- Beta release channel: install `tele-beta` from the Homebrew tap
  (`brew install sorokin-vladimir/tap/tele-beta`) to run the latest merged
  changes ahead of the weekly stable release. It ships as a separate binary with
  its own config and state (`~/.config/tele-beta`), so it coexists with a stable
  install; beta builds come from `vX.Y.Z-beta.N` prerelease tags and never appear
  as the "latest" GitHub release

### Changed

- Composer redesign: the legacy `> ` prompt is replaced with a cleaner one-space
  inset, and a send indicator (`➤`) now sits on the bottom border - dim while the
  composer is empty, blue once there is text to send - alongside a
  remaining-character counter that appears as you approach the 4096-character
  limit and turns amber when close to it. The composer border turns green while
  focused (insert mode), and an empty composer shows context-aware placeholder
  text: a "Press <key> to write…" hint when unfocused, or reply/edit/attachment
  prompts when focused

## [1.7.0] - 2026-06-30

### Added

- Forward messages: select a focused message and forward it to another chat via
  the context-menu "Forward" entry or the `f` key. A fuzzy target-chat picker
  (reusing the search overlay, with unread counts) lets you filter and confirm
  the destination; forwarding restricted by the source chat's content protection
  surfaces a clear status message (#1)
- React directly from the chat pane: pressing `t` on the focused message opens
  the reaction picker (previously reactions were only reachable through the
  context menu), consistent with `r`/`e` for reply/edit
- Forward with a comment: in the forward chat picker, `Enter` still forwards
  instantly, while `Tab` opens a comment line for the highlighted chat - the
  typed comment is sent as a separate message just before the forwarded message
  (#1)
- Highlight cues that fade out over ~3 seconds: jumping to a message via "Jump to
  original" briefly tints the target bubble's border in an accent color, and a
  new incoming message that bumps a non-open chat to the top of the list briefly
  tints that row's title. The accent is amber on dark themes and a more saturated
  orange on light themes (#39)
- Extended markdown rendering in messages: the chat view now styles
  strikethrough, underline, and hidden-URL links (underlined, wrapped in an
  OSC 8 terminal hyperlink), and colors auto-detected entities - links, emails,
  phone numbers, and bank cards in one hue; mentions, hashtags, cashtags, and bot
  commands in another - with theme-adaptive colors readable on dark and light
  backgrounds. Overlapping and nested styles now compose correctly (#27)

### Changed

- Keybinding: `f` now forwards the focused message; staging a file attachment
  moved to `u` (the status-bar hint reads "upload")
- Overlay hints now use the status-bar hint style everywhere (search, file
  picker, context menus, reaction picker, video modal): the key is accented in
  place, `enter` shows as a trailing `↵`, descriptions are dim, and entries are
  ` · `-separated - consistent with the main status bar instead of the previous
  per-overlay `key -> label` / literal formats
- Composer `esc`/`x` behavior unified: `esc` now only unfocuses the composer,
  keeping any active reply, edit, or staged attachment (so you can scroll and
  refocus without losing it). Removing the extra is the explicit job of the
  cancel key `x`, which now clears a reply or edit too (previously it only
  dropped a staged attachment / pending upload). Pressing `esc` again from the
  unfocused composer still closes the chat
- Message heights are now cached instead of being recomputed every frame, so the
  chat list no longer re-wraps every message on each render - cutting idle CPU on
  long or media-heavy chats (#146)
- Light/dark theme is now detected via an event-driven handler instead of a
  periodic ticker, removing a constant background poll (#148)

### Fixed

- Forwarding a message now bubbles the target chat to the top of the chat list
  (with its preview updated), matching how sending in the open chat behaves.
  Previously a forward (sent from the picker, not the open chat) left the target
  chat in place until the next dialog refresh (#1)
- Chat pickers (search `/` and the forward picker) now scroll to keep the
  selected row visible when the cursor moves past the visible window, instead of
  letting the highlight run off-view. Cursor and scroll behavior is now shared by
  all list modals
- Idle CPU: stopped unconditional repaints driven by the always-on logo and
  spinner ticks when nothing is animating (#147)
- Windows: opening a file now launches the OS default viewer correctly (#145)
- Media downloads now work for all media file types; previously some types could
  not be downloaded (#144)
- The chat list keeps its scroll position after history loads, and image sizes
  now render correctly

## [1.6.0] - 2026-06-21

### Added

- Per-chat composer drafts synced with Telegram: each chat now keeps its own
  unsent message, so switching chats no longer loses what you typed. Drafts are
  saved to Telegram via `messages.saveDraft` when you leave or close a chat, so
  they survive restarts and appear in other clients (desktop, mobile); incoming
  draft changes from other devices are reflected live when you are not typing.
  Drafts load from the dialog list on startup and update via `updateDraftMessage`
  (#62)
- Download received files: selecting a generic file (document) bubble and
  pressing `s` - or choosing "Download" in the context menu - streams the file
  to the OS Downloads folder under its original name, resolving name collisions
  (`name (1).ext`). A status-bar indicator shows progress (reusing #114) and the
  saved path is confirmed on completion; failures surface a warning. No external
  app is launched (#135)
- Media download indicator: opening a video or round video note in the external
  player now shows an immediate animated `downloading…` indicator in the status
  bar, cleared when the player launches and replaced by the usual error status
  on failure. Covers the external-player path (non-Kitty/`ffmpeg` terminals and
  explicit `o`); the in-app video modal already shows its own spinner (#114)
- Modal overlay dimming: opening a large modal (search, file picker, video
  player) now fades the background UI to a faded monochrome wash, btop-style, so
  the modal stands out. Kitty images are left untouched, and the small
  contextual menus are unaffected.

### Changed

- Decoded images are now held in a fixed-size LRU cache instead of unbounded
  maps, so memory no longer grows monotonically over a long session that browses
  many photos. Thumbnails and full-resolution viewer images have separate caps;
  evicted images are re-fetched transparently on demand, so only memory is
  bounded - nothing visible changes (#113)

## [1.5.0] - 2026-06-20 - Send media & inline video/GIF playback

### Added

- In-app video playback: pressing the open key (`o`) on a video now plays it
  silently in a bordered modal overlaid on the chat - autoplay + loop, `space`
  to pause/resume, `esc` to close, a progress bar with `m:ss / m:ss`, a loading
  spinner, and the sender on the top border. Kitty graphics mode only and
  requires `ffmpeg`; otherwise the key opens the external player as before. The
  context menu offers both "Play in app" and "Open externally" (`o` / `O`),
  consistent with the keys (#136)
- Inline GIF playback: GIFs now render a static thumbnail with a `GIF` badge
  (distinct from a still photo), and the selected GIF loops silently in place
  while a spinner shows in the badge during its initial fetch. Kitty graphics
  mode only; requires `ffmpeg` on `PATH` to decode frames (without it, GIFs stay
  static). Decoded frames are dropped when switching chats so memory is released
  (#105)
- Send photos from the composer: press `f` in a chat to open a file browser
  (navigate, type-to-filter, or paste a path), pick an image, optionally add a
  caption, and send. The outgoing bubble appears immediately with an upload
  progress bar and can be cancelled with `x` before it completes; `ctrl+t`
  toggles the staged file between Photo and File. Built on the #128 upload
  pipeline (#106)
- Send any file as a document from the composer: pick a non-image/video file (or
  pick an image/video and toggle `ctrl+t` to "File") to keep the original bytes,
  optionally add a caption, and send. The document uploads with a progress bar
  and renders as `📎 name · size`. Built on the #128 upload pipeline (#129)
- Send videos from the composer: pick a video file to send it as inline video
  (toggle `ctrl+t` to send as a plain file instead), optionally add a caption,
  and send. When `ffmpeg`/`ffprobe` are on `PATH` the duration, dimensions and a
  thumbnail frame are attached; without them the video is still sent and Telegram
  generates the preview server-side. The outgoing bubble shows `🎥 name` with an
  upload progress bar and renders inline once sent. Built on the #128 upload
  pipeline (#107)
- Foundational outbound-media plumbing: a chunked file-upload pipeline (with a
  progress callback) and a generic, type-agnostic `SendMedia` that posts through
  the same optimistic + update-suppression path as text messages. Also a shared
  `internal/media` MIME helper (detect a file's type, map it to a default media
  kind) and an optimistic local-media field on stored messages. No user-facing
  send UI yet - this is the shared layer the photo/video/voice send features
  build on (#128)

### Changed

- Status-bar key hints now use a btop-style layout: the trigger key is the only
  coloured element - highlighted in place inside the description word when the
  key is a letter that appears in it (e.g. `quit`), or shown as an accented
  prefix/suffix otherwise (`f attach`, `ctrl+j/k select`, `send ↵`). The `key ->
  desc` arrows are gone; hints stay separated by ` · `. The accent colour follows
  the vim mode (blue in NORMAL, green in INSERT) and the mapping is still derived
  from the live keymap, so custom keybindings display correctly (#133)
- Desktop notifications now post through a terminal-native OSC escape when the
  terminal supports it (Ghostty/WezTerm/foot via OSC 777, iTerm2 via OSC 9):
  clicking a notification focuses the exact tab/window the client runs in, and
  the chat name shows as the notification title. Terminals without OSC support
  fall back to the previous generic notifications (beeep). Previously every
  notification went through beeep and, on macOS, clicking one opened Script
  Editor instead of the terminal (#17)
- Homebrew is now installed from the unified tap `sorokin-vladimir/tap` (`brew
  tap sorokin-vladimir/tap && brew install tele`). The old single-tool tap
  `sorokin-vladimir/tele` is deprecated but still updated for now, so existing
  installs keep working with `brew upgrade`; it prints a migration notice on use.
  Formulae are published by an in-repo release script rather than GoReleaser's
  deprecated `brews` publisher

### Fixed

- A keybinding override for a key that is also a global binding now takes
  effect. Previously global bindings were resolved first and short-circuited the
  dispatch, so e.g. `chatlist: { confirm: l }` did nothing because the global
  `l` (focus-cycle) was consumed first. A key explicitly bound in the focused
  context now wins over a conflicting global binding (#132)

## [1.4.0] - 2026-06-15 - Message cursor & richer inline media

### Added

- A movable **active-message cursor** in the open chat: step bubble-by-bubble
  with `ctrl+j` / `ctrl+k`. The cursor rises to the vertical middle and then the
  viewport follows it (no jump), works even when the history is shorter than the
  screen (so the top message in a 2–3 message chat is reachable), and is the
  target for the context menu and per-message actions. Plain `j`/`k` line
  scrolling keeps the cursor on screen (#124)
- Static WEBP stickers now render as small inline images (with transparency,
  borderless - no message bubble) in Kitty mode; animated (`.tgs`) and video
  (`.webm`) stickers keep the alt-emoji placeholder, as do all stickers outside
  Kitty mode (#103)
- Round video notes (кружочки) now render borderless too - the circular preview
  and play/duration overlay without the surrounding message bubble
- `photos.max_long_side_px` config option (default 800) caps a rendered inline
  image's long side in pixels (#125)

### Fixed

- A tall image could render taller than the chat pane, pushing the surrounding
  messages out of view. Inline images are now bounded - long side to a fixed
  pixel cap and height to at most 2/3 of the chat pane - preserving aspect ratio
  and re-evaluated on resize; block-art and Kitty render at the same size (#125)
- A newly arrived message could be clipped or left unreachable below the bottom
  of an open chat (only its top border visible, "can't scroll down"), surviving
  refresh and restart. The viewport height estimate under-counted forwarded
  messages, so it never scrolled fully to the new tail (#115)
- Multi-line and wrapping messages were under-measured (the estimate assumed
  perfect character packing while rendering uses word-wrap), which could also
  clip the newest message at the bottom of a chat (#115)
- Opening or playing a large document/video could crash the client with an
  out-of-memory error - the whole file was buffered in memory. Downloads now
  stream to a private temp file, bounded regardless of file size (#112)

## [1.3.1] - 2026-06-12

### Added

- Scroll position indicators on the folders, chat list, and chat panes: a thumb
  on the right border shows how far through the content you are, appearing only
  when a pane has more than fits on screen (#14)

### Fixed

- Incoming reactions on your own messages no longer flip them to "edited";
  Telegram's hidden-edit flag is now respected (#118)
- Returning from idle no longer fires a burst of desktop notifications for the
  backlog of caught-up messages; only genuinely fresh messages now notify (#123)

## [1.3.0] - 2026-06-11 - Mute-aware notifications, incoming edits & proxy support

### Added

- Chat list now shows muted (dim `×`) and manual-unread (`[•]`) indicators so
  these states are visible at a glance (#117)
- Connect through a system proxy via the `ALL_PROXY` environment variable
  (SOCKS5/HTTP) (#121)
- Messages edited on another client now update in place without a history
  reload (#42)

### Fixed

- Desktop notifications are no longer shown for muted chats or chats in the
  Archive folder (archived chats are now treated as muted)
- Mute/unmute performed on another device is now reflected at runtime, so muted
  chats stop notifying without needing an app restart
- In-place message updates (edits, reactions) no longer jump the scroll position
  when the message's height changes while viewing the latest messages
- Emoji reaction picker now responds to non-Latin keyboard layouts (e.g. the
  Russian `hjkl` navigation keys), matching the remap used everywhere else

## [1.2.0] - 2026-06-11 - Reliable updates and history scrolling

### Fixed

- Messages and updates keep arriving after the app has been idle for a long
  time, instead of silently stalling until restart (#119)
- Fixed history scrollback looping between two dates instead of loading older messages (#120)
