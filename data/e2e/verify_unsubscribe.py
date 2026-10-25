"""邮件一键退订验收：token 签名 → 公开链接关闭开关 → 开关恢复。"""
from __future__ import annotations

import base64
import hashlib
import hmac
import json
import os
import time
import urllib.error
import urllib.request
from pathlib import Path

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
API = f"{BASE}/api/v1"
ROOT = Path(__file__).resolve().parents[2]
SECRET = os.environ.get("NEXFORUM_UNSUBSCRIBE_SECRET") or ""
if not SECRET:
    f = ROOT / "data" / "unsubscribe.secret"
    SECRET = f.read_text(encoding="utf-8").strip() if f.exists() else ""
results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"[{'PASS' if ok else 'FAIL'}] {name} {detail}")


def api(method: str, path: str, body: dict | None = None, token: str | None = None) -> tuple[int, dict]:
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(f"{API}{path}", data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode(errors="replace")
        try:
            return exc.code, json.loads(raw)
        except json.JSONDecodeError:
            return exc.code, {"raw": raw}


def token(uid: int, tid: int, kind: str, exp_offset: int = 3600) -> str:
    payload = json.dumps({"u": uid, "t": tid, "k": kind, "e": int(time.time()) + exp_offset}, separators=(",", ":")).encode()
    body = base64.urlsafe_b64encode(payload).decode().rstrip("=")
    mac = hmac.new(SECRET.encode(), body.encode(), hashlib.sha256).hexdigest()
    return f"{body}.{mac}"


def html_get(path: str) -> tuple[int, str]:
    with urllib.request.urlopen(BASE + path, timeout=20) as resp:
        return resp.status, resp.read().decode(errors="replace")


def main() -> int:
    if not SECRET:
        print("FATAL missing unsubscribe secret")
        return 1
    _, body = api("POST", "/auth/login", {"type": "password", "username": "admin", "password": "Admin123456"})
    token_str = (body.get("data") or {}).get("accessToken")
    _, me = api("GET", "/auth/me", token=token_str)
    uid = int(me["data"]["id"])
    tid = int(me["data"].get("tenantId") or 1)

    _, before = api("GET", "/preference", token=token_str)
    was = bool((before.get("data") or {}).get("notifyReplyEmail"))
    api("PUT", "/preference", {"notifyReplyEmail": True}, token_str)

    status, page = html_get(f"/api/v1/public/email/unsubscribe?token={token(uid, tid, 'reply')}")
    check("unsubscribe page ok", status == 200 and ("退订" in page or "nsubscribe" in page), str(status))
    _, after = api("GET", "/preference", token=token_str)
    check("reply email switch turned off", (after.get("data") or {}).get("notifyReplyEmail") is False)

    status, page = html_get(f"/api/v1/public/email/unsubscribe?token={token(uid, tid, 'reply', exp_offset=-60)}")
    check("expired token rejected", status == 200 and ("无效" in page or "invalid" in page or "expired" in page), page[:40])
    status, page = html_get("/api/v1/public/email/unsubscribe?token=bad.token")
    check("bad signature rejected", status == 200 and ("无效" in page or "invalid" in page), page[:40])

    api("PUT", "/preference", {"notifyReplyEmail": was}, token_str)
    _, restored = api("GET", "/preference", token=token_str)
    check("preference restored", bool((restored.get("data") or {}).get("notifyReplyEmail")) == was)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
