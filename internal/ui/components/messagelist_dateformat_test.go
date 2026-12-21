package components

import (
	"image"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/media"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sentAt is 18 November, 14:05:07: every part of it differs from Go's
// reference moment, so a layout that drew the wrong part would show it.
var sentAt = time.Date(2025, time.November, 18, 14, 5, 7, 0, time.UTC)

func TestMessageList_DateFormatDefaultsTo1504(t *testing.T) {
	ml := NewMessageList(20, 80)

	assert.Equal(t, "15:04", ml.DateFormat())

	ml.SetDateFormat("")
	assert.Equal(t, "15:04", ml.DateFormat(), "the empty layout is the default, not an empty time")
}

func TestMessageList_CustomDateFormatIsDrawnOnABubble(t *testing.T) {
	ml := NewMessageList(20, 80)
	ml.SetDateFormat("02.01 15:04")
	msg := domain.Message{ID: 1, ChatID: 1, Text: "hi", Date: sentAt}
	ml.SetMessages([]domain.Message{msg})

	drawn := strings.Join(ml.renderMessage(msg, false), "\n")

	assert.Contains(t, drawn, "18.11 14:05")
}

func TestMessageList_CustomDateFormatIsDrawnUnderAStickerAndARoundVideo(t *testing.T) {
	for _, kind := range []domain.MediaKind{domain.MediaSticker, domain.MediaVideoNote} {
		ml := NewMessageList(20, 80)
		ml.SetImageMode(media.ModeKitty)
		ml.SetDateFormat("02.01 15:04")
		msg := domain.Message{ID: 1, Date: sentAt, Media: &domain.MediaRef{Kind: kind, Duration: 12}, Document: &domain.DocumentRef{ID: 42, MimeType: "image/webp", ThumbSize: "m"}}
		ml.imageCache.Add(42, image.NewRGBA(image.Rect(0, 0, 50, 50)))
		require.True(t, ml.isBareMedia(msg))

		drawn := strings.Join(ml.renderBareMedia(msg, false), "\n")

		assert.Contains(t, drawn, "18.11 14:05", "kind %v", kind)
	}
}

// A longer layout widens the bubble's bottom border to hold the time, and
// nothing it draws crosses the pane. An outgoing bubble is pushed right by
// leading spaces, so the bubble is measured without them.
func TestMessageList_LongDateFormatStaysInsideThePane(t *testing.T) {
	const long = "Monday 2 January 2006 15:04:05"
	for _, width := range []int{30, 40, 80} {
		for _, out := range []bool{false, true} {
			ml := NewMessageList(20, width)
			ml.SetDateFormat(long)
			msg := domain.Message{ID: 1, ChatID: 1, Text: "hi", Date: sentAt, IsOut: out}
			ml.SetMessages([]domain.Message{msg})

			lines := ml.renderMessage(msg, true)

			require.Equal(t, len(lines), ml.msgHeight(msg), "height must match the rendered rows (width %d)", width)
			for row, line := range lines {
				require.LessOrEqual(t, lipgloss.Width(line), width, "row %d crosses the pane at width %d", row, width)
				bubble := strings.TrimLeft(ansi.Strip(line), " ")
				require.LessOrEqual(t, ansi.StringWidth(bubble), ml.maxContentWidth()+bubbleFrameWidth,
					"row %d is wider than a bubble may be at width %d: %q", row, width, bubble)
			}
		}
	}
}

// Where the pane has room, the bubble grows until the whole time fits.
func TestMessageList_LongDateFormatIsDrawnWholeWhereItFits(t *testing.T) {
	ml := NewMessageList(20, 80)
	ml.SetDateFormat("Monday 2 January 2006 15:04:05")
	msg := domain.Message{ID: 1, ChatID: 1, Text: "hi", Date: sentAt}
	ml.SetMessages([]domain.Message{msg})

	drawn := ansi.Strip(strings.Join(ml.renderMessage(msg, false), "\n"))

	assert.Contains(t, drawn, "Tuesday 18 November 2025 14:05:07")
}

// A bubble's height is remembered; a new layout must not be measured against
// the old one.
func TestMessageList_SetDateFormatForgetsMeasuredHeights(t *testing.T) {
	ml := NewMessageList(20, 30)
	msg := domain.Message{ID: 1, ChatID: 1, Text: "hi", Date: sentAt}
	ml.SetMessages([]domain.Message{msg})
	_ = ml.msgHeight(msg)

	ml.SetDateFormat("Monday 2 January 2006 15:04:05")

	assert.Equal(t, len(ml.renderMessage(msg, false)), ml.msgHeight(msg))
}
