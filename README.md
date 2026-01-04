
 Telegram Message Forwarder

Библиотека для пересылки сообщений между чатами Telegram.

## Установка
```bash
go get github.com/vmkotov/telegram-forwarder

import "github.com/vmkotov/telegram-forwarder"

// Создаем forwarder
forwarder := forwarder.New(bot, -1001234567890)

// Пересылаем сообщение
forwarder.Forward(message)