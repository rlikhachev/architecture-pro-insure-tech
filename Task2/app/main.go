package main

import (
	"container/list"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

const (
	cacheChunk = 32 * 1024
	cacheTTL   = 30 * time.Second
	cacheCap   = 20 * 1024 * 1024
)

var (
	reqTotal atomic.Int64
	mu       sync.Mutex
	cache    = list.New()
	cacheSum int
)

type entry struct {
	exp time.Time
	buf []byte
}

func touchCache() {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	for e := cache.Front(); e != nil; {
		en := e.Value.(*entry)
		if en.exp.After(now) {
			break
		}
		cacheSum -= len(en.buf)
		next := e.Next()
		cache.Remove(e)
		e = next
	}
	buf := make([]byte, cacheChunk)
	cache.PushBack(&entry{exp: now.Add(cacheTTL), buf: buf})
	cacheSum += cacheChunk
	for cacheSum > cacheCap {
		e := cache.Front()
		if e == nil {
			break
		}
		cacheSum -= len(e.Value.(*entry).buf)
		cache.Remove(e)
	}
}

func purger() {
	for range time.Tick(5 * time.Second) {
		mu.Lock()
		now := time.Now()
		for e := cache.Front(); e != nil; {
			en := e.Value.(*entry)
			if en.exp.After(now) {
				break
			}
			cacheSum -= len(en.buf)
			next := e.Next()
			cache.Remove(e)
			e = next
		}
		mu.Unlock()
	}
}

func main() {
	debug.SetMemoryLimit(26 * 1024 * 1024)
	go purger()

	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP http_requests_total No of request handled\n# TYPE http_requests_total counter\nhttp_requests_total %d\n", reqTotal.Load())
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		reqTotal.Add(1)
		touchCache()
		podName := os.Getenv("HOSTNAME")
		if podName == "" {
			podName = "Неизвестен"
		}
		fmt.Fprintf(w, "Идентификатор пода: %s\n", podName)
	})

	http.ListenAndServe(":8080", nil)
}
