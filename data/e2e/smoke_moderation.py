"""用户屏蔽与主题合并真实后端冒烟。

前置：后端运行在 E2E_API（默认 http://127.0.0.1:28080/api/v1），管理员 admin/Admin123456。
用法：python data/e2e/smoke_moderation.py
"""
from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.request

API = os.environ.get("E2E_API", "http://127.0.0.1:28080/api/v1").rstrip("/")
STAMP = str(int(time.time()))
results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"[{'PASS' if ok else 'FAIL'}] {name} {detail}")


def call(method: str, path: str, body: dict | None = None, token: str | None = None) -> tuple[int, dict]:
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


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):  # noqa: D401
        return None


def portal_status(path: str) -> tuple[int, str]:
    opener = urllib.request.build_opener(NoRedirect)
    req = urllib.request.Request(f"{API}{path}")
    try:
        with opener.open(req, timeout=20) as resp:
            return resp.status, resp.headers.get("Location", "")
    except urllib.error.HTTPError as exc:
        return exc.code, exc.headers.get("Location", "")


def main() -> int:
    status, body = call("POST", "/auth/login", {"username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken") or ""
    check("login", status == 200 and bool(token))
    if not token:
        return 1
    _, me = call("GET", "/auth/me", token=token)
    admin_id = str((me.get("data") or {}).get("id") or "")
    _, users = call("GET", "/users?page=1&pageSize=50", token=token)
    bob = next((u for u in (users.get("data") or {}).get("list", []) if u.get("username") == "bob"), None)
    bob_id = str((bob or {}).get("id") or "")
    check("find target user bob", bool(bob_id), bob_id)

    ids = {"cat": "", "src": "", "dst": "", "src2": ""}
    try:
        # ---------- 屏蔽 ----------
        status, _ = call("PUT", f"/blocks/{admin_id}", token=token)
        check("cannot block self", status == 400, f"status={status}")
        if bob_id:
            status, body = call("PUT", f"/blocks/{bob_id}", token=token)
            check("block user", status == 200 and (body.get("data") or {}).get("blocked") is True)
            status, body = call("GET", f"/blocks/status/{bob_id}", token=token)
            check("block status", status == 200 and (body.get("data") or {}).get("blocked") is True)
            status, body = call("GET", "/blocks/mine", token=token)
            check("block list", status == 200 and any(str(i.get("userId")) == bob_id for i in body.get("data") or []))
            status, _ = call("POST", "/dm/conversations", {"userIds": [bob_id]}, token)
            check("blocked user cannot receive direct message", status == 400, f"status={status}")
            status, body = call("DELETE", f"/blocks/{bob_id}", token=token)
            check("unblock user", status == 200 and (body.get("data") or {}).get("blocked") is False)

        # ---------- 合并 ----------
        _, body = call("POST", "/categories", {"name": f"E2E 公开分类 {STAMP}", "isPublic": True}, token)
        ids["cat"] = str((body.get("data") or {}).get("id") or "")
        for key, name in (("src", "源主题"), ("dst", "目标主题"), ("src2", "带投票源主题")):
            _, body = call("POST", "/topics", {
                "title": f"E2E 互动主题 {STAMP} {name}", "categoryId": ids["cat"],
                "content": "合并测试正文", "status": "published", "contentLang": "zh-CN",
            }, token)
            ids[key] = str((body.get("data") or {}).get("id") or "")
        check("seed merge topics", bool(ids["src"] and ids["dst"] and ids["src2"]))
        for i in range(2):
            call("POST", "/replies", {
                "topicId": ids["src"], "content": f"源主题回复 {i}", "status": "published", "contentLang": "zh-CN",
            }, token)

        status, body = call("POST", f"/topics/{ids['src']}/merge", {"targetId": ids["dst"]}, token)
        moved = (body.get("data") or {}).get("movedReplies")
        check("merge source into target", status == 200 and moved == 2, f"status={status} moved={moved}")
        status, body = call("GET", f"/topics/{ids['dst']}", token=token)
        check("target reply count after merge", status == 200 and (body.get("data") or {}).get("replyCount") == 2)
        status, location = portal_status(f"/public/portal/topic/{ids['src']}")
        check("merged source redirects to target", status == 301 and location.endswith(f"/t/{ids['dst']}"), f"status={status} loc={location}")

        call("POST", f"/topics/{ids['src2']}/poll", {
            "question": f"E2E 投票 {STAMP}", "multiple": False, "options": ["A", "B"],
        }, token)
        status, _ = call("POST", f"/topics/{ids['src2']}/merge", {"targetId": ids["dst"]}, token)
        check("merge rejected when source has poll", status == 400, f"status={status}")
    finally:
        for key in ("dst", "src", "src2"):
            if ids.get(key):
                call("DELETE", f"/topics/{ids[key]}", token=token)
        if ids.get("cat"):
            call("DELETE", f"/categories/{ids['cat']}", token=token)
        if bob_id:
            call("DELETE", f"/blocks/{bob_id}", token=token)

    failed = [r for r in results if not r[1]]
    print(f"\nSUMMARY: {len(results) - len(failed)}/{len(results)} passed")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
