# Prometheus + Grafana, with metrics, logs and traces wired together

[ภาษาไทย](README.md)

An observability stack for a server that runs Docker Compose. It comes with dashboards, SLO alerts, runbooks, and an example app you can break on purpose. Alerts can go to LINE. Dashboards, alerts and runbooks are written in Thai.

![Service dashboard during an incident](docs/services.webp)

## Start

```sh
git clone https://github.com/nuttakulsv/prometheus-grafana-stack && cd prometheus-grafana-stack
./setup.sh
docker compose up -d
```

Open <http://localhost:3000> and log in as `admin` with `GRAFANA_PASSWORD` from `.env`.

## Break it

```sh
curl -X POST 'localhost:8082/chaos?errors=60'    # 60% of payments fail
curl -X POST 'localhost:8082/chaos?errors=0'     # and recover
```

Watch the errors appear, wait a few minutes for `ErrorBudgetBurningFast`, click a dot on the latency graph to open its trace, and go from the trace to the logs of that one request.

## Inside

Prometheus, Alertmanager, Grafana, Loki, Tempo, Alloy, node-exporter, cAdvisor and blackbox exporter, all with pinned versions. With the example app it used about 650 MB of memory shortly after starting in CI, and grows with your data.

Alerts follow the [multi-window burn rate method](https://sre.google/workbook/alerting-on-slos/) from the Google SRE workbook, for an objective of 99.5% over 30 days. Every alert links to a [runbook](docs/runbooks.md), and the important rules have unit tests in `test/rules.yml`.

## Add your service

1. Expose `/metrics` with a histogram `http_request_duration_seconds` labelled `route`, `method` and `code`. See [`app/main.go`](app/main.go).
2. Join the network `prometheus-grafana-stack_apps` and add the target to `prometheus/prometheus.yml`.
3. Send traces with `OTEL_EXPORTER_OTLP_ENDPOINT=http://alloy:4318`.
4. Log JSON with `level` and `trace_id`. Alloy reads this Compose project only, change `filter` in `alloy/config.alloy` for others.

For LINE, set `COMPOSE_PROFILES=line`, `LINE_CHANNEL_ACCESS_TOKEN` and `LINE_TO` in `.env`, as described in [alertmanager-line](https://github.com/nuttakulsv/alertmanager-line).

## Before production

- Ports are bound to localhost. Reach them through a VPN, an SSH tunnel, or an HTTPS proxy in front of Grafana.
- Prometheus has no password, and containers on the `apps` network can reach it and send it false metrics. Do not attach software you do not trust.
- cAdvisor runs privileged. Remove it if you cannot accept that, only the per-container graphs go away. Alloy reaches Docker through a read-only filter, not the socket itself.
- It is one machine. If it goes down, so do the alerts, so have something outside check on it.

CI starts everything on each push, breaks the payment service, and follows the incident to a fake LINE, the trace, and the logs. See [`test/e2e.py`](test/e2e.py). MIT.
