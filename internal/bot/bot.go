package bot

import (
	telegram "github.com/go-telegram/bot"
)

func NewBot(token string, h *Handler) (*telegram.Bot, error) {
	b, err := telegram.New(token)
	if err != nil {
		return nil, err
	}

	b.RegisterHandler(
		telegram.HandlerTypeMessageText,
		"/start",
		telegram.MatchTypeExact,
		StartHandler,
	)

	b.RegisterHandler(
		telegram.HandlerTypeMessageText,
		"https://",
		telegram.MatchTypePrefix,
		h.YouTubeHandler,
	)

	return b, nil
}
