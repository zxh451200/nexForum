"""最小 OpenAI 兼容 embeddings 服务（本地 E2E）。

用法：python data/e2e/fake_embedding.py [port]
- 文本含 golang/go → [1,0,0]；rust → [0,1,0]；python → [0,0,1]；其他用 sha256 生成归一化向量。
"""
from __future__ import annotations

import hashlib
import json
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer


def embed(text: str) -> list[float]:
    low = text.lower()
    if "golang" in low or low.strip() == "go" or " go " in f" {low} ":
        return [1.0, 0.0, 0.0]
    if "rust" in low:
        return [0.0, 1.0, 0.0]
    if "python" in low:
        return [0.0, 0.0, 1.0]
    digest = hashlib.sha256(text.encode()).digest()
    vec = [b / 255.0 for b in digest[:3]]
    norm = sum(v * v for v in vec) ** 0.5 or 1.0
    return [round(v / norm, 6) for v in vec]


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):  # noqa: N802
        if self.path == "/health":
            self._json(200, {"ok": True})
            return
        self._json(404, {"error": "not found"})

    def do_POST(self):  # noqa: N802
        if not self.path.endswith("/embeddings"):
            self._json(404, {"error": "not found"})
            return
        length = int(self.headers.get("Content-Length", "0"))
        raw = self.rfile.read(length)
        try:
            body = json.loads(raw.decode())
        except json.JSONDecodeError:
            self._json(400, {"error": "bad json"})
            return
        inputs = body.get("input", [])
        if isinstance(inputs, str):
            inputs = [inputs]
        data = [{"object": "embedding", "index": i, "embedding": embed(str(t))} for i, t in enumerate(inputs)]
        self._json(200, {"object": "list", "data": data, "model": body.get("model", "test-embed")})

    def _json(self, status: int, payload: dict) -> None:
        raw = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def log_message(self, fmt, *args):  # noqa: A003
        sys.stderr.write("fake-embedding: " + (fmt % args) + "\n")


if __name__ == "__main__":
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 2627
    HTTPServer(("127.0.0.1", port), Handler).serve_forever()
