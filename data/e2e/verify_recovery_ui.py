"""2FA 恢复码页面验收（Playwright，真实后端 + 嵌入 SPA）。

用法：python data/e2e/verify_recovery_ui.py
前置：后端运行、管理员 admin/Admin123456、2FA 当前为关闭状态。
流程：API 开启 2FA → UI 用 OTP 登录 → 生成恢复码并断言展示 → API 关闭 2FA 复原。
"""
from __future__ import annotations

import base64
import hashlib
import hmac
import json
import os
import struct
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright, TimeoutError as PWTimeout

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
API = f"{BASE}/api/v1"
SHOTS = Path(__file__).resolve().parent / "screenshots"
SHOTS.mkdir(parents=True, exist_ok=True)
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


def totp(secret: str) -> str:
    key = base64.b32decode(secret + "=" * ((8 - len(secret) % 8) % 8))
    digest = hmac.new(key, struct.pack(">Q", int(time.time()) // 30), hashlib.sha1).digest()
    off = digest[-1] & 0x0F
    return f"{(struct.unpack('>I', digest[off:off + 4])[0] & 0x7FFFFFFF) % 1_000_000:06d}"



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
    status, body = api("POST", "/auth/login", {"type": "password", "username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken")
    if status != 200 or not token:
        print("FATAL login failed", status, body)
        return 1
    mark_notices_read(token)
    _, st = api("GET", "/security/status", token=token)
    if (st.get("data") or {}).get("totpEnabled"):
        print("FATAL admin already has 2FA enabled; refusing to touch")
        return 1

    _, st = api("POST", "/security/2fa/setup", {"password": "Admin123456"}, token)
    secret = (st.get("data") or {}).get("secret") or ""
    check("2fa setup for admin", bool(secret))
    code = totp(secret)
    status, _ = api("POST", "/security/2fa/enable", {"code": code}, token)
    check("2fa enabled via API", status == 200)

    console_errors: list[str] = []
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            ctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN", accept_downloads=True)
            page = ctx.new_page()
            page.on("console", lambda m: console_errors.append(m.text) if m.type == "error" else None)

            page.goto(f"{BASE}/login", wait_until="domcontentloaded")
            page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
            page.fill('input[autocomplete="username"]', "admin")
            page.fill('input[type="password"]', "Admin123456")
            page.get_by_role("button", name="登录", exact=True).click()
            page.wait_for_selector('input[autocomplete="one-time-code"]', timeout=20000)
            page.fill('input[autocomplete="one-time-code"]', totp(secret))
            page.get_by_role("button", name="登录", exact=True).click()
            try:
                page.wait_for_url(lambda u: "/login" not in u, timeout=30000)
            except PWTimeout:
                pass
            check("login with TOTP via UI", "/login" not in page.url, page.url)
            page.wait_for_load_state("domcontentloaded")
            dismiss_announcement(page)

            page.goto(f"{BASE}/security", wait_until="domcontentloaded")
            dismiss_announcement(page)
            page.wait_for_selector("text=恢复码", timeout=20000)
            check("recovery card visible", page.get_by_text("尚未生成").count() > 0)
            page.fill("#recovery-totp", totp(secret))
            page.get_by_role("button", name="生成恢复码", exact=True).click()
            page.wait_for_selector("text=请立即保存这些恢复码", timeout=20000)
            codes = page.locator("ul.font-mono li").all_inner_texts()
            check("10 recovery codes rendered", len(codes) == 10, str(len(codes)))
            check("download button rendered", page.get_by_role("button", name="下载 TXT").count() == 1)
            page.screenshot(path=str(SHOTS / "security_recovery_codes.png"), full_page=True)
            # 首次不带 OTP 登录必然 401（TOTP_REQUIRED），这是流程的一部分，不算缺陷
            unexpected = [e for e in console_errors if "401 (Unauthorized)" not in e]
            check("no unexpected console errors during flow", not unexpected, "; ".join(unexpected[:2]))
            ctx.close()
            browser.close()
    finally:
        status, _ = api("POST", "/security/2fa/disable", {"code": totp(secret), "password": "Admin123456"}, token)
        check("2fa disabled after test", status == 200)
        _, st = api("GET", "/security/status", token=token)
        data = st.get("data") or {}
        check("2fa state restored", data.get("totpEnabled") is False and data.get("recoveryRemaining") == 0, json.dumps(data))

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
