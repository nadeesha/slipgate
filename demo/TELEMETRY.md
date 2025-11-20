# Telemetry and Observability Guide

This guide explains how to integrate Slipgate with observability platforms using OpenTelemetry-compatible structured logging.

## Overview

Slipgate follows the [12-factor app](https://12factor.net/logs) methodology:
- Application writes structured JSON logs to **stdout**
- External log collector ships logs to observability backend
- No application dependencies on telemetry infrastructure

## Quick Start

### 1. Enable Telemetry in Config

Edit your `slipgate.yaml`:

```yaml
telemetry:
  enabled: true
  service_name: slipgate-proxy
  service_version: 1.0.0
  environment: production

postgres:
  listen: "localhost:5433"
  destination: "postgresql://serviceuser:servicepass@localhost:5432/mydb"
```

Run in production mode for structured logs:

```bash
./slipgate-proxy -config slipgate.yaml -mode production
```

### 2. Choose a Log Collector

#### OpenTelemetry Collector (Recommended)

Vendor-neutral, works with multiple backends:

```bash
# Using Docker Compose
docker-compose up
```

Configure backends in `otel-collector-config.yaml`:
- Grafana Loki
- Jaeger
- Prometheus
- Elastic
- Datadog
- Any OTLP-compatible backend

#### Alternative Collectors

- **Fluent Bit**: Lightweight, low resource usage
- **Vector**: High performance, Rust-based
- **Promtail**: Grafana Loki native
- **Logstash**: Elastic Stack integration

## Log Format

### Without Telemetry (`enabled: false`)

Simple structured JSON:

```json
{
  "timestamp": "2024-11-20T10:30:45Z",
  "level": "INFO",
  "message": "Server started"
}
```

### With Telemetry (`enabled: true`)

OpenTelemetry semantic conventions:

```json
{
  "timestamp": "2024-11-20T10:30:45.123456789Z",
  "level": "INFO",
  "severity_number": 9,
  "body": "Server started",
  "message": "Server started",
  "resource": {
    "service.name": "slipgate-proxy",
    "service.version": "1.0.0",
    "deployment.environment": "production"
  }
}
```

**Severity Numbers** (OpenTelemetry standard):
- `1` - TRACE
- `5` - DEBUG
- `9` - INFO
- `13` - WARN
- `17` - ERROR
- `21` - FATAL

### Query Logs

Queries include fingerprints and metadata:

```json
{
  "timestamp": "2024-11-20T10:30:45.123456789Z",
  "level": "INFO",
  "severity_number": 9,
  "type": "query",
  "body": "Query: SELECT",
  "data": {
    "query": "SELECT id, name FROM users WHERE id = $1",
    "type": "SELECT",
    "fingerprint": "a1b2c3d4e5f6...",
    "tables": ["users"]
  },
  "resource": {
    "service.name": "slipgate-proxy",
    "service.version": "1.0.0",
    "deployment.environment": "production"
  }
}
```

## OpenTelemetry Collector Setup

### Basic Configuration

`otel-collector-config.yaml`:

```yaml
receivers:
  filelog:
    include: [/var/lib/docker/containers/*/*.log]
    operators:
      - type: json_parser

processors:
  batch:
    timeout: 10s

exporters:
  debug:
    verbosity: detailed

service:
  pipelines:
    logs:
      receivers: [filelog]
      processors: [batch]
      exporters: [debug]
```

### Export to Grafana Loki

```yaml
exporters:
  loki:
    endpoint: http://loki:3100/loki/api/v1/push
    labels:
      attributes:
        service.name: ""
        deployment.environment: ""

service:
  pipelines:
    logs:
      receivers: [filelog]
      processors: [batch]
      exporters: [loki]
```

### Export to Multiple Backends

```yaml
service:
  pipelines:
    logs:
      receivers: [filelog]
      processors: [batch]
      exporters: [loki, jaeger, otlp]
```

## Docker Deployment

### Docker Compose with OTEL Collector

```yaml
services:
  slipgate:
    image: your-slipgate-image
    volumes:
      - ./slipgate-with-telemetry.yaml:/etc/slipgate.yaml
    command: ["/slipgate-proxy", "/etc/slipgate.yaml"]
    depends_on:
      - postgres

  otel-collector:
    image: otel/opentelemetry-collector-contrib:0.91.0
    command: ["--config=/etc/otel-collector-config.yaml"]
    volumes:
      - ./otel-collector-config.yaml:/etc/otel-collector-config.yaml:ro
      - /var/lib/docker/containers:/var/lib/docker/containers:ro
    ports:
      - "4317:4317"
      - "8888:8888"

  postgres:
    image: postgres:16
```

### Kubernetes Deployment

For Kubernetes, use the OpenTelemetry Operator or DaemonSet:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: slipgate-config
data:
  slipgate.yaml: |
    mode: "production"
    telemetry:
      enabled: true
      service_name: slipgate-proxy
      service_version: 1.0.0
      environment: production
    # ... rest of config

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: slipgate
spec:
  template:
    spec:
      containers:
      - name: slipgate
        image: your-slipgate-image
        volumeMounts:
        - name: config
          mountPath: /etc/slipgate.yaml
          subPath: slipgate.yaml
      volumes:
      - name: config
        configMap:
          name: slipgate-config
```

Then deploy OTEL Collector as a DaemonSet or Sidecar.

