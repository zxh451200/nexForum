"""附件与编辑历史真实后端冒烟。

前置：后端运行在 E2E_API（默认 http://127.0.0.1:28080/api/v1），管理员 admin/Admin123456。
用法：python data/e2e/smoke_attachments.py
"""
from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.request
import uuid

API = os.environ.get("E2E_API", "http://127.0.0.1:28080/api/v1").rstrip("/")
STAMP = str(int(time.time()))
results: list[tuple[str, bool, str]] = []


def check(name: str, ok: bool, detail: str = "") -> None:
    results.append((name, ok, detail))
    print(f"[{'PASS' if ok else 'FAIL'}] {name} {detail}")


def call(method: str, path: str, body: dict | None = None, token: str | None = None) -> tuple[int, dict, bytes]:
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(f"{API}{path}", data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            raw = resp.read()
            try:
                return resp.status, json.loads(raw.decode()), raw
            except json.JSONDecodeError:
                return resp.status, {}, raw
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        try:
            return exc.code, json.loads(raw.decode(errors="replace")), raw
        except json.JSONDecodeError:
            return exc.code, {}, raw


def multipart_upload(path: str, token: str, fields: dict[str, str], filename: str, content: bytes, mime: str):
    boundary = "----nexforum" + uuid.uuid4().hex
    lines: list[bytes] = []
    for key, value in fields.items():
        lines.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"{key}\"\r\n\r\n{value}\r\n".encode())
    lines.append(
        f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{filename}\"\r\n"
        f"Content-Type: {mime}\r\n\r\n".encode() + content + b"\r\n"
    )
    lines.append(f"--{boundary}--\r\n".encode())
    data = b"".join(lines)
    req = urllib.request.Request(f"{API}{path}", data=data, method="POST")
    req.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
    req.add_header("Authorization", f"Bearer {token}")
    req.add_header("Content-Length", str(len(data)))
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, json.loads(resp.read().decode()), {}
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        try:
            return exc.code, json.loads(raw.decode(errors="replace")), exc.headers
        except json.JSONDecodeError:
            return exc.code, {}, exc.headers


def download(path: str, token: str | None = None) -> tuple[int, bytes, dict]:
    req = urllib.request.Request(f"{API}{path}")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, resp.read(), dict(resp.headers)
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read(), dict(exc.headers)


def main() -> int:
    status, body, _ = call("POST", "/auth/login", {"username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken") or ""
    check("login", status == 200 and bool(token))
    if not token:
        return 1

    ids = {"cat": "", "topic": "", "reply": "", "att": "", "pcat": "", "ptopic": "", "patt": ""}
    try:
        # ---------- 公开分类/主题/回复 ----------
        _, body, _ = call("POST", "/categories", {"name": f"E2E 公开分类 {STAMP}", "isPublic": True}, token)
        ids["cat"] = str((body.get("data") or {}).get("id") or "")
        _, body, _ = call("POST", "/topics", {
            "title": f"E2E 互动主题 {STAMP}", "categoryId": ids["cat"],
            "content": "原始正文内容", "status": "published", "contentLang": "zh-CN",
        }, token)
        ids["topic"] = str((body.get("data") or {}).get("id") or "")
        _, body, _ = call("POST", "/replies", {
            "topicId": ids["topic"], "content": "原始回复内容", "status": "published", "contentLang": "zh-CN",
        }, token)
        ids["reply"] = str((body.get("data") or {}).get("id") or "")
        check("seed public topic/reply", bool(ids["topic"] and ids["reply"]))

        # ---------- 附件上传/列表/下载 ----------
        status, body, _ = multipart_upload("/attachments", token, {"topicId": ids["topic"]},
                                           "测试文档.txt", "附件正文 hello".encode(), "text/plain")
        att = body.get("data") or {}
        ids["att"] = str(att.get("id") or "")
        check("upload topic attachment", status == 200 and ids["att"] != "", f"status={status}")
        status, body, _ = call("GET", f"/public/topics/{ids['topic']}/attachments")
        listed = body.get("data") or []
        check("public attachment list", status == 200 and any(str(a.get("id")) == ids["att"] for a in listed))
        status, raw, headers = download(f"/public/attachments/{ids['att']}")
        disposition = headers.get("Content-Disposition", "")
        check("anonymous download public attachment", status == 200 and raw == "附件正文 hello".encode()
              and "attachment" in disposition, f"status={status} disp={disposition[:60]}")
        status, body, _ = multipart_upload("/attachments", token, {"replyId": ids["reply"]},
                                           "reply.txt", b"reply file", "text/plain")
        rid = str((body.get("data") or {}).get("id") or "")
        status, body, _ = call("GET", f"/topics/{ids['topic']}/attachments", token=token)
        all_atts = body.get("data") or []
        check("topic attachment list includes reply attachment", status == 200 and any(str(a.get("id")) == rid for a in all_atts))
        if rid:
            call("DELETE", f"/attachments/{rid}", token=token)

        # ---------- 编辑历史 ----------
        status, body, _ = call("PUT", f"/topics/{ids['topic']}", {
            "title": f"E2E 互动主题 {STAMP}", "categoryId": ids["cat"],
            "content": "更新后的正文", "status": "published", "contentLang": "zh-CN",
        }, token)
        check("update topic", status == 200)
        status, body, _ = call("GET", f"/topics/{ids['topic']}/revisions", token=token)
        revs = body.get("data") or []
        check("topic revision snapshot", status == 200 and len(revs) >= 1
              and any("原始正文内容" in (r.get("content") or "") for r in revs), f"count={len(revs)}")

        status, body, _ = call("PUT", f"/replies/{ids['reply']}", {
            "topicId": ids["topic"], "content": "更新后的回复", "status": "published", "contentLang": "zh-CN",
        }, token)
        check("update reply", status == 200)
        status, body, _ = call("GET", f"/replies/{ids['reply']}/revisions", token=token)
        rrevs = body.get("data") or []
        check("reply revision snapshot", status == 200 and len(rrevs) >= 1)

        # ---------- 私有主题附件不可匿名下载 ----------
        _, body, _ = call("POST", "/categories", {"name": f"E2E 公开分类 {STAMP} 私有", "isPublic": False}, token)
        ids["pcat"] = str((body.get("data") or {}).get("id") or "")
        _, body, _ = call("POST", "/topics", {
            "title": f"E2E 互动主题 {STAMP} 私有", "categoryId": ids["pcat"],
            "content": "私有正文", "status": "published", "contentLang": "zh-CN",
        }, token)
        ids["ptopic"] = str((body.get("data") or {}).get("id") or "")
        status, body, _ = multipart_upload("/attachments", token, {"topicId": ids["ptopic"]},
                                           "private.txt", b"secret", "text/plain")
        ids["patt"] = str((body.get("data") or {}).get("id") or "")
        status_anon, raw_anon, _ = download(f"/public/attachments/{ids['patt']}")
        status_auth, raw_auth, _ = download(f"/public/attachments/{ids['patt']}", token)
        check("private attachment blocks anonymous", status_anon == 404 and b"secret" not in raw_anon, f"status={status_anon}")
        check("private attachment allows author", status_auth == 200 and raw_auth == b"secret", f"status={status_auth}")

        # ---------- 门户附件与 RSS ----------
        status, body, _ = call("GET", f"/public/portal/topic/{ids['topic']}")
        html = json.dumps(body, ensure_ascii=False) if body else ""
        req = urllib.request.Request(f"{API}/public/portal/topic/{ids['topic']}")
        with urllib.request.urlopen(req, timeout=20) as resp:
            html = resp.read().decode(errors="replace")
        check("portal topic lists attachment", f"/attachments/{ids['att']}" in html)
        status, body, _ = call("GET", "/public/portal/rss.xml")
        req = urllib.request.Request(f"{API}/public/portal/rss.xml")
        with urllib.request.urlopen(req, timeout=20) as resp:
            rss = resp.read().decode(errors="replace")
            ctype = resp.headers.get("Content-Type", "")
        check("RSS feed", status == 200 and "application/rss+xml" in ctype and f"/t/{ids['topic']}" in rss)
    finally:
        for key in ("att", "patt"):
            if ids.get(key):
                call("DELETE", f"/attachments/{ids[key]}", token=token)
        if ids.get("reply"):
            call("DELETE", f"/replies/{ids['reply']}", token=token)
        for key in ("topic", "ptopic"):
            if ids.get(key):
                call("DELETE", f"/topics/{ids[key]}", token=token)
        for key in ("cat", "pcat"):
            if ids.get(key):
                call("DELETE", f"/categories/{ids[key]}", token=token)

    failed = [r for r in results if not r[1]]
    print(f"\nSUMMARY: {len(results) - len(failed)}/{len(results)} passed")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
