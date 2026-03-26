package main

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth/qrlogin"
)

func main() {
	client := telegram.NewClient(telegram.TestAppID, telegram.TestAppHash, telegram.Options{})
	if err := client.Run(context.Background(), func(ctx context.Context) error {
		api := client.API()

		qr := qrlogin.NewQR(api, telegram.TestAppID, telegram.TestAppHash, qrlogin.Options{})
		tgAuth, err := qr.Auth(ctx, nil, func(ctx context.Context, token qrlogin.Token) error {
			fmt.Printf("QR URL: %s\n", token.URL())
			return nil
		})
		if err != nil {
			return fmt.Errorf("some error with Authorization: %w", err)
		}
		fmt.Printf("Authorized: %s\n\n", tgAuth.User)
		api.AuthLogOut(ctx)
		return nil
	}); err != nil {
		panic(err)
	}
}
