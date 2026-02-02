package main

import (
	"aggregator/auth"
	"aggregator/service"
	"aggregator/state"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

const (
	appID   = 1
	apiHash = ""

	phone              = "+"
	targetChannelTitle = ""
)

func main() {
	// загружаем состояние из файла
	state.LoadState()

	for {
		ctx := context.Background()

		client := telegram.NewClient(appID, apiHash, telegram.Options{
			SessionStorage: &session.FileStorage{
				Path: "session.json",
			},
		})
		err := client.Run(ctx, func(ctx context.Context) error {
			auth.RunAuth(ctx, client, phone)
			api := client.API()
			sources := []string{"bbbreaking", "markettwits", "MSCinsider", "ProfitGate"}
			for _, sourceTitle := range sources {
				resendNewMessages(sourceTitle, api, ctx)
			}
			return nil
		})
		if err != nil {
			log.Println("Ошибка клиента:", err)
		}
		time.Sleep(10 * time.Second)
	}
}

func resendNewMessages(sourceTitle string, api *tg.Client, ctx context.Context) error {
	res, err := api.ContactsResolveUsername(ctx, sourceTitle)
	if err != nil {
		return err
	}

	ch := res.Chats[0].(*tg.Channel)

	history, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer: &tg.InputPeerChannel{
			ChannelID:  ch.ID,
			AccessHash: ch.AccessHash,
		},
		Limit: 20, // получаем несколько последних сообщений
	})
	if err != nil {
		return err
	}

	targetPeer, err := service.GetTargetChannel(api, targetChannelTitle, ctx)
	if err != nil {
		return err
	}

	h := history.(*tg.MessagesChannelMessages)
	// идем от старых к новым
	for i := len(h.Messages) - 1; i >= 0; i-- {
		msg, ok := h.Messages[i].(*tg.Message)
		if !ok {
			continue
		}

		// проверка: если сообщение уже переслано, пропускаем
		if msg.ID <= state.GetMessageIDs()[sourceTitle] {
			continue
		}

		text := fmt.Sprintf("%s\n\nИсточник: @%s", msg.Message, sourceTitle)
		err := service.SendTextToTargetChannel(ctx, api, targetPeer, text)
		if err != nil {
			log.Println("Не удалось отправить сообщение:", err)
		}

		// обновляем последний ID
		state.SetMessageIDs(sourceTitle, msg.ID)
	}

	// сохраняем состояние после обработки канала
	state.SaveState()

	return nil
}
