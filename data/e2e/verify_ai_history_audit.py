"""AI 历史/反馈 + 审计日志 验收（真实后端 + GLM）。"""
from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
API = f"{BASE}/api/v1"
SHOTS = Path(__file__).resolve().parent / "screenshots"
STAMP = str(int(time.time()))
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
        with urllib.request.urlopen(req, timeout=90) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode(errors="replace")
        try:
            return exc.code, json.loads(raw)
        except json.JSONDecodeError:
            return exc.code, {"raw": raw}


def main() -> int:
    _, body = api("POST", "/auth/login", {"type": "password", "username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken")
    if not token:
        print("FATAL login failed")
        return 1
    _, popup = api("GET", "/notices/popup", token=token)
    for n in popup.get("data") or []:
        if n.get("id"):
            api("POST", f"/notices/{n['id']}/read", token=token)

    usage_id = ""
    for _ in range(3):
        status, ans = api("POST", "/assistant/chat", {"prompt": "PING"}, token)
        if status == 200:
            usage_id = str((ans.get("data") or {}).get("usageId") or "")
            break
        time.sleep(1)
    check("chat returns usageId", bool(usage_id), usage_id)

    _, hist = api("GET", "/assistant/history?page=1&pageSize=8", token=token)
    hd = hist.get("data") or {}
    rows = hd.get("list") or []
    check("history lists call", any(r.get("id") == usage_id for r in rows), str(len(rows)))
    check("history has no prompt text", "PING" not in json.dumps(hd, ensure_ascii=False))

    status, _ = api("POST", "/assistant/feedback", {"usageId": usage_id, "rating": "up"}, token)
    _, hist = api("GET", "/assistant/history?page=1&pageSize=8", token=token)
    first = ((hist.get("data") or {}).get("list") or [{}])[0]
    check("feedback up recorded", status == 200 and first.get("rating") == "up", str(first.get("rating")))
    status, _ = api("POST", "/assistant/feedback", {"usageId": usage_id, "rating": "down"}, token)
    _, hist = api("GET", "/assistant/history?page=1&pageSize=8", token=token)
    first = ((hist.get("data") or {}).get("list") or [{}])[0]
    check("feedback updates to down", status == 200 and first.get("rating") == "down", str(first.get("rating")))

    # 越权：别人的用量不能评价
    uname = f"fb-e2e-{STAMP}"
    _, created = api("POST", "/users", {"username": uname, "nickname": "FB E2E", "status": "1"}, token)
    uid = (created.get("data") or {}).get("id")
    if uid:
        api("POST", f"/users/{uid}/reset-password", {"password": "FbE2E12345"}, token)
        _, lb = api("POST", "/auth/login", {"type": "password", "username": uname, "password": "FbE2E12345"})
        utok = (lb.get("data") or {}).get("accessToken")
        status, _ = api("POST", "/assistant/feedback", {"usageId": usage_id, "rating": "up"}, utok)
        check("foreign usage feedback rejected", status == 404, str(status))

    # 审计：删除分类应写 oper_log
    _, cat = api("POST", "/categories", {"name": f"E2E 审计分类 {STAMP}", "isPublic": False}, token)
    cid = str((cat.get("data") or {}).get("id") or "")
    if cid:
        api("DELETE", f"/categories/{cid}", token=token)
    time.sleep(1.5)
    _, logs = api("GET", "/oper-logs?page=1&pageSize=30", token=token)
    entries = (logs.get("data") or {}).get("list") or []
    hit = any(e.get("module") == "category" and e.get("type") == "delete" for e in entries)
    check("destructive action audited", hit, f"entries={len(entries)}")

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
        page = ctx.new_page()
        page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        page.fill('input[autocomplete="username"]', "admin")
        page.fill('input[type="password"]', "Admin123456")
        page.locator('button[type="submit"]').first.click()
        page.wait_for_url(lambda u: "/login" not in u, timeout=30000)
        page.goto(f"{BASE}/assistant", wait_until="domcontentloaded")
        page.keyboard.press("Escape")
        page.wait_for_selector("text=最近 AI 调用", timeout=20000)
        page.wait_for_timeout(800)
        section = page.locator("section").filter(has_text="最近 AI 调用").first
        section.get_by_role("button", name="有帮助").first.click()
        page.wait_for_selector("text=感谢反馈", timeout=15000)
        check("history feedback via UI", True)
        page.screenshot(path=str(SHOTS / "assistant_history.png"), full_page=True)
        ctx.close()
        browser.close()

    if uid:
        api("DELETE", f"/users/{uid}", token=token)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
