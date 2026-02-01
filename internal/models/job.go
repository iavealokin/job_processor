package models

type ActionType int

const (
	Create ActionType = iota
	Read
	Update
	Delete
)

type Job struct {
	Action ActionType       `json:"action"`
	Task   Task             `json:"task"`
	Reply  chan interface{} `json:"reply"`
}
