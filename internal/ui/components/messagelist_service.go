package components

import (
	"charm.land/lipgloss/v2"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// isServiceLine reports a service message drawn as a line in the middle of
// the chat: every one but a call, which is a bubble (#344).
func isServiceLine(msg domain.Message) bool {
	return msg.Service != nil && msg.Service.Kind != domain.ServiceCall
}

// asCallBubble is a call as the bubble draws it: a message whose text says
// how the call went (#427). Any other message comes back as it is.
func asCallBubble(msg domain.Message) domain.Message {
	if msg.Service == nil || msg.Service.Kind != domain.ServiceCall {
		return msg
	}
	glyph := "📞 "
	if msg.Service.Video {
		glyph = "📹 "
	}
	msg.Text = glyph + msg.ServiceText()
	return msg
}

// serviceLineText is what a service line says. An action tele has no words
// for says where to see it, as unsupported media does.
func serviceLineText(msg domain.Message) string {
	if msg.Service.Kind == domain.ServiceOther {
		return "📦 " + msg.Service.What() + " (you can open it in another client)"
	}
	return msg.ServiceText()
}

// renderServiceLine draws a service message as one line in the middle of the
// chat, in the date separator's colour but without its rules, with the
// selection mark before it when the cursor is on it.
func (ml *MessageList) renderServiceLine(msg domain.Message, selected bool) []string {
	text := serviceLineText(msg)
	if w := ml.viewWidth - 2*(indicatorGap+1); lipgloss.Width(text) > w {
		text = TruncateText(text, max(w, 1))
	}
	textW := lipgloss.Width(text)
	leftPad := max((ml.viewWidth-textW)/2, 0)
	left := theme.Pad(leftPad)
	if selected && ml.showIndicator {
		if indicated, fits := leadingIndicator(leftPad); fits {
			left = indicated
		}
	}
	right := max(ml.viewWidth-leftPad-textW, 0)
	return []string{left + theme.S().Separator.Render(text) + theme.Pad(right)}
}
