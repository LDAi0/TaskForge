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
		if err := ctx.Err(); err != nil {
			return err
		}
		t, err := w.repository.ReportTask(ctx)
		if err != nil{
			if errors.Is(err, task.ErrNoFindTaskPending){
				time.Sleep(1000 * time.Millisecond)
				continue
			}
			slog.Error("worker error", "error", err)
			time.Sleep(1000 * time.Millisecond)
			continue
		}
		switch
		{
		case (strings.ToLower(t.Report_type))=="summary":
			reportedTask, err := task.SummaryReportTask(t, time.Now())
			if err != nil{
				failedTask := failTask(reportedTask, err)
				_, err = w.repository.Update(ctx, failedTask)
				if err != nil {
					slog.Error("update failed task", "error", err)
					time.Sleep(1000 * time.Millisecond)
				}
				slog.Error("report task error", "error", err)
				time.Sleep(1000 * time.Millisecond)
				continue
			}
			
			if reportedTask.Lease_until.After(time.Now()){
				slog.Error("lease is passed")
				time.Sleep(1000 * time.Millisecond)
				continue
			}

			if _, errUpdate := w.repository.Update(ctx, reportedTask); errUpdate!=nil{
				slog.Error("update task error", "error", errUpdate)
				time.Sleep(1000 * time.Millisecond)
				continue
			}
		default:
			failedTask := failTask(t,errors.New("unknown report type"))
			_, err := w.repository.Update(ctx, failedTask)
			if err!=nil{
				slog.Error("update failed task", "error", err)
				time.Sleep(1000 * time.Millisecond)
				continue
			}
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
	reportedTask.Finished_at = &failTime
	return reportedTask
}