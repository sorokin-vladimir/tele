package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/sorokin-vladimir/tele/internal/config"
	"github.com/sorokin-vladimir/tele/internal/core/state"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
)

// A chat read on another device can stay unread in tele, and nothing in the
// log says whether the read marker arrived (#449). Each one is logged with
// where the chat stood before and after, so the next case shows whether the
// marker never came or came and moved nothing.
func TestReadMarker_IsLoggedWithWhatItChanged(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	st := store.NewMemory()
	o := New(&config.Config{}, zap.New(core), state.New(st), nil, nopNotifier{})
	st.SetChat(domain.Chat{ID: 7, ReadInboxMaxID: 10, UnreadCount: 2})

	o.handleEvent(store.Event{Kind: store.EventReadInbox, ChatID: 7, ReadMaxID: 12})
	o.handleEvent(store.Event{Kind: store.EventReadInbox, ChatID: 7, ReadMaxID: 11})

	markers := logs.FilterMessage("read marker").All()
	require.Len(t, markers, 2)
	assert.Equal(t, map[string]any{
		"chat": int64(7), "max_id": int64(12), "pointer_before": int64(10),
		"unread_before": int64(2), "unread_after": int64(0), "applied": true,
	}, markers[0].ContextMap())
	assert.Equal(t, map[string]any{
		"chat": int64(7), "max_id": int64(11), "pointer_before": int64(12),
		"unread_before": int64(0), "unread_after": int64(0), "applied": false,
	}, markers[1].ContextMap())
}
