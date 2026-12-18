package components

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sorokin-vladimir/tele/internal/domain"
)

// The height reserved for a service message is the height drawn, selected or
// not, or every row below it scrolls out of place (#115, #344).
func TestServiceMessageHeightMatchesRender(t *testing.T) {
	for _, a := range []domain.ServiceAction{
		{Kind: domain.ServicePin},
		{Kind: domain.ServiceOther, Noun: "a gift with a name far too long to fit in one narrow pane at all"},
		{Kind: domain.ServiceCall, CallEnd: domain.CallMissed},
		{Kind: domain.ServiceCall, Duration: 3725, Video: true},
	} {
		ml := NewMessageList(24, 30)
		ml.SetShowIndicator(true)
		ml.SetMessages([]domain.Message{{ID: 1, ChatID: 1, SenderName: "Alice", Date: time.Now(), Service: &a}})
		i := len(ml.items) - 1
		assert.Equal(t, len(ml.renderItem(i, false)), ml.computeItemHeight(i), "%+v", a)
		assert.Equal(t, len(ml.renderItem(i, true)), ml.computeItemHeight(i), "%+v selected", a)
	}
}
