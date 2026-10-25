"""订阅邮件 + 举报申诉真实后端冒烟（含本地 SMTP 捕获）。

前置：后端在 E2E_API（默认 http://127.0.0.1:28080/api/v1），已配置 NEXFORUM_SMTP_* 指向本地
`data/e2e/smtpsink`（日志 data/e2e/mail.log）；管理员 admin/Admin123456。
用法：python data/e2e/smoke_subscription_appeal.py
"""
from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

API = os.environ.get("E2E_API", "http://127.0.0.1:28080/api/v1").rstrip("/")
MAIL_LOG = Path(__file__).resolve().parent / "mail.log"
STAMP = str(int(time.time()))
PASSWORD = "E2E_User123456"
results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"[{'PASS' if ok else 'FAIL'}] {name} {detail}")


def call(method: str, path: str, body: dict | None = None, *, token: str | None = None) -> tuple[int, dict]:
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


def login(username: str, password: str) -> str:
    _, body = call("POST", "/auth/login", {"username": username, "password": password})
    return (body.get("data") or {}).get("accessToken") or ""


def wait_mail(needle: str, timeout: float = 12.0) -> bool:
    deadline = time.time() + timeout
    while time.time() < deadline:
        if MAIL_LOG.exists() and needle in MAIL_LOG.read_text(encoding="utf-8", errors="replace"):
            return True
        time.sleep(0.5)
    return False


def main() -> int:
    admin = login("admin", "Admin123456")
    check("admin login", bool(admin))
    if not admin:
        return 1

    username = f"e2e_user_{STAMP}"
    email = f"{username}@example.com"
    ids = {"user": "", "cat": "", "topic": "", "reply": "", "report": "", "appeal": ""}
    try:
        # ---------- 测试用户 ----------
        status, body = call("POST", "/users", {
            "username": username, "nickname": "E2E User", "email": email,
            "status": "1", "remark": "e2e subscription/appeal",
        }, token=admin)
        ids["user"] = str((body.get("data") or {}).get("id") or "")
        check("create test user", status == 200 and bool(ids["user"]), f"status={status}")
        if not ids["user"]:
            raise SystemExit(1)
        status, _ = call("POST", f"/users/{ids['user']}/reset-password", {"password": PASSWORD}, token=admin)
        check("reset test user password", status == 200)
        user = login(username, PASSWORD)
        check("test user login", bool(user))
        if not user:
            raise SystemExit(1)

        # ---------- 分类/主题/回复 ----------
        _, body = call("POST", "/categories", {"name": f"E2E 公开分类 {STAMP}", "isPublic": True}, token=admin)
        ids["cat"] = str((body.get("data") or {}).get("id") or "")
        status, _ = call("PUT", "/preference", {"notifySubscriptionEmail": True}, token=user)
        check("enable subscription email preference", status == 200)

        status, body = call("PUT", "/subscriptions", {"targetType": "category", "targetId": ids["cat"]}, token=user)
        check("subscribe category", status == 200 and (body.get("data") or {}).get("subscribed") is True)
        status, body = call("GET", f"/subscriptions/status?targetType=category&targetId={ids['cat']}", token=user)
        check("category subscription status", status == 200 and (body.get("data") or {}).get("subscribed") is True)

        status, body = call("POST", "/topics", {
            "title": f"E2E 订阅主题 {STAMP}", "categoryId": ids["cat"],
            "content": "订阅测试正文", "status": "published", "contentLang": "zh-CN",
        }, token=admin)
        ids["topic"] = str((body.get("data") or {}).get("id") or "")
        check("create topic triggers category subscription", wait_mail(f"订阅的分类有新主题", 15), "mail")
        status, body = call("GET", "/notification/mine?page=1&pageSize=20", token=user)
        notes = body.get("data") or {}
        note_list = notes.get("list") or []
        check("category subscription in-app notification", any(n.get("type") == "subscription.topic" for n in note_list),
              ",".join(sorted({str(n.get("type")) for n in note_list})))

        status, body = call("PUT", "/subscriptions", {"targetType": "topic", "targetId": ids["topic"]}, token=user)
        check("subscribe topic", status == 200 and (body.get("data") or {}).get("subscribed") is True)
        status, body = call("GET", "/subscriptions/mine", token=user)
        subs = body.get("data") or []
        check("subscription list", status == 200 and len(subs) >= 2)
        status, body = call("POST", "/replies", {
            "topicId": ids["topic"], "content": "订阅测试回复", "status": "published", "contentLang": "zh-CN",
        }, token=admin)
        ids["reply"] = str((body.get("data") or {}).get("id") or "")
        check("reply triggers topic subscription mail", wait_mail("订阅的主题有新回复", 15), "mail")
        status, body = call("GET", "/notification/mine?page=1&pageSize=20", token=user)
        note_list = (body.get("data") or {}).get("list") or []
        check("topic subscription in-app notification", any(n.get("type") == "subscription.reply" for n in note_list))
        mail_text = MAIL_LOG.read_text(encoding="utf-8", errors="replace") if MAIL_LOG.exists() else ""
        check("subscription mail addressed to test user", email in mail_text)

        # ---------- 举报 + 申诉 ----------
        status, body = call("POST", "/report", {
            "targetType": "topic", "targetId": ids["topic"], "reasonCode": "spam", "reasonText": "E2E 申诉测试",
        }, token=user)
        ids["report"] = str((body.get("data") or {}).get("id") or "")
        check("user reports admin topic", status == 200 and bool(ids["report"]))
        status, _ = call("POST", f"/reports/{ids['report']}/decide", {
            "decision": "resolve", "action": "hide", "resolution": "E2E 隐藏处置",
        }, token=admin)
        check("admin hides reported topic", status == 200)
        status, body = call("GET", f"/topics/{ids['topic']}", token=admin)
        check("topic hidden after decision", status == 200 and (body.get("data") or {}).get("status") == "hidden")

        status, body = call("GET", "/report-appeals/candidates", token=admin)
        candidates = body.get("data") or []
        check("appeal candidate visible to author", status == 200 and any(str(c.get("reportId")) == ids["report"] for c in candidates))
        status, body = call("POST", f"/reports/{ids['report']}/appeal", {"reason": "E2E 申诉理由：内容合规，请复核处置。"}, token=admin)
        ids["appeal"] = str((body.get("data") or {}).get("id") or "")
        check("submit appeal", status == 200 and bool(ids["appeal"]))
        status, _ = call("POST", f"/reports/{ids['report']}/appeal", {"reason": "E2E 重复申诉理由：内容合规，请复核。"}, token=admin)
        check("duplicate appeal rejected", status == 409, f"status={status}")

        status, body = call("GET", "/report-appeals?status=pending&page=1&pageSize=20", token=admin)
        queue = (body.get("data") or {}).get("list") or []
        check("admin appeal queue", status == 200 and any(str(a.get("id")) == ids["appeal"] for a in queue))
        status, _ = call("POST", f"/report-appeals/{ids['appeal']}/decide", {
            "decision": "accept", "resolution": "E2E 申诉通过，恢复内容",
        }, token=admin)
        check("accept appeal", status == 200)
        status, body = call("GET", f"/topics/{ids['topic']}", token=admin)
        check("topic restored to published", status == 200 and (body.get("data") or {}).get("status") == "published")
        status, body = call("GET", f"/public/topics/{ids['topic']}")
        check("restored topic publicly visible", status == 200 and bool((body.get("data") or {}).get("id")))
    finally:
        if ids.get("report"):
            call("DELETE", f"/reports/{ids['report']}", token=admin)
        if ids.get("reply"):
            call("DELETE", f"/replies/{ids['reply']}", token=admin)
        if ids.get("topic"):
            call("DELETE", f"/topics/{ids['topic']}", token=admin)
        if ids.get("cat"):
            call("DELETE", f"/categories/{ids['cat']}", token=admin)
        if ids.get("user"):
            call("DELETE", f"/users/{ids['user']}", token=admin)

    failed = [r for r in results if not r[1]]
    print(f"\nSUMMARY: {len(results) - len(failed)}/{len(results)} passed")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
