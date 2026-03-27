package domain

import (
	"context"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

type Session struct {
	ID      string
	Client  *telegram.Client
	Api     *tg.Client
	Ctx     context.Context
	Cancel  context.CancelFunc
	Updates chan *Message
}
