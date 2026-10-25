"""管理端框架分组 ja/ar 文案验收（Playwright）。

前置：后端运行、admin/Admin123456、ja-JP/ar-SA 语言包已加载。
断言：侧栏分组/菜单不再出现英文分组名，管理页标题本地化，ar 为 RTL 且无横向溢出。
"""
from __future__ import annotations

import json
import os
import re
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
API = f"{BASE}/api/v1"
ROOT = Path(__file__).resolve().parents[2]
SHOTS = Path(__file__).resolve().parent / "screenshots"
results: list[tuple[str, bool, str]] = []

EN_GROUPS = ["Dashboard", "Users", "Roles", "Departments", "Positions", "System", "Content", "Monitoring", "Tenants", "My account", "Plugins"]
EN_PHRASES = ["User Management", "New user", "Search user", "Reset password", "Dictionary", "Login logs"]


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


def load_locale(lang: str) -> dict:
    return json.loads((ROOT / "web/src/locales" / f"{lang}.json").read_text(encoding="utf-8"))


def dismiss_announcement(page) -> None:
    try:
        page.keyboard.press("Escape")
        page.wait_for_timeout(250)
        close = page.get_by_role("button", name="Close")
        if close.count() > 0 and close.first.is_visible():
            close.first.click()
            page.wait_for_timeout(200)
    except Exception:
        pass


def main() -> int:
    _, body = api("POST", "/auth/login", {"type": "password", "username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken")
    _, popup = api("GET", "/notices/popup", token=token)
    for n in popup.get("data") or []:
        if n.get("id"):
            api("POST", f"/notices/{n['id']}/read", token=token)

    script_re = {"ja-JP": re.compile(r"[\u3040-\u30ff\u4e00-\u9fff]"), "ar-SA": re.compile(r"[\u0600-\u06FF]")}
    for lang in ("ja-JP", "ar-SA"):
        doc = load_locale(lang)

        def get_key(key: str) -> str:
            cur = doc
            for part in key.split("."):
                cur = cur[part]
            return str(cur)

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            ctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale=lang)
            ctx.add_init_script(f"localStorage.setItem('nex-lang', {json.dumps(lang)})")
            page = ctx.new_page()
            errors: list[str] = []
            page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
            page.goto(f"{BASE}/login", wait_until="domcontentloaded")
            page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
            page.fill('input[autocomplete="username"]', "admin")
            page.fill('input[type="password"]', "Admin123456")
            page.locator('button[type="submit"]').first.click()
            page.wait_for_url(lambda u: "/login" not in u, timeout=30000)
            page.wait_for_timeout(800)
            dismiss_announcement(page)

            body_text = page.locator("body").inner_text()
            leaked = [g for g in EN_GROUPS if re.search(rf"(?m)^\s*{re.escape(g)}\s*$", body_text)]
            check(f"{lang}: sidebar groups localized", not leaked, ",".join(leaked))
            check(f"{lang}: target script used in sidebar", bool(script_re[lang].search(body_text)))
            check(f"{lang}: sidebar no English phrases", not any(ph in body_text for ph in EN_PHRASES))

            expected = {"system/user": get_key("user.menu"), "system/role": get_key("role.menu"), "system/dict": get_key("dict.menu")}
            for path, want in expected.items():
                page.goto(BASE + "/" + path, wait_until="domcontentloaded")
                dismiss_announcement(page)
                page.wait_for_selector("h1", timeout=15000)
                page.wait_for_timeout(500)
                text = page.locator("body").inner_text()
                heading = page.locator("h1").first.inner_text().strip()
                leaked = [ph for ph in EN_PHRASES if ph in text]
                check(f"{lang}: /{path} lacks English UI", not leaked, ",".join(leaked))
                check(f"{lang}: /{path} title localized", heading == want, f"{heading!r} != {want!r}")
                check(f"{lang}: /{path} not a 404", "404" not in text)

            if lang == "ar-SA":
                check("ar-SA: document dir rtl", page.evaluate("document.documentElement.dir") == "rtl")
                sizes = page.evaluate("({scroll: document.documentElement.scrollWidth, client: document.documentElement.clientWidth})")
                check("ar-SA: no horizontal overflow", sizes["scroll"] <= sizes["client"] + 1, str(sizes))
            page.screenshot(path=str(SHOTS / f"admin_{lang}.png"), full_page=True)
            unexpected = [e for e in errors if "401 (Unauthorized)" not in e]
            check(f"{lang}: no unexpected console errors", not unexpected, "; ".join(unexpected[:2]))
            ctx.close()
            browser.close()

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
