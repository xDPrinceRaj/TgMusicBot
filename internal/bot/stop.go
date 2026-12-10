/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"fmt"
	"github.com/xdprinceraj/tgmusic/internal/cache"
	"github.com/xdprinceraj/tgmusic/internal/calls"
	"github.com/xdprinceraj/tgmusic/internal/messaging"

	td "github.com/AshokShau/gotdbot"
)

func stopHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId
	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, "The bot isn't streaming in the video chat.", nil)
		return nil
	}

	_ = calls.Calls.Stop(chatID, false)
	_, _ = messaging.Reply(c, m, fmt.Sprintf("<b>Stream ended by</b> %s", firstName(c, m)), replyOpts)
	return nil
}
