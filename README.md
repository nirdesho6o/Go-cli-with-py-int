# krkn-go-integration-demo

A small learning prototype that explores how a Go-based CLI (similar in spirit to krknctl) could invoke an external Python-based service and consume structured results.

This repository is not a full NLP implementation.
The Python script is intentionally minimal and only demonstrates process orchestration, argument passing, and JSON parsing in Go.

The actual natural-language scenario discovery logic is explored separately in a Python notebook as part of my mentorship application work.

## 🎯 Motivation

While preparing for the Natural Language–Based Chaos Scenario Discovery project, I began learning Go to better understand how the existing krknctl CLI is structured and how a containerized NLP component might be integrated.

This mini-project was built to:

*   practice Go CLI development,
*   experiment with spawning external processes,
*   pass user input via arguments or environment variables,
*   parse structured JSON responses,
*   and think through how orchestration would work in a real tool.

.
├── cmd/
│   └── root.go  ## Entry point. Defines the CLI commands and flags.
├── internal/
│   ├── runner/
│   │   └── python.go ##  Runs the Python script and handles I/O.
│   └── model/
│       └── result.go ## Defines the data structures for the JSON response.
├── scripts/
│   └── mock_service.py ##  The Python script that processes the query and returns JSON.
├── go.mod
├── README.md
``` 

## 🚀 How to Run

### Requirements

*   Go 1.21+
*   Python 3.x

### Build

Using Make:
```bash
make build
```

Or manually:
```bash
go build -o bin/krkn-go-demo ./cmd/root.go
```

### Run

Using Make (runs a demo query):
```bash
make run
```

Or manually:
```bash
./bin/krkn-go-demo discover "kill pod" --debug
```

## 📤 What the Demo Does

1.  The Go CLI accepts a user query.
2.  It spawns a small Python script (`scripts/mock_service.py`).
3.  The query is passed as a command-line argument.
4.  The Python script prints a JSON object to stdout.
5.  The Go program parses the JSON and prints a formatted result.

### Example Output (Test Logs)

When running `make run`, you should see the following output:

```text
$ make run
go build -o bin/krkn-go-demo ./cmd/root.go
./bin/krkn-go-demo discover "hello world" --debug
Debug enabled. Query: hello world
DEBUG: Raw output from python: {"input": "hello world", "accepted": true, "message": "query received"}

--- Result ---
Input: hello world
Accepted: true
Message: query received
```

## 📌 Relation to krknctl

This project is a learning exercise inspired by the design of krknctl.

In a production implementation:

*   the Python script would be replaced by a containerized NLP service,
*   the JSON contract would include scenario IDs and confidence scores,
*   and the CLI command would be integrated directly into krknctl.

This repository only focuses on understanding the integration pattern.

## 📚 Notes

*   The Python script contains no NLP or ML logic.
*   The goal is to demonstrate orchestration and integration, not scenario classification.
*   The code prioritizes clarity and simplicity over completeness.

## 🙌 What I Learned

While building this prototype, I practiced:

*   basic Go project layout,
*   CLI argument parsing,
*   running external processes with os/exec,
*   JSON marshaling and unmarshaling,
*   error handling,
*   and structuring code for readability.
