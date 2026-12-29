package tg

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"go.uber.org/zap"
)

func (c *GotdClient) GetDialogFilters(ctx context.Context) ([]domain.FolderFilter, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return nil, err
	}

	var filters []domain.FolderFilter
	err = WithRetry(ctx, func() error {
		result, err := api.MessagesGetDialogFilters(ctx)
		if err != nil {
			c.log.Error("MessagesGetDialogFilters failed", zap.Error(err))
			return err
		}
		filters = parseDialogFilters(result.Filters)
		return nil
	})
	return filters, err
}

func parseDialogFilters(raw []tg.DialogFilterClass) []domain.FolderFilter {
	var out []domain.FolderFilter
	for _, f := range raw {
		switch df := f.(type) {
		case *tg.DialogFilter:
			out = append(out, domain.FolderFilter{
				ID:              df.ID,
				Title:           folderTitle(df.ID, df.Title.Text, df.Emoticon),
				Emoji:           df.Emoticon,
				PinnedPeers:     extractPeerIDs(df.PinnedPeers),
				IncludePeers:    extractPeerIDs(df.IncludePeers),
				ExcludePeers:    extractPeerIDs(df.ExcludePeers),
				Contacts:        df.Contacts,
				NonContacts:     df.NonContacts,
				Groups:          df.Groups,
				Broadcasts:      df.Broadcasts,
				Bots:            df.Bots,
				ExcludeMuted:    df.ExcludeMuted,
				ExcludeRead:     df.ExcludeRead,
				ExcludeArchived: df.ExcludeArchived,
			})
		case *tg.DialogFilterChatlist:
			out = append(out, domain.FolderFilter{
				ID:           df.ID,
				Title:        folderTitle(df.ID, df.Title.Text, df.Emoticon),
				Emoji:        df.Emoticon,
				ReadOnly:     true,
				PinnedPeers:  extractPeerIDs(df.PinnedPeers),
				IncludePeers: extractPeerIDs(df.IncludePeers),
			})
		}
	}
	return out
}

// Telegram includes the regular emoji fallback for custom emoji in title text.
func folderTitle(id int, title, emoticon string) string {
	if title != "" {
		return title
	}
	if emoticon != "" {
		return emoticon
	}
	return fmt.Sprintf("Folder %d", id)
}

func extractPeerIDs(peers []tg.InputPeerClass) []int64 {
	ids := make([]int64, 0, len(peers))
	for _, p := range peers {
		switch v := p.(type) {
		case *tg.InputPeerUser:
			ids = append(ids, v.UserID)
		case *tg.InputPeerChat:
			ids = append(ids, v.ChatID)
		case *tg.InputPeerChannel:
			ids = append(ids, v.ChannelID)
		}
	}
	return ids
}
