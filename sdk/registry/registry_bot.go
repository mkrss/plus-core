package registry

import telebot "github.com/mkrss/gfbot"

type BotRegistry struct {
	registry[*telebot.Bot]
}
