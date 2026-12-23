package task

import (
	"time"

	"github.com/google/uuid"
)

type Task struct{
	ID 			string
	Report_type string
	Parameters 	Parameters
	Status 		string
	Result 		*Result
	Error 		*Error
	Attempts 	int32
	Created_at 	time.Time
	Started_at 	*time.Time
	Finished_at *time.Time
	Lease_until *time.Time
	Lease_token *uuid.UUID
}

type HealthStatus struct{
	Status 			 string
	Response_Time_Ms int
}

type Parameters struct{
	PeriodDays int `json:"period_days"`
}

type PostInput struct{
	Parameters Parameters `json:"parameters"`
	ReportType string	  `json:"report_type"`
}

type Result struct{
	Summary string `json:"summary"`
}

type Error struct{
	Details *string `json:"details,omitempty"`
	Message string	`json:"message"`
}