"""OIDC 完整登录验收（本地 Dex 测试 IdP）。

前置：
- Dex 运行在 OIDC_ISSUER（默认 http://127.0.0.1:5556/dex）
- 后端运行在 E2E_BASE（默认 http://127.0.0.1:28080），已配置 auth.providers.oidc
- 测试账号默认 oidc-e2e@nexforum.local / OidcTest2026!（可用环境变量覆盖）
"""
from __future__ import annotations

import json
import os
import sys
import urllib.parse
import urllib.request

from playwright.sync_api import sync_playwright

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
EMAIL = os.environ.get("OIDC_TEST_EMAIL", "oidc-e2e@nexforum.local")
PASSWORD = os.environ.get("OIDC_TEST_PASSWORD", "OidcTest2026!")

cb = urllib.parse.quote(BASE + "/login/oauth/oidc", safe="")
start = json.loads(urllib.request.urlopen(f"{BASE}/api/v1/auth/oauth/oidc/start?redirect={cb}").read())["data"]["authUrl"]

with sync_playwright() as p:
    browser = p.chromium.launch(headless=True)
    ctx = browser.new_context(viewport={"width": 1280, "height": 800}, locale="zh-CN")
    page = ctx.new_page()
    errors: list[str] = []
    page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)
    page.goto(start, wait_until="domcontentloaded")
    page.wait_for_selector('input[name="login"]', timeout=20000)
    page.fill('input[name="login"]', EMAIL)
    page.fill('input[name="password"]', PASSWORD)
    page.get_by_role("button", name="Login", exact=True).click()
    page.wait_for_url(lambda u: "/dashboard" in u or "/login/oauth" not in u, timeout=30000)
    page.wait_for_timeout(1500)
    token = page.evaluate("() => localStorage.getItem('nex-access-token')")
    body = page.locator("body").inner_text()
    ok = bool(token) and "OIDC E2E" in body and "/dashboard" in page.url
    page.screenshot(path="data/e2e/screenshots/26-oidc-login.png", full_page=True)
    print(f"[{'PASS' if ok else 'FAIL'}] oidc full login url={page.url} token_len={len(token or '')} console_errors={len(errors)}")
    browser.close()
    sys.exit(0 if ok else 1)
