# tele

```
  _            _
 | |_    ___  | |   ___
 | __|  / _ \ | |  / _ \
 | |_  |  __/ | | |  __/
  \__|  \___| |_|  \___|
```

> A terminal-native Telegram client built for keyboard-driven workflows.

<p align="center"><a href="README.ru.md">🇷🇺 Русский</a> · <a href="README.zh-CN.md">🇨🇳 简体中文</a></p>

[![Release](https://img.shields.io/github/v/release/sorokin-vladimir/tele)](https://github.com/sorokin-vladimir/tele/releases)
[![Downloads](https://img.shields.io/github/downloads/sorokin-vladimir/tele/total?color=blue)](https://github.com/sorokin-vladimir/tele/releases)
[![License](https://img.shields.io/badge/license-GPL--3.0-green)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-lightgrey)](#installation)

<p align="center">
  <a href="#features">Features</a> •
  <a href="#command-line-and-ai-agents">Command line</a> •
  <a href="#installation">Installation</a> •
  <a href="#keybindings">Keybindings</a> •
  <a href="#roadmap">Roadmap</a> •
  <a href="#documentation">Docs</a>
</p>

---

![tele demo](./assets/demo.gif)

---

## Why `tele`?

Telegram Desktop, the web client and the mobile apps are built around the mouse.
If you live in the terminal, with Neovim, yazi, k9s or tmux, switching to a GUI messenger breaks your flow.

`tele` keeps Telegram in the terminal.
You drive it from the keyboard the way you drive lazygit, and it works over SSH.
At startup the background service and a window take about 50 MB of memory each, more once media is cached, where desktop clients take several hundred.
Its author uses it every day.

The same `tele` answers on the command line: you, or an AI agent you let run it, can list chats, read one and send a message without opening a window.

---

## Features

- **Keyboard first.**
  Vim-style navigation and a cursor that steps from message to message.
  The mouse is optional.
- **Notifications with no window open.**
  `tele daemon install` keeps the account connected from login.
- **One account, many windows.**
  A second `tele` joins the running one instead of connecting again.
- **Chats, groups, channels and forums**, with folders, replies, reactions, edits, forwards, and drafts synced with Telegram.
- **Rich messages** render headings, lists, tables, block quotes and detail blocks with their layout intact.
- **Photos inline** at full quality in kitty, Ghostty and iTerm2 3.7.0+, as block art everywhere else.
- **Voice messages play in the app**, with a waveform and a moving playhead.
- **Video, round notes (кружки) and GIFs** as inline previews.
  The selected GIF loops in place.
- **Albums.**
  Stage several files with `u` and send them as one album.
- **Proxies** as in the official clients: MTProto, fake-TLS included, or SOCKS5.
- **A command line** for reading and sending, and a guide for AI agents.
- **Themes** that switch between dark and light with your terminal.
  Eight ship in the binary.
- **One static binary.**
  No TDLib, no cgo, no runtime to install.

`tele` does not record voice or video and does not make calls: [why](docs/media.md#recording-is-out-of-scope).
Every media type in detail: [docs/media.md](docs/media.md).

---

## Command line and AI agents

Commands work on the account the running `tele` holds, a window or the service:

```sh
tele chats --unread          # the chats with unread messages
tele show me --limit 5       # the newest messages in Saved Messages
tele send me "buy milk"      # send, and wait until Telegram has it
```

Add `--json` to any of them for JSON Lines.
Every command: [docs/commands.md](docs/commands.md).
Exit codes and the JSON: [docs/cli.md](docs/cli.md).

`tele help agents` prints a guide for AI agents, written for the `tele` you have installed.
The `tele` skill points an agent to it.

<details>
<summary>Install the skill</summary>

| Agent              | Install the skill                                                                               |
| ------------------ | ----------------------------------------------------------------------------------------------- |
| Claude Code        | `/plugin install tele --marketplace sorokin-vladimir/tele`                                      |
| GitHub Copilot CLI | `copilot plugin marketplace add sorokin-vladimir/tele`, then `copilot plugin install tele@tele` |
| OpenAI Codex       | `npx skills add sorokin-vladimir/tele -a codex`                                                 |
| Cursor             | `npx skills add sorokin-vladimir/tele -a cursor`                                                |
| Gemini CLI         | `npx skills add sorokin-vladimir/tele -a gemini-cli`                                            |

On a Claude Code older than 2.1.275, add the marketplace first: `claude plugin marketplace add sorokin-vladimir/tele`, then `claude plugin install tele@tele`.
`npx skills add sorokin-vladimir/tele` with no `-a` asks which of the agents it knows to install into, OpenCode and others among them.

</details>

`cli.account_commands` decides how far commands may go: by default, `read`, they read and do not send, `all` lets them send as well, and `none` keeps them out.
[docs/cli.md](docs/cli.md#keeping-commands-out-of-your-chats)

---

## Compared to other terminal clients

Nearly every terminal Telegram client is built on TDLib, Telegram's C++ library, linked directly or through Python.
`tele` speaks MTProto itself via [gotd/td](https://github.com/gotd/td) and builds without cgo.

|                  | `tele`                                                  | [tgt](https://github.com/FedericoBruzzone/tgt)                                                     | [tg](https://github.com/paul-nameless/tg) · [tuigram](https://codeberg.org/Yehoslav/tuigram) |
| ---------------- | ------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Telegram backend | gotd/td, MTProto in pure Go                             | TDLib                                                                                              | TDLib via `python-telegram`                                                                   |
| What you install | one static binary                                       | `cargo install` plus TDLib; CMake for voice notes; `chafa` for inline images                       | Python 3.9+/3.10+ plus TDLib; `ffmpeg`, `terminal-notifier`, `urlview`, `ranger`/`fzf`        |
| Inline photos    | Kitty graphics protocol at full quality, block art      | `chafa` block art, behind an optional build feature                                                | an external viewer via mailcap                                                                |
| With no window   | a service from login; notifications with no window open | runs only while its terminal is open                                                               | runs only while its terminal is open                                                          |
| Windows          | binary, Scoop, winget                                   | supported                                                                                          | not practical                                                                                 |

`tele` also has what none of the three list: reactions, chat folders, album sending, inline previews for video, round notes and GIFs, and voice playback with no external player.

`tg` and `tuigram` record voice messages, which `tele` leaves out ([why](docs/media.md#recording-is-out-of-scope)), and support secret chats, which are on the [backlog](https://github.com/sorokin-vladimir/tele/issues/234).

Abandoned projects are left out: `TelegramTUI`, `arigram`, `tg-tui`, `Telegram-TUI`, `tg9` and `ithil`.

---

## Installation

### Any Unix (macOS · Linux · FreeBSD · OpenBSD · NetBSD) - one-liner

```sh
curl -sL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/scripts/install.sh | sh
```

The script detects your OS and architecture and installs the matching binary from the latest release.
Options:

```sh
# Latest beta (prerelease), installed as `tele-beta` so it coexists with stable:
curl -sL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/scripts/install.sh | sh -s -- --beta

# A specific version, or a custom install directory:
curl -sL .../install.sh | sh -s -- --version v1.9.0
curl -sL .../install.sh | PREFIX="$HOME/.local/bin" sh
```

On FreeBSD, desktop notifications go through the terminal (supported terminals only), and audio playback needs a running PulseAudio/PipeWire server.
Without them, that feature turns itself off without an error.

### macOS / Linux - Homebrew

```sh
brew install tele  # from homebrew/core
```

Or from `tele`'s own tap:

```sh
brew tap sorokin-vladimir/tap
brew trust sorokin-vladimir/tap
brew install sorokin-vladimir/tap/tele
```

Both formula names are written out in full on purpose.
Once the tap is tapped, a plain `brew install tele` picks the tap's formula and mentions it only in a `Warning: tele shadows homebrew/core/tele` line that is easy to scroll past.
The two differ in one way worth knowing about, described in [docs/app-key.md](docs/app-key.md#which-formula-is-which).

<details>
<summary>Beta channel</summary>

For the latest merged changes ahead of the weekly stable release, install the beta package from the same tap.
It ships as a separate `tele-beta` binary with its own config and state (`~/.config/tele-beta`), so it lives alongside a stable install:

```sh
brew tap sorokin-vladimir/tap
brew trust sorokin-vladimir/tap
brew install tele-beta
brew upgrade tele-beta   # pull newer betas as they are cut
```

Beta builds come from prerelease tags (`vX.Y.Z-beta.N`) and are published as GitHub prereleases, so they never show up as the "latest" release.
Run it with `tele-beta`.

</details>

### Other platforms

<details>
<summary>Linux - binary</summary>

```sh
curl -sL https://github.com/sorokin-vladimir/tele/releases/latest/download/tele-linux-amd64 \
  -o ~/.local/bin/tele && chmod +x ~/.local/bin/tele
```

For arm64: replace `amd64` with `arm64`.

</details>

<details>
<summary>Debian / Ubuntu / Mint - apt</summary>

```sh
sudo install -d -m 755 /etc/apt/keyrings
curl -fsSL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc \
  | sudo tee /etc/apt/keyrings/tele.asc > /dev/null
echo 'deb [signed-by=/etc/apt/keyrings/tele.asc] https://apt.fury.io/sorokin-vladimir/ * *' \
  | sudo tee /etc/apt/sources.list.d/tele.list > /dev/null
sudo chmod 644 /etc/apt/keyrings/tele.asc /etc/apt/sources.list.d/tele.list
sudo apt update && sudo apt install tele
```

</details>

<details>
<summary>Fedora / RHEL - dnf</summary>

```sh
sudo tee /etc/yum.repos.d/tele.repo > /dev/null <<'EOF'
[tele]
name=tele
baseurl=https://yum.fury.io/sorokin-vladimir/
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc
EOF
sudo chmod 644 /etc/yum.repos.d/tele.repo
sudo dnf install tele
```

dnf asks once whether to import the key: check its fingerprint against the one in [Checking a download](#checking-a-download).

</details>

<details>
<summary>openSUSE - zypper</summary>

```sh
sudo tee /etc/zypp/repos.d/tele.repo > /dev/null <<'EOF'
[tele]
name=tele
baseurl=https://yum.fury.io/sorokin-vladimir/
type=rpm-md
enabled=1
autorefresh=1
gpgcheck=1
repo_gpgcheck=1
pkg_gpgcheck=1
gpgkey=https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.asc
EOF
sudo chmod 644 /etc/zypp/repos.d/tele.repo
sudo zypper refresh && sudo zypper install tele
```

zypper asks once whether to trust the key: check its fingerprint against the one in [Checking a download](#checking-a-download).

</details>

<details>
<summary>Alpine - apk</summary>

`tele` is installed on Alpine as a signed package file, with no repository:

```sh
sudo curl -fsSL -o /etc/apk/keys/tele.rsa.pub \
  https://raw.githubusercontent.com/sorokin-vladimir/tele/main/keys/tele.rsa.pub
v=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/sorokin-vladimir/tele/releases/latest)
v=${v##*/v}
curl -fsSLO "https://github.com/sorokin-vladimir/tele/releases/download/v$v/tele_${v}_$(uname -m).apk"
sudo apk add "./tele_${v}_$(uname -m).apk"
```

To upgrade, run the last four lines again.

</details>

Added the apt, dnf or Alpine repository before 2.1.7?
That line installs `tele` with no check and will stop working: [docs/signed-packages.md](docs/signed-packages.md) says what to put in its place.

<details>
<summary>Windows - Scoop, winget or binary</summary>

With [Scoop](https://scoop.sh) or [winget](https://learn.microsoft.com/windows/package-manager/):

```powershell
scoop bucket add tele https://github.com/sorokin-vladimir/scoop-tele
scoop install tele
# or
winget install sorokin-vladimir.tele
```

Or download the executable with PowerShell (run as your normal user):

```powershell
$dir = "$Env:LOCALAPPDATA\Programs\tele"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
Invoke-WebRequest `
  -Uri "https://github.com/sorokin-vladimir/tele/releases/latest/download/tele-windows-amd64.exe" `
  -OutFile "$dir\tele.exe"
```

For arm64: replace `amd64` with `arm64`.
Add `$dir` to your `PATH` (or run `tele.exe` by full path) and launch it from any terminal.
A `.zip` containing `tele.exe` (`tele_windows_amd64.zip`) is also attached to every [release](https://github.com/sorokin-vladimir/tele/releases/latest).

Photos are block art on Windows for now: [docs/media.md](docs/media.md#photos-on-windows).

</details>

<details>
<summary>Nix / NixOS</summary>

`tele` ships a flake.
Try it without installing anything:

```sh
nix run github:sorokin-vladimir/tele
```

Or install it into your profile:

```sh
nix profile install github:sorokin-vladimir/tele
```

To pull it in as an input of your own flake (e.g. a NixOS configuration):

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    tele = {
      url = "github:sorokin-vladimir/tele";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };
}
```

Then, in your configuration:

```nix
environment.systemPackages = [
  inputs.tele.packages.${pkgs.system}.default
];
```

</details>

AUR and Snap packages are planned but not published yet.

### Checking a download

Every release carries `checksums.txt`, with the SHA-256 of every binary, archive and package in it, signed by the release workflow with [Sigstore](https://www.sigstore.dev/).
To check a file you downloaded, put it next to `checksums.txt` and `checksums.txt.sigstore.json` from the same release, and run:

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/sorokin-vladimir/tele/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
sha256sum --ignore-missing -c checksums.txt   # macOS: shasum -a 256 --ignore-missing -c checksums.txt
```

The first command shows that `checksums.txt` came from tele's release workflow, the second that your file matches it.

Each of those files also carries a build provenance attestation, which the [GitHub CLI](https://cli.github.com/) checks without `checksums.txt`:

```sh
gh attestation verify <file> --repo sorokin-vladimir/tele \
  --signer-workflow sorokin-vladimir/tele/.github/workflows/release.yml
```

It shows that the file was built by tele's release workflow, and from which commit.
Releases up to 2.1.4 have no attestation: check them with the commands above.

The `.rpm` packages and the apt and rpm repositories are signed with the key [`keys/tele.asc`](keys/tele.asc), fingerprint `746A 3203 DFCA 9ADC 057D  9AE6 B602 55C5 7AA7 34BA`.
The `.apk` packages are signed with [`keys/tele.rsa.pub`](keys/tele.rsa.pub).
Packages are signed from 2.1.6 on.

---

## Getting started

Run `tele` and scan the QR code it shows with Telegram on your phone, or log in with your phone number, the code Telegram sends you and your 2FA password, if you have one.
`tele` then asks once whether to keep running as a service.

The first launch, the service, the app key and upgrading from 1.11: [docs/getting-started.md](docs/getting-started.md)

---

## Keybindings

| Key                 | Action                                            |
| ------------------- | ------------------------------------------------- |
| `j` / `k`           | Navigate chats or select next / previous message  |
| `ctrl+j` / `ctrl+k` | Scroll messages                                   |
| `i`                 | Compose message                                   |
| `r`                 | Reply                                             |
| `e` / `d`           | Edit / delete message                             |
| `t`                 | React                                             |
| `f`                 | Forward message                                   |
| `u`                 | Attach a file to send (repeat to send an album)   |
| `o`                 | Open / view media (photo in viewer, video inline) |
| `O`                 | Open video in the external player                 |
| `p`                 | Play voice message in-app                         |
| `s`                 | Download the selected file                        |
| `y`                 | Copy the selected message                         |
| `V` / `m`           | Select a range / mark messages, `y` or `Y` copies |
| `/`                 | Search chats; in a chat, search its messages      |
| `g /`               | Search the messages of every chat                 |
| `space`             | Message context menu                              |
| `0` / `1` / `2`     | Focus panes                                       |
| `,`                 | Settings                                          |
| `g L`               | Log out                                           |
| `?`                 | Keyboard shortcuts                                |
| `q`                 | Quit                                              |

Full reference: [docs/keybindings.md](docs/keybindings.md)

---

## Configuration

Everything lives in `~/.config/tele/config.yml`.
Press `,` for the settings overlay: it lists every setting and writes your changes to the same file, keeping your comments.
[docs/configuration.md](docs/configuration.md)

`tele` holds a dark and a light theme and switches between them as your terminal background changes.
Eight themes ship in the binary, and your own are files that set only the colours they change.
[docs/themes.md](docs/themes.md)

Every key can be rebound per context, chords included, in the `keybindings:` section of the config.
[docs/keybindings.md](docs/keybindings.md#customizing-keybindings)

---

## Roadmap

Planned work lives on the public [**project board**](https://github.com/users/sorokin-vladimir/projects/2), grouped into [milestones](https://github.com/sorokin-vladimir/tele/milestones).
Milestones track minor lines (`v1.11`, `v2.0`, …); patch releases ship incrementally within a line as fixes land.

| Release             | Focus                                                                                                                                                                                                                                    |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `v1.11` _(done)_    | Settings & people: in-app settings overlay, user profile overlay, avatars, themes shipped inside the binary, plus the distribution and audit gaps left behind                                                                            |
| `v2.0` _(done)_     | Single owner of the Telegram connection: windows that join one `tele`, a service that keeps it running at login, notifications with no window open, one budget for calls to Telegram; in 2.0.1, commands that list chats and topics, read a chat and send to it, and a guide for AI agents |
| `v2.1`              | Rendering and layout: rich messages (tables, headings, lists), names with emoji drawn at their real width, a focused pane that takes the whole screen, an emoji picker in the composer; message search in a chat or everywhere, in a window and on the command line, and opening a chat at any message, however old |
| `v2.2`              | More of the command line: logging in, sending files and reactions, following a chat as messages arrive                                                                                                                                  |
| `Backlog`           | Power-user & platform: search filters (sender, type, date, archive) and paging, command palette, scheduled sending, bot commands & inline keyboards, secret chats, polls, extended vim motions, notification click routing |

Work is also categorized by theme (Security & Reliability, Architecture & Performance, Feature Completeness, Power User & Polish) via the board's **Theme** field.

---

## Build from source

Requires Go 1.26+.
The binary this produces carries the shared app key described in [docs/app-key.md](docs/app-key.md), so it runs without you registering anything:

```sh
git clone https://github.com/sorokin-vladimir/tele
cd tele
go build -o tele ./cmd/tele/
```

Building with your own app key, the `nix develop` shell and the flake's `vendorHash`: [docs/development.md](docs/development.md)

---

## Documentation

- [Getting started](docs/getting-started.md): the first launch, the service, the app key, upgrading from 1.11
- [Commands](docs/commands.md): every command and its flags
- [Command line](docs/cli.md): what commands exit with, their JSON, and how they are named
- [Configuration](docs/configuration.md): the config file, the settings overlay, notifications, photo and avatar caches
- [Keybindings](docs/keybindings.md): every key by context, and how to rebind them
- [Themes](docs/themes.md): theme slots, writing your own, every color token
- [Media](docs/media.md): inline photos, voice playback, video, GIFs, sending files
- [App key](docs/app-key.md): what it is, and what to do when Telegram blocks it
- [Development](docs/development.md): building from source, the Nix flake
- [Contributing](.github/CONTRIBUTING.md): how to propose a change

---

## License

GPL-3.0: free to use and fork; derivative works must remain open-source.

---

Built with:

- [gotd/td](https://github.com/gotd/td)
- [bubbletea](https://github.com/charmbracelet/bubbletea)
- [lipgloss](https://github.com/charmbracelet/lipgloss)
- inspired by [lazygit](https://github.com/jesseduffield/lazygit)
