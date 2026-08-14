package main

import (
	"bytes"
	"encoding/json"
	"errors"
)

func CompactPayload(payload []byte) ([]byte, error) {
	trimmed := bytes.TrimSpace(payload)
	if len(trimmed) == 0 {
		return nil, ErrEmptyPayload
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return nil, errors.New("payload must be a JSON object")
	}
	if object == nil {
		return nil, errors.New("payload must be a JSON object")
	}
	var out bytes.Buffer
	if err := json.Compact(&out, trimmed); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
