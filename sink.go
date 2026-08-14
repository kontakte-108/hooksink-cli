package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var (
	ErrEmptyPayload    = errors.New("payload is empty")
	ErrPayloadTooLarge = errors.New("payload exceeds max bytes")
)

type Sink struct {
	mu       sync.Mutex
	dir      string
	maxBytes int64
	index    int
	size     int64
	file     *os.File
}

func NewSink(dir string, maxBytes int64) (*Sink, error) {
	if maxBytes < 1 {
		return nil, errors.New("max bytes must be positive")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	index, err := nextIndex(dir)
	if err != nil {
		return nil, err
	}
	s := &Sink{dir: dir, maxBytes: maxBytes, index: index}
	if err := s.openLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Sink) Write(payload []byte) (string, error) {
	line, err := CompactPayload(payload)
	if err != nil {
		return "", err
	}
	line = append(line, '\n')
	if int64(len(line)) > s.maxBytes {
		return "", ErrPayloadTooLarge
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		if err := s.openLocked(); err != nil {
			return "", err
		}
	}
	if s.size > 0 && s.size+int64(len(line)) > s.maxBytes {
		if err := s.rotateLocked(); err != nil {
			return "", err
		}
	}
	n, err := s.file.Write(line)
	if err != nil {
		return "", err
	}
	s.size += int64(n)
	return s.file.Name(), nil
}

func (s *Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

func (s *Sink) openLocked() error {
	name := fmt.Sprintf("payload-%06d.ndjson", s.index)
	path := filepath.Join(s.dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	s.file = f
	s.size = 0
	return nil
}

func (s *Sink) rotateLocked() error {
	if s.file != nil {
		if err := s.file.Close(); err != nil {
			return err
		}
		s.file = nil
	}
	s.index++
	return s.openLocked()
}

func nextIndex(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	max := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "payload-") || !strings.HasSuffix(name, ".ndjson") {
			continue
		}
		raw := strings.TrimSuffix(strings.TrimPrefix(name, "payload-"), ".ndjson")
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			continue
		}
		if n > max {
			max = n
		}
	}
	return max + 1, nil
}
