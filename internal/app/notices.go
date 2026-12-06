package app

import (
	"context"
	"time"

	"github.com/sorokin-vladimir/tele/internal/notices"
)

// NoticesFile is the machine's record of the one-time notices already shown,
// in the state directory. A notice is about the machine rather than the
// account, so it outlives every log out (#297).
const NoticesFile = "notices.json"

// noticeDelay is how long a notice waits before it shows.
const noticeDelay = 7 * time.Second

// StartupNotices lists the one-time messages this build can show at start.
// Conditional ones are left out when they do not apply, so a person only ever
// sees what happened on their machine. stateMoved and sessionPinned are the
// host's to know: a client that only attaches to another tele's host passes
// false for both, since the window of the tele that moved the state said so.
// offer is the service this tele could install, nil when there is none to
// offer. repo is the old package repository line found on this machine, if
// any.
func StartupNotices(stateDir string, stateMoved, sessionPinned bool, offer *ServiceOffer, repo OldRepo) []notices.Notice {
	out := []notices.Notice{
		{
			ID:    "second-window-v2.0",
			Title: "A second tele joins the first",
			Delay: noticeDelay,
			Body: "A second tele on the same account now opens alongside the first and " +
				"shares its connection. It closes when the first one quits.",
		},
	}
	if stateMoved {
		out = append(out, notices.Notice{
			ID:    "state-dir-moved-v1.10",
			Title: "Your data moved",
			Delay: noticeDelay,
			Body: "The session and local database now live in " + stateDir +
				", instead of next to the config file. They were moved for you and " +
				"nothing was lost: you are still logged in. The old location is now empty " +
				"and can be ignored.",
		})
	}
	if sessionPinned {
		out = append(out, notices.Notice{
			ID:    "session-file-deprecated-v1.10",
			Title: "session_file is going away",
			Delay: noticeDelay,
			Body: "Your config sets telegram.session_file, so your session was left exactly " +
				"where it is. That setting is deprecated and will be removed in the next " +
				"release. Replace it with state_dir pointing at the directory that should " +
				"hold the session and the database.",
		})
	}
	if repo.File != "" {
		out = append(out, repo.notice())
	}
	if offer != nil {
		out = append(out, offer.notice())
	}
	return out
}

// signedPackagesDoc says what replaces each old repository line.
const signedPackagesDoc = "https://github.com/sorokin-vladimir/tele/blob/main/docs/signed-packages.md"

// notice tells the person to replace the old line. A file that could not be
// read may hold a new line already, so then it says so (#342).
func (r OldRepo) notice() notices.Notice {
	body := "tele's packages are now signed. " + r.File + " still holds tele's old " +
		"repository line: it installs tele with no check and will stop working. " +
		"What to put in its place: " + signedPackagesDoc
	if r.Unsure {
		body = "tele's packages are now signed. If you added tele's repository by the " +
			"old instructions, that line installs tele with no check and will stop " +
			"working. " + r.File + " could not be read to tell. " +
			"What to put in its place: " + signedPackagesDoc
	}
	return notices.Notice{
		ID:    "signed-packages-v2.1.7",
		Title: "Replace tele's package repository line",
		Delay: noticeDelay,
		Body:  body,
	}
}

// ServiceOffer is a service a tele that hosts can install for its config: App
// is the command the person runs it by, and Install installs it and says what
// came of it. It is offered only where installing can succeed, so only a tele
// that knows that makes one (#208).
type ServiceOffer struct {
	App     string
	Install func(context.Context) (string, error)
}

// notice asks, once logged in, whether to install the service: before that the
// account it would hold is not there yet.
func (o ServiceOffer) notice() notices.Notice {
	return notices.Notice{
		ID:    "service-prompt-v2.0",
		Title: "Keep " + o.App + " running with no window?",
		Body: o.App + " can run as a service: it starts with your desktop session and holds " +
			"the account with no window open, so desktop notifications keep coming after " +
			"the last window is closed. To install it later, run `" + o.App + " daemon install`.",
		Yes:        o.Install,
		AfterLogin: true,
	}
}

// noticeIDs is every notice an earlier build may have recorded as seen in an
// account's database, for carrying over into the file once.
func noticeIDs() []string {
	ids := []string{"single-instance-v1.10"}
	for _, n := range StartupNotices("", true, true, nil, OldRepo{}) {
		ids = append(ids, n.ID)
	}
	return ids
}
