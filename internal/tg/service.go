package tg

import (
	"time"

	"github.com/gotd/td/tg"

	"github.com/sorokin-vladimir/tele/internal/domain"
)

// convertServiceMessage keeps a service message in its history like any
// other message, with what it says happened (#344).
func convertServiceMessage(msg *tg.MessageService, chatID int64) domain.Message {
	out := domain.Message{
		ID:        msg.ID,
		ChatID:    chatID,
		Date:      time.Unix(int64(msg.Date), 0),
		IsOut:     msg.Out,
		Mentioned: msg.Mentioned,
	}
	if from, ok := msg.FromID.(*tg.PeerUser); ok {
		out.SenderID = from.UserID
	}
	replyTo, topicID := replyPlace(msg.ReplyTo)
	out.TopicID = topicID
	action := serviceAction(msg.Action, out.SenderID)
	action.Post = msg.Post
	if action.Kind == domain.ServicePin {
		// A pin names the message it pinned where a reply names the one it
		// answers: it is no reply.
		action.PinnedMsgID = replyTo
	}
	out.Service = &action
	return out
}

// nameServiceUsers names the people a service message added or removed, by
// name, which knows them from the answer or update that carried it.
func nameServiceUsers(msg *domain.Message, name func(int64) string) {
	if msg.Service == nil || len(msg.Service.UserIDs) == 0 {
		return
	}
	names := make([]string, len(msg.Service.UserIDs))
	for i, id := range msg.Service.UserIDs {
		names[i] = name(id)
	}
	msg.Service.UserNames = names
}

// serviceAction says what an action did. actorID is who did it, which tells
// joining from adding someone and leaving from removing someone.
func serviceAction(action tg.MessageActionClass, actorID int64) domain.ServiceAction {
	switch a := action.(type) {
	case *tg.MessageActionPhoneCall:
		call := domain.ServiceAction{Kind: domain.ServiceCall, Video: a.Video, Duration: a.Duration}
		switch a.Reason.(type) {
		case *tg.PhoneCallDiscardReasonMissed:
			call.CallEnd = domain.CallMissed
		case *tg.PhoneCallDiscardReasonBusy:
			call.CallEnd = domain.CallBusy
		case *tg.PhoneCallDiscardReasonDisconnect:
			call.CallEnd = domain.CallDisconnect
		default:
			call.CallEnd = domain.CallHangup
		}
		return call
	case *tg.MessageActionPinMessage:
		return domain.ServiceAction{Kind: domain.ServicePin}
	case *tg.MessageActionChatJoinedByLink, *tg.MessageActionChatJoinedByRequest:
		return domain.ServiceAction{Kind: domain.ServiceJoin}
	case *tg.MessageActionChatAddUser:
		if len(a.Users) == 1 && a.Users[0] == actorID {
			return domain.ServiceAction{Kind: domain.ServiceJoin}
		}
		return domain.ServiceAction{Kind: domain.ServiceAdd, UserIDs: a.Users}
	case *tg.MessageActionChatDeleteUser:
		if a.UserID == actorID {
			return domain.ServiceAction{Kind: domain.ServiceLeave}
		}
		return domain.ServiceAction{Kind: domain.ServiceRemove, UserIDs: []int64{a.UserID}}
	case *tg.MessageActionChatEditTitle:
		return domain.ServiceAction{Kind: domain.ServiceTitle, Title: a.Title}
	case *tg.MessageActionChatEditPhoto:
		return domain.ServiceAction{Kind: domain.ServicePhoto}
	case *tg.MessageActionChatDeletePhoto:
		return domain.ServiceAction{Kind: domain.ServicePhotoRemoved}
	case *tg.MessageActionChatCreate:
		return domain.ServiceAction{Kind: domain.ServiceCreate, Title: a.Title}
	case *tg.MessageActionChannelCreate:
		return domain.ServiceAction{Kind: domain.ServiceCreate, Title: a.Title}
	}
	noun := "event"
	if action != nil {
		if n, ok := serviceNouns[action.TypeID()]; ok {
			noun = n
		}
	}
	return domain.ServiceAction{Kind: domain.ServiceOther, Noun: noun}
}

// serviceNouns names the actions tele has no words of its own for. Any
// action missing here is still named, as "event" (#344).
var serviceNouns = map[uint32]string{
	tg.MessageActionTopicCreateTypeID:    "topic created",
	tg.MessageActionStarGiftTypeID:       "gift",
	tg.MessageActionStarGiftUniqueTypeID: "gift",
	tg.MessageActionGiftPremiumTypeID:    "gift",
	tg.MessageActionGiftCodeTypeID:       "gift",
	tg.MessageActionGiftStarsTypeID:      "gift",
	tg.MessageActionGiftTonTypeID:        "gift",
	tg.MessageActionPaymentSentTypeID:    "payment",
	tg.MessageActionPaymentSentMeTypeID:  "payment",
	tg.MessageActionBoostApplyTypeID:     "boost",
	tg.MessageActionSetMessagesTTLTypeID: "auto-delete timer",
}
