package task

import (
	"time"

	"github.com/google/uuid"
)

// State represents the status of a task (Pending, Running, etc.)
type State int

const (
	Pending State = iota
	Scheduled
	Running
	Completed
	Failed
)

// Task is the fundamental unit of work
type Task struct {
	ID            uuid.UUID         `json:"id"`
	Name          string            `json:"name"`
	State         State             `json:"state"`
	Image         string            `json:"image"`    // e.g., "postgres:13"
	Memory        int               `json:"memory"`   // e.g., 1024 (MB)
	Disk          int               `json:"disk"`     // e.g., 20 (GB)
	ExposedPorts  map[string]string `json:"exposed_ports"`
	PortBindings  map[string]string `json:"port_bindings"`
	RestartPolicy string            `json:"restart_policy"`
	StartTime     time.Time         `json:"startTime"`
	FinishTime    time.Time         `json:"finishTime"`
}

// TaskEvent is what the Worker sends back to the Manager
type TaskEvent struct {
	ID        uuid.UUID `json:"id"`
	State     State     `json:"state"`
	Timestamp time.Time `json:"timestamp"`
	Task      Task      `json:"task"`
}