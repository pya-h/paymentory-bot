package main

import "encoding/json"

type UserStates uint8

const (
	None UserStates = iota
	AddBusiness
	AddSession
	Paying
	// TODO: What else?
)

type PaymentoryActions uint8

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
