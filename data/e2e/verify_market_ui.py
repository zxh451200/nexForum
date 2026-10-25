"""插件市场页面验收（Playwright + 本地目录服务）。

用法：
    python data/e2e/verify_market_ui.py
前置：
    - 后端以 NEXFORUM_PLUGIN_MARKET_URL=http://127.0.0.1:8791/catalog.json、
      NEXFORUM_PLUGIN_MARKET_INSECURE=1 启动
    - 本地目录服务（/tmp/nexmarket）在 8791 端口提供 catalog.json 与插件包
流程：目录/校验下载/坏包拒绝/非超管 403 → UI 打开 /plugin-market 下载并查看命令 → 清理。
"""
from __future__ import annotations

import hashlib
import json
import os
import time
import urllib.error
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright, TimeoutError as PWTimeout

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
API = f"{BASE}/api/v1"
ROOT = Path(__file__).resolve().parents[2]
INBOX = ROOT / "data" / "plugin-inbox"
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
    _, body = api("GET", "/notices/popup", token=token)
    for n in body.get("data") or []:
        if n.get("id"):
            api("POST", f"/notices/{n['id']}/read", token=token)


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
    status, cat = api("GET", "/plugin-market/catalog", token=token)
    data = cat.get("data") or {}
    check("catalog loaded", status == 200 and data.get("configured") is True, data.get("sourceHost", ""))
    names = {p["id"]: p for p in data.get("plugins") or []}
    check("catalog has demo plugin", "hello-market" in names, ",".join(names))
    check("latest version picked", (names.get("hello-market") or {}).get("latestVersion") == "1.1.0")

    status, res = api("POST", "/plugin-market/download", {"id": "hello-market", "version": "1.1.0"}, token)
    got = res.get("data") or {}
    path = ROOT / got.get("path", "")
    check("download returns sha256", status == 200 and len(got.get("sha256", "")) == 64, got.get("path", ""))
    check("package written to inbox", path.is_file(), str(path))
    if path.is_file():
        check("file sha256 matches", hashlib.sha256(path.read_bytes()).hexdigest() == got.get("sha256"))
    check("install command returned", "go run ./cmd/nexadmin plugin install" in got.get("installCommand", ""))

    status, res = api("POST", "/plugin-market/download", {"id": "bad-market", "version": "1.0.0"}, token)
    check("checksum mismatch rejected", status == 400, str(status))
    check("bad package not written", not (INBOX / "bad-market-1.0.0.zip").exists())

    # 非超管必须 403
    status, created = api("POST", "/users", {
        "username": f"market-e2e-{STAMP}", "nickname": "Market E2E", "status": "1",
    }, token)
    uid = (created.get("data") or {}).get("id")
    check("created non-super user", bool(uid), str(uid))
    if uid:
        api("POST", f"/users/{uid}/reset-password", {"password": "Market123456"}, token)
        status, lb = api("POST", "/auth/login", {"type": "password", "username": f"market-e2e-{STAMP}", "password": "Market123456"})
        low = (lb.get("data") or {}).get("accessToken")
        status, _ = api("GET", "/plugin-market/catalog", token=low)
        check("non-super gets 403", status == 403, str(status))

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
            check("login for market", "/login" not in page.url, page.url)

            page.goto(f"{BASE}/plugin-market", wait_until="domcontentloaded")
            page.wait_for_selector("text=Hello Market", timeout=20000)
            page.wait_for_timeout(800)
            check("market card rendered", page.get_by_text("hello-market", exact=True).count() > 0)
            card = page.locator("div").filter(
                has=page.locator("button", has_text="下载并校验")
            ).filter(has_text="Hello Market").last
            card.locator("button", has_text="下载并校验").click()
            page.wait_for_selector("text=安装说明", timeout=20000)
            dialog = page.locator("[role=dialog]").last
            text = dialog.inner_text()
            check("install dialog shows command", "go run ./cmd/nexadmin plugin install" in text, text[:80])
            check("dialog explains rebuild", "重新编译" in text)
            page.screenshot(path=str(SHOTS / "plugin_market.png"), full_page=True)
            page.locator("button", has_text="复制命令").first.click()
            page.wait_for_timeout(300)
            unexpected = [e for e in console_errors if "401 (Unauthorized)" not in e]
            check("no unexpected console errors", not unexpected, "; ".join(unexpected[:2]))
            ctx.close()
            browser.close()
    finally:
        for name in ("hello-market-1.1.0.zip", "bad-market-1.0.0.zip"):
            try:
                (INBOX / name).unlink()
            except FileNotFoundError:
                pass
        if uid:
            api("DELETE", f"/users/{uid}", token=token)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
