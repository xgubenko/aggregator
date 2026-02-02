package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gotd/td/tg"
)

func GetTargetChannel(api *tg.Client, channelUsername string, ctx context.Context) (*tg.InputPeerChannel, error) {
	res, err := api.ContactsResolveUsername(ctx, channelUsername)
	if err != nil {
		return nil, err
	}

	ch := res.Chats[0].(*tg.Channel)

	if !ch.AdminRights.PostMessages {
		full, _ := api.ChannelsGetFullChannel(ctx, ch.AsInput())
		fmt.Printf("Full channel: %+v\n", full)
		log.Fatal("Аккаунт не имеет права писать в канал! Проверь админку и создай новую сессию.")
	} else {
		return &tg.InputPeerChannel{
			ChannelID:  ch.ID,
			AccessHash: ch.AccessHash,
		}, nil
	}
	return nil, nil
}

func SendTextToTargetChannel(ctx context.Context, api *tg.Client, targetPeer *tg.InputPeerChannel, text string) error {
	randomID := time.Now().UnixNano()
	_, err := api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		Peer:     targetPeer,
		Message:  text,
		RandomID: randomID,
	})

	if err != nil {
		log.Println("Ошибка отправки:", err)
		return err
	}

	log.Println("Сообщение отправлено:", text)
	return nil
}
