package task

import "os"

const (
	TasksTopic   = "tasks"
	ResultsTopic = "results"
	WorkerGroup  = "workers"
)

type Task struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
}

type Result struct {
	TaskID    int64  `json:"task_id"`
	Text      string `json:"text"`
	Hash      string `json:"hash"`
	Worker    string `json:"worker"`
	Partition int32  `json:"partition"`
}

func Broker() string {
	if v := os.Getenv("KAFKA_BROKER"); v != "" {
		return v
	}
	return "kafka:9092"
}
