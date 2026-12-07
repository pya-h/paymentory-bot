package main

import (
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type PaymentoryBot struct {
	*tgbotapi.BotAPI
}

func NewPaymenttoryBot(token string) *PaymentoryBot {
	return &PaymentoryBot{
		BotAPI: Try("Bot setup", tgbotapi.NewBotAPI, token),
	}
}

func (bot *PaymentoryBot) RegisterCommands() error {
	// TODO: Define commands here
	return nil
}

func (bot *PaymentoryBot) HandleCallbackQuery(query *CallbackQueryExtended) {
	// TODO:
}

func (bot *PaymentoryBot) HandleMessage(message *tgbotapi.Message) {
	// TODO:
}

func (bot *PaymentoryBot) HandleCommand(command string, message *tgbotapi.Message) {
	// TODO:
}

func (bot *PaymentoryBot) Handle(update tgbotapi.Update) {
	if update.Message != nil {
		if text, isCommand := strings.CutPrefix(strings.TrimSpace(update.Message.Text), "/"); !isCommand {
			bot.HandleMessage(update.Message)
		} else {
			bot.HandleCommand(text, update.Message)
		}
	} else if update.CallbackQuery != nil {
		query, err := NewCallbackQueryExtended(update.CallbackQuery).Load()
		if err != nil {
			// TODO: Send bot error message; Also maybe write a Try specific for these ones?
			return
		}
		bot.HandleCallbackQuery(query)
	}
}

func (bot *PaymentoryBot) Poll(timeout int) error {
	if err := bot.RegisterCommands(); err != nil {
		return err
	}
	updateCfg := tgbotapi.NewUpdate(0)
	updateCfg.Timeout = timeout
	updatesChann, err := bot.GetUpdatesChan(updateCfg)
	if err != nil {
		return err
	}
	for update := range updatesChann {
		go bot.Handle(update) // TODO: CHECK! Which one is better? goroutine handling, or normal handle
	}
	return nil
}
