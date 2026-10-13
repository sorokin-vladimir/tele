package config

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/viper"

	"github.com/sorokin-vladimir/tele/internal/proxy"
	"github.com/sorokin-vladimir/tele/internal/settings"
)

// proxyPrefix marks the keys that are judged by internal/proxy rather than by
// the machinery every other setting goes through.
const proxyPrefix = "proxy."

// registry declares every setting kept in the config file, in the order a
// person meets them - the order of the file itself, so a row on screen and a
// key in the file are found the same way.
//
// This list is written by hand rather than derived from Config. Reflection over
// the struct yields the key path, the Go type and the nesting, and none of the
// rest: that toasts.error_zone accepts exactly three strings, that
// disk_cache_size is bytes and belongs on screen in megabytes, that
// history_limit takes hold at the next history fetch rather than at once. What
// reflection is kept for is noticing a field nobody has described - see
// TestRegistry_CoversEveryConfigField and ADR 0008.
var registry = []settings.Entry{
	{
		Key:      "telegram.api_id",
		Process:  settings.Host,
		Group:    "telegram",
		Label:    "API ID",
		Help:     "The application this client signs in as, issued at my.telegram.org. Changing it is signing in as a different application, not editing a value.",
		Widget:   settings.Text,
		Applies:  settings.Startup,
		ReadOnly: true,
	},
	{
		Key:      "telegram.api_hash",
		Process:  settings.Host,
		Group:    "telegram",
		Label:    "API hash",
		Help:     "The secret paired with the API ID. It is shown masked because it is a credential and this screen ends up in recordings.",
		Widget:   settings.Text,
		Applies:  settings.Startup,
		ReadOnly: true,
		Secret:   true,
	},
	{
		Key:      "telegram.session_file",
		Process:  settings.Host,
		Group:    "telegram",
		Label:    "Session file",
		Help:     "Where the signed-in session is kept. Derived from the state directory unless the config pinned a path of its own; deprecated in favour of state_dir.",
		Widget:   settings.Text,
		Applies:  settings.Startup,
		ReadOnly: true,
	},
	{
		Key:     "proxy.type",
		Process: settings.Host,
		Group:   "proxy",
		Label:   "Proxy",
		Help:    "How tele reaches Telegram. auto leaves that to the ALL_PROXY environment variable, which is deprecated; direct puts nothing in between and ignores the variable; mtproto and socks5 use the proxy named below. Every connection takes it, media included.",
		Widget:  settings.Choice,
		Applies: settings.Startup,
		Choices: proxy.Types(),
	},
	{
		Key:     "proxy.server",
		Process: settings.Host,
		Group:   "proxy",
		Label:   "Proxy server",
		Help:    "The host the proxy answers on. Read by the mtproto and socks5 types; under any other type it is read by nothing, which tele says at launch rather than leaving you to believe it is in use.",
		Widget:  settings.Text,
		Applies: settings.Startup,
	},
	{
		Key:     "proxy.port",
		Process: settings.Host,
		Group:   "proxy",
		Label:   "Proxy port",
		Help:    "The port the proxy answers on. Zero is not a port: it is what the file says when no proxy is configured, and a type that dials somebody is refused without a real one.",
		// Zero is legal here and only here, because it is how absence is
		// spelled for a number. What makes it legal in the file is not what
		// makes it usable: proxy.Parse wants 1 to 65535 the moment the type
		// names a proxy to dial.
		Widget:  settings.Number,
		Applies: settings.Startup,
		Min:     0,
		Max:     65535,
	},
	{
		Key:     "proxy.secret",
		Process: settings.Host,
		Group:   "proxy",
		Label:   "Proxy secret",
		Help:    "What an mtproto proxy asks a client to prove it knows, written the way the proxy published it - hex or base64url, both are read. It is shown masked because it is a credential and this screen ends up in recordings.",
		Widget:  settings.Text,
		Applies: settings.Startup,
		Secret:  true,
	},
	{
		Key:     "proxy.username",
		Process: settings.Host,
		Group:   "proxy",
		Label:   "Proxy username",
		Help:    "Who tele says it is to a socks5 proxy that asks. A proxy is given a username and a password together or neither of them.",
		Widget:  settings.Text,
		Applies: settings.Startup,
	},
	{
		Key:     "proxy.password",
		Process: settings.Host,
		Group:   "proxy",
		Label:   "Proxy password",
		Help:    "The password paired with the proxy username. Masked for the same reason the API hash is.",
		Widget:  settings.Text,
		Applies: settings.Startup,
		Secret:  true,
	},
	{
		Key:     "state_dir",
		Process: settings.Host,
		// The file's root has no section name. The overlay titles this group
		// after the file itself.
		Group:    "",
		Label:    "State directory",
		Help:     "Where this account's state lives: the session, the local database and the lock that keeps a second instance out. Moving it is an account migration - files move and the session reopens - so it is a decision of its own rather than a field in a list.",
		Widget:   settings.Text,
		Applies:  settings.Startup,
		ReadOnly: true,
	},
	{
		Key:     "ui.history_limit",
		Process: settings.Host,
		Group:   "ui",
		Label:   "History limit",
		Help:    "How many messages are asked for when a chat is opened or scrolled back. What is already loaded stays loaded; the new value is what the next fetch asks for.",
		Widget:  settings.Number,
		Applies: settings.NextUse,
		Unit:    "messages",
		Min:     1,
		Max:     500,
	},
	{
		Key:     "ui.confirm_quit",
		Process: settings.Client,
		Group:   "ui",
		Label:   "Confirm before quitting",
		Help:    "Whether q, ctrl+c and ctrl+q ask before closing tele. Off quits at once, as it always has. Read at the key press, so the change takes hold immediately.",
		Widget:  settings.Toggle,
		Applies: settings.Immediate,
	},
	{
		Key:     "ui.mouse_scroll_lines",
		Process: settings.Client,
		Group:   "ui",
		Label:   "Mouse scroll step",
		Help:    "How many lines one notch of the mouse wheel scrolls the message view. The arrow keys always move one line, and the chat list and a forum's topic list move one row per notch. Raise it if a notch feels slow, or lower it to 1 to make the wheel as fine as the keys.",
		Widget:  settings.Number,
		Applies: settings.Immediate,
		Unit:    "lines",
		Min:     1,
		Max:     20,
	},
	{
		// Last of the ui keys, where every template tele has ever written puts
		// it, so the overlay and the file read in the same order.
		Key:     "ui.theme",
		Process: settings.Client,
		Group:   "ui",
		Label:   "Theme",
		Help:    "The theme to use. A name uses that theme against either terminal background; a dark/light pair uses one per background. Kept in the spelling you wrote: naming one theme stays one row, naming a pair stays two.",
		Widget:  settings.Text,
		Applies: settings.Immediate,
		Slots:   []string{"dark", "light"},
	},
	{
		Key:     "ui.notifications.desktop",
		Process: settings.Host,
		Group:   "ui.notifications",
		Label:   "Desktop notifications",
		Help:    "Whether a notification is handed to the operating system, where it outlives tele not being on screen. Off leaves the in-app toast alone, and neither switch touches the chat list: the row still highlights and moves up.",
		Widget:  settings.Toggle,
		Applies: settings.Immediate,
	},
	{
		Key:     "ui.notifications.toast",
		Process: settings.Client,
		Group:   "ui.notifications",
		Label:   "In-app toasts",
		Help:    "Whether a notification is drawn in a corner of tele's own window. Errors and confirmations still appear: this silences the interruption, not the reports.",
		Widget:  settings.Toggle,
		Applies: settings.Immediate,
	},
	{
		Key:     "ui.notifications.preview",
		Process: settings.Host,
		Group:   "ui.notifications",
		Label:   "Notification preview",
		Help:    "Whether a notification carries the message text, in the desktop notification and the toast alike - the text is rendered once and both are given the same one. Off sends the sender's name and nothing else.",
		Widget:  settings.Toggle,
		Applies: settings.Immediate,
	},
	{
		Key:     "ui.toasts.error_zone",
		Process: settings.Client,
		Group:   "ui.toasts",
		Label:   "Error zone",
		Help:    "The corner errors appear in. The bottom-left corner is not offered: it is kept for the key-press overlay.",
		Widget:  settings.Choice,
		Applies: settings.Immediate,
		// The bottom-left corner is spoken for: it is where the demo mode's
		// key-press visualiser goes (#83). Offering it here would let a person
		// send their toasts to a corner nothing draws them in.
		Choices: []string{"bottom-right", "top-right"},
	},
	{
		Key:     "ui.toasts.notify_zone",
		Process: settings.Client,
		Group:   "ui.toasts",
		Label:   "Notification zone",
		Help:    "The corner notifications appear in. The same corner as errors is allowed; they then stack together. The bottom-left corner is not offered: it is kept for the key-press overlay.",
		Widget:  settings.Choice,
		Applies: settings.Immediate,
		Choices: []string{"bottom-right", "top-right"},
	},
	{
		Key:     "ui.toasts.max_visible",
		Process: settings.Client,
		Group:   "ui.toasts",
		Label:   "Max visible",
		Help:    "How many toasts a corner shows at once. The rest are counted rather than drawn.",
		Widget:  settings.Number,
		Applies: settings.Immediate,
		Unit:    "toasts",
		Min:     1,
		Max:     10,
	},
	{
		Key:     "photos.eager_full_quality",
		Process: settings.Client,
		Group:   "photos",
		Label:   "Eager full quality",
		Help:    "Whether opening a chat fetches full-resolution photos in the background, so opening one is instant at the cost of traffic.",
		Widget:  settings.Toggle,
		Applies: settings.Immediate,
	},
	{
		Key:     "photos.mode",
		Process: settings.Client,
		Group:   "photos",
		Label:   "Image mode",
		Help:    "How images are drawn: auto picks Kitty graphics when the terminal supports them and block art otherwise. Read once at startup, because the renderer and everything already transmitted to the terminal are chosen from it.",
		Widget:  settings.Choice,
		Applies: settings.Startup,
		Choices: []string{"auto", "kitty", "blocks"},
	},
	{
		Key:     "photos.kitty_placement_cap",
		Process: settings.Client,
		Group:   "photos",
		Label:   "Kitty placement cap",
		Help:    "How many Kitty image placements stay on the terminal at once. A whole heavy chat exceeds the terminal's own limit and corrupts placements, so only on-screen images and a few recently scrolled past stay transmitted. Lower it if images still corrupt.",
		Widget:  settings.Number,
		Applies: settings.NextUse,
		Unit:    "placements",
		Min:     1,
		Max:     256,
	},
	{
		Key:     "photos.max_long_side_px",
		Process: settings.Client,
		Group:   "photos",
		Label:   "Max long side",
		Help:    "The longest side a rendered inline image is drawn at. Height is additionally bounded to a fraction of the chat pane. What is already drawn keeps the size it was drawn at.",
		Widget:  settings.Number,
		Applies: settings.NextUse,
		Unit:    "px",
		Min:     64,
		Max:     4096,
	},
	{
		Key:     "photos.disk_cache_size",
		Process: settings.Host,
		Group:   "photos",
		Label:   "Media cache size",
		Help:    "How much of the on-disk media cache is kept between runs, so a chat re-renders its images instantly on restart. Zero keeps nothing: the cache moves into a temporary directory and is deleted on exit.",
		Widget:  settings.Bytes,
		Applies: settings.Startup,
		Min:     0,
	},
	{
		Key:     "avatars.disk_cache_size",
		Process: settings.Host,
		Group:   "avatars",
		Label:   "Avatar cache size",
		Help:    "How much of the on-disk avatar cache is kept between runs. Budgeted apart from chat media so a scrolling session cannot evict the faces of people you talk to.",
		Widget:  settings.Bytes,
		Applies: settings.Startup,
		Min:     0,
	},
	{
		Key:     "cli.name_width",
		Process: settings.Client,
		Group:   "cli",
		Label:   "Name width",
		Help:    "How many columns a command gives a name or title before cutting it short: a sender's in tele show, a chat's or a topic's in tele chats and tele topics. What follows a name starts after the widest one shown, so one long name would push it all to the right.",
		Widget:  settings.Number,
		Applies: settings.NextUse,
		Unit:    "columns",
		Min:     4,
		Max:     60,
	},
	{
		Key:     "cli.list_limit",
		Process: settings.Client,
		Group:   "cli",
		Label:   "List limit",
		Help:    "How many rows tele chats and tele topics print as text when no --limit is given. 0 prints them all. Does not affect --json or tele show.",
		Widget:  settings.Number,
		Applies: settings.NextUse,
		Unit:    "rows",
		Min:     0,
	},
	{
		Key:     "cli.account_commands",
		Process: settings.Host,
		Group:   "cli",
		Label:   "Account commands",
		Help:    "What tele chats, tele topics, tele show and tele send may do with your chats. all: everything. read, the default: list and show, and change nothing, so no sending and no marking read. none: nothing at all. What is not allowed exits 7, so a script or an AI agent allowed to run tele cannot go further through it. It does not stop a program that reads the state directory itself.",
		Widget:  settings.Choice,
		Applies: settings.Immediate,
		Choices: []string{"all", "read", "none"},
	},
}

// excluded names a field of Config that is deliberately not a setting, and says
// why. It is part of the contract rather than an escape hatch: a field lands
// here with a reason, and a reason is expected to name an issue.
type excluded struct {
	Key    string
	Reason string
}

var exclusions = []excluded{
	{
		Key: "ui.date_format",
		Reason: "Read by nothing: the key is parsed into Config and dropped, and message timestamps use a hardcoded layout. " +
			"Declaring it would put a knob on screen that turns nothing. Implemented by #238, and this exclusion goes when it is.",
	},
	{
		Key: "keybindings",
		Reason: "Open by construction - the entries are whatever the user wrote - so there is no fixed list to declare. " +
			"Rebinding is also a different interaction from every widget here: capture a chord, report a collision, show the default it overrides. " +
			"Shown read-only in the overlay; edited by #241.",
	},
}

// repairIllegal checks every editable setting against its declaration and puts
// a value the app will not accept back to its default, before anything is
// unmarshalled into Config.
//
// Legality is declared once and used twice. The overlay refuses an illegal
// value at the widget; this refuses the same value in the file. Otherwise the
// two disagree, and the promise that editing by hand and editing in the overlay
// are the same act is only true for values that happen to be legal.
//
// It repairs rather than refuses to start: one wrong key should not keep a
// person out of their messages. What it replaces is a silent fallback deep in
// the UI, where the value was quietly swapped and nobody was told.
func repairIllegal(v *viper.Viper) []Warning {
	defaults := defaultValues()
	var warns []Warning
	for _, e := range registry {
		if e.ReadOnly {
			continue
		}
		// The proxy section is not repaired. Repair puts an illegal value back
		// to its default, and for a route that default is a direct connection
		// to Telegram - the one outcome somebody writing this section is
		// working to avoid. It refuses in Load instead (ADR 0017).
		if strings.HasPrefix(e.Key, proxyPrefix) {
			continue
		}
		err := e.Validate(v.Get(e.Key))
		if err == nil {
			continue
		}
		def, ok := defaults[e.Key]
		if !ok {
			// No default to fall back to. Say so and leave the value alone;
			// whatever reads it is where the fallback lives.
			warns = append(warns, Warning{Text: fmt.Sprintf("%s: %v; ignored", e.Key, err), Process: e.Process})
			continue
		}
		v.Set(e.Key, def)
		warns = append(warns, Warning{Text: fmt.Sprintf("%s: %v; using %v instead", e.Key, err, def), Process: e.Process})
	}
	return warns
}

// namedInFile records which declared settings the file itself names. A setting
// the file does not name is at its default, which the overlay says out loud so
// that a value nobody chose does not read as a choice.
//
// Asked while the file is open. Comparing a value with its default afterwards
// would answer a different question: somebody who wrote the default explicitly
// chose it, and telling them they did not would be wrong.
func namedInFile(v *viper.Viper) map[string]bool {
	named := make(map[string]bool, len(registry))
	for _, e := range registry {
		if v.InConfig(e.Key) {
			named[e.Key] = true
		}
	}
	return named
}

// Settings returns the declared settings kept in the config file, in display
// order. The entries must be treated as read-only.
func Settings() []settings.Entry { return slices.Clone(registry) }

// Setting returns the declaration for a key.
func Setting(key string) (settings.Entry, bool) {
	i := slices.IndexFunc(registry, func(e settings.Entry) bool { return e.Key == key })
	if i < 0 {
		return settings.Entry{}, false
	}
	return registry[i], true
}

// settingFor returns the declaration a key is judged by: its own, or - for a
// slot of a setting written as a mapping, like ui.theme.dark - its parent's. A
// slot has no declaration of its own because it has no field of its own, so the
// setting it belongs to is what says whether it is legal.
func settingFor(key string) (settings.Entry, bool) {
	if e, ok := Setting(key); ok {
		return e, true
	}
	cut := strings.LastIndex(key, ".")
	if cut < 0 {
		return settings.Entry{}, false
	}
	e, ok := Setting(key[:cut])
	if !ok || !slices.Contains(e.Slots, key[cut+1:]) {
		return settings.Entry{}, false
	}
	return e, true
}
