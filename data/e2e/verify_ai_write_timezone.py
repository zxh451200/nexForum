"""AI 起稿 + 用户时区格式化验收（Playwright，真实后端 + GLM）。"""
from __future__ import annotations

import json
import os
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright, TimeoutError as PWTimeout

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
API = f"{BASE}/api/v1"
SHOTS = Path(__file__).resolve().parent / "screenshots"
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
    with urllib.request.urlopen(req, timeout=30) as resp:
        return resp.status, json.loads(resp.read().decode())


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
    _, popup = api("GET", "/notices/popup", token=token)
    for n in popup.get("data") or []:
        if n.get("id"):
            api("POST", f"/notices/{n['id']}/read", token=token)
    _, pub = api("GET", "/public/topics?page=1&pageSize=1")
    items = (pub.get("data") or {}).get("list") or []
    topic_id = items[0]["id"] if items else ""
    created_topic = ""
    created_cat = ""
    if not topic_id:
        _, tree = api("GET", "/public/category/tree")
        cats = tree.get("data") or []
        if not cats:
            _, cat = api("POST", "/categories", {"name": "E2E 时区分类", "isPublic": True}, token)
            cid = str((cat.get("data") or {}).get("id") or "")
            if cid:
                created_cat = cid
                cats = [{"id": cid}]
        if cats:
            _, tp = api("POST", "/topics", {
                "title": "E2E 时区验收主题", "categoryId": cats[0]["id"],
                "content": "用于验证时区格式化。", "status": "published", "contentLang": "zh-CN",
            }, token)
            created_topic = str((tp.get("data") or {}).get("id") or "")
            topic_id = created_topic
    check("public topic available", bool(topic_id), topic_id)

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
        page = ctx.new_page()
        errors: list[str] = []
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
        page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        page.fill('input[autocomplete="username"]', "admin")
        page.fill('input[type="password"]', "Admin123456")
        page.locator('button[type="submit"]').first.click()
        page.wait_for_url(lambda u: "/login" not in u, timeout=30000)

        page.goto(f"{BASE}/forum", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_timeout(800)
        page.get_by_role("button", name="发起主题", exact=True).click()
        page.get_by_role("button", name="AI 起稿", exact=True).click()
        page.wait_for_selector("text=写作方向（可选）", timeout=15000)
        page.fill("#topic-ai-direction", "介绍新版本的多语言与插件市场")
        generated = False
        for _ in range(2):
            page.get_by_role("button", name="AI 生成", exact=True).click()
            try:
                page.wait_for_selector("text=可选标题", timeout=90000)
                generated = True
                break
            except PWTimeout:
                page.wait_for_timeout(1500)
        check("AI suggestion rendered", generated)
        if generated:
            panel = page.locator("div.border-dashed").first
            labels = {"AI 起稿", "AI 生成", "生成中…", "使用这段正文"}
            titles = [b for b in panel.locator("button").all() if b.inner_text().strip() not in labels]
            check("three title candidates", len(titles) == 3, str(len(titles)))
            if titles:
                want = titles[0].inner_text().strip()
                titles[0].click()
                page.wait_for_timeout(300)
                got = page.locator('input[name="title"]').input_value()
                check("title applied to form", got == want, f"{got!r} vs {want!r}")
            page.get_by_role("button", name="使用这段正文", exact=True).click()
            page.wait_for_timeout(300)
            content = page.locator('textarea[name="content"]').input_value()
            check("body applied to form", len(content) > 20, str(len(content)))
            page.screenshot(path=str(SHOTS / "forum_ai_write.png"), full_page=True)
            page.keyboard.press("Escape")
            page.wait_for_timeout(400)
        unexpected = [e for e in errors if "401 (Unauthorized)" not in e and "404" not in e]
        check("no unexpected console errors", not unexpected, "; ".join(unexpected[:2]))
        ctx.close()

        if topic_id:
            times = {}
            for zone in ("Pacific/Kiritimati", "Pacific/Midway"):
                c = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
                c.add_init_script(f"localStorage.setItem('nex-timezone', {json.dumps(zone)})")
                pg = c.new_page()
                pg.goto(f"{BASE}/login", wait_until="domcontentloaded")
                pg.wait_for_selector('input[autocomplete="username"]', timeout=20000)
                pg.fill('input[autocomplete="username"]', "admin")
                pg.fill('input[type="password"]', "Admin123456")
                pg.locator('button[type="submit"]').first.click()
                pg.wait_for_url(lambda u: "/login" not in u, timeout=30000)
                pg.goto(f"{BASE}/forum/{topic_id}", wait_until="domcontentloaded")
                pg.wait_for_selector("span.num", timeout=20000)
                times[zone] = pg.locator("span.num").nth(1).inner_text().strip()
                c.close()
            check("timezone preference affects rendering", times.get("Pacific/Kiritimati") != times.get("Pacific/Midway"), json.dumps(times, ensure_ascii=False))
        browser.close()
    if created_topic:
        api("DELETE", f"/topics/{created_topic}", token=token)
    if created_cat:
        api("DELETE", f"/categories/{created_cat}", token=token)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
