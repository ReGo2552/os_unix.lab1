package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"lab4_scalable_service/internal/task"
)

func main() {
	broker := task.Broker()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.RecordPartitioner(kgo.RoundRobinPartitioner()),
		kgo.ConsumeTopics(task.ResultsTopic),
		kgo.AllowAutoTopicCreation(),
	)
	if err != nil {
		log.Fatalf("create kafka client: %v", err)
	}
	defer client.Close()

	var (
		mu       sync.Mutex
		results  = make([]task.Result, 0)
		byWorker = make(map[string]int)
		seq      atomic.Int64
	)

	go func() {
		for ctx.Err() == nil {
			fetches := client.PollFetches(ctx)
			if ctx.Err() != nil {
				return
			}
			if errs := fetches.Errors(); len(errs) > 0 {
				for _, fe := range errs {
					log.Printf("results fetch error: %v", fe.Err)
				}
				time.Sleep(time.Second)
				continue
			}
			for _, rec := range fetches.Records() {
				var res task.Result
				if err := json.Unmarshal(rec.Value, &res); err != nil {
					log.Printf("invalid result: %v", err)
					continue
				}
				mu.Lock()
				results = append(results, res)
				byWorker[res.Worker]++
				mu.Unlock()
			}
		}
	}()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		n := 1
		if raw := r.URL.Query().Get("n"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 {
				http.Error(w, "invalid parameter n", http.StatusBadRequest)
				return
			}
			n = parsed
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}
		text := strings.TrimSpace(string(body))

		records := make([]*kgo.Record, 0, n)
		ids := make([]int64, 0, n)
		for range n {
			id := seq.Add(1)
			t := text
			if t == "" {
				t = fmt.Sprintf("task-%d", id)
			} else if n > 1 {
				t = fmt.Sprintf("%s-%d", t, id)
			}
			payload, err := json.Marshal(task.Task{ID: id, Text: t})
			if err != nil {
				http.Error(w, "marshal task failed", http.StatusInternalServerError)
				return
			}
			records = append(records, &kgo.Record{Topic: task.TasksTopic, Value: payload})
			ids = append(ids, id)
		}

		pubCtx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if err := client.ProduceSync(pubCtx, records...).FirstErr(); err != nil {
			http.Error(w, fmt.Sprintf("kafka produce failed: %v", err), http.StatusBadGateway)
			return
		}

		writeJSON(w, http.StatusAccepted, map[string]any{
			"queued": len(ids),
			"ids":    ids,
		})
	})

	mux.HandleFunc("GET /results", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		items := slices.Clone(results)
		counts := maps.Clone(byWorker)
		mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"total":     len(items),
			"by_worker": counts,
			"results":   items,
		})
	})

	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		total := len(results)
		counts := maps.Clone(byWorker)
		mu.Unlock()

		writeJSON(w, http.StatusOK, map[string]any{
			"total":     total,
			"by_worker": counts,
		})
	})

	server := &http.Server{Addr: ":8080", Handler: mux}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("manager listening on :8080 (broker=%s)", broker)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http server: %v", err)
	}
	log.Printf("manager stopped")
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(data)
}
