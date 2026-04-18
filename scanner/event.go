package scanner

import "time"

type Event struct {
	Description string
	UserInput   string
	DateAt      time.Time
}

func NewEvent(description string, userunput string) Event {
	return Event{
		Description: description,
		UserInput:   userunput,
		DateAt:      time.Now(),
	}
}
