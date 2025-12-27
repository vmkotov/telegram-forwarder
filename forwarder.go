package forwarder

import (
	"log"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type MessageForwarder struct {
	bot           *tgbotapi.BotAPI
	forwardChatID int64
}

func New(bot *tgbotapi.BotAPI, forwardChatID int64) *MessageForwarder {
	return &MessageForwarder{
		bot:           bot,
		forwardChatID: forwardChatID,
	}
}

func (mf *MessageForwarder) Forward(msg *tgbotapi.Message) {
	if mf.forwardChatID == 0 || mf.bot == nil {
		return
	}
	if msg.From != nil && msg.From.ID == mf.bot.Self.ID {
		return
	}
	forward := tgbotapi.NewForward(mf.forwardChatID, msg.Chat.ID, msg.MessageID)
	if _, err := mf.bot.Send(forward); err != nil {
		log.Printf("❌ Не удалось переслать: %v", err)
	} else {
		log.Printf("✅ Сообщение переслано в %d", mf.forwardChatID)
	}
}
