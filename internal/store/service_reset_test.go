package store_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
)

// storeHolding writes a chat and one stored message at path, and leaves the
// database as an older build left it: at version 0.
func storeHolding(t *testing.T, path string) {
	t.Helper()
	s, err := store.NewSQLite(path, zap.NewNop())
	require.NoError(t, err)
	s.SetChat(domain.Chat{ID: 7, Title: "Bob", Peer: domain.Peer{ID: 7, Type: domain.PeerUser}})
	// Runs are written only for a history loaded this session.
	s.LoadMessages(domain.HistoryKey{ChatID: 7})
	s.SetMessages(7, []domain.Message{{ID: 1, ChatID: 7, Text: "hi", Date: time.Unix(1, 0)}})
	require.NoError(t, s.Close())

	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	_, err = db.Exec(`PRAGMA user_version = 0`)
	require.NoError(t, err)
	require.NoError(t, db.Close())
}

func rowCount(t *testing.T, path, table string) int {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM `+table).Scan(&n))
	return n
}

// Stored histories were written by a build that dropped service messages, so
// every one of them misses some while its runs claim to be whole. They are
// dropped once, and fetched again as each chat is opened; the chats stay
// (#344).
func TestNewSQLite_DropsHistoriesStoredWithoutServiceMessagesOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	storeHolding(t, path)
	require.Equal(t, 1, rowCount(t, path, "messages"))
	require.Equal(t, 1, rowCount(t, path, "runs"))

	s, err := store.NewSQLite(path, zap.NewNop())
	require.NoError(t, err)
	s.LoadMessages(domain.HistoryKey{ChatID: 7})
	assert.Empty(t, s.Messages(domain.HistoryKey{ChatID: 7}))
	chat, ok := s.GetChat(7)
	assert.True(t, ok)
	assert.Equal(t, "Bob", chat.Title)
	assert.Zero(t, rowCount(t, path, "runs"))

	// What is stored from now on is kept.
	s.SetMessages(7, []domain.Message{{ID: 2, ChatID: 7, Text: "again", Date: time.Unix(2, 0)}})
	require.NoError(t, s.Close())
	s, err = store.NewSQLite(path, zap.NewNop())
	require.NoError(t, err)
	defer func() { _ = s.Close() }()
	s.LoadMessages(domain.HistoryKey{ChatID: 7})
	assert.Len(t, s.Messages(domain.HistoryKey{ChatID: 7}), 1)
}
