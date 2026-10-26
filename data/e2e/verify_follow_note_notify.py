"""关注分类 / 收藏备注 / 处置结果通知 验收。"""
from __future__ import annotations

import json
import os
import re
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
        with urllib.request.urlopen(req, timeout=30) as resp:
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

    cname = f"E2E 关注分类 {STAMP}"
    _, cat = api("POST", "/categories", {"name": cname, "isPublic": True}, token)
    cid = str((cat.get("data") or {}).get("id") or "")
    _, tp = api("POST", "/topics", {
        "title": f"E2E 关注分类主题 {STAMP}", "categoryId": cid,
        "content": "关注分类后的动态应包含本主题。", "status": "published", "contentLang": "zh-CN",
    }, token)
    tid = str((tp.get("data") or {}).get("id") or "")
    _, tp2 = api("POST", "/topics", {
        "title": f"E2E 处置通知主题 {STAMP}", "categoryId": cid,
        "content": "用于验证处置结果通知。", "status": "published", "contentLang": "zh-CN",
    }, token)
    tid2 = str((tp2.get("data") or {}).get("id") or "")
    check("seed category/topic", bool(cid and tid and tid2), f"{cid}/{tid}")

    status, _ = api("PUT", "/follows", {"targetType": "category", "targetId": cid}, token)
    _, mine = api("GET", "/follows/mine?targetType=category", token=token)
    items = mine.get("data") or []
    hit = next((x for x in items if x.get("targetType") == "category" and x.get("targetId") == cid), None)
    check("follow category recorded", status == 200 and hit and hit.get("title") == cname, json.dumps(hit, ensure_ascii=False))

    _, feed = api("GET", "/follows/feed?page=1&pageSize=20", token=token)
    feed_ids = [x.get("id") for x in (feed.get("data") or {}).get("list") or []]
    check("feed includes followed category topic", tid in feed_ids, str(len(feed_ids)))

    note = f"我的备注 {STAMP}"
    status, _ = api("PUT", "/bookmarks", {"targetType": "topic", "targetId": tid}, token)
    status2, _ = api("PUT", "/bookmarks/note", {"targetType": "topic", "targetId": tid, "note": note}, token)
    _, bms = api("GET", "/bookmarks/mine?page=1&pageSize=10", token=token)
    row = next((x for x in (bms.get("data") or {}).get("list") or [] if x.get("targetId") == tid), None)
    check("bookmark note saved", status == 200 and status2 == 200 and row and row.get("note") == note, json.dumps(row, ensure_ascii=False))
    status_same, _ = api("PUT", "/bookmarks/note", {"targetType": "topic", "targetId": tid, "note": note}, token)
    check("unchanged note save succeeds", status_same == 200, str(status_same))
    status3, _ = api("PUT", "/bookmarks/note", {"targetType": "topic", "targetId": tid, "note": "x" * 501}, token)
    check("note length guarded", status3 == 400, str(status3))

    # 处置结果通知举报人
    uname = f"decide-e2e-{STAMP}"
    _, created = api("POST", "/users", {"username": uname, "nickname": "Decide E2E", "status": "1"}, token)
    uid = (created.get("data") or {}).get("id")
    rid = ""
    utok = ""
    if uid:
        api("POST", f"/users/{uid}/reset-password", {"password": "DecideE2E123"}, token)
        _, lb = api("POST", "/auth/login", {"type": "password", "username": uname, "password": "DecideE2E123"})
        utok = (lb.get("data") or {}).get("accessToken")
        if utok:
            _, upop = api("GET", "/notices/popup", token=utok)
            for n in upop.get("data") or []:
                if n.get("id"):
                    api("POST", f"/notices/{n['id']}/read", token=utok)
        _, rep = api("POST", "/report", {"targetType": "topic", "targetId": tid2, "reasonCode": "spam", "reasonText": "E2E 处置通知"}, utok)
        rid = str((rep.get("data") or {}).get("id") or "")
    status, _ = api("POST", f"/reports/{rid}/decide", {"decision": "resolve", "action": "hide", "resolution": "E2E"}, token)
    # 第二条通知：对仍公开的 tid 再举报一次并驳回
    rid2 = ""
    if utok:
        _, rep2 = api("POST", "/report", {"targetType": "topic", "targetId": tid, "reasonCode": "other", "reasonText": "E2E 第二条通知"}, utok)
        rid2 = str((rep2.get("data") or {}).get("id") or "")
        api("POST", f"/reports/{rid2}/decide", {"decision": "reject", "action": "none", "resolution": "E2E"}, token)
    time.sleep(0.5)
    _, notifs = api("GET", "/notification/mine?page=1&pageSize=20", None, utok)
    nrows = (notifs.get("data") or {}).get("list") or []
    hitn = next((x for x in nrows if x.get("type") == "moderation.decision"), None)
    check("reporter notified with decision", status == 200 and hitn is not None, json.dumps(hitn, ensure_ascii=False)[:120])

    # UI：收藏备注展示与编辑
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
        page.goto(f"{BASE}/bookmarks", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_selector(f"text={note}", timeout=20000)
        check("bookmark note rendered", True)
        page.get_by_role("button", name="编辑备注").first.click()
        page.wait_for_selector('input[aria-label="备注"]', timeout=10000)
        page.fill('input[aria-label="备注"]', note + " 已更新")
        page.get_by_role("button", name="保存备注").click()
        page.wait_for_selector(f"text={note} 已更新", timeout=15000)
        check("bookmark note edited via UI", True)
        page.screenshot(path=str(SHOTS / "bookmark_note.png"), full_page=True)
        page.goto(f"{BASE}/follows", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_selector(f"text={cname}", timeout=20000)
        check("follows page shows category", page.get_by_text("分类", exact=True).count() > 0)
        page.screenshot(path=str(SHOTS / "follow_category.png"), full_page=True)

        # 桌面分类树星标可见
        page.goto(f"{BASE}/forum", wait_until="domcontentloaded")
        dismiss(page)
        page.wait_for_selector("text=分类", timeout=20000)
        page.wait_for_selector("aside [role='group']", timeout=20000)
        page.wait_for_timeout(1000)
        star = page.get_by_role("button", name=re.compile("关注分类"))
        check("desktop category star rendered", star.count() > 0, str(star.count()))

        # 举报人自己的通知页（本地化 + 标记已读）
        uctx = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
        upage = uctx.new_page()
        upage.goto(f"{BASE}/login", wait_until="domcontentloaded")
        upage.wait_for_selector('input[autocomplete="username"]', timeout=20000)
        upage.fill('input[autocomplete="username"]', uname)
        upage.fill('input[type="password"]', "DecideE2E123")
        upage.locator('button[type="submit"]').first.click()
        upage.wait_for_url(lambda u: "/login" not in u, timeout=30000)
        upage.goto(f"{BASE}/my-notifications", wait_until="domcontentloaded")
        for _ in range(2):
            upage.keyboard.press("Escape")
            upage.wait_for_timeout(350)
            if upage.locator("button", has_text="Close").count() > 0:
                upage.locator("button", has_text="Close").first.click()
                upage.wait_for_timeout(250)
        upage.wait_for_selector("text=举报处理结果", timeout=20000)
        check("reporter sees localized decision", upage.get_by_text("内容已隐藏").count() > 0)
        upage.wait_for_selector("button:has-text('标为已读')", timeout=15000)
        for _ in range(2):
            upage.keyboard.press("Escape")
            upage.wait_for_timeout(300)
            if upage.locator("button", has_text="Close").count() > 0:
                upage.locator("button", has_text="Close").first.click()
                upage.wait_for_timeout(250)
        upage.locator("button", has_text="标为已读").first.click()
        upage.wait_for_selector("button:has-text('已读')", timeout=15000)
        check("reporter can mark read", True)
        print("DBG_BUTTONS", [b.strip() for b in upage.locator("button").all_inner_texts()][:20])
        upage.get_by_role("button", name="全部已读").click()
        upage.wait_for_timeout(900)
        _, unread = api("GET", "/notification/unread-count", None, utok)
        check("read all clears unread", (unread.get("data") or {}).get("count") == 0, json.dumps(unread.get("data")))
        upage.screenshot(path=str(SHOTS / "my_notifications.png"), full_page=True)
        uctx.close()

        # 游客不显示关注/订阅按钮
        guest = browser.new_context(viewport={"width": 1280, "height": 900}, locale="zh-CN")
        gpage = guest.new_page()
        gpage.goto(f"{BASE}/forum", wait_until="domcontentloaded")
        gpage.wait_for_timeout(1500)
        check("guest redirected to login (no follow star shown)", "/login" in gpage.url)
        guest.close()

        ctx.close()
        browser.close()

    # 清理
    api("DELETE", "/follows?targetType=category&targetId=" + cid, token=token)
    if rid:
        api("DELETE", f"/reports/{rid}", token=token)
    if rid2:
        api("DELETE", f"/reports/{rid2}", token=token)
    if uid:
        api("DELETE", f"/users/{uid}", token=token)
    api("DELETE", f"/topics/{tid}", token=token)
    if tid2:
        api("DELETE", f"/topics/{tid2}", token=token)
    if cid:
        api("DELETE", f"/categories/{cid}", token=token)

    ok = sum(1 for _, passed, _ in results if passed)
    print(f"\nSUMMARY: {ok}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if ok == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
