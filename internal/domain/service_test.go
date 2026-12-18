package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sorokin-vladimir/tele/internal/domain"
)

func service(a domain.ServiceAction) domain.Message {
	return domain.Message{SenderName: "Alice", Service: &a}
}

func own(m domain.Message) domain.Message {
	m.IsOut = true
	return m
}

// A service message says what happened in words, the same wherever it is
// shown: in the chat, in the chat list, in a command's output (#344, #427).
func TestMessage_ServiceText(t *testing.T) {
	call := func(end domain.CallEnd, seconds int, video bool) domain.Message {
		return service(domain.ServiceAction{Kind: domain.ServiceCall, CallEnd: end, Duration: seconds, Video: video})
	}
	cases := []struct {
		msg  domain.Message
		want string
	}{
		{call(domain.CallHangup, 125, false), "Incoming call, 2:05"},
		{own(call(domain.CallHangup, 42, true)), "Outgoing video call, 0:42"},
		{call(domain.CallDisconnect, 3, false), "Incoming call, 0:03"},
		{call(domain.CallMissed, 0, false), "Missed call"},
		{call(domain.CallMissed, 0, true), "Missed video call"},
		{own(call(domain.CallMissed, 0, false)), "Cancelled call"},
		{call(domain.CallBusy, 0, false), "Declined call"},
		{own(call(domain.CallBusy, 0, false)), "Declined call"},
		{call(domain.CallHangup, 0, false), "Missed call"},
		{own(call(domain.CallHangup, 0, false)), "Cancelled call"},

		{service(domain.ServiceAction{Kind: domain.ServicePin}), "Alice pinned a message"},
		{own(service(domain.ServiceAction{Kind: domain.ServicePin})), "You pinned a message"},
		{service(domain.ServiceAction{Kind: domain.ServicePin, Post: true}), "A message was pinned"},

		{service(domain.ServiceAction{Kind: domain.ServiceJoin}), "Alice joined the group"},
		{own(service(domain.ServiceAction{Kind: domain.ServiceJoin})), "You joined the group"},
		{service(domain.ServiceAction{Kind: domain.ServiceLeave}), "Alice left the group"},
		{service(domain.ServiceAction{Kind: domain.ServiceAdd, UserNames: []string{"Bob"}}), "Alice added Bob"},
		{service(domain.ServiceAction{Kind: domain.ServiceAdd, UserNames: []string{"Bob", "Carol"}}), "Alice added Bob and Carol"},
		{service(domain.ServiceAction{Kind: domain.ServiceAdd, UserNames: []string{"Bob", "Carol", "Dan"}}), "Alice added Bob, Carol and Dan"},
		{own(service(domain.ServiceAction{Kind: domain.ServiceAdd, UserNames: []string{"Bob"}})), "You added Bob"},
		{service(domain.ServiceAction{Kind: domain.ServiceRemove, UserNames: []string{"Bob"}}), "Alice removed Bob"},

		{service(domain.ServiceAction{Kind: domain.ServiceTitle, Title: "Hikers"}), `Alice changed the group name to "Hikers"`},
		{service(domain.ServiceAction{Kind: domain.ServiceTitle, Title: "News", Post: true}), `Channel name changed to "News"`},
		{service(domain.ServiceAction{Kind: domain.ServicePhoto}), "Alice changed the group photo"},
		{service(domain.ServiceAction{Kind: domain.ServicePhoto, Post: true}), "Channel photo changed"},
		{service(domain.ServiceAction{Kind: domain.ServicePhotoRemoved}), "Alice removed the group photo"},
		{service(domain.ServiceAction{Kind: domain.ServicePhotoRemoved, Post: true}), "Channel photo removed"},
		{service(domain.ServiceAction{Kind: domain.ServiceCreate, Title: "Hikers"}), `Alice created the group "Hikers"`},
		{service(domain.ServiceAction{Kind: domain.ServiceCreate, Title: "News", Post: true}), "Channel created"},

		{service(domain.ServiceAction{Kind: domain.ServiceOther, Noun: "gift"}), "gift (not supported)"},
		// A sender tele could not name is still someone.
		{domain.Message{Service: &domain.ServiceAction{Kind: domain.ServicePin}}, "Someone pinned a message"},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, tc.msg.ServiceText())
	}
}

// A message a person wrote has no service text.
func TestMessage_ServiceText_EmptyForAWrittenMessage(t *testing.T) {
	assert.Empty(t, domain.Message{Text: "hi"}.ServiceText())
}
