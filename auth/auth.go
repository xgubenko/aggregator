package auth

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

func RunAuth(ctx context.Context, client *telegram.Client, phone string) error {
	return client.Auth().IfNecessary(ctx, auth.NewFlow(
		auth.Constant(phone, "", auth.CodeAuthenticatorFunc(
			func(ctx context.Context, sent *tg.AuthSentCode) (string, error) {
				fmt.Print("Enter code: ")
				var code string
				fmt.Scanln(&code)
				return code, nil
			},
		)),
		auth.SendCodeOptions{},
	))
}
