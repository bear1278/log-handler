# log-handler

A small Go utility for digging through microservice logs. It walks a directory recursively, reads all `.log` files, stitches entries together by `request_id` and finds requests that went through with warnings or errors. The result is written to a JSON report that you can hand off to a human or pipe into another script.

The main problem it was built to answer: "which requests failed, on which service, and what happened before and after".

## What it does

1. **Scans the directory** — recursively finds all files with the `.log` extension.
2. **Parses the lines** — each log line is matched against a regexp. Lines that fail to parse are simply skipped, the program doesn't crash on them.
3. **Processes files concurrently** — `runtime.NumCPU()` workers pull files from a task pool. This noticeably speeds things up on large directories.
4. **Correlates requests** — entries are grouped by `request_id`. If even one entry of a request has a `WARN` or `ERROR` level, the request is considered failed.
5. **Builds the report** — for each failed request it records the service, the first error message, and the full request timeline in chronological order.

The program handles Ctrl+C gracefully: processing stops and a message is printed to stderr saying the report is incomplete. If a file can't be read (no permission, for example), it doesn't stop the whole run — the file is skipped with a warning.

## Log format

The expected line looks like this:

```
2023-12-25T14:30:15.123Z [INFO] user-service: User authenticated, request_id=req_abc123, user_id=12345
```

The following fields are parsed:

| Field       | Required | Description                                          |
|-------------|:---:|------------------------------------------------------|
| timestamp   | yes | Time in RFC3339 format (fractional seconds allowed)  |
| level       | yes | Log level: `INFO`, `WARN`, `ERROR` ...               |
| service     | yes | Name of the service that wrote the line              |
| message     | yes | Message text                                         |
| request_id  | yes | Request identifier, used for grouping                |
| user_id     | no  | User, if the service logs it                         |

A line without `request_id` is considered unrecognized and ignored.

## Example report

```json
{
  "total_entries_processed": 18,
  "failed_requests_found": 1,
  "processing_time_seconds": 0.0010031,
  "failed_requests": [
    {
      "request_id": "req_abc123",
      "failing_service": "user-service",
      "error_message": "User authenticated",
      "timeline": [
        "2023-12-25T14:30:15Z [INFO] user-service: User authenticated",
        "2023-12-25T14:30:15Z [WARN] user-service: User authenticated",
        "2023-12-25T14:30:16Z [INFO] user-service: User authenticated"
      ]
    }
  ]
}
```

## Installation

You need Go 1.25 or newer. Build from source:

```bash
git clone https://github.com/bear1278/log-handler.git
cd log-handler
go build -o log-handler .
```

On Windows you'll get `log-handler.exe`. The project has no external dependencies, only the standard library.

## Running

Without arguments the program looks for logs in `./log` and writes the report to `./report.json`:

```bash
./log-handler
```

You can override both:

```bash
./log-handler -input-dir /var/log/myapp -output-file analysis.json
```

Flags:

- `-input-dir` — directory containing log files (default `./log`)
- `-output-file` — where to put the JSON report (default `report.json`)

Or skip the build and run straight from source:

```bash
go run . -input-dir ./log -output-file report.json
```

The repo includes a couple of test files under `log/`, so you can run it right away and see what comes out.

## Project structure

```
├── main.go                  // entry point, glues everything together
├── internal/
│   ├── cli/                 // command line argument parsing
│   ├── scanner/             // finding .log files in the directory
│   ├── parser/              // regexps and the log entry struct
│   ├── processor/           // concurrent reading, correlation, failure detection
│   └── reporter/            // building and writing the JSON report
└── log/                     // test logs (gitignored)
```

## Ideas for the future

- Configurable levels: right now a `WARN` counts as a failed request, which isn't always what you want
- Filter by service or time range
- Human-readable output (currently JSON only)
