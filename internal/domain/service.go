package domain

import (
	"strings"
)

// ServiceText says in words what a service message records, the same in the
// chat, the chat list and a command's output (#344, #427). Empty for a
// message a person wrote.
func (m Message) ServiceText() string {
	a := m.Service
	if a == nil {
		return ""
	}
	who := m.SenderName
	switch {
	case m.IsOut:
		who = "You"
	case who == "":
		who = "Someone"
	}
	switch a.Kind {
	case ServiceCall:
		return callText(*a, m.IsOut)
	case ServicePin:
		if a.Post {
			return "A message was pinned"
		}
		return who + " pinned a message"
	case ServiceJoin:
		return who + " joined the group"
	case ServiceLeave:
		return who + " left the group"
	case ServiceAdd:
		return who + " added " + nameList(a.UserNames)
	case ServiceRemove:
		return who + " removed " + nameList(a.UserNames)
	case ServiceTitle:
		if a.Post {
			return `Channel name changed to "` + a.Title + `"`
		}
		return who + ` changed the group name to "` + a.Title + `"`
	case ServicePhoto:
		if a.Post {
			return "Channel photo changed"
		}
		return who + " changed the group photo"
	case ServicePhotoRemoved:
		if a.Post {
			return "Channel photo removed"
		}
		return who + " removed the group photo"
	case ServiceCreate:
		if a.Post {
			return "Channel created"
		}
		return who + ` created the group "` + a.Title + `"`
	case ServiceOther:
		fallthrough
	default:
		return a.What() + " (not supported)"
	}
}

// What names a service action tele has no words of its own for: its noun, or
// "event" where it has none.
func (a ServiceAction) What() string {
	if a.Noun == "" {
		return "event"
	}
	return a.Noun
}

// callText says which way a call went and how it ended. A call nobody
// answered is missed on the side it rang and cancelled on the side that
// called.
func callText(a ServiceAction, out bool) string {
	kind := "call"
	if a.Video {
		kind = "video call"
	}
	switch {
	case a.CallEnd == CallBusy:
		return "Declined " + kind
	case a.CallEnd == CallMissed || a.Duration == 0:
		if out {
			return "Cancelled " + kind
		}
		return "Missed " + kind
	case out:
		return "Outgoing " + kind + ", " + clock(a.Duration)
	default:
		return "Incoming " + kind + ", " + clock(a.Duration)
	}
}

// nameList joins names as a sentence does: "Bob", "Bob and Carol",
// "Bob, Carol and Dan".
func nameList(names []string) string {
	switch len(names) {
	case 0:
		return "someone"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// ServiceKind is what a service message says happened.
type ServiceKind int

const (
	ServiceOther ServiceKind = iota // any action without words of its own; Noun names it
	ServiceCall
	ServicePin
	ServiceJoin
	ServiceLeave
	ServiceAdd
	ServiceRemove
	ServiceTitle
	ServicePhoto
	ServicePhotoRemoved
	ServiceCreate
)

// CallEnd is how a call ended.
type CallEnd int

const (
	CallHangup CallEnd = iota
	CallMissed
	CallBusy
	CallDisconnect
)

// ServiceAction is what a service message records. Who did it is the
// message's sender; a channel's own action is marked Post instead.
type ServiceAction struct {
	Kind ServiceKind
	// Post marks an action said by a channel itself rather than by a person.
	Post bool

	// A call: whether it was a video call, how it ended, and for how long in
	// seconds.
	Video    bool
	CallEnd  CallEnd
	Duration int

	// Title is the chat's new name, for ServiceTitle and ServiceCreate.
	Title string
	// UserIDs are the people added or removed, and UserNames their names in
	// the same order, for ServiceAdd and ServiceRemove.
	UserIDs   []int64
	UserNames []string
	// PinnedMsgID is the message a ServicePin pinned.
	PinnedMsgID int

	// Noun names a ServiceOther action: "gift", or "event" where tele has no
	// noun for it.
	Noun string
}
