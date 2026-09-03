package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteRotatesBySize(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 48)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	first := []byte(`{"event":"ping","data":{"n":1}}`)
	second := []byte(`{"event":"ping","data":{"n":2}}`)
	path1, err := sink.Write(first)
	if err != nil {
		t.Fatal(err)
	}
	path2, err := sink.Write(second)
	if err != nil {
		t.Fatal(err)
	}
	if path1 == path2 {
		t.Fatalf("expected rotation, both writes used %s", path1)
	}
	files, err := filepath.Glob(filepath.Join(dir, "payload-*.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d files, want 2", len(files))
	}
}

func TestWriteRejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 128)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	if _, err := sink.Write([]byte(`[1,2,3]`)); err == nil {
		t.Fatal("expected array payload to be rejected")
	}
}

func TestWriteRejectsOversizedPayload(t *testing.T) {
	dir := t.TempDir()
	sink, err := NewSink(dir, 32)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	_, err = sink.Write([]byte(`{"event":"a","data":{"value":"this is too long"}}`))
	if !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("got %v, want ErrPayloadTooLarge", err)
	}
}

func TestNewSinkStartsAfterExistingFile(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "payload-000007.ndjson")
	if err := os.WriteFile(existing, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sink, err := NewSink(dir, 128)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	if got := filepath.Base(sink.file.Name()); got != "payload-000008.ndjson" {
		t.Fatalf("active file = %s, want payload-000008.ndjson", got)
	}
}
