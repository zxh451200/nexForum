"""NexForum 页面级验收（Playwright，真实后端 + 嵌入 SPA）。

用法：
    python data/e2e/verify_pages.py

前置：
    - 后端运行（默认 http://127.0.0.1:28080，-tags embedweb 提供 SPA），可用 E2E_BASE 覆盖
    - 管理员 admin/Admin123456
脚本会通过 API 准备一条公开分类/主题/回复/投票/关注，并在结束后清理。
"""
from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.request
import uuid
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
        with urllib.request.urlopen(req, timeout=20) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode(errors="replace")
        try:
            return exc.code, json.loads(raw)
        except json.JSONDecodeError:
            return exc.code, {"raw": raw}


def upload_attachment(token: str, target: dict[str, str], filename: str, content: bytes, mime: str = "text/plain"):
    boundary = "----nexforum" + uuid.uuid4().hex
    parts: list[bytes] = []
    for key, value in target.items():
        parts.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"{key}\"\r\n\r\n{value}\r\n".encode())
    parts.append(
        f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{filename}\"\r\n"
        f"Content-Type: {mime}\r\n\r\n".encode() + content + b"\r\n"
    )
    parts.append(f"--{boundary}--\r\n".encode())
    body = b"".join(parts)
    req = urllib.request.Request(f"{API}/attachments", data=body, method="POST")
    req.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
    req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as exc:
        return exc.code, {"raw": exc.read().decode(errors="replace")}


def dismiss_announcement(page) -> None:
    try:
        page.keyboard.press("Escape")
        page.wait_for_timeout(300)
        close = page.get_by_role("button", name="Close")
        if close.count() > 0 and close.first.is_visible():
            close.first.click()
            page.wait_for_timeout(300)
    except Exception:
        pass


def prepare_data() -> dict:
    _, body = api("POST", "/auth/login", {"username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken") or ""
    data = {"token": token, "adminId": "", "categoryId": "", "topicId": "", "replyId": "", "pollId": "", "attachmentId": ""}
    if not token:
        return data
    _, me = api("GET", "/auth/me", token=token)
    data["adminId"] = str((me.get("data") or {}).get("id") or "")
    status, body = api("POST", "/categories", {"name": f"E2E 公开分类 {STAMP}", "isPublic": True}, token)
    data["categoryId"] = str((body.get("data") or {}).get("id") or "")
    status, body = api("POST", "/topics", {
        "title": f"E2E 互动主题 {STAMP}",
        "categoryId": data["categoryId"],
        "content": "这是浏览器验收的正文内容。\n第二段用于检查多行渲染。",
        "status": "published",
        "contentLang": "zh-CN",
    }, token)
    data["topicId"] = str((body.get("data") or {}).get("id") or "")
    if data["topicId"]:
        _, body = api("POST", "/replies", {
            "topicId": data["topicId"], "content": "E2E 浏览器验收回复", "status": "published", "contentLang": "zh-CN",
        }, token)
        data["replyId"] = str((body.get("data") or {}).get("id") or "")
        _, body = api("POST", f"/topics/{data['topicId']}/poll", {
            "question": f"E2E 投票 {STAMP}", "multiple": False, "options": ["选项甲", "选项乙"],
        }, token)
        data["pollId"] = str((body.get("data") or {}).get("id") or "")
        api("PUT", "/follows", {"targetType": "topic", "targetId": data["topicId"]}, token)
        # 更新主题生成一条编辑历史（快照为更新前正文）
        api("PUT", f"/topics/{data['topicId']}", {
            "title": f"E2E 互动主题 {STAMP}",
            "categoryId": data["categoryId"],
            "content": "更新后的正文内容",
            "status": "published",
            "contentLang": "zh-CN",
        }, token)
        # 上传主题附件，供页面展示与下载
        status, body = upload_attachment(token, {"topicId": data["topicId"]}, "测试文档.txt", "附件正文".encode())
        data["attachmentId"] = str((body.get("data") or {}).get("id") or "")
    return data


def cleanup(data: dict) -> None:
    token = data.get("token")
    if not token:
        return
    topic_id = data.get("topicId")
    if topic_id:
        _, body = api("GET", f"/topics/{topic_id}/attachments", token=token)
        for att in body.get("data") or []:
            api("DELETE", f"/attachments/{att.get('id')}", token=token)
        api("DELETE", f"/reactions?targetType=topic&targetId={topic_id}&kind=like", token=token)
        api("DELETE", f"/bookmarks?targetType=topic&targetId={topic_id}", token=token)
        api("DELETE", f"/follows?targetType=topic&targetId={topic_id}", token=token)
        if data.get("replyId"):
            api("DELETE", f"/replies/{data['replyId']}", token=token)
        api("DELETE", f"/topics/{topic_id}", token=token)
    if data.get("categoryId"):
        api("DELETE", f"/categories/{data['categoryId']}", token=token)


def main() -> int:
    data = prepare_data()
    check("seed category/topic for browser flow", bool(data.get("topicId")), data.get("topicId", ""))
    title = f"E2E 互动主题 {STAMP}"
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            ctx = browser.new_context(
                viewport={"width": 1280, "height": 800}, locale="zh-CN", accept_downloads=True
            )
            page = ctx.new_page()
            console_errors: list[str] = []
            page.on("console", lambda m: console_errors.append(m.text) if m.type == "error" else None)

            # ---------- Login ----------
            page.goto(f"{BASE}/login", wait_until="domcontentloaded")
            page.wait_for_selector('input[autocomplete="username"]', timeout=20000)
            page.fill('input[autocomplete="username"]', "admin")
            page.fill('input[type="password"]', "Admin123456")
            page.get_by_role("button", name="登录", exact=True).click()
            try:
                page.wait_for_url(lambda u: "/login" not in u, timeout=30000)
            except PWTimeout:
                pass
            logged_in = "/login" not in page.url
            check("login redirects away from /login", logged_in, page.url)
            page.wait_for_load_state("domcontentloaded")
            dismiss_announcement(page)
            page.wait_for_selector('a[href="/forum"]', timeout=20000)
            page.wait_for_timeout(800)
            menu_want = ("/forum", "/bookmarks", "/follows", "/leaderboard", "/subscriptions", "/security", "/blocks", "/appeals", "/moderation", "/user-admin", "/my-notifications", "/review-queue")
            menu_missing = [h for h in menu_want if page.locator(f'a[href="{h}"]').count() == 0]
            menu_ok = not menu_missing
            check("seeded menus appear in sidebar", menu_ok, ",".join(menu_missing))
            page.screenshot(path=str(SHOTS / "01-dashboard.png"), full_page=True)

            # ---------- Preferences ----------
            page.goto(f"{BASE}/preferences", wait_until="domcontentloaded")
            page.wait_for_selector("h1", timeout=20000)
            dismiss_announcement(page)
            prefs_ok = page.locator("text=界面语言").count() > 0 and page.locator('[role="switch"]').count() >= 5
            check("preferences renders fields and switches", prefs_ok)
            page.screenshot(path=str(SHOTS / "02-preferences.png"), full_page=True)

            # ---------- DM ----------
            page.goto(f"{BASE}/dm", wait_until="domcontentloaded")
            page.wait_for_selector("h1", timeout=20000)
            dismiss_announcement(page)
            check("dm page renders", page.locator("h1").count() > 0)
            page.screenshot(path=str(SHOTS / "03-dm.png"), full_page=True)

            # ---------- Orgs ----------
            page.goto(f"{BASE}/orgs", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("组织")', timeout=20000)
            dismiss_announcement(page)
            org_name = f"E2E 验收组织 {STAMP}"
            page.get_by_role("button", name="新建组织").click()
            page.wait_for_selector("#orgName", timeout=10000)
            page.fill("#orgName", org_name)
            page.get_by_role("button", name="保存", exact=True).click()
            page.wait_for_timeout(1500)
            try:
                page.wait_for_selector('[role="dialog"]', state="detached", timeout=5000)
            except PWTimeout:
                page.keyboard.press("Escape")
                page.wait_for_timeout(300)
            created = page.locator(f"text={org_name}").count() > 0
            check("orgs creates organization via UI", created)
            if created:
                page.locator("button", has_text=org_name).first.click()
                page.wait_for_timeout(800)
                check("orgs members panel visible for owner", page.locator("text=添加成员").count() > 0)

            # ---------- Analytics ----------
            page.goto(f"{BASE}/analytics", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("运营分析")', timeout=20000)
            dismiss_announcement(page)
            analytics_ok = page.locator("text=用户").count() > 0 and page.locator("text=近 14 天趋势").count() > 0
            check("analytics renders stats and trends", analytics_ok)

            # ---------- Assistant ----------
            page.goto(f"{BASE}/assistant", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("AI 助手")', timeout=20000)
            dismiss_announcement(page)
            page.wait_for_function(
                "() => document.body.innerText.includes('已启用') || document.body.innerText.includes('AI 功能未启用')",
                timeout=20000,
            )
            body_text = page.locator("body").inner_text()
            disabled_banner = "AI 功能未启用" in body_text
            enabled_hint = "已启用" in body_text and not disabled_banner
            check("assistant renders and reflects AI state", disabled_banner or enabled_hint, "disabled" if disabled_banner else "enabled")

            # ---------- Account ----------
            page.goto(f"{BASE}/account", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("我的数据")', timeout=20000)
            dismiss_announcement(page)
            try:
                with page.expect_download(timeout=20000) as dl_info:
                    page.get_by_role("button", name="下载 JSON").click()
                exported = json.loads(Path(dl_info.value.path()).read_text(encoding="utf-8"))
                check("account exports JSON data", "exportedAt" in exported and "replies" in exported)
            except Exception as exc:  # noqa: BLE001
                check("account exports JSON data", False, str(exc)[:160])
            delete_gate = page.get_by_role("button", name="确认注销").is_disabled()
            page.fill("#confirmDelete", "DELETE")
            delete_armed = page.get_by_role("button", name="确认注销").is_enabled()
            page.fill("#confirmDelete", "")
            check("account delete requires DELETE confirmation", delete_gate and delete_armed)

            # ---------- Blocks / Moderation ----------
            page.goto(f"{BASE}/blocks", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("屏蔽管理")', timeout=20000)
            dismiss_announcement(page)
            check("blocks page renders", True)
            page.screenshot(path=str(SHOTS / "16-blocks.png"), full_page=True)
            page.goto(f"{BASE}/moderation", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("主题合并")', timeout=20000)
            dismiss_announcement(page)
            merge_form = page.locator("text=合并设置").count() > 0
            check("moderation merge page renders", merge_form)
            page.screenshot(path=str(SHOTS / "17-moderation.png"), full_page=True)
            page.goto(f"{BASE}/user-admin", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("用户处罚管理")', timeout=20000)
            dismiss_announcement(page)
            check("user admin page renders", True)
            page.screenshot(path=str(SHOTS / "23-user-admin.png"), full_page=True)
            page.goto(f"{BASE}/leaderboard", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("社区排行榜")', timeout=20000)
            dismiss_announcement(page)
            check("leaderboard page renders", page.locator("text=徽章").count() > 0)
            page.screenshot(path=str(SHOTS / "24-leaderboard.png"), full_page=True)
            page.goto(f"{BASE}/security", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("安全设置")', timeout=20000)
            dismiss_announcement(page)
            check("security page renders 2FA/email", page.locator("text=动态验证码").count() > 0)
            page.screenshot(path=str(SHOTS / "25-security.png"), full_page=True)
            page.goto(f"{BASE}/appeals", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("举报申诉")', timeout=20000)
            dismiss_announcement(page)
            check("appeals page renders", page.locator("text=我的申诉").count() > 0)
            page.screenshot(path=str(SHOTS / "19-appeals.png"), full_page=True)

            # ---------- Webhooks ----------
            page.goto(f"{BASE}/webhooks", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("Webhook")', timeout=20000)
            dismiss_announcement(page)
            hook_name = f"E2E 钩子 {int(time.time())}"
            page.get_by_role("button", name="新建 Webhook").click()
            page.wait_for_selector("#hookName", timeout=10000)
            page.fill("#hookName", hook_name)
            page.fill("#hookUrl", "https://example.com/hook")
            page.fill("#hookSecret", "0123456789abcdef0123")
            page.get_by_role("button", name="保存", exact=True).click()
            page.wait_for_timeout(1500)
            hook_created = page.locator("text=" + hook_name).count() > 0
            check("webhooks creates endpoint via UI", hook_created)
            if hook_created:
                card = page.locator("div.rounded-md", has_text=hook_name).first
                card.get_by_role("button", name="投递记录").click()
                page.wait_for_selector("text=暂无投递记录", timeout=10000)
                check("webhooks shows delivery records dialog", True)
                page.keyboard.press("Escape")
                page.wait_for_timeout(400)
                card.get_by_role("button", name="删除").click()
                page.get_by_role("button", name="确定").click()
                page.wait_for_timeout(1200)
                check("webhooks deletes endpoint via UI", page.locator("text=" + hook_name).count() == 0)

            # ---------- Forum list ----------
            page.goto(f"{BASE}/forum", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("论坛")', timeout=20000)
            dismiss_announcement(page)
            page.wait_for_selector(f"text={title}", timeout=20000)
            check("forum lists seeded public topic", True)
            page.screenshot(path=str(SHOTS / "11-forum.png"), full_page=True)

            # ---------- Topic detail: like / bookmark / poll ----------
            page.get_by_text(title, exact=True).first.click()
            page.wait_for_selector('button:has-text("点赞")', timeout=20000)
            dismiss_announcement(page)
            page.locator('button:has-text("点赞")').first.click()
            page.wait_for_selector('button:has-text("已点赞")', timeout=10000)
            check("topic like via UI", True)
            page.locator('button:has-text("收藏")').first.click()
            page.wait_for_selector('button:has-text("已收藏")', timeout=10000)
            check("topic bookmark via UI", True)
            page.wait_for_selector("text=E2E 浏览器验收回复", timeout=20000)
            check("topic detail shows seeded reply", True)
            page.locator('button:has-text("设为最佳答案")').first.click()
            page.wait_for_selector("text=最佳答案", timeout=10000)
            check("accept best answer via UI", True)
            option = page.get_by_text("选项甲", exact=True).first
            option.click()
            page.get_by_role("button", name="投票", exact=True).click()
            page.wait_for_selector("text=1 人参与", timeout=10000)
            check("poll vote via UI", True)
            page.locator('button:has-text("订阅主题")').first.click()
            page.wait_for_selector('button:has-text("已订阅")', timeout=10000)
            check("topic subscription via UI", True)
            page.wait_for_selector("text=测试文档.txt", timeout=20000)
            check("topic attachment visible", True)
            page.get_by_role("button", name="编辑历史", exact=True).click()
            page.wait_for_selector("text=这是浏览器验收的正文内容", timeout=10000)
            check("revision history dialog shows previous version", True)
            page.keyboard.press("Escape")
            page.wait_for_timeout(400)

            # 回复附件上传（真实 multipart）
            tmp_file = Path(__file__).resolve().parent / "ui_reply.txt"
            tmp_file.write_text("UI 回复附件", encoding="utf-8")
            page.get_by_label("添加附件").last.set_input_files(str(tmp_file))
            page.get_by_placeholder("写下你的回复…").fill("带附件的回复")
            page.get_by_role("button", name="发表回复").click()
            page.wait_for_timeout(2000)
            page.reload(wait_until="domcontentloaded")
            page.wait_for_selector("text=ui_reply.txt", timeout=20000)
            check("reply attachment upload via UI", True)
            page.screenshot(path=str(SHOTS / "12-topic-detail.png"), full_page=True)
            page.goto(f"{BASE}/subscriptions", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("我的订阅")', timeout=20000)
            dismiss_announcement(page)
            page.wait_for_selector(f"text={title}", timeout=20000)
            check("subscriptions page lists subscribed topic", True)
            page.screenshot(path=str(SHOTS / "18-subscriptions.png"), full_page=True)

            # ---------- Bookmarks ----------
            page.goto(f"{BASE}/bookmarks", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("我的收藏")', timeout=20000)
            dismiss_announcement(page)
            page.wait_for_selector(f"text={title}", timeout=20000)
            check("bookmarks page lists bookmarked topic", True)
            page.screenshot(path=str(SHOTS / "13-bookmarks.png"), full_page=True)
            if data.get("adminId"):
                page.goto(f"{BASE}/u/{data['adminId']}", wait_until="domcontentloaded")
                page.wait_for_selector("h1", timeout=20000)
                dismiss_announcement(page)
                page.wait_for_selector("text=首次发帖", timeout=20000)
                check("public profile page renders badges", True)
                page.screenshot(path=str(SHOTS / "22-public-profile.png"), full_page=True)

            # ---------- Follows ----------
            page.goto(f"{BASE}/follows", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("关注")', timeout=20000)
            dismiss_announcement(page)
            page.wait_for_selector(f"text={title}", timeout=20000)
            check("follows page lists followed topic", True)
            page.screenshot(path=str(SHOTS / "14-follows.png"), full_page=True)

            # ---------- Draft autosave ----------
            page.goto(f"{BASE}/forum", wait_until="domcontentloaded")
            page.wait_for_selector('h1:has-text("论坛")', timeout=20000)
            dismiss_announcement(page)
            page.get_by_role("button", name="发起主题").click()
            page.get_by_placeholder("用一句话概括主题").fill("草稿自动保存测试")
            page.wait_for_timeout(900)
            page.keyboard.press("Escape")
            page.wait_for_timeout(400)
            page.get_by_role("button", name="发起主题").click()
            restored = page.get_by_placeholder("用一句话概括主题").input_value()
            check("topic draft autosave restores", restored == "草稿自动保存测试", restored)
            page.evaluate("() => localStorage.removeItem('nexforum.forum.topicDraft')")
            page.keyboard.press("Escape")
            page.wait_for_timeout(300)

            # ---------- RTL layout smoke ----------
            page.goto(f"{BASE}/forum", wait_until="domcontentloaded")
            page.wait_for_selector(f"text={title}", timeout=20000)
            dismiss_announcement(page)
            overflow = page.evaluate(
                """() => {
                    document.documentElement.dir = 'rtl';
                    const de = document.documentElement;
                    return { scroll: de.scrollWidth, client: de.clientWidth };
                }"""
            )
            page.wait_for_timeout(500)
            check("rtl layout has no horizontal overflow", overflow["scroll"] <= overflow["client"] + 2, str(overflow))
            page.screenshot(path=str(SHOTS / "15-rtl-forum.png"), full_page=True)
            page.evaluate("() => { document.documentElement.dir = 'ltr' }")

            check("no console errors during flow", len(console_errors) == 0, "; ".join(console_errors[:3]))
            browser.close()
    finally:
        cleanup(data)

    failed = [r for r in results if not r[1]]
    print(f"\nSUMMARY: {len(results) - len(failed)}/{len(results)} passed, screenshots -> {SHOTS}")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
