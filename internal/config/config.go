package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"

	"github.com/sorokin-vladimir/tele/internal/proxy"
	"github.com/sorokin-vladimir/tele/internal/settings"
)

type TelegramConfig struct {
	APIID       int    `mapstructure:"api_id"`
	APIHash     string `mapstructure:"api_hash"`
	SessionFile string `mapstructure:"session_file"`
}

// ThemeSlots names the theme to use against each terminal background. An empty
// name means the built-in for that slot.
type ThemeSlots struct {
	Dark, Light string
}

// themesDirName is the directory, alongside the config file, that theme files
// are read from.
const themesDirName = "themes"

type UIConfig struct {
	// Theme is kept as written because its two spellings mean different things:
	// a name puts that theme in both slots, a map fills the slots it names. Read
	// ThemeSlots instead; resolveTheme fills it.
	Theme         any                 `mapstructure:"theme"`
	ThemeSlots    ThemeSlots          `mapstructure:"-"`
	DateFormat    string              `mapstructure:"date_format"`
	HistoryLimit  int                 `mapstructure:"history_limit"`
	ConfirmQuit   bool                `mapstructure:"confirm_quit"`
	Notifications NotificationsConfig `mapstructure:"notifications"`
	Toasts        ToastsConfig        `mapstructure:"toasts"`
}

// NotificationsConfig governs the one decision that an event deserves the
// person's attention: which sinks carry it, and how much it says. Desktop and
// Toast are the two sinks and are switched independently, because one of them
// is reachable by the platform's own tooling and the other is not (#249). Both
// gates live at the fork in the owner, never at the sink that draws — see ADR
// 0013.
//
// Neither reaches the chat list. A row still highlights and takes its new place
// with both switched off: that is the message arriving, not an interruption.
type NotificationsConfig struct {
	// Desktop hands the notification to the operating system's notification
	// service, where it outlives tele not being on screen.
	Desktop bool `mapstructure:"desktop"`
	// Toast draws the notification in a corner of tele's own window. Errors,
	// warnings and confirmations are unaffected: silencing an interruption is
	// not silencing a report that something went wrong.
	Toast bool `mapstructure:"toast"`
	// Preview includes the message text in the notification. It reaches both
	// sinks, because the body is rendered once and handed to each unchanged:
	// off sends the sender's name and nothing else to the desktop and to the
	// toast alike. Set false to keep message text out of places that persist it
	// (#80).
	Preview bool `mapstructure:"preview"`
}

// ToastsConfig controls the floating toast component (#87). Zone strings are
// "bottom-right" or "top-right"; unknown values fall back to the default at the
// UI layer. ZoneBottomLeft exists as a position but is not one of them: that
// corner is kept for the key-press overlay (#83), so nothing offers it and
// writing it here lands in the default.
type ToastsConfig struct {
	ErrorZone  string `mapstructure:"error_zone"`
	NotifyZone string `mapstructure:"notify_zone"`
	MaxVisible int    `mapstructure:"max_visible"`
}

type PhotosConfig struct {
	EagerFullQuality bool   `mapstructure:"eager_full_quality"`
	Mode             string `mapstructure:"mode"` // auto | kitty | blocks
	// KittyPlacementCap bounds how many Kitty image placements are kept on the
	// terminal at once. Transmitting an entire heavy chat exceeds the terminal's
	// limit and corrupts placements, so only on-screen images (plus a few
	// recently scrolled-past) stay transmitted. Lower it if images still corrupt.
	KittyPlacementCap int `mapstructure:"kitty_placement_cap"`
	// MaxLongSidePx caps a rendered inline image's long side in pixels (mirrors
	// the desktop client's fixed media ceiling). Height is additionally bounded
	// to a fraction of the chat pane. Raise it for larger inline images.
	MaxLongSidePx int `mapstructure:"max_long_side_px"`
	// DiskCacheSize bounds the on-disk media cache in bytes. Fetched thumbnails,
	// stickers and voice notes are cached per account under the user cache
	// directory, so a chat re-renders its images instantly on restart. 0 means
	// keep nothing between runs: the cache moves into the process's temp
	// directory under a fixed bound and is deleted on exit. See issues #174 and
	// #196.
	DiskCacheSize int64 `mapstructure:"disk_cache_size"`
}

// AvatarsConfig controls people's pictures. It is separate from PhotosConfig
// because an avatar and a photo in a chat share nothing but being an image: an
// avatar is bounded in size, belongs to a person, and is fetched over and over
// for the same handful of people, so it gets its own budget rather than
// competing with scrolled-past video thumbnails (#223, ADR 0007).
// CLIConfig is how the commands print what they answer with (#181).
type CLIConfig struct {
	// NameWidth is how many columns a command gives a name or title before
	// cutting it short: a sender's in `tele show`, a chat's or topic's in the
	// listings. One long name would push everything after it to the right.
	NameWidth int `mapstructure:"name_width"`
	// ListLimit is how many rows `tele chats` and `tele topics` print as text
	// when no `--limit` is given. 0 prints them all (#329).
	ListLimit int `mapstructure:"list_limit"`
	// AccountCommands is what commands may do with the account: all, read
	// (list and show, change nothing) or none. It is the host's, since a
	// command could be given another config, and it stops tele's own command
	// line only, not a program that reads the state directory (#181).
	AccountCommands string `mapstructure:"account_commands"`
}

type AvatarsConfig struct {
	// DiskCacheSize bounds the on-disk avatar cache in bytes. An avatar is
	// fetched at Telegram's big size (ADR 0011), around a hundred kilobytes, so
	// the default holds more people than a chat list shows in a sitting rather
	// than the several hundred it held when the picture was small.
	// 0 means keep nothing between runs, exactly as in
	// PhotosConfig: the cache moves into the process's temp directory under a
	// fixed bound and is deleted on exit.
	DiskCacheSize int64 `mapstructure:"disk_cache_size"`
}

type Config struct {
	Telegram TelegramConfig `mapstructure:"telegram"`
	// Proxy is how tele reaches Telegram. Its type lives in internal/proxy
	// together with what judges it: unlike every other section, an unreadable
	// one stops the start rather than falling back to its default, and the
	// reason is that its default is a direct connection (ADR 0017).
	Proxy       proxy.Config              `mapstructure:"proxy"`
	UI          UIConfig                  `mapstructure:"ui"`
	Photos      PhotosConfig              `mapstructure:"photos"`
	Avatars     AvatarsConfig             `mapstructure:"avatars"`
	CLI         CLIConfig                 `mapstructure:"cli"`
	Keybindings map[string]map[string]any `mapstructure:"keybindings"`

	// StateDir holds one account's state: the session, the SQLite database and
	// the ownership lock. See resolveState for how it is chosen.
	StateDir string `mapstructure:"state_dir"`

	// ThemesDir holds the user's theme files. It sits beside the config rather
	// than in the state directory: a theme is something you edit, like the
	// config, not something the app maintains.
	ThemesDir string `mapstructure:"-"`

	// SessionPinned reports that telegram.session_file named a deliberate
	// location. The caller must not migrate files away from it.
	SessionPinned bool `mapstructure:"-"`

	// Warnings collects non-fatal config notices for the caller to log, in the
	// same spirit as keys.MergeOverrides.
	Warnings []Warning `mapstructure:"-"`

	// named records which settings the file itself names, as opposed to holding
	// their default. It is what lets a setting be shown as "default" rather than
	// as a choice somebody made, and it can only be known while the file is
	// open, which is why it is captured here rather than worked out later.
	named map[string]bool
}

// Warning is a non-fatal config notice.
//
// Most describe something that is still wrong — a theme that is not there, a
// color that did not parse — and belong on screen every launch, because every
// launch they are still true.
//
// One carrying an ID does not: it describes a key that is merely dead, where
// acting on it changes nothing and only tidies the file. Repeating that at every
// launch is nagging, so the ID keys a seen-state and it is shown once.
//
// Process is whose setting it is about. The host and a client read the same
// file, and each reports only the warnings about its own settings, so a tele
// that is both says each one once (#315).
type Warning struct {
	Text    string
	ID      string
	Process settings.Process
}

// warn records a warning about one of p's settings, shown at every launch.
func (c *Config) warn(p settings.Process, format string, args ...any) {
	c.Warnings = append(c.Warnings, Warning{Text: fmt.Sprintf(format, args...), Process: p})
}

// warnOnce records a warning about one of p's settings, shown only until the
// user has seen it.
func (c *Config) warnOnce(p settings.Process, id, format string, args ...any) {
	c.Warnings = append(c.Warnings, Warning{Text: fmt.Sprintf(format, args...), ID: id, Process: p})
}

// Load reads the config at path. defaultStateDir is the platform state
// directory, used when the config names none.
func Load(path, defaultStateDir string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	setDefaults(v)
	if err := readConfig(v, path); err != nil {
		return nil, err
	}
	repairs := repairIllegal(v)
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	cfg.Warnings = append(cfg.Warnings, repairs...)
	if err := cfg.resolveProxy(path); err != nil {
		return nil, err
	}
	cfg.named = namedInFile(v)
	cfg.resolveNotifications(v)
	cfg.resolveState(defaultStateDir)
	cfg.ThemesDir = filepath.Join(filepath.Dir(path), themesDirName)
	cfg.resolveTheme()
	cfg.resolveDateFormat()
	return &cfg, nil
}

// DefaultDateFormat is the layout a message's time is drawn with when
// ui.date_format names none, or names one that shows no time.
const DefaultDateFormat = "15:04"

// resolveDateFormat refuses a ui.date_format that holds no time element. Go
// reads a layout by its parts of Mon Jan 2 15:04:05 2006, and a layout with
// none of them formats every moment back to itself: "hello" would be stamped
// on every message. Formatting a date and finding the layout unchanged is how
// such a layout is told apart. The date differs from the reference moment in
// every part, so any one element in the layout changes the result.
func (c *Config) resolveDateFormat() {
	layout := c.UI.DateFormat
	if layout == "" {
		c.UI.DateFormat = DefaultDateFormat
		return
	}
	probe := time.Date(2023, time.November, 18, 14, 7, 9, 0, time.UTC)
	if probe.Format(layout) == layout {
		c.warn(settings.Client, "ui.date_format %q shows no part of a time; using %s instead", layout, DefaultDateFormat)
		c.UI.DateFormat = DefaultDateFormat
	}
}

// readConfig reads the file at path into v while no edit is replacing it.
//
// A directory the lock file cannot be made in is one no edit can rename a file
// into either, so the file is read without the lock there rather than refused:
// a config a system configuration manages is read-only and must still load. A
// directory that does not exist is ReadInConfig's to report.
func readConfig(v *viper.Viper, path string) error {
	if unlock, err := lockEdits(path); err == nil {
		defer unlock()
	}
	return v.ReadInConfig()
}

// resolveProxy is the one section that can stop a config from loading.
//
// Everything else in the file is repaired to its default and reported, because
// one wrong key should not keep somebody out of their messages. A proxy cannot
// be: the default it would fall back to is a direct connection to Telegram,
// which is what the section was written to avoid, and the report would be one
// warning line among the theme notices (ADR 0017).
//
// The message carries all three things its reader needs and fits on one line,
// because it is read in two places: on a terminal by somebody whose tele did
// not start, and in a toast by somebody whose reload was refused.
func (c *Config) resolveProxy(path string) error {
	if _, err := proxy.Parse(c.Proxy); err != nil {
		return fmt.Errorf("%w (in %s; set proxy.type: direct to connect without a proxy)", err, path)
	}
	for _, n := range proxy.Notices(c.Proxy) {
		if n.ID == "" {
			c.warn(settings.Host, "%s", n.Text)
			continue
		}
		c.warnOnce(settings.Host, n.ID, "%s", n.Text)
	}
	return nil
}

// legacyThemeName is the value shipped in every config tele has ever written. It
// named a family holding both a dark and a light palette; themes no longer come
// in pairs, so nothing resolves by it and it is read as "leave both slots
// alone" — which is exactly what it used to do.
const legacyThemeName = "default"

// resolveTheme reads ui.theme, which is either a theme name or a map naming one
// per slot:
//
//	theme: gruvbox-dark          # this theme against either background
//	theme: {dark: g, light: s}   # one per background
//	theme: {dark: g}             # dark from g, light stays built-in
//
// The spelling carries the intent, so nothing has to be guessed. A bare name
// filling both slots is what makes "follow the terminal" need no off switch:
// both slots are always filled, and naming one theme fills them with the same
// one.
func (c *Config) resolveTheme() {
	switch v := c.UI.Theme.(type) {
	case nil:
		return
	case string:
		name := c.themeName(v)
		c.UI.ThemeSlots = ThemeSlots{Dark: name, Light: name}
	case map[string]any:
		for key, raw := range v {
			name, ok := raw.(string)
			if !ok {
				c.warn(settings.Client, "ui.theme.%s must be a theme name; ignored", key)
				continue
			}
			switch strings.ToLower(strings.TrimSpace(key)) {
			case "dark":
				c.UI.ThemeSlots.Dark = c.themeName(name)
			case "light":
				c.UI.ThemeSlots.Light = c.themeName(name)
			default:
				c.warn(settings.Client, "ui.theme has no slot %q; the slots are dark and light", key)
			}
		}
	default:
		c.warn(settings.Client, "ui.theme must be a theme name or a map of dark/light; ignored")
	}
}

// themeName normalizes one name out of ui.theme, turning the retired "default"
// into the empty name that means the built-in.
func (c *Config) themeName(s string) string {
	name := strings.TrimSpace(s)
	if name == "" {
		return ""
	}
	if strings.EqualFold(name, legacyThemeName) {
		// Shown once: the config already behaves the way it always did, and the
		// only thing left to do is delete a line. Nagging about that every
		// launch would be worse than the dead line itself.
		c.warnOnce(settings.Client, "config.ui.theme.default",
			`ui.theme: "default" is no longer a theme name and is ignored — the built-in themes are tele-dark and tele-light. Nothing has changed for you; you can delete the line. See docs/themes.md`)
		return ""
	}
	return name
}

// deprecatedNotificationPreview is where the message-text switch lived before
// the notification settings became a group of their own. It is read for as long
// as configs written by older builds are still out there.
const deprecatedNotificationPreview = "ui.notification_preview"

// resolveNotifications carries the old spelling of the preview switch into the
// group that replaced it. The new key outranks the old one when a file names
// both, which is how state_dir already outranks telegram.session_file: one
// spelling is canonical and the other is a leftover, rather than the two
// racing.
//
// Both notices are shown once. Neither describes something that is still wrong
// — the config behaves as it always did — so what is left to do is tidy a line,
// and saying so at every launch would be nagging.
func (c *Config) resolveNotifications(v *viper.Viper) {
	if !v.InConfig(deprecatedNotificationPreview) {
		return
	}
	if v.InConfig("ui.notifications.preview") {
		c.warnOnce(settings.Host, "config.ui.notification_preview.ignored",
			"ui.notification_preview is ignored because ui.notifications.preview is set — you can delete the old line")
		return
	}
	// The old key is no longer declared, so repairIllegal never sees it. A value
	// the app cannot read must not quietly become false: it falls to the default
	// the way a repair does, and says so at every launch rather than once,
	// because unlike a moved line it is still wrong.
	old := settings.Entry{Key: deprecatedNotificationPreview, Widget: settings.Toggle}
	if err := old.Validate(v.Get(deprecatedNotificationPreview)); err != nil {
		c.warn(settings.Host, "%s: %v; using %v instead", deprecatedNotificationPreview, err, c.UI.Notifications.Preview)
		return
	}
	c.UI.Notifications.Preview = v.GetBool(deprecatedNotificationPreview)
	c.warnOnce(settings.Host, "config.ui.notification_preview.moved",
		"ui.notification_preview has moved to ui.notifications.preview and is read from where it is — nothing has changed for you; move the line when convenient")
}

// resolveState fixes StateDir and Telegram.SessionFile. Precedence:
//
//  1. state_dir is canonical when set; a session_file alongside it is ignored.
//  2. telegram.session_file alone keeps its own directory as the state
//     directory and pins it. A deliberate path — an encrypted volume, an
//     external disk — must never be relocated behind the user's back.
//  3. neither: the platform state directory. Legacy files next to the config
//     are moved into it at startup by statedir.Migrate.
func (c *Config) resolveState(defaultStateDir string) {
	switch {
	case c.StateDir != "":
		c.StateDir = ExpandTilde(c.StateDir)
		if c.Telegram.SessionFile != "" {
			c.warn(settings.Host, "telegram.session_file is ignored because state_dir is set; remove it from the config")
		}
	case c.Telegram.SessionFile != "":
		c.Telegram.SessionFile = ExpandTilde(c.Telegram.SessionFile)
		c.StateDir = filepath.Dir(c.Telegram.SessionFile)
		c.SessionPinned = true
		c.warn(settings.Host, "telegram.session_file is deprecated and will be removed in the next release; set state_dir instead")
		return
	default:
		c.StateDir = defaultStateDir
	}
	c.Telegram.SessionFile = filepath.Join(c.StateDir, "session.json")
}

// ExpandTilde replaces a leading ~/ with the user home directory, and a ~
// followed by the platform's own separator, which is ~\ on Windows. Other paths
// are returned unchanged.
func ExpandTilde(path string) string {
	if !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, "~"+string(filepath.Separator)) {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[2:])
}

// KeybindingOverrides flattens the raw keybindings section into
// context -> action -> []key, normalizing scalar ("R") and sequence
// (["g g","gg"]) values. Returns nil when the section is absent.
// Exported because internal/app and external tests call it across packages.
func (c *Config) KeybindingOverrides() map[string]map[string][]string {
	if len(c.Keybindings) == 0 {
		return nil
	}
	out := make(map[string]map[string][]string, len(c.Keybindings))
	for ctx, actions := range c.Keybindings {
		m := make(map[string][]string, len(actions))
		for action, raw := range actions {
			m[action] = toStringSlice(raw)
		}
		out[ctx] = m
	}
	return out
}

func toStringSlice(v any) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, e := range t {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}
