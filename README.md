# Lantern

**Minimal-deps ECS JSON logging for Go & Python**  
Logs to `stdout` for collection by Elastic Agent (Docker).  
Config is **JSON-only** (no YAML deps).

![License](https://img.shields.io/badge/license-MIT-informational)
![Deps](https://img.shields.io/badge/deps-stdlib%20only-success)
![Schema](https://img.shields.io/badge/schema-ECS-brightgreen)
![Go](https://img.shields.io/badge/Go-%3E%3D1.22-00ADD8)
![Python](https://img.shields.io/badge/Python-%3E%3D3.10-3776AB)

## Why Lantern?
- **Production-friendly:** ECS JSON → `stdout` → Elastic Agent tails Docker logs
- **Tiny SBOM:** stdlib only (`slog` in Go, `logging` in Python)
- **Unified config:** Same JSON keys for both languages

## Repository layout
```
lantern/
├─ .github/workflows/
│  ├─ ci-go.yml
│  ├─ ci-python.yml
│  ├─ release-python-pypi.yml
│  └─ release-go-tag.yml
├─ config.example.json
├─ docs/
│  └─ elastic-agent-docker.md
├─ examples/
│  ├─ go/main.go
│  └─ python/example.py
├─ go/lantern/
│  ├─ go.mod
│  ├─ config.go
│  └─ logger.go
└─ python/lantern/
   ├─ pyproject.toml
   └─ lantern/
      ├─ __init__.py
      ├─ __version__.py
      ├─ config.py
      └─ logger.py
```

## Configuration (JSON-only)

`config.example.json`
```json
{
  "service": { "name": "service-name", "version": "1.4.2" },
  "environment": "prod",
  "log": { "level": "info", "drop_below_info_in_prod": true },
  "redaction": { "keys": ["password", "token", "authorization", "credit_card"] },
  "context": { "inject_env_metadata": true }
}
```

## Quick start

### Go
```bash
cd examples/go
go run ./main.go
```

Usage:
```go
cfg, _ := lantern.LoadConfig("../../config.example.json")
log := lantern.NewLogger(cfg)
log.Info("Lantern started",
    slog.String("trace.id", "abc123"),
    slog.String("user.id", "u-42"),
)
```

### Python
```bash
cd python/lantern
python3 -m pip install -e .
python3 ../../examples/python/example.py
```

Usage:
```python
from lantern.config import load_config
from lantern.logger import get_logger

cfg = load_config("../../config.example.json")
log = get_logger(cfg, "demo")
log.info("Lantern started", extra={"extra": {"trace.id": "abc123", "user.id": "u-42"}})
```

## ECS fields emitted
- `@timestamp` (UTC RFC3339)
- `log.level`
- `message`
- `service.name`
- `service.version`
- `deployment.environment`
- `host.name`
- `process.pid`
- Custom attrs: `trace.id`, `span.id`, `user.id`, `http.*`

## Elastic Agent ingestion (Docker)
Lantern writes ECS JSON lines to `stdout`. Elastic Agent (or Filebeat docker input) tails container logs and ships them to Elasticsearch. See [`docs/elastic-agent-docker.md`](docs/elastic-agent-docker.md).

## CI/CD (GitHub Actions)
- **Go:** On PRs, run vet and tests. On tag `v*`, build and publish a GitHub Release (Go modules are fetched from VCS; `pkg.go.dev` indexes automatically once public).
- **Python:** On PRs, build. On GitHub Release, **publish to PyPI** using the `PYPI_API_TOKEN` secret.

## Versioning
- Semantic Versioning (MAJOR.MINOR.PATCH).
- Tag releases with `vX.Y.Z`.

## Contributing
See `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`.

## License
MIT
