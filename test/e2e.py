"""Breaks the example on purpose and follows the incident: metric, alert, LINE message, trace, logs.

Needs the stack running with test/compose.yml, see .github/workflows/ci.yml
"""
import base64
import json
import re
import subprocess
import sys
import time
import urllib.parse
import urllib.request
from pathlib import Path

ENV = dict(line.split("=", 1) for line in Path(".env").read_text().splitlines() if "=" in line and not line.startswith("#"))
LOGIN = "Basic " + base64.b64encode(f"admin:{ENV['GRAFANA_PASSWORD']}".encode()).decode()


def grafana(path, body=None, **query):
    url = "http://localhost:3000" + path + ("?" + urllib.parse.urlencode(query) if query else "")
    req = urllib.request.Request(url, json.dumps(body).encode() if body else None, {"Content-Type": "application/json", "Authorization": LOGIN})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.load(r)


def prom(path, **query):
    return grafana("/api/datasources/proxy/uid/prometheus/api/v1/" + path, **query)["data"]


def until(what, seconds, check):
    end, last = time.time() + seconds, None
    while time.time() < end:
        try:
            if result := check():
                print(f"ok {what}", flush=True)
                return result
        except (OSError, KeyError, IndexError, AssertionError) as e:
            last = e
        time.sleep(3)
    sys.exit(f"FAILED {what}: {last!r}")


def targets_up():
    active = prom("targets")["activeTargets"]
    down = [(t["scrapeUrl"], t["lastError"]) for t in active if t["health"] != "up"]
    assert not down, down
    return len(active) == 11


def panels_have_data():
    now = int(time.time() * 1000)
    for uid in ("services", "machines"):
        for panel in grafana(f"/api/dashboards/uid/{uid}")["dashboard"]["panels"]:
            if panel["type"] == "nodeGraph":  # Grafana builds it in the browser, from this metric
                assert prom("query", query="traces_service_graph_request_total")["result"], "service map"
                continue
            queries = [json.loads(json.dumps(t).replace("$service", "shop").replace("$__rate_interval", "1m")) | {"intervalMs": 15000, "maxDataPoints": 100} for t in panel["targets"]]
            answer = grafana("/api/ds/query", {"from": str(now - 900_000), "to": str(now), "queries": queries})["results"]
            assert set(answer) == {q["refId"] for q in queries}, f"missing answers: {panel['title']}"
            for ref, result in answer.items():
                assert not result.get("error"), f"{panel['title']}: {result['error']}"
                assert any(v is not None for f in result["frames"] for column in f["data"]["values"][1:] for v in column), f"no data: {panel['title']} {ref}"
    return True


def slow_trace():
    series = prom("query_exemplars", query='http_request_duration_seconds_bucket{service="shop",code="502"}', start=time.time() - 600, end=time.time())
    trace = series[0]["exemplars"][-1]["labels"]["trace_id"]
    spans = json.dumps(grafana(f"/api/datasources/proxy/uid/tempo/api/traces/{trace}"))
    assert '"shop"' in spans and '"payment"' in spans, "the trace does not cover both services"
    return trace


def logs_of(trace):
    found = grafana("/api/datasources/proxy/uid/loki/loki/api/v1/query_range", query=f'{{service=~"shop|payment"}} |= "{trace}"', since="1h")["data"]["result"]
    return {s["stream"]["service"] for s in found} == {"shop", "payment"}


def line_received(text):
    out = subprocess.run(["docker", "compose", "logs", "--no-log-prefix", "fake-line"], capture_output=True, text=True, check=True).stdout
    return re.search("accepted.*" + text, out)


until("every target is up", 120, targets_up)
urllib.request.urlopen(urllib.request.Request("http://localhost:8082/chaos?errors=60", method="POST")).close()
started = time.time()
until("LINE hears about the incident", 420, lambda: line_received("shop ผิดพลาด"))
print(f"   {time.time() - started:.0f} seconds after it began")
trace = until("a failed request on the graph leads to its trace", 60, slow_trace)
until("the trace leads to the logs of both services", 60, lambda: logs_of(trace))
until("every panel has data", 90, panels_have_data)
