# Contributing to Lantern

Thanks for your interest!

## Development quickstart

### Python
```bash
cd python/lantern
python3 -m venv .venv && . .venv/bin/activate
pip install -e .
python ../../examples/python/example.py
```

### Go
```bash
cd examples/go
go run ./main.go
```

## Guidelines
- Keep runtime deps minimal (stdlib preferred).
- Emit ECS-compatible JSON to stdout, one line per log entry.
- Redact secrets. Never log PII.

## Commit messages
Use conventional commits when possible: `feat:`, `fix:`, `docs:`, `refactor:`, `chore:`.

## Pull requests
- Describe the change and reasoning.
- Update examples and docs if behavior changes.
- Ensure CI is green.
