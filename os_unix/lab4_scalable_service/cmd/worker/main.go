package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"lab4_scalable_service/internal/task"
)

const workDelay = 200 * time.Millisecond

func main() {
	broker := task.Broker()
	workerID, err := os.Hostname()
	if err != nil {
		log.Fatalf("get hostname: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.ConsumerGroup(task.WorkerGroup),
		kgo.ConsumeTopics(task.TasksTopic),
		kgo.AllowAutoTopicCreation(),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		log.Fatalf("create kafka client: %v", err)
	}
	defer client.Close()

	log.Printf("worker %s started (broker=%s)", workerID, broker)

	for ctx.Err() == nil {
		fetches := client.PollRecords(ctx, 1)
		if ctx.Err() != nil {
			break
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			for _, fe := range errs {
				log.Printf("fetch error: %v", fe.Err)
			}
			time.Sleep(time.Second)
			continue
		}
		for _, rec := range fetches.Records() {
			handle(client, rec, workerID)
		}
	}

	log.Printf("worker %s stopped", workerID)
}

func handle(client *kgo.Client, rec *kgo.Record, workerID string) {
	doneCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var t task.Task
	if err := json.Unmarshal(rec.Value, &t); err != nil {
		log.Printf("worker %s: invalid task at %d:%d: %v", workerID, rec.Partition, rec.Offset, err)
		_ = client.CommitRecords(doneCtx, rec)
		return
	}

	time.Sleep(workDelay)

	sum := sha256.Sum256([]byte(t.Text))
	res := task.Result{
		TaskID:    t.ID,
		Text:      t.Text,
		Hash:      hex.EncodeToString(sum[:]),
		Worker:    workerID,
		Partition: rec.Partition,
	}

	payload, err := json.Marshal(res)
	if err != nil {
		log.Printf("worker %s: marshal result: %v", workerID, err)
		return
	}

	if err := client.ProduceSync(doneCtx, &kgo.Record{
		Topic: task.ResultsTopic,
		Value: payload,
	}).FirstErr(); err != nil {
		log.Printf("worker %s: produce result #%d: %v", workerID, t.ID, err)
		return
	}

	if err := client.CommitRecords(doneCtx, rec); err != nil {
		log.Printf("worker %s: commit %d:%d: %v", workerID, rec.Partition, rec.Offset, err)
		return
	}

	log.Printf("worker %s: task #%d (partition=%d) hash=%s", workerID, t.ID, rec.Partition, res.Hash[:12])
}
