package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"softly/model"
	"softly/service"
	"softly/utils"
	"strconv"
	"time"
)

type HandlerConfig struct {
	Mux           http.Handler
	ChannelConfig *EventChannelConfig
	EventChannel  chan Event
}

func NewHandlerConfig(c *EventChannelConfig) *HandlerConfig {
	return &HandlerConfig{
		ChannelConfig: c,
		EventChannel:  c.Channel,
	}
}

func (c *HandlerConfig) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	currentTasks := service.GetTasks()
	data := utils.Response{
		Code:    200,
		Message: "Get tasks success",
		Data:    currentTasks,
	}

	// Marshal the Go struct into JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header to indicate JSON
	w.Header().Set("Content-Type", "application/json")
	// Write the JSON bytes to the response writer
	w.Write(jsonData)
}

func (c *HandlerConfig) GetTaskByIdHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Errorf("Error parsing id", err)
		return
	}

	currentTask := service.GetTaskById(idInt)
	data := utils.Response{
		Code:    200,
		Message: "Get task by id success",
		Data:    currentTask,
	}

	// Marshal the Go struct into JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header to indicate JSON
	w.Header().Set("Content-Type", "application/json")
	// Write the JSON bytes to the response writer
	w.Write(jsonData)
}

func (c *HandlerConfig) PostTaskHandler(w http.ResponseWriter, r *http.Request) {
	var newTask model.Task
	err := json.NewDecoder(r.Body).Decode(&newTask) // Using json.NewDecoder for efficiency
	if err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		fmt.Println("time ", time.Now())
		fmt.Printf("newTask %+v\n", newTask)
		fmt.Printf("Error parsing JSON : %+v", err.Error())
		return
	}

	newEvent := &Event{
		EventType: EventPost,
		Id:        0,
		Data:      newTask,
	}

	go func() {
		c.EventChannel <- *newEvent
		fmt.Printf("Sending Post message to event channel success, value : %+v\n", newEvent)
	}()

	data := utils.Response{
		Code:    200,
		Message: "Create task success",
		Data:    "",
	}
	fmt.Printf("data : %+v\n", data)

	// Marshal the Go struct into JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header to indicate JSON
	w.Header().Set("Content-Type", "application/json")
	// Write the JSON bytes to the response writer
	w.Write(jsonData)
}

func (c *HandlerConfig) PutTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Errorf("Error parsing id", err)
		return
	}

	var taskData model.Task
	err = json.NewDecoder(r.Body).Decode(&taskData) // Using json.NewDecoder for efficiency
	if err != nil {
		fmt.Printf("Error parsingi json : %+v\n", err.Error())
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	newEvent := &Event{
		EventType: EventPut,
		Id:        idInt,
		Data:      taskData,
	}

	go func() {
		c.EventChannel <- *newEvent
		fmt.Printf("Sending Put message to event channel success")
	}()

	data := utils.Response{
		Code:    200,
		Message: "Update task by id success",
		Data:    "",
	}

	// Marshal the Go struct into JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header to indicate JSON
	w.Header().Set("Content-Type", "application/json")
	// Write the JSON bytes to the response writer
	w.Write(jsonData)
}

func (c *HandlerConfig) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Errorf("Error parsing id", err)
		return
	}

	deletedTask, deleteSuccess := service.DeleteTask(idInt)

	successString := ""
	if deleteSuccess {
		successString = "Delete task by id success"
	}

	data := utils.Response{
		Code:    200,
		Message: successString,
		Data:    deletedTask,
	}

	// Marshal the Go struct into JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set the Content-Type header to indicate JSON
	w.Header().Set("Content-Type", "application/json")
	// Write the JSON bytes to the response writer
	w.Write(jsonData)
}
