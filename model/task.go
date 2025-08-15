package model

import "time"

type Task struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Priority int       `json:"priority"`
	Done     bool      `json:"done"`
	Created  time.Time `json:"created"`
}
