package task

import (
	"errors"
	"time"
)

var(
	ErrNoFindTaskPending = errors.New("no task pending")
)

func SummaryReportTask(t Task, started time.Time) (Task, error){
	finished := time.Now()
	return Task{
		ID: t.ID,
		Report_type: t.Report_type,
		Parameters: t.Parameters,
		Status: "completed",
		Result: &Result{Summary: "Report task of summary"},
		Error: nil,
		Attempts: t.Attempts,
		Created_at: t.Created_at,
		Started_at: &started,
		Finished_at: &finished,
		Lease_until: t.Lease_until,
		Lease_token: t.Lease_token,
	}, nil
}