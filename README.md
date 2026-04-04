# whap — what happened?

`whap` is a command-line log analyser that surfaces errors, anomalies, and
actionable findings from any log stream. It runs entirely offline with no
external dependencies — no AI services, no network calls, no telemetry. This
makes it suitable for regulated environments or air-gapped systems.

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

**From source (requires Go 1.26+):**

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

### Pipe from stdin

```sh
kubectl logs my-pod | whap
journalctl -u nginx | whap
cat /var/log/app.log | whap
```

### Analyse a file

```sh
whap --file /var/log/syslog
whap -f /var/log/postgresql/postgresql.log
```

### Flags

| Flag | Short | Default | Description |
|---|---|---|---|
| `--file` | `-f` | _(stdin)_ | Path to a log file to analyse |
| `--rules` | `-r` | `~/.config/whap/rules.yaml` | Path to a custom rules YAML file |
| `--no-color` | | `false` | Disable coloured output |
| `--chunk-size` | `-c` | `200` | Lines per analysis chunk |
| `--backend` | `-b` | `rules` | Analysis backend to use |

### Exit codes

| Code | Meaning |
|---|---|
| `0` | No errors or critical findings |
| `1` | One or more `error` or `critical` findings |

---

## Built-in rules

`whap` ships with 48 built-in rules across 7 categories:

| Category | Rules |
|---|---|
| Network | 7 |
| System | 7 |
| Process | 8 |
| Auth & Access | 3 |
| Database | 9 |
| Syslog | 7 |
| Java | 7 |

The full list of rules — including patterns, descriptions, and suggestions — is
in [`internal/rules/builtin.yaml`](internal/rules/builtin.yaml).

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
| `severity` | Yes | One of `info`, `warning`, `error`, `critical`. |
| `title` | Yes | Short human-readable label shown in output. |
| `description` | No | Sentence describing what the pattern means. |
| `suggestion` | No | Actionable guidance shown below the finding. |

Custom rules are merged with the built-ins. Rules in your config file take
precedence if a `name` conflicts with a built-in.

To disable a built-in rule entirely, add its name to the `disable` list. The
full list of built-in rule names is in
[`internal/rules/builtin.yaml`](internal/rules/builtin.yaml).

---

## Contributing rules

Rules live in a single YAML file — no Go knowledge required.

1. Open [`internal/rules/builtin.yaml`](internal/rules/builtin.yaml).
2. Find the right section (`Network`, `System`, `Process`, `Auth & Access`,
   `Database`, `Syslog`, `Java`), or add a new one with the same comment style.
3. Add your rule following this template:

```yaml
  - name: your_rule_name
    severity: error
    title: Human Readable Title
    pattern: '(?i)(your|regex|here)'
    description: One sentence describing what this pattern indicates.
    suggestion: One or two sentences on what to do about it.
```

4. Test it locally:

```sh
go build -o whap .
echo "your matching log line" | ./whap --no-color
```

5. Open a pull request.

A few guidelines:
- Rule names must be unique and use `snake_case`.
- Patterns are Go regular expressions — test them at [regex101.com](https://regex101.com) with the Go flavour.
- Keep `description` factual (what happened) and `suggestion` actionable (what to do).
- Prefer `warning` over `error` when the condition is not definitively broken.

---

## Contributing code

**Prerequisites:** Go 1.26+

```sh
git clone git@github.com:dblore/whap.git
cd whap
go build -o whap .
go test ./...
```

The codebase is organised as follows:

```
cmd/           CLI entry point and flag wiring
internal/
  analyzer/    Analyzer interface + RulesAnalyzer implementation
  chunk/       Fixed-size log chunker with overlap
  config/      User rules YAML loader
  input/       stdin and file reader
  model/       Shared types (LogLine, Finding, Severity)
  output/      Terminal output formatter
  rules/       Built-in rule definitions and YAML parser
```

To add a new analysis backend (e.g. a different engine), implement the
`Analyzer` interface in `internal/analyzer/analyzer.go` and wire it up in
`cmd/root.go`.

---

## License

[MIT](LICENSE) — Copyright (c) 2026 Dan Blore
