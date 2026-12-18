package tg

import (
	"testing"

	"github.com/gotd/td/tg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
)

func serviceOf(t *testing.T, svc *tg.MessageService) domain.Message {
	t.Helper()
	msg, ok := convertMessage(svc, 7)
	require.True(t, ok, "%T", svc.Action)
	require.NotNil(t, msg.Service, "%T", svc.Action)
	return msg
}

// A service message is kept in its history like any other, with its place,
// date and sender, and says what happened (#344).
func TestConvertMessage_KeepsAServiceMessage(t *testing.T) {
	msg := serviceOf(t, &tg.MessageService{
		ID: 5, Date: 1000, Out: true,
		PeerID: &tg.PeerUser{UserID: 7}, FromID: &tg.PeerUser{UserID: 9},
		Action:  &tg.MessageActionPinMessage{},
		ReplyTo: &tg.MessageReplyHeader{ReplyToMsgID: 3},
	})

	assert.Equal(t, 5, msg.ID)
	assert.Equal(t, int64(7), msg.ChatID)
	assert.Equal(t, int64(9), msg.SenderID)
	assert.Equal(t, int64(1000), msg.Date.Unix())
	assert.True(t, msg.IsOut)
	assert.Equal(t, domain.ServicePin, msg.Service.Kind)
	assert.Equal(t, 3, msg.Service.PinnedMsgID)
	assert.Zero(t, msg.ReplyToMsgID, "a pin names the pinned message, it is no reply")
}

// A call says how it went: which way, whether it was answered, for how long,
// and whether it was a video call (#427).
func TestConvertMessage_ACallSaysHowItWent(t *testing.T) {
	cases := []struct {
		action *tg.MessageActionPhoneCall
		end    domain.CallEnd
	}{
		{&tg.MessageActionPhoneCall{Reason: &tg.PhoneCallDiscardReasonMissed{}}, domain.CallMissed},
		{&tg.MessageActionPhoneCall{Reason: &tg.PhoneCallDiscardReasonBusy{}}, domain.CallBusy},
		{&tg.MessageActionPhoneCall{Reason: &tg.PhoneCallDiscardReasonHangup{}, Duration: 125}, domain.CallHangup},
		{&tg.MessageActionPhoneCall{Reason: &tg.PhoneCallDiscardReasonDisconnect{}, Duration: 3}, domain.CallDisconnect},
		{&tg.MessageActionPhoneCall{}, domain.CallHangup},
	}
	for _, tc := range cases {
		msg := serviceOf(t, &tg.MessageService{ID: 1, PeerID: &tg.PeerUser{UserID: 7}, Action: tc.action})
		assert.Equal(t, domain.ServiceCall, msg.Service.Kind)
		assert.Equal(t, tc.end, msg.Service.CallEnd, "%v", tc.action.Reason)
		assert.Equal(t, tc.action.Duration, msg.Service.Duration)
	}

	video := serviceOf(t, &tg.MessageService{ID: 1, PeerID: &tg.PeerUser{UserID: 7},
		Action: &tg.MessageActionPhoneCall{Video: true, Reason: &tg.PhoneCallDiscardReasonMissed{}}})
	assert.True(t, video.Service.Video)
}

// The actions tele has its own words for: who joined, left, was added or
// removed, and what the chat became (#344).
func TestConvertMessage_NamesTheChatsOwnActions(t *testing.T) {
	cases := []struct {
		name   string
		action tg.MessageActionClass
		want   domain.ServiceAction
	}{
		{"joined by link", &tg.MessageActionChatJoinedByLink{InviterID: 4},
			domain.ServiceAction{Kind: domain.ServiceJoin}},
		{"joined by request", &tg.MessageActionChatJoinedByRequest{},
			domain.ServiceAction{Kind: domain.ServiceJoin}},
		{"added themselves", &tg.MessageActionChatAddUser{Users: []int64{9}},
			domain.ServiceAction{Kind: domain.ServiceJoin}},
		{"added others", &tg.MessageActionChatAddUser{Users: []int64{4, 5}},
			domain.ServiceAction{Kind: domain.ServiceAdd, UserIDs: []int64{4, 5}}},
		{"left", &tg.MessageActionChatDeleteUser{UserID: 9},
			domain.ServiceAction{Kind: domain.ServiceLeave}},
		{"removed", &tg.MessageActionChatDeleteUser{UserID: 4},
			domain.ServiceAction{Kind: domain.ServiceRemove, UserIDs: []int64{4}}},
		{"renamed", &tg.MessageActionChatEditTitle{Title: "Hikers"},
			domain.ServiceAction{Kind: domain.ServiceTitle, Title: "Hikers"}},
		{"photo", &tg.MessageActionChatEditPhoto{Photo: &tg.PhotoEmpty{}},
			domain.ServiceAction{Kind: domain.ServicePhoto}},
		{"photo removed", &tg.MessageActionChatDeletePhoto{},
			domain.ServiceAction{Kind: domain.ServicePhotoRemoved}},
		{"group created", &tg.MessageActionChatCreate{Title: "Hikers", Users: []int64{9, 4}},
			domain.ServiceAction{Kind: domain.ServiceCreate, Title: "Hikers"}},
		{"channel created", &tg.MessageActionChannelCreate{Title: "News"},
			domain.ServiceAction{Kind: domain.ServiceCreate, Title: "News"}},
	}
	for _, tc := range cases {
		msg := serviceOf(t, &tg.MessageService{
			ID: 1, PeerID: &tg.PeerChat{ChatID: 7}, FromID: &tg.PeerUser{UserID: 9}, Action: tc.action,
		})
		assert.Equal(t, tc.want, *msg.Service, tc.name)
	}
}

// A history page names the people a service message added or removed, from
// the users the page carried (#344).
func TestParseHistory_NamesThePeopleAServiceMessageNames(t *testing.T) {
	raw := &tg.MessagesMessages{
		Messages: []tg.MessageClass{&tg.MessageService{
			ID: 1, PeerID: &tg.PeerChat{ChatID: 7}, FromID: &tg.PeerUser{UserID: 9},
			Action: &tg.MessageActionChatDeleteUser{UserID: 4},
		}},
		Users: []tg.UserClass{
			&tg.User{ID: 9, FirstName: "Alice"},
			&tg.User{ID: 4, FirstName: "Bob"},
		},
	}

	msgs := parseHistory(raw, 7)

	require.Len(t, msgs, 1)
	assert.Equal(t, "Alice", msgs[0].SenderName)
	require.NotNil(t, msgs[0].Service)
	assert.Equal(t, []string{"Bob"}, msgs[0].Service.UserNames)
}

// An action said by a channel itself, not by a person, says so (#344).
func TestConvertMessage_AChannelPostSaysItIsTheChannels(t *testing.T) {
	msg := serviceOf(t, &tg.MessageService{
		ID: 1, Post: true, PeerID: &tg.PeerChannel{ChannelID: 7},
		Action: &tg.MessageActionChatEditTitle{Title: "News"},
	})
	assert.True(t, msg.Service.Post)
}

// Any other action is named by a noun where tele has one, and as an event
// where it has none, so a service message never comes out as nothing (#344).
func TestConvertMessage_NamesEveryOtherAction(t *testing.T) {
	cases := []struct {
		action tg.MessageActionClass
		noun   string
	}{
		{&tg.MessageActionTopicCreate{Title: "Plans"}, "topic created"},
		{&tg.MessageActionStarGift{}, "gift"},
		{&tg.MessageActionGiftPremium{}, "gift"},
		{&tg.MessageActionGiftCode{}, "gift"},
		{&tg.MessageActionGiftStars{}, "gift"},
		{&tg.MessageActionGiftTon{}, "gift"},
		{&tg.MessageActionStarGiftUnique{}, "gift"},
		{&tg.MessageActionPaymentSent{}, "payment"},
		{&tg.MessageActionPaymentSentMe{}, "payment"},
		{&tg.MessageActionBoostApply{}, "boost"},
		{&tg.MessageActionSetMessagesTTL{}, "auto-delete timer"},
		{&tg.MessageActionHistoryClear{}, "event"},
		{&tg.MessageActionScreenshotTaken{}, "event"},
	}
	for _, tc := range cases {
		msg := serviceOf(t, &tg.MessageService{ID: 1, PeerID: &tg.PeerUser{UserID: 7}, Action: tc.action})
		assert.Equal(t, domain.ServiceOther, msg.Service.Kind, "%T", tc.action)
		assert.Equal(t, tc.noun, msg.Service.Noun, "%T", tc.action)
	}
}
