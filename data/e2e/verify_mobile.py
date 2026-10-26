"""移动端（375x812）关键页面验收：无横向溢出、关键操作可见、无异常 console error。"""
from __future__ import annotations

import json
import os
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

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
    with urllib.request.urlopen(req, timeout=20) as resp:
        return resp.status, json.loads(resp.read().decode())


def dismiss(page) -> None:
    try:
        page.keyboard.press("Escape")
        page.wait_for_timeout(300)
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

    pages = {
        "/forum": "论坛",
        "/bookmarks": "我的收藏",
        "/follows": "关注",
        "/review-queue": "审核队列",
        "/assistant": "AI 助手",
        "/security": "安全设置",
        "/my-notifications": "我的通知",
        "/plugin-market": "插件市场",
    }
    errors: list[str] = []
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(
            viewport={"width": 375, "height": 812}, locale="zh-CN",
            is_mobile=True, has_touch=True, device_scale_factor=2,
        )
        page = ctx.new_page()
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
        page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        page.fill('input[autocomplete="username"]', "admin")
        page.fill('input[type="password"]', "Admin123456")
        page.locator('button[type="submit"]').first.click()
        page.wait_for_url(lambda u: "/login" not in u, timeout=30000)

        for path, heading in pages.items():
            page.goto(BASE + path, wait_until="domcontentloaded")
            dismiss(page)
            try:
                page.wait_for_selector(f"h1:has-text('{heading}')", timeout=20000)
                rendered = True
            except Exception:
                rendered = False
            check(f"{path} renders heading", rendered, heading)
            page.wait_for_timeout(600)
            sizes = page.evaluate("({scroll: document.documentElement.scrollWidth, client: document.documentElement.clientWidth})")
            check(f"{path} no horizontal overflow", sizes["scroll"] <= sizes["client"] + 1, json.dumps(sizes))
            # 触控目标：正文区域带文字按钮的高度 >= 40px
            small = page.evaluate(
                """() => {
                  const main = document.querySelector('main') || document.body;
                  return [...main.querySelectorAll('button')]
                    .filter(el => el.offsetParent !== null && (el.innerText || '').trim().length > 1)
                    .map(el => ({text: (el.innerText || '').trim().slice(0, 20), h: Math.round(el.getBoundingClientRect().height)}))
                    .filter(x => x.h > 0 && x.h < 40);
                }"""
            )
            check(f"{path} touch targets >= 40px", not small, json.dumps(small[:2], ensure_ascii=False))
        page.screenshot(path=str(SHOTS / "mobile_pages.png"), full_page=False)
        unexpected = [e for e in errors if "401 (Unauthorized)" not in e and "404" not in e]
        check("no unexpected console errors", not unexpected, "; ".join(unexpected[:2]))
        ctx.close()

        # 阿拉伯语 RTL（375 宽）
        ar = browser.new_context(
            viewport={"width": 375, "height": 812}, locale="ar-SA",
            is_mobile=True, has_touch=True, device_scale_factor=2,
        )
        ar.add_init_script("localStorage.setItem('nex-lang', 'ar-SA')")
        apage = ar.new_page()
        ar_errors: list[str] = []
        apage.on("console", lambda m: ar_errors.append(m.text) if m.type == "error" else None)
        apage.goto(f"{BASE}/login", wait_until="domcontentloaded")
        apage.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        apage.fill('input[autocomplete="username"]', "admin")
        apage.fill('input[type="password"]', "Admin123456")
        apage.locator('button[type="submit"]').first.click()
        apage.wait_for_url(lambda u: "/login" not in u, timeout=30000)
        import re as _re
        arabic = _re.compile(r"[؀-ۿ]")
        for path in ("/forum", "/bookmarks", "/my-notifications"):
            apage.goto(BASE + path, wait_until="domcontentloaded")
            dismiss(apage)
            apage.wait_for_timeout(900)
            check(f"ar {path} dir=rtl", apage.evaluate("document.documentElement.dir") == "rtl")
            body = apage.locator("body").inner_text()
            check(f"ar {path} arabic script", bool(arabic.search(body)))
            sizes = apage.evaluate("({scroll: document.documentElement.scrollWidth, client: document.documentElement.clientWidth})")
            check(f"ar {path} no overflow", sizes["scroll"] <= sizes["client"] + 1, json.dumps(sizes))
        apage.screenshot(path=str(SHOTS / "mobile_ar.png"), full_page=False)
        ar_bad = [e for e in ar_errors if "401" not in e and "404" not in e]
        check("ar no unexpected console errors", not ar_bad, "; ".join(ar_bad[:2]))
        ar.close()
        browser.close()

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
