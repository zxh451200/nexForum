"""互动 5 类 / 审核队列 / AI 配额 验收（真实后端 + GLM）。"""
from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright, TimeoutError as PWTimeout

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
        with urllib.request.urlopen(req, timeout=60) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode(errors="replace")
        try:
            return exc.code, json.loads(raw)
        except json.JSONDecodeError:
            return exc.code, {"raw": raw}


def dismiss(page) -> None:
    try:
        page.keyboard.press("Escape")
        page.wait_for_timeout(250)
        close = page.get_by_role("button", name="Close")
        if close.count() > 0 and close.first.is_visible():
            close.first.click()
            page.wait_for_timeout(150)
    except Exception:
        pass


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

    # 清理历史 E2E 举报，避免同名记录干扰断言
    _, old = api("GET", "/reports/queue?status=pending&page=1&pageSize=100", token=token)
    for row in (old.get("data") or {}).get("list") or []:
        if str(row.get("reasonText") or "").startswith("E2E 举报待审"):
            api("DELETE", f"/reports/{row['id']}", token=token)

    reason = f"E2E 举报待审 {STAMP}"
    _, cat = api("POST", "/categories", {"name": f"E2E 互动队列 {STAMP}", "isPublic": True}, token)
    cid = str((cat.get("data") or {}).get("id") or "")
    _, tp = api("POST", "/topics", {
        "title": f"E2E 互动队列主题 {STAMP}", "categoryId": cid,
        "content": "用于验证 5 类互动与审核队列。", "status": "published", "contentLang": "zh-CN",
    }, token)
    tid = str((tp.get("data") or {}).get("id") or "")
    check("seed topic", bool(tid), tid)

    # ---- API：互动切换（互斥） ----
    status, _ = api("PUT", "/reactions", {"targetType": "topic", "targetId": tid, "kind": "love"}, token)
    _, summary = api("GET", f"/reactions/summary?targetType=topic&targetId={tid}", token=token)
    data = summary.get("data") or {}
    check("love reaction stored", status == 200 and data.get("myKinds") == ["love"] and (data.get("kinds") or {}).get("love") == 1, json.dumps(data, ensure_ascii=False))
    api("PUT", "/reactions", {"targetType": "topic", "targetId": tid, "kind": "like"}, token)
    _, summary = api("GET", f"/reactions/summary?targetType=topic&targetId={tid}", token=token)
    data = summary.get("data") or {}
    check("switch to like removes love", data.get("myKinds") == ["like"] and (data.get("kinds") or {}).get("love") == 0, json.dumps(data, ensure_ascii=False))

    # ---- 临时用户提交举报 ----
    uname = f"queue-e2e-{STAMP}"
    _, created = api("POST", "/users", {"username": uname, "nickname": "Queue E2E", "status": "1"}, token)
    uid = (created.get("data") or {}).get("id")
    if uid:
        api("POST", f"/users/{uid}/reset-password", {"password": "QueueE2E123"}, token)
        _, lb = api("POST", "/auth/login", {"type": "password", "username": uname, "password": "QueueE2E123"})
        utok = (lb.get("data") or {}).get("accessToken")
        status, rep = api("POST", "/report", {"targetType": "topic", "targetId": tid, "reasonCode": "spam", "reasonText": reason}, utok)
        rid = str((rep.get("data") or {}).get("id") or "")
    else:
        rid = ""
    check("report queued", bool(rid), rid)
    status, q = api("GET", "/reports/queue?status=pending&page=1&pageSize=20", token=token)
    qd = q.get("data") or {}
    check("queue contains report", status == 200 and any(r.get("id") == rid for r in qd.get("list") or []), f"pending={qd.get('counts', {}).get('pending')}")

    # ---- 配额 ----
    status, quota = api("GET", "/assistant/quota", token=token)
    qual = quota.get("data") or {}
    check("quota endpoint", status == 200 and qual.get("limit") == 200 and qual.get("used", 0) >= 0, json.dumps(qual, ensure_ascii=False))
    check("quota counts AI usage", qual.get("used", 0) > 0, str(qual.get("used")))

    errors: list[str] = []
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
        page = ctx.new_page()
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
        page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        page.fill('input[autocomplete="username"]', "admin")
        page.fill('input[type="password"]', "Admin123456")
        page.locator('button[type="submit"]').first.click()
        page.wait_for_url(lambda u: "/login" not in u, timeout=30000)

        page.goto(f"{BASE}/forum/{tid}", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_selector("text=E2E 互动队列主题", timeout=20000)
        group = page.get_by_role("group", name="互动")
        check("five reaction buttons", group.get_by_role("button").count() == 5, str(group.get_by_role("button").count()))
        group.get_by_role("button", name="惊讶").click()
        page.wait_for_timeout(1200)
        pressed = group.get_by_role("button", name="惊讶").get_attribute("aria-pressed")
        like_pressed = group.get_by_role("button", name="点赞").get_attribute("aria-pressed")
        check("wow active and like off", pressed == "true" and like_pressed == "false", f"{pressed}/{like_pressed}")

        page.goto(f"{BASE}/review-queue", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_selector("text=审核队列", timeout=20000)
        page.wait_for_timeout(1200)
        dismiss(page)
        check("queue lists report", page.get_by_text(reason).count() > 0)
        card = page.locator("div.rounded-lg").filter(has_text=reason).last
        risk = False
        for _ in range(2):
            card.locator("button", has_text="AI 建议").first.click()
            try:
                page.wait_for_selector("text=AI 风险", timeout=90000)
                risk = True
                break
            except PWTimeout:
                page.wait_for_timeout(1200)
        check("AI review risk rendered", risk)
        card.locator("button", has_text="隐藏内容").first.click()
        page.get_by_role("button", name="确定", exact=True).click()
        page.wait_for_timeout(1500)
        check("report resolved after hide", page.get_by_text(reason).count() == 0)
        page.screenshot(path=str(SHOTS / "review_queue.png"), full_page=True)

        page.goto(f"{BASE}/assistant", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_timeout(1200)
        body_text = page.locator("body").inner_text()
        check("assistant shows quota", "今日 AI 调用" in body_text or "不限量" in body_text, body_text[:60].replace("\n", " | "))
        unexpected = [e for e in errors if "401 (Unauthorized)" not in e and "404" not in e]
        check("no unexpected console errors", not unexpected, "; ".join(unexpected[:2]))
        ctx.close()
        browser.close()

    if rid:
        api("DELETE", f"/reports/{rid}", token=token)
    if uid:
        api("DELETE", f"/users/{uid}", token=token)
    api("DELETE", f"/topics/{tid}", token=token)
    if cid:
        api("DELETE", f"/categories/{cid}", token=token)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
