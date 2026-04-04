# whap — what happened?

`whap` is a command-line log analyser that surfaces errors, anomalies, and
actionable findings from any log stream. It runs entirely offline with no
external dependencies — no AI services, no network calls, no telemetry.

Pipe any log source into `whap` and get a structured, colour-coded summary of
what went wrong and what to do about it. Exit code `1` when findings at `error`
or `critical` severity are found, making it drop-in compatible with CI pipelines.

```
kubectl logs my-pod | whap
journalctl -u postgres --since "1 hour ago" | whap
whap --file /var/log/syslog
```

---

## Installation

**Homebrew (macOS and Linux):**

```sh
brew install dblore/tap/whap
```

**Go install (requires Go 1.26+):**

```sh
go install github.com/dblore/whap@latest
```

**Build locally:**

```sh
git clone git@github.com:dblore/whap.git
cd whap
go build -o whap .
```

---

## Usage

Pipe any log source to `whap`, or point it at a file with `--file`. Pass
`--no-color` for plain output in scripts.

### Flags

| Flag | Short | Default | Description |
|---|---|---|---|
| `--file` | `-f` | _(stdin)_ | Path to a log file to analyse |
| `--rules` | `-r` | `~/.config/whap/rules.yaml` | Path to a custom rules YAML file |
| `--no-color` | | `false` | Disable coloured output |

### Exit codes

| Code | Meaning |
|---|---|
| `0` | No errors or critical findings |
| `1` | One or more `error` or `critical` findings |

---

## Built-in rules

`whap` ships with 71 built-in rules across 8 categories:

| Category | Rules |
|---|---|
| Network | 7 |
| System | 7 |
| Process | 8 |
| Auth & Access | 3 |
| Database | 9 |
| Syslog | 7 |
| Java | 7 |
| Kubernetes | 23 |

The full list of rules — including patterns, descriptions, and suggestions — is
in [`internal/rules/builtin.yaml`](internal/rules/builtin.yaml).

If a line looks like an error but doesn't match any specific rule, `whap` will
still flag it as "Unrecognised Error-like Lines". It also always checks for a
high error rate and repeated identical lines, regardless of rule matches.

---

## Custom rules

You can extend `whap` with your own rules without touching any Go code.

### Automatic config

Place a rules file at `~/.config/whap/rules.yaml` and it will be picked up
automatically on every run. Use `--rules` to point at a different path:

```sh
whap --rules ./my-rules.yaml --file app.log
```

### File format

```yaml
# Suppress built-in rules by name.
disable:
  - deprecated
  - retry

rules:
  - name: deploy_started
    severity: info
    title: Deployment Started
    pattern: 'deploying version|deployment started|rolling update'
    description: A deployment or rolling update was initiated.
    suggestion: Correlate this timestamp with any issues that follow to determine if the deployment is the cause.

  - name: rate_limited
    severity: warning
    title: Rate Limited
    pattern: '(?i)(rate.?limit(ed)?|too many requests|429)'
    description: The service is being rate-limited by an upstream dependency.
    suggestion: Review request volume, implement client-side throttling, or request a quota increase.
```

### Field reference

| Field | Required | Description |
|---|---|---|
| `name` | Yes | Unique identifier, used in the `disable` list and output. Snake_case. |
| `pattern` | Yes | Go regular expression matched against each log line. |
| `severity` | No | One of `info`, `warning`, `error`, `critical`. Defaults to `error`. |
| `title` | Yes | Short human-readable label shown in output. |
| `description` | No | Sentence describing what the pattern means. |
| `suggestion` | No | Actionable guidance shown below the finding. |

Custom rules are merged with the built-ins. Rules in your config file take
precedence if a `name` conflicts with a built-in.

To disable a built-in rule entirely, add its name to the `disable` list. The
full list of built-in rule names is in
[`internal/rules/builtin.yaml`](internal/rules/builtin.yaml).

---

## Architecture — how it ties together

```
                           main.go
                              │
                              ▼
                        cmd/root.go  (Cobra CLI — flags, orchestration)
                              │
              ┌───────────────┼───────────────┐
              ▼               ▼               ▼
      internal/input   internal/config  internal/rules
       (read lines)    (load user YAML) (builtin + custom
                                         patterns compiled
                                         to *regexp.Regexp)
              │               │               │
              └───────────────┼───────────────┘
                              │
                              ▼
                   internal/chunk
              (split lines into fixed-size
               overlapping windows so large
               logs are never fully in memory)
                              │
                              ▼
                  internal/analyzer
              (match every line against every
               enabled pattern; also detect
               high error-rate, repeated lines,
               and unrecognised error-like lines)
                              │
                              ▼
                   internal/output
              (sort findings by severity, render
               ANSI-coloured summary to stdout)
                              │
                              ▼
                      exit 0 / exit 1
           (1 when any ERROR or CRITICAL finding)
```

### Component responsibilities

| Package | Role |
|---|---|
| `main.go` | Calls `cmd.NewRootCmd().Execute()` — the only entry point. |
| `cmd/root.go` | Declares flags (`--file`, `--rules`, `--no-color`), wires every other package together, and drives the analysis loop. |
| `internal/input` | Reads log lines from **stdin** or a **file** and returns `[]model.LogLine` with sequential line numbers. |
| `internal/config` | Loads the optional user YAML file (`~/.config/whap/rules.yaml` or `--rules`). Returns extra patterns and a list of built-in rule names to suppress. |
| `internal/rules` | Embeds `builtin.yaml` (71 rules), parses YAML into `Pattern` structs, and compiles each `pattern` field to a `*regexp.Regexp` at startup. |
| `internal/chunk` | Splits a flat `[]LogLine` slice into overlapping windows (`chunkSize=200`, `overlap=10`). The last 10 lines of each chunk are repeated as the first 10 lines of the next chunk, so patterns that straddle a boundary are not silently missed. |
| `internal/analyzer` | `RulesAnalyzer` runs three passes per chunk: ① regex pattern matching, ② statistical anomaly checks (error rate, repeated lines), ③ catch-all for unrecognised error-like lines. Findings are deduplicated by `Rule + Title` key across chunks before rendering. |
| `internal/model` | Shared value types (`LogLine`, `LogChunk`, `Finding`, `Severity`) — no logic, no dependencies. |
| `internal/output` | `Pretty` formats findings with ANSI colour codes (or plain text with `--no-color`), prints the severity summary header, and writes matched example lines. |

### Data flow in detail

1. **Input** → `reader.ReadAll()` returns every log line as `[]model.LogLine`.
2. **Chunking** → `chunker.Chunk()` wraps those lines in `[]model.LogChunk`, each carrying its start/end line numbers and source name.
3. **Rules assembly** → `config.Load()` merges the user's extra patterns with the output of `rules.BuiltinPatterns()`; disabled rule names are filtered out; the result is passed to `analyzer.NewRulesAnalyzer()`.
4. **Analysis loop** → `cmd/root.go` iterates over chunks, calling `analyzer.Analyze(ctx, chunk)` on each. Returned `[]model.Finding` slices are merged; duplicates (same `Rule` + `Title`) are collapsed so the same issue is reported only once regardless of how many chunks it appeared in.
5. **Rendering** → `output.Pretty.Render()` receives the final deduplicated, severity-sorted findings together with the source name and total line count, then writes the report to stdout.
6. **Exit code** → `cmd/root.go` sets exit code `1` if any finding has severity ≥ `SeverityError`.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

---

## License

[MIT](LICENSE) — Copyright (c) 2026 Dan Blore
