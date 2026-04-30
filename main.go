package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

var Queue chan string

func addToQueueHandler(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query().Get("v")
	if v == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	go func() {
		Queue <- v
	}()
	w.WriteHeader(http.StatusOK)
	return
}

func getFromQueueHandler(w http.ResponseWriter, r *http.Request) {
	timeout := r.URL.Query().Get("timeout")
	ctx, close := context.WithCancel(context.Background())
	defer close()
	if timeout != "" {
		timeout_, err := strconv.Atoi(timeout)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("incorrect value in timeout, must be integer"))
			return
		}
		ctx, close = context.WithTimeout(ctx, time.Second*time.Duration(timeout_))
	}
	select {
	case v := <-Queue:
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(v))
		return
	case <-ctx.Done():
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
		return
	}
}

func main() {
	port := "8888"
	if len(os.Args) >= 2 {
		args := os.Args[1:]
		for i, arg := range args {
			if arg == "--port" {
				port = args[i+1]
				break
			}
		}
	}

	Queue = make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /queue", addToQueueHandler)
	mux.HandleFunc("GET /queue", getFromQueueHandler)
	fmt.Println("Сервер запущен на порту -", port)
	http.ListenAndServe(fmt.Sprintf(":%s", port), mux)
}
