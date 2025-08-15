package main

import (
	"fmt"
	"net/http"
	"softly/handler"
	"time"
)

func SetupServer(c *handler.EventChannelConfig) *http.ServeMux {
	handlerConfig := handler.NewHandlerConfig(c)
	fmt.Printf("Init handler success %+v\n", handlerConfig)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", handlerConfig.GetTasksHandler)
	mux.HandleFunc("GET /tasks/{id}", handlerConfig.GetTaskByIdHandler)
	mux.HandleFunc("POST /tasks", handlerConfig.PostTaskHandler)
	mux.HandleFunc("PUT /tasks/{id}", handlerConfig.PutTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}", handlerConfig.DeleteTaskHandler)
	return mux
}

func SetupEventChannels() *handler.EventChannelConfig {
	config := &handler.EventChannelConfig{}
	config.Init()
	go StartEventLoop(config)
	return config
}

const DELAY = 1 * time.Second

func StartEventLoop(c *handler.EventChannelConfig) {
	fmt.Println("Starting event loop")
	for {
		select {
		case msg := <-c.Channel:
			handler.HandlerEvents(msg)
		default:
			fmt.Println("No new event, wait for a bit...")
			time.Sleep(DELAY)
		}
	}
}
func main() {
	config := SetupEventChannels()
	newServer := SetupServer(config)
	fmt.Println("Server listening on :8080")
	muxWithMiddlewares := http.TimeoutHandler(newServer, time.Second*5, "Timeout!")
	http.ListenAndServe(":8080", muxWithMiddlewares)
}
