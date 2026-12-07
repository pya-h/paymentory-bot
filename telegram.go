package main

import (
	"encoding/json"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type UserStates uint8

const (
	None UserStates = iota
	AddBusiness
	AddSession
	Paying
	// TODO: What else?
)

type StateCache struct {
	Data json.RawMessage `json:"data"` // TODO: Which one? Holding whole data as raw, or defining all fields and make them all nullable?
}

type CurrentUserState struct {
	ChatId int        `json:"chat_id"`
	State  UserStates `json:"state"`
	Cache  StateCache `json:"cache"`
}

type ActionTypes uint8

const (
	ViewSessions ActionTypes = iota
	ViewBusinesses
	// TODO: Others...
)

type CallbackQueryData struct {
	Action ActionTypes `json:"a,omitempty"`
	Data   any         `json:"d,omitempty"`
}

type CallbackQueryExtended struct {
	*tgbotapi.CallbackQuery
	DataEx CallbackQueryData `json:"-"`
}

func NewCallbackQueryExtended(query *tgbotapi.CallbackQuery) *CallbackQueryExtended {
	return &CallbackQueryExtended{CallbackQuery: query}
}

func (query *CallbackQueryExtended) Load() (*CallbackQueryExtended, error) { // returning itself is just to simplify instantiations
	if err := json.Unmarshal([]byte(query.Data), &query.DataEx); err != nil {
		return query, err
	}
	return query, nil
}

func (query *CallbackQueryExtended) JsonData() (string, error) {
	if jsonData, err := json.Marshal(query.DataEx); err != nil {
		return "", err
	} else {
		return string(jsonData), nil
	}
}
