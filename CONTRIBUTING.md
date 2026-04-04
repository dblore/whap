# Contributing to whap

Thanks for your interest in contributing. There are two ways to contribute:
improving the built-in rules, and contributing to the Go codebase.

---

## Contributing rules

Rules live in a single YAML file — no Go knowledge required.

1. Open [`internal/rules/builtin.yaml`](internal/rules/builtin.yaml).
2. Find the right section (`Network`, `System`, `Process`, `Auth & Access`,
   `Database`, `Syslog`, `Java`, `Kubernetes`), or add a new one following
   the same comment style.
3. Add your rule using this template:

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

### Guidelines

- Rule names must be unique and use `snake_case`.
- Patterns are Go regular expressions — test them at [regex101.com](https://regex101.com) using the Go flavour.
- Keep `description` factual (what happened) and `suggestion` actionable (what to do).
- Prefer `warning` over `error` when the condition is not definitively broken.
- Avoid patterns that are too broad — false positives erode trust in the tool.

---

## Contributing code

**Prerequisites:** Go 1.26+

```sh
git clone git@github.com:dblore/whap.git
cd whap
go build -o whap .
go test ./...
```

### Codebase layout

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

### Adding a new analysis backend

Implement the `Analyzer` interface in `internal/analyzer/analyzer.go` and
wire it up with a new `--backend` value in `cmd/root.go`.

### Code style

- Only add comments where the behaviour is non-obvious — don't restate what the code does.
- Keep changes focused — one concern per pull request.
