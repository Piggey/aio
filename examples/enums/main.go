package main

import (
	"context"
	"log"
	"log/slog"
	"sync"

	"github.com/Piggey/aio"
)

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

var StatusValues = []Status{StatusTodo, StatusInProgress, StatusDone}

type Priority int

const (
	PriorityLow    Priority = 1
	PriorityMedium Priority = 2
	PriorityHigh   Priority = 3
)

var PriorityValues = []Priority{PriorityLow, PriorityMedium, PriorityHigh}

type (
	Task struct {
		Title    string   `json:"title"`
		Status   Status   `json:"status"`
		Priority Priority `json:"priority"`
	}

	ListTasksRequest struct {
		Status Status `query:"status" validate:"omitempty,oneof=todo in_progress done" json:"-" xml:"-"`
	}

	ListTasksResponse struct {
		Tasks    []Task   `json:"tasks"`
		Statuses []Status `json:"statuses"`
	}

	CreateTaskRequest struct {
		Title    string   `json:"title" validate:"required"`
		Priority Priority `json:"priority" validate:"oneof=1 2 3"`
	}
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New(
		"enums example", "v1.0.0",
		aio.WithOpenAPIOptions(
			aio.WithEnumType(StatusValues),
			aio.WithEnumType(PriorityValues),
		),
	)

	var mu sync.Mutex
	tasks := []Task{
		{Title: "napisac przyklady", Status: StatusDone, Priority: PriorityHigh},
		{Title: "wyniesc smieci", Status: StatusTodo, Priority: PriorityLow},
	}

	app.Get("/tasks", func(ctx context.Context, req ListTasksRequest) (ListTasksResponse, error) {
		mu.Lock()
		defer mu.Unlock()

		resp := ListTasksResponse{Tasks: []Task{}, Statuses: StatusValues}
		for _, task := range tasks {
			if req.Status == "" || task.Status == req.Status {
				resp.Tasks = append(resp.Tasks, task)
			}
		}

		return resp, nil
	})

	app.Post("/tasks", func(ctx context.Context, req CreateTaskRequest) (Task, error) {
		mu.Lock()
		defer mu.Unlock()

		task := Task{Title: req.Title, Status: StatusTodo, Priority: req.Priority}
		tasks = append(tasks, task)
		return task, nil
	})

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
