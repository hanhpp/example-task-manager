package service

import (
	"softly/model"
	"time"
)

// {ID:2,Name:"Task 1 ",Priority: 1,Done:false,Created:  time.Now()}
//curl -X POST -H "Content-Type: application/json" -d '{"key1": "value1", "key2": "value2"}' YOUR_URL_HERE
// curl --location 'localhost:8080/tasks' \
// --header 'Content-Type: application/json' \
// --data '{
//  "ID": 2,
//  "Name": "Task 2",
//  "Priority": 1,
//  "Done": false,
// "Created": "2006-01-02T15:04:05Z"
//   }'

// Storing tasks locally
var tasks []model.Task = []model.Task{
	{
		ID:       1,
		Name:     "Task 1 ",
		Priority: 1,
		Done:     false,
		Created:  time.Now(),
	},
	{
		ID:       2,
		Name:     "Task 2 ",
		Priority: 1,
		Done:     false,
		Created:  time.Now(),
	},
	{
		ID:       3,
		Name:     "Task 3 ",
		Priority: 1,
		Done:     false,
		Created:  time.Now(),
	},
}

var CurrentIndex = 1

func GetTasks() []model.Task {
	return tasks
}

func GetTaskById(id int) model.Task {
	for _, v := range tasks {
		if v.ID == id {
			return v
		}
	}
	return model.Task{}
}

func CreateTask(task model.Task) int {
	CurrentIndex += 1
	task.ID = CurrentIndex
	tasks = append(tasks, task)
	return task.ID
}

func PutTask(id int, data model.Task) bool {
	currentTask := GetTaskById(id)
	newTask := &model.Task{
		Name:     currentTask.Name,
		Priority: currentTask.Priority,
		Done:     currentTask.Done,
		Created:  currentTask.Created,
	}
	if data.Name != "" {
		newTask.Name = data.Name
	}

	if data.Priority != 0 {
		newTask.Priority = data.Priority
	}

	for i, v := range tasks {
		if v.ID == id {
			tasks[i] = *newTask
		}
	}
	return true
}

func DeleteTask(id int) (*model.Task, bool) {
	deleteSuccess := false
	deletedTask := &model.Task{}
	for i, v := range tasks {
		if v.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			deleteSuccess = true
			deletedTask = &v
		}
	}
	return deletedTask, deleteSuccess
}
