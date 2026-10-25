"""AI 翻译页面验收（Playwright，真实后端 + GLM）。

用法：python data/e2e/verify_translate_ui.py
前置：后端运行、管理员 admin/Admin123456、AI 已配置（/assistant/status enabled）。
流程：API 建测试分类/主题 → UI 打开主题 → AI 翻译为 en-US → 断言译文展示与原文切换 → 清理数据。
"""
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
SHOTS.mkdir(parents=True, exist_ok=True)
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
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode(errors="replace")
        try:
            return exc.code, json.loads(raw)
        except json.JSONDecodeError:
            return exc.code, {"raw": raw}



def mark_notices_read(token: str) -> None:
    """把弹窗公告标记为已读，避免 Radix 弹窗在整页刷新后反复出现干扰测试。"""
    _, body = api("GET", "/notices/popup", token=token)
    ids = [n.get("id") for n in (body.get("data") or []) if n.get("id")]
    for nid in ids:
        api("POST", f"/notices/{nid}/read", token=token)

def dismiss_announcement(page) -> None:
    try:
        page.keyboard.press("Escape")
        page.wait_for_timeout(300)
        close = page.get_by_role("button", name="Close")
        if close.count() > 0 and close.first.is_visible():
            close.first.click()
            page.wait_for_timeout(200)
    except Exception:
        pass


def main() -> int:
    _, body = api("POST", "/auth/login", {"type": "password", "username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken")
    if not token:
        print("FATAL login failed", body)
        return 1
    mark_notices_read(token)
    _, st = api("GET", "/assistant/status", token=token)
    if not (st.get("data") or {}).get("enabled"):
        print("FATAL AI disabled:", st)
        return 1

    _, cat = api("POST", "/categories", {"name": f"E2E 翻译分类 {STAMP}", "isPublic": True}, token)
    cid = str((cat.get("data") or {}).get("id") or "")
    _, tp = api("POST", "/topics", {
        "title": f"E2E 翻译主题 {STAMP}",
        "categoryId": cid,
        "content": "这是一个用于验证 AI 翻译的主题，正文包含中文段落。",
        "status": "published",
        "contentLang": "zh-CN",
    }, token)
    tid = str((tp.get("data") or {}).get("id") or "")
    if tid:
        # 主题无投票时 GET /topics/:id/poll 会 404，浏览器必然产生一条网络错误；这里补一个投票避免无关噪声
        api("POST", f"/topics/{tid}/poll", {
            "question": "翻译验收投票", "multiple": False, "options": ["甲", "乙"],
        }, token)
    check("seed topic for translation", bool(cid and tid), tid)
    if not tid:
        return 1

    console_errors: list[str] = []
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            ctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
            page = ctx.new_page()
            page.on("console", lambda m: console_errors.append(m.text) if m.type == "error" else None)

            page.goto(f"{BASE}/login", wait_until="domcontentloaded")
            page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
            page.fill('input[autocomplete="username"]', "admin")
            page.fill('input[type="password"]', "Admin123456")
            page.get_by_role("button", name="登录", exact=True).click()
            try:
                page.wait_for_url(lambda u: "/login" not in u, timeout=30000)
            except PWTimeout:
                pass
            check("login for translation", "/login" not in page.url, page.url)

            page.goto(f"{BASE}/forum/{tid}", wait_until="domcontentloaded")
            page.wait_for_selector(f"text=E2E 翻译主题 {STAMP}", timeout=20000)
            page.wait_for_timeout(1200)  # 公告弹窗异步拉取，等它出现后再关
            dismiss_announcement(page)
            page.locator("button", has_text="AI 翻译").first.click()
            page.wait_for_selector("text=目标语言", timeout=10000)
            page.locator("button", has_text="开始翻译").first.click()
            try:
                page.wait_for_selector("text=译文 ·", timeout=90000)
                translated = True
            except PWTimeout:
                translated = False
            check("translation applied to topic", translated, page.url)
            title_after = page.locator("h1").first.inner_text()
            check("title switched to translation", title_after.strip() != f"E2E 翻译主题 {STAMP}", title_after[:60])
            page.screenshot(path=str(SHOTS / "forum_translation.png"), full_page=True)

            if translated:
                # 用 Esc 关闭翻译弹窗：若公告弹窗晚到，Esc 会先关它，随后再按一次关翻译弹窗
                for _ in range(2):
                    page.keyboard.press("Escape")
                    page.wait_for_timeout(350)
                    if page.locator("button", has_text="Close").count() > 0:
                        page.locator("button", has_text="Close").first.click()
                        page.wait_for_timeout(250)
                if page.locator("[role=dialog]").count() > 0:
                    page.locator("[role=dialog]").last.get_by_role("button", name="关闭").click()
                    page.wait_for_timeout(300)
                page.locator("button", has_text="显示原文").first.click()
                page.wait_for_timeout(500)
                title_back = page.locator("h1").first.inner_text()
                check("original title restored", f"E2E 翻译主题 {STAMP}" == title_back.strip(), title_back)
            unexpected = [e for e in console_errors if "401 (Unauthorized)" not in e]
            check("no unexpected console errors", not unexpected, "; ".join(unexpected[:2]))
            ctx.close()
            browser.close()
    finally:
        api("DELETE", f"/topics/{tid}", token=token)
        api("DELETE", f"/categories/{cid}", token=token)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
