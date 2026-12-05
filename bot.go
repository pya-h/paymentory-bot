package main

import (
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

func (bot *PaymentoryBot) Handle(update tgbotapi.Update) {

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
