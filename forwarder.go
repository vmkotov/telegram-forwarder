package forwarder

import (
    "log"
    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// MessageForwarder - объект для постоянной пересылки сообщений в фиксированный чат.
// Используйте этот объект, если нужно пересылать много сообщений в один и тот же чат.
type MessageForwarder struct {
    bot           *tgbotapi.BotAPI
    forwardChatID int64
}

// New создаёт новый MessageForwarder.
// Параметры:
//   bot - инициализированный объект бота Telegram API
//   forwardChatID - ID чата, в который будут пересылаться все сообщения
func New(bot *tgbotapi.BotAPI, forwardChatID int64) *MessageForwarder {
    return &MessageForwarder{
        bot:           bot,
        forwardChatID: forwardChatID,
    }
}

// Forward пересылает сообщение в чат, указанный при создании MessageForwarder.
// Метод автоматически проверяет корректность настроек и предотвращает
// пересылку сообщений от самого бота (защита от зацикливания).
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

// JustForward - простая функция для одноразовой пересылки сообщения.
// Не требует создания объекта MessageForwarder. Идеально подходит для:
//   - Разовых пересылок
//   - Пересылки в разные чаты
//   - Быстрых прототипов и тестирования
//
// Параметры:
//   bot - инициализированный объект бота Telegram API
//   msg - сообщение для пересылки
//   forwardChatID - ID чата, куда переслать сообщение
func JustForward(bot *tgbotapi.BotAPI, msg *tgbotapi.Message, forwardChatID int64) {
    // Проверяем входные параметры
    if forwardChatID == 0 || bot == nil || msg == nil {
        log.Printf("❌ JustForward: некорректные параметры")
        return
    }
    
    // Защита от пересылки сообщений самого бота
    if msg.From != nil && msg.From.ID == bot.Self.ID {
        return
    }
    
    // Создаём запрос на пересылку
    forward := tgbotapi.NewForward(forwardChatID, msg.Chat.ID, msg.MessageID)
    
    // Выполняем пересылку
    if _, err := bot.Send(forward); err != nil {
        log.Printf("❌ JustForward: не удалось переслать: %v", err)
    } else {
        log.Printf("✅ JustForward: сообщение переслано в %d", forwardChatID)
    }
}
