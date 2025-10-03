# Elastic Agent (Docker) ingestion

Lantern emits ECS JSON lines to stdout. Elastic Agent (or Filebeat docker input) can tail container logs and ship them to Elasticsearch.

## Elastic Agent docker input (concept)
```yaml
inputs:
  - type: docker
    use_output: default
    streams:
      - type: docker/containers
        parsers:
          - ndjson:
              target: ""
              add_error_key: true
              overwrite_keys: true
```
