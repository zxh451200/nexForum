"""语言切换与 RTL 布局验收（Playwright，真实后端 + 嵌入 SPA）。

用法：python data/e2e/verify_i18n.py
前置：后端运行在 E2E_BASE（默认 http://127.0.0.1:28080），已配置 ja-JP / ar-SA。
"""
from __future__ import annotations

import json
import os
import sys
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

BASE = os.environ.get("E2E_BASE", "http://127.0.0.1:28080").rstrip("/")
SHOTS = Path(__file__).resolve().parent / "screenshots"
SHOTS.mkdir(parents=True, exist_ok=True)
results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"[{'PASS' if ok else 'FAIL'}] {name} {detail}")


def languages() -> list[dict]:
    with urllib.request.urlopen(f"{BASE}/api/v1/i18n/languages", timeout=20) as resp:
        return json.loads(resp.read().decode()).get("data") or []


def main() -> int:
    langs = languages()
    codes = {l.get("code"): l for l in langs}
    check("i18n api lists four languages", {"zh-CN", "en-US", "ja-JP", "ar-SA"} <= set(codes), str(sorted(codes)))
    check("ar-SA is rtl", (codes.get("ar-SA") or {}).get("dir") == "rtl")

    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(viewport={"width": 1280, "height": 800}, locale="zh-CN")
        page = ctx.new_page()
        errors: list[str] = []
        page.on("console", lambda m: errors.append(m.text) if m.type == "error" else None)

        page.add_init_script("localStorage.setItem('nex-lang','ar-SA')")
        page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        ar = page.evaluate("() => ({dir: document.documentElement.dir, lang: document.documentElement.lang})")
        overflow = page.evaluate("() => ({s: document.documentElement.scrollWidth, c: document.documentElement.clientWidth})")
        ar_text = page.evaluate("() => document.body.innerText")
        check("ar-SA sets rtl direction", ar.get("dir") == "rtl", str(ar))
        check("ar-SA renders Arabic copy", any('؀' <= c <= 'ۿ' for c in ar_text), ar_text[:40])
        check("ar-SA has no horizontal overflow", overflow["s"] <= overflow["c"] + 2, str(overflow))
        page.screenshot(path=str(SHOTS / "20-rtl-login.png"), full_page=True)

        page.add_init_script("localStorage.setItem('nex-lang','ja-JP')")
        page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        ja = page.evaluate("() => ({dir: document.documentElement.dir, lang: document.documentElement.lang})")
        ja_text = page.evaluate("() => document.body.innerText")
        check("ja-JP is ltr and tagged ja", ja.get("dir") == "ltr" and str(ja.get("lang", "")).lower().startswith("ja"), str(ja))
        check("ja-JP renders Japanese copy", any('぀' <= c <= 'ヿ' for c in ja_text), ja_text[:40])
        page.screenshot(path=str(SHOTS / "21-ja-login.png"), full_page=True)

        check("no console errors during i18n flow", len(errors) == 0, "; ".join(errors[:3]))
        browser.close()

    failed = [r for r in results if not r[1]]
    print(f"\nSUMMARY: {len(results) - len(failed)}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
