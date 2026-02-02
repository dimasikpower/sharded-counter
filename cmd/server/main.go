package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"sharded-counter/internal/counter"
)

func init() {
	log.Printf("PaddedCounter size: %d bytes (should be %d)", unsafe.Sizeof(counter.PaddedCounter{}), counter.CacheLineSize)
}

const shards = 64

var (
	globalCounter int64 // для распределения по шардам
	shardedCtr    = counter.New(shards)
)

func getShardIndex() int {
	n := int(atomic.AddInt64(&globalCounter, 1))
	return n % shardedCtr.ShardCount()
}

func incHandler(w http.ResponseWriter, r *http.Request) {
	slot := getShardIndex()
	shardedCtr.Inc(slot)
	w.WriteHeader(http.StatusOK)
}

func valueHandler(w http.ResponseWriter, r *http.Request) {
	total := shardedCtr.Value()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, strconv.FormatInt(total, 10))
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	mux := http.NewServeMux()
	mux.HandleFunc("/inc", incHandler)
	mux.HandleFunc("/value", valueHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Starting server on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-sigCh
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	} else {
		log.Println("Server stopped gracefully")
	}
}
