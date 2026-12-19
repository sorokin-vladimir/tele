package components_test

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
)

func serviceMsg(a domain.ServiceAction) domain.Message {
	return domain.Message{ID: 1, ChatID: 1, SenderName: "Alice", Date: time.Now(), Service: &a}
}

// lineWith is the one rendered line holding text, without its styling.
func lineWith(t *testing.T, view, text string) string {
	t.Helper()
	for _, line := range strings.Split(stripANSI(view), "\n") {
		if strings.Contains(line, text) {
			return line
		}
	}
	require.Failf(t, "line not found", "no line holds %q in:\n%s", text, stripANSI(view))
	return ""
}

// A call is a bubble on the side of whoever called, as official clients draw
// it (#427).
func TestMessageList_ACallIsABubbleOnTheCallersSide(t *testing.T) {
	ml := components.NewMessageList(20, 80)
	missed := serviceMsg(domain.ServiceAction{Kind: domain.ServiceCall, CallEnd: domain.CallMissed})
	ml.SetMessages([]domain.Message{missed})
	line := lineWith(t, ml.View(), "📞 Missed call")
	assert.True(t, strings.HasPrefix(line, "│"), "an incoming call sits at the left margin: %q", line)

	ml = components.NewMessageList(20, 80)
	outgoing := serviceMsg(domain.ServiceAction{Kind: domain.ServiceCall, Video: true, Duration: 42})
	outgoing.IsOut = true
	ml.SetMessages([]domain.Message{outgoing})
	line = lineWith(t, ml.View(), "📹 Outgoing video call, 0:42")
	assert.True(t, strings.HasPrefix(line, " "), "an outgoing call sits at the right: %q", line)
	assert.True(t, strings.HasSuffix(strings.TrimRight(line, " "), "│"), "%q", line)
}

// Any other service message is one line in the middle of the chat, with no
// bubble and none of the rules a date separator draws (#344).
func TestMessageList_AServiceMessageIsOneCentredLine(t *testing.T) {
	ml := components.NewMessageList(20, 80)
	ml.SetMessages([]domain.Message{serviceMsg(domain.ServiceAction{Kind: domain.ServicePin})})
	view := ml.View()

	line := lineWith(t, view, "Alice pinned a message")
	assert.NotContains(t, line, "─")
	assert.NotContains(t, stripANSI(view), "╭", "no bubble")
	text := "Alice pinned a message"
	left := len(line) - len(strings.TrimLeft(line, " "))
	assert.InDelta(t, (80-lipgloss.Width(text))/2, left, 1, "centred: %q", line)
}

// An action tele has no words for says what it is and where to see it (#344).
func TestMessageList_AnUnsupportedActionSaysWhereToSeeIt(t *testing.T) {
	ml := components.NewMessageList(20, 80)
	ml.SetMessages([]domain.Message{serviceMsg(domain.ServiceAction{Kind: domain.ServiceOther, Noun: "gift"})})
	lineWith(t, ml.View(), "📦 gift (you can open it in another client)")
}

// A reply to a service message quotes what it says, as a reply to any
// message quotes its text (#344).
func TestMessageList_AReplyQuotesTheServiceMessage(t *testing.T) {
	ml := components.NewMessageList(20, 80)
	pin := serviceMsg(domain.ServiceAction{Kind: domain.ServicePin})
	pin.ID = 2
	reply := domain.Message{ID: 3, ChatID: 1, SenderName: "Bob", Text: "why?", Date: time.Now(), ReplyToMsgID: 2}
	ml.SetMessages([]domain.Message{pin, reply})
	lineWith(t, ml.View(), "▌ Alice pinned a message")
}

// Copying a service message copies what it says (#344).
func TestMessageList_CopiesWhatAServiceMessageSays(t *testing.T) {
	ml := components.NewMessageList(20, 80)
	ml.SetMessages([]domain.Message{serviceMsg(domain.ServiceAction{Kind: domain.ServicePin})})
	text, ok := ml.SelectedMessageText()
	assert.True(t, ok)
	assert.Equal(t, "Alice pinned a message", text)
}

// The line under the cursor carries the same mark a selected bubble does.
func TestMessageList_ASelectedServiceLineIsMarked(t *testing.T) {
	ml := components.NewMessageList(20, 80)
	ml.SetShowIndicator(true)
	ml.SetMessages([]domain.Message{serviceMsg(domain.ServiceAction{Kind: domain.ServicePin})})
	assert.Contains(t, lineWith(t, ml.View(), "Alice pinned a message"), "┃")
}
