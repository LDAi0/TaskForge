package worker

import (
	"taskforge/internal/task"
	"time"
)

type Worker struct{}

func NewWorker(t task.Task) *Worker{
	return &Worker{}
}

func (w *Worker) ReportTask(t task.Task) (task.Task, error){
	started := time.Now()
	return task.Task{
		ID: t.ID,
		Report_type: t.Report_type,
		Parameters: t.Parameters,
		Status: "completed",
		Result: &task.Result{Summary: "summary"},
		Error: nil,
		Attempts: t.Attempts+1,
		Created_at: t.Created_at,
		Started_at: &started,
		Finished_at: &time.Now(),
		Lease_until: nil,
	}, nil
}