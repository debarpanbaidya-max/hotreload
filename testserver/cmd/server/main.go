package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const version = "1.0.2"

var startTime = time.Now()

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w,
			"Hello from hotreload testserver!\n\nVersion: %s\nServer Started: %s\nCurrent Time: %s\n",
			version,
			startTime.Format(time.RFC3339),
			time.Now().Format(time.RFC3339),
		)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		msg := r.URL.Query().Get("msg")
		if msg == "" {
			msg = "no message provided"
		}
		fmt.Fprintf(w, "Echo: %s\n", msg)
	})

	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		uptime := time.Since(startTime)

		fmt.Fprintf(w,
			"Version: %s\nPID: %d\nUptime: %s\nServer Started: %s\n",
			version,
			os.Getpid(),
			uptime.String(),
			startTime.Format(time.RFC3339),
		)
	})

	addr := ":8080"

	log.Printf("testserver v%s listening on %s", version, addr)
	// //fmt.Println("test"
	// fmt.Println("test")

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
