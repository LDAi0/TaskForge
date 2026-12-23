package worker

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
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
	id int
}

func NewWorker(r Reposiroty, Id int) *Worker{
	return &Worker{
		repository: r,
		id: Id,
	}
}

type PoolWorker struct{
	repository Reposiroty
	quantity int
}

func NewPool(r Reposiroty, qt int) *PoolWorker{
	return &PoolWorker{
		repository: r,
		quantity: qt,
	}
}

func (p *PoolWorker) Run (ctx context.Context) error{
	var wg sync.WaitGroup
	for i := 0; i < p.quantity; i++ {
		wrk := NewWorker(p.repository, i)
		wg.Go(func(){
			if err := wrk.Run(ctx); err!=nil{
				slog.Error("worker is down", "error", err, "worker id", wrk.id)
			}
		})
	}
	wg.Wait(); return nil
}
func (w *Worker) Run (ctx context.Context) error{
	for{
		if err := ctx.Err(); err != nil {
			return nil
		}
		t, err := w.repository.ReportTask(ctx)
		if err != nil{
			if errors.Is(err, task.ErrNoFindTaskPending){
				time.Sleep(1000 * time.Millisecond)
				continue
			}
			slog.Error("worker error", "error", err, "id", w.id)
			time.Sleep(1000 * time.Millisecond)
			continue
		}
		if t.Attempts == 100{
			t.Status = "failed"
			failedTask := failTask(t, err)
			_, updateErr := w.repository.Update(ctx, failedTask)
			if updateErr != nil {
				slog.Error("update failed task", "error", err, "worker id", w.id)
				time.Sleep(1000 * time.Millisecond)
			}
			slog.Error("report task error", "error", err, "worker id", w.id)
			time.Sleep(1000 * time.Millisecond)
			continue
		}
		switch
		{
		case (strings.ToLower(t.Report_type))=="summary":
			reportedTask, err := task.SummaryReportTask(t, time.Now())
			if err != nil{
				failedTask := failTask(reportedTask, err)
				_, updateErr := w.repository.Update(ctx, failedTask)
				if updateErr != nil {
					slog.Error("update failed task", "error", err, "worker id", w.id)
					time.Sleep(1000 * time.Millisecond)
				}
				slog.Error("report task error", "error", err, "worker id", w.id)
				time.Sleep(1000 * time.Millisecond)
				continue
			}
			
			if !reportedTask.Lease_until.After(time.Now()){
				slog.Error("lease is passed", "worker id", w.id)
				time.Sleep(1000 * time.Millisecond)
				continue
			}

			if _, errUpdate := w.repository.Update(ctx, reportedTask); errUpdate!=nil{
				slog.Error("update task error", "error", errUpdate, "worker id", w.id)
				time.Sleep(1000 * time.Millisecond)
				continue
			}
		default:
			failedTask := failTask(t,errors.New("unknown report type"))
			_, err := w.repository.Update(ctx, failedTask)
			if err!=nil{
				slog.Error("update failed task", "error", err, "worker id", w.id)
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