"""互动功能真实后端冒烟：点赞/收藏/关注/投票/公开门户/SEO。

前置：后端运行在 E2E_API（默认 http://127.0.0.1:28080/api/v1），管理员 admin/Admin123456。
用法：python data/e2e/smoke_interactions.py
脚本自建并清理测试数据（分类、主题、回复、点赞、收藏、关注、投票）。
"""
from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

API = os.environ.get("E2E_API", "http://127.0.0.1:28080/api/v1").rstrip("/")
ROOT = API.rsplit("/api/v1", 1)[0]
STAMP = str(int(time.time()))
results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"[{'PASS' if ok else 'FAIL'}] {name} {detail}")


def call(method: str, path: str, body: dict | None = None, token: str | None = None) -> tuple[int, dict]:
    url = f"{API}{path}"
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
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


def get_text(path: str) -> tuple[int, str, str]:
    req = urllib.request.Request(f"{API}{path}")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            return resp.status, resp.read().decode(errors="replace"), resp.headers.get("Content-Type", "")
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read().decode(errors="replace"), exc.headers.get("Content-Type", "")


def main() -> int:
    status, body = call("POST", "/auth/login", {"username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken")
    check("login", status == 200 and bool(token), f"status={status}")
    if not token:
        return 1
    auth = {"Authorization": f"Bearer {token}"}

    cat_id = topic_id = reply_id = poll_id = option_id = ""
    try:
        # ---------- 基础数据 ----------
        status, body = call("POST", "/categories", {
            "name": f"E2E 公开分类 {STAMP}", "description": "e2e", "isPublic": True,
        }, token)
        cat_id = str((body.get("data") or {}).get("id") or "")
        check("create public category", status == 200 and cat_id != "", f"status={status} id={cat_id}")

        status, body = call("GET", "/public/category/tree")
        tree_ok = status == 200 and any(str(c.get("id")) == cat_id for c in body.get("data") or [])
        check("public category tree exposes category", tree_ok)

        status, body = call("POST", "/topics", {
            "title": f"E2E 互动主题 {STAMP}",
            "categoryId": cat_id,
            "content": "正文 <script>alert('xss')</script> 与多行\n第二行",
            "status": "published",
            "contentLang": "zh-CN",
        }, token)
        topic_id = str((body.get("data") or {}).get("id") or "")
        check("create published topic", status == 200 and topic_id != "", f"status={status} id={topic_id}")

        status, body = call("GET", f"/public/topics/{topic_id}")
        check("public topic detail", status == 200 and (body.get("data") or {}).get("title", "").startswith("E2E 互动主题"))

        # ---------- 回复 + 公开回复接口 ----------
        status, body = call("POST", "/replies", {
            "topicId": topic_id, "content": "E2E 回复内容", "status": "published", "contentLang": "zh-CN",
        }, token)
        reply_id = str((body.get("data") or {}).get("id") or "")
        check("create reply", status == 200 and reply_id != "", f"status={status}")
        status, body = call("GET", f"/public/topic/{topic_id}/replies")
        replies = (body.get("data") or {}).get("list") or []
        check("public replies endpoint", status == 200 and any(str(r.get("id")) == reply_id for r in replies))

        # ---------- 点赞 ----------
        status, body = call("PUT", "/reactions", {"targetType": "topic", "targetId": topic_id, "kind": "like"}, token)
        check("reaction add", status == 200 and (body.get("data") or {}).get("count") == 1, f"status={status}")
        status, body = call("PUT", "/reactions", {"targetType": "topic", "targetId": topic_id, "kind": "like"}, token)
        check("reaction idempotent", status == 200 and (body.get("data") or {}).get("count") == 1)
        status, body = call("GET", f"/reactions/summary?targetType=topic&targetId={topic_id}", token=token)
        check("reaction summary mine", status == 200 and (body.get("data") or {}).get("mine") is True)
        status, body = call("GET", f"/public/reactions/summary?targetType=topic&targetId={topic_id}")
        check("public reaction summary", status == 200 and (body.get("data") or {}).get("count") == 1)

        # ---------- 收藏 ----------
        status, body = call("PUT", "/bookmarks", {"targetType": "topic", "targetId": topic_id}, token)
        check("bookmark add", status == 200 and (body.get("data") or {}).get("bookmarked") is True)
        status, body = call("GET", f"/bookmarks/status?targetType=topic&targetId={topic_id}", token=token)
        check("bookmark status", status == 200 and (body.get("data") or {}).get("bookmarked") is True)
        status, body = call("GET", "/bookmarks/mine?page=1&pageSize=50", token=token)
        listed = (body.get("data") or {}).get("list") or []
        check("bookmark mine lists topic", status == 200 and any(str(i.get("targetId")) == topic_id for i in listed))

        # ---------- 关注 ----------
        status, body = call("PUT", "/follows", {"targetType": "topic", "targetId": topic_id}, token)
        check("follow topic", status == 200 and (body.get("data") or {}).get("following") is True)
        status, body = call("GET", "/follows/mine", token=token)
        follows = body.get("data") or []
        check("follow mine lists topic", status == 200 and any(str(i.get("targetId")) == topic_id for i in follows))
        status, body = call("GET", "/follows/feed?page=1&pageSize=10", token=token)
        check("follow feed responds", status == 200 and "list" in (body.get("data") or {}))

        # ---------- 投票 ----------
        status, body = call("POST", f"/topics/{topic_id}/poll", {
            "question": f"E2E 投票 {STAMP}", "multiple": False, "options": ["选项 A", "选项 B"],
        }, token)
        poll = body.get("data") or {}
        poll_id = str(poll.get("id") or "")
        opts = poll.get("options") or []
        option_id = str(opts[0].get("id")) if opts else ""
        check("poll create", status == 200 and poll_id != "" and len(opts) == 2, f"status={status}")
        status, body = call("POST", f"/polls/{poll_id}/vote", {"optionIds": [option_id]}, token)
        data = body.get("data") or {}
        check("poll vote", status == 200 and data.get("myOptionIds") == [option_id] and data.get("totalVoters") == 1)
        status, body = call("GET", f"/public/topics/{topic_id}/poll")
        pub = body.get("data") or {}
        check("public poll hides voter", status == 200 and pub.get("myOptionIds") == [] and pub.get("totalVoters") == 1)
        status, body = call("DELETE", f"/polls/{poll_id}/vote", token=token)
        check("poll unvote", status == 200 and (body.get("data") or {}).get("totalVoters") == 0)

        # ---------- 公开门户 / SEO ----------
        status, html, ctype = get_text(f"/public/portal/topic/{topic_id}")
        escaped = "&lt;script&gt;" in html and "<script>alert" not in html
        check("portal topic HTML renders + escapes XSS", status == 200 and "text/html" in ctype and escaped, f"status={status}")
        canonical_ok = f"/t/{topic_id}" in html and "hreflang" in html
        check("portal canonical + hreflang", canonical_ok)
        status, xml, ctype = get_text("/public/portal/sitemap.xml")
        check("sitemap contains topic", status == 200 and "application/xml" in ctype and f"/t/{topic_id}" in xml)
        status, robots, _ = get_text("/public/portal/robots.txt")
        check("robots.txt", status == 200 and "Sitemap:" in robots and "Disallow: /api/" in robots)
        status, html, _ = get_text("/public/portal/topics")
        check("portal list page", status == 200 and "E2E 互动主题" in html)
    finally:
        # ---------- 清理 ----------
        if poll_id:
            call("DELETE", f"/polls/{poll_id}/vote", token=token)
        if reply_id:
            call("DELETE", f"/replies/{reply_id}", token=token)
        if topic_id:
            call("DELETE", f"/reactions?targetType=topic&targetId={topic_id}&kind=like", token=token)
            call("DELETE", f"/bookmarks?targetType=topic&targetId={topic_id}", token=token)
            call("DELETE", f"/follows?targetType=topic&targetId={topic_id}", token=token)
            call("DELETE", f"/topics/{topic_id}", token=token)
        if cat_id:
            call("DELETE", f"/categories/{cat_id}", token=token)

    failed = [r for r in results if not r[1]]
    print(f"\nSUMMARY: {len(results) - len(failed)}/{len(results)} passed")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
