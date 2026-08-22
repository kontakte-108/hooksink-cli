package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hooksink", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "inbox", "directory for append-only payload files")
	maxBytes := fs.Int64("max-bytes", 1048576, "rotate before a file grows past this many bytes")
	addr := fs.String("addr", ":8080", "HTTP listen address")
	timeout := fs.Duration("timeout", 5*time.Second, "header read timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *dir == "" || *maxBytes < 64 {
		fmt.Fprintln(stderr, "dir must be set and max-bytes must be at least 64")
		return 2
	}
	sink, err := NewSink(*dir, *maxBytes)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer sink.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/hook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body := http.MaxBytesReader(w, r.Body, *maxBytes+1)
		payload, err := io.ReadAll(body)
		if err != nil {
			http.Error(w, "payload read failed", http.StatusBadRequest)
			return
		}
		path, err := sink.Write(payload)
		if errors.Is(err, ErrPayloadTooLarge) {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "payload rejected", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprintf(w, "stored %s\n", path)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: *timeout,
	}
	fmt.Fprintf(stdout, "hooksink listening on %s dir=%s max-bytes=%d\n", *addr, *dir, *maxBytes)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
