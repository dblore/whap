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
| `--chunk-size` | `-c` | `200` | Lines per analysis chunk |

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

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

---

## License

[MIT](LICENSE) — Copyright (c) 2026 Dan Blore
