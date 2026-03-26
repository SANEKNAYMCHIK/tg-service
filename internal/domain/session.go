package domain

import (
	"context"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

type Session struct {
	ID     int
	Client *telegram.Client
	Api    *tg.Client
	Ctx    context.Context
	Cancel context.CancelFunc
}
