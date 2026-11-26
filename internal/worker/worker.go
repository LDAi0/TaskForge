package worker

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"taskforge/internal/task"
	"time"
)

var(
	emptyTask = task.Task{}
)

type Reposiroty interface{
	ReportTask(context.Context) (task.Task,error)
	Update(ctx context.Context, tsk task.Task) (task.Task, error)
}

type Worker struct{
	repository Reposiroty
}

func NewWorker(r Reposiroty) *Worker{
	return &Worker{
		repository: r,
	}
}

func (w *Worker) Run (ctx context.Context) error{
	for{
		t, err := w.repository.ReportTask(ctx)
		if err != nil{
			if errors.Is(err, task.ErrNoFindTaskPending){
				time.Sleep(1000 * time.Millisecond)
				continue
			}
			slog.Error("worker error", "error", err)
		}
		switch
		{
		case (strings.ToLower(t.Report_type))=="summary":
			reportedTask, err := task.SummaryReportTask(t, time.Now())
			if err != nil{
				failTask(reportedTask, err)
				slog.Error("report task error", "error", err)
				continue
			}
			
			if _, errUpdate := w.repository.Update(ctx, reportedTask); errUpdate!=nil{
				slog.Error("update task error", "error", err)
				continue
			}
		default:
			slog.Error("unknown report type")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func failTask(reportedTask task.Task, err error) task.Task{
	details := err.Error()
	failTime := time.Now()
	reportedTask.Error =  &task.Error{
		Message: "Failed report task",
		Details: &details,
	}
	reportedTask.Status = "failed"
	reportedTask.Started_at = &failTime
	reportedTask.Finished_at = &failTime
	return reportedTask
}