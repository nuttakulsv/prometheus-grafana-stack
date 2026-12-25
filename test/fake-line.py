# Stands in for api.line.me in the end-to-end test. Prints only what the real one would accept.
import http.server
import json
import sys
import uuid


class Handler(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        uuid.UUID(self.headers["X-Line-Retry-Key"])
        message = body["messages"][0]
        assert self.path == "/v2/bot/message/push"
        assert self.headers["Authorization"] == "Bearer test"
        assert body["to"] == "Ctest"
        assert message["type"] == "text" and message["text"] or message["type"] == "flex" and message["contents"]["type"] in ("bubble", "carousel")
        # One write, or two messages at the same moment end up on one line.
        sys.stdout.write("accepted " + json.dumps(body, ensure_ascii=False) + "\n")
        sys.stdout.flush()
        self.answer({})

    def do_GET(self):
        self.answer({"type": "limited", "value": 300, "totalUsage": 1})

    def answer(self, body):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(json.dumps(body).encode())

    def log_message(self, *_):
        pass


http.server.ThreadingHTTPServer(("", 80), Handler).serve_forever()
