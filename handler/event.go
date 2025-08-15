package handler

import (
	"fmt"
	"softly/model"
	"softly/service"
)

type EventType int

const (
	EventPost EventType = iota
	EventPut
)

type Event struct {
	EventType EventType
	Id        int
	Data      model.Task
}

type EventChannelConfig struct {
	Channel chan Event
}

func (c *EventChannelConfig) Init() *EventChannelConfig {
	eChan := make(chan Event, 1000)
	c.Channel = eChan
	return c
}

func HandlerEvents(e Event) {
	fmt.Printf("Received event : %+v\n", e)
	switch e.EventType {
	case EventPost:
		HandlerPostEvent(e)
	case EventPut:
		HandlerPutEvent(e)
	default:
		HandlerUnknownEvent(e)
		return
	}
}

func HandlerUnknownEvent(e Event) {
	fmt.Printf("Unknown event type received %+v\n", e)
}

func HandlerPostEvent(e Event) {
	fmt.Println("Handling Post event...")
	//Create new data
	id := service.CreateTask(e.Data)
	fmt.Printf("Create tasks success for id : %d\n", id)
}

func HandlerPutEvent(e Event) {
	//Update new data
	success := service.PutTask(e.Id, e.Data)
	if success {
		fmt.Printf("Update task success for id : %d\n", e.Id)
	} else {
		fmt.Printf("Update task failed for id : %d\n", e.Id)
	}
}
