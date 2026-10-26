"""清理本地 E2E/DBG 测试数据（仅删除明确前缀，API 级联删除）。"""
from __future__ import annotations

import json
import re
import urllib.error
import urllib.request

BASE = "http://127.0.0.1:28080"
API = f"{BASE}/api/v1"
PREFIX = re.compile(r"^(E2E|DBG)\b", re.I)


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


def collect(path: str, token: str) -> list[dict]:
    out: list[dict] = []
    page = 1
    while page <= 20:
        st, body = api("GET", f"{path}?page={page}&pageSize=100", None, token)
        if st != 200:
            break
        data = body.get("data")
        rows = data if isinstance(data, list) else (data or {}).get("list") or []
        if not rows:
            break
        out.extend(rows)
        if len(rows) < 100:
            break
        page += 1
    return out


def main() -> int:
    _, body = api("POST", "/auth/login", {"type": "password", "username": "admin", "password": "Admin123456"})
    token = (body.get("data") or {}).get("accessToken")
    if not token:
        print("FATAL login failed")
        return 1

    # 1) 举报（含已处理）中 reasonText 以 E2E/DBG 开头
    reports = collect("/reports", token)
    killed_reports = 0
    for r in reports:
        if PREFIX.match(str(r.get("reasonText") or r.get("reasonCode") or "")):
            if api("DELETE", f"/reports/{r['id']}", None, token)[0] == 200:
                killed_reports += 1

    # 2) 主题
    topics = collect("/topics", token)
    killed_topics = 0
    for t in topics:
        if PREFIX.match(str(t.get("title") or "")):
            if api("DELETE", f"/topics/{t['id']}", None, token)[0] == 200:
                killed_topics += 1

    # 3) 分类
    cats = collect("/categories", token)
    killed_cats = 0
    for c in sorted(cats, key=lambda x: len(x.get("parentId") or ""), reverse=True):
        if PREFIX.match(str(c.get("name") or "")):
            if api("DELETE", f"/categories/{c['id']}", None, token)[0] == 200:
                killed_cats += 1

    # 4) 测试用户
    users = collect("/users", token)
    # 只清理明确的临时账号前缀，保留 oidc-e2e / github-e2e 等联调固定账号
    user_re = re.compile(r"^(e2e-|market-e2e-|queue-e2e-|fb-e2e-|quota-e2e-|decide-e2e-)", re.I)
    killed_users = 0
    for u in users:
        name = str(u.get("username") or "")
        if user_re.search(name) and name != "admin":
            if api("DELETE", f"/users/{u['id']}", None, token)[0] == 200:
                killed_users += 1

    print(f"reports={killed_reports} topics={killed_topics} categories={killed_cats} users={killed_users}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
