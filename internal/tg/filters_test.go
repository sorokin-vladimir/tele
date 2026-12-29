package tg

import (
	"testing"

	"github.com/gotd/td/tg"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/domain"
)

func TestParseDialogFiltersKeepsChatlists(t *testing.T) {
	filters := parseDialogFilters([]tg.DialogFilterClass{
		&tg.DialogFilterDefault{},
		&tg.DialogFilter{ID: 5, Title: tg.TextWithEntities{Text: "✉️ Unread"}, Contacts: true, ExcludeRead: true, ExcludeMuted: true},
		&tg.DialogFilterChatlist{
			ID: 6,
			Title: tg.TextWithEntities{
				Text:     "😺",
				Entities: []tg.MessageEntityClass{&tg.MessageEntityCustomEmoji{Length: 2, DocumentID: 123}},
			},
			PinnedPeers:  []tg.InputPeerClass{&tg.InputPeerChannel{ChannelID: 10}},
			IncludePeers: []tg.InputPeerClass{&tg.InputPeerChat{ChatID: 11}},
		},
		&tg.DialogFilterChatlist{ID: 7, Emoticon: "🎮"},
		&tg.DialogFilterChatlist{ID: 9},
	})

	require.Equal(t, []domain.FolderFilter{
		{ID: 5, Title: "✉️ Unread", PinnedPeers: []int64{}, IncludePeers: []int64{}, ExcludePeers: []int64{}, Contacts: true, ExcludeRead: true, ExcludeMuted: true},
		{ID: 6, Title: "😺", ReadOnly: true, PinnedPeers: []int64{10}, IncludePeers: []int64{11}},
		{ID: 7, Title: "🎮", Emoji: "🎮", ReadOnly: true, PinnedPeers: []int64{}, IncludePeers: []int64{}},
		{ID: 9, Title: "Folder 9", ReadOnly: true, PinnedPeers: []int64{}, IncludePeers: []int64{}},
	}, filters)
	require.True(t, filters[1].Matches(domain.Chat{ID: 10}))
	require.True(t, filters[1].Matches(domain.Chat{ID: 11}))
	require.False(t, filters[1].Matches(domain.Chat{ID: 12}))
}
