# Murphy

Murphy is a terminal-based AI agent written in Go. It sends your prompts to Google's Gemini API, keeps the conversation in memory, and can use a project file-reading tool after you approve the call. The main agent can also delegate independent questions to subagents.

## Requirements

- A Go installation compatible with the version in `go.mod` (currently `1.26.12`)
- A Gemini API key with access to the configured model
- Network access to the Gemini API

Murphy uses `gemini-3.1-flash-lite` by default. The model name is set in `cmd/main.go`.

## Getting started

From the project root, set the API key and run the command line program:

```sh
export apikey="your-gemini-api-key"
go run ./cmd
```

The environment variable name is lowercase **`apikey`**. Murphy reads it when the program starts.

At the `You >` prompt, enter a question or task. Murphy prints the response after the `Agent >` label, then waits for your next prompt. Enter `exit` to end the session. Empty lines are ignored.

For example, you can ask:

```text
You > Explain how this agent handles tool calls.
```

If the model requests a tool, Murphy displays its name and arguments and asks `allow execution? [y/n]:`. Enter `y` to approve that call. Any other response denies it, and the model receives a tool error so it can continue the conversation.

## What Murphy can do

### Read project files

The `read_file` tool accepts a relative file path. Paths are resolved from the directory where you start Murphy, so run it from the project root when asking about this repository. File access is confined to that directory through Go's `os.OpenRoot` API. Murphy asks for approval each time the model calls the tool.

The current tool set does not include file editing, shell command execution, or web browsing.

### Delegate independent tasks

The main agent can call `run_subagents` with one to three named tasks. Murphy runs up to two of those tasks concurrently and returns their results to the main agent. Each subagent starts with its own conversation and can use `read_file` with approval, but cannot create further subagents.

### Manage conversation length

Murphy retains messages across prompts in a single session. When its estimated conversation size reaches 8,000 tokens, it asks the model to summarize older messages while keeping the five most recent messages. The estimate is approximate; it is based on message text length.

Each prompt starts with a fresh budget of five model calls. Subagents have their own five-call budgets. Murphy prints step and token usage after model responses. If a budget is exhausted or an API call fails, the program reports the error and exits.

## Project layout

| Path | Purpose |
| --- | --- |
| `cmd/main.go` | Reads the API key, selects the model, and starts the terminal loop. |
| `internal/agent/` | Runs conversations, calls Gemini, dispatches tools, and manages subagents. |
| `internal/tools/` | Implements project file reading. |
| `internal/guardrails/` | Handles tool approval and model-call budgets. |
| `internal/agentContext/` | Estimates conversation size and summarizes older messages. |
| `internal/prompts/` | Contains the summarization prompt. |
| `internal/types/` | Defines shared messages, tool calls, responses, and task types. |

## Configuration and common errors

- **API key:** Set `apikey` before running Murphy. If it is missing or invalid, requests to Gemini will fail.
- **Model:** Change `modelName` in `cmd/main.go` to use a different Gemini model supported by your API key.
- **File paths:** Tool paths are relative to the current working directory. Start Murphy in the repository root to read its files.
- **Tool approval:** Denying a call does not stop the program. Murphy returns the denial to the model as a tool error.
- **Step limit:** A task that needs more than five model calls ends with `step budget exhausted`.
