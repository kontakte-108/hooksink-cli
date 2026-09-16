# hooksink-cli

Append-only webhook sink for small JSON events. It writes each accepted payload as one compact line and starts a new file before the active file passes `--max-bytes`.

## Run it

```sh
git clone https://github.com/kontakte-108/hooksink-cli.git
cd hooksink-cli
go run . --dir inbox --max-bytes 1048576
```

```text
hooksink listening on :8080 dir=inbox max-bytes=1048576
```

## Send a payload

```sh
curl -sS -X POST -H 'Content-Type: application/json' -d '{"event":"ping","data":{"n":1}}' http://localhost:8080/hook
```

```text
stored inbox/payload-000001.ndjson
```

## How rotation works

- Each accepted body is compacted to a single JSON line.
- The sink checks the current file size before writing the next line.
- A body that cannot fit on its own returns an error instead of creating a huge file.
- Files are opened with append mode and old files are never rewritten.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--dir` | `inbox` | Directory for append-only payload files. |
| `--max-bytes` | `1048576` | Rotate before the active file passes this size. |
| `--addr` | `:8080` | HTTP listen address. |
| `--timeout` | `5s` | Header read timeout for the HTTP server. |

## Responses

| Status | When |
| --- | --- |
| `202` | Payload was accepted and stored. |
| `400` | Body was empty, unreadable, or not a JSON object. |
| `405` | Method was not POST. |
| `413` | Body was larger than `--max-bytes`. |

## Files on disk

```text
inbox/
  payload-000001.ndjson
  payload-000002.ndjson
```

Each line is one compact JSON object. The process does not rewrite old files.

## Tests

```sh
go test ./...
go vet ./...
```

The tests use temporary directories and cover rotation, invalid JSON, and oversized bodies.

## Limits

- This is a local sink, not a queue. A full disk or permission error returns an HTTP error.
- There is no authentication in this version; put it behind a trusted proxy if needed.
- Payloads must be JSON objects. Arrays and bare values are rejected.
- Rotation is size based only. Time based rotation is not included.

## License

MIT. See `LICENSE`.
