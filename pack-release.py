#!/usr/bin/env python3
"""打包可交付发布件（只含二进制、文档、契约、默认配置；不含本地密钥与 data/）。

用法：python pack-release.py
输出：dist/nexforum-v1.0.0-<日期>.zip（内含 SHA256SUMS）
"""
from __future__ import annotations

import hashlib
import zipfile
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent
VERSION = "1.0.0"
DIST = ROOT / "dist"
OUT = DIST / f"nexforum-v{VERSION}-{date.today().isoformat()}.zip"

# (源文件, 包内路径)
FILES = [
    ("bin/nexforum-server", "bin/nexforum-server-windows-amd64.exe"),
    ("bin/nexforum-server-linux-amd64", "bin/nexforum-server-linux-amd64"),
    ("bin/nexforum-dbadmin.exe", "bin/nexforum-dbadmin.exe"),
    ("bin/nexforum-dbadmin-linux-amd64", "bin/nexforum-dbadmin-linux-amd64"),
    ("README.md", "README.md"),
    ("LICENSE", "LICENSE"),
    ("RELEASE_NOTES_v1.0.0.md", "docs/RELEASE_NOTES_v1.0.0.md"),
    ("RELEASE_CHECKLIST_v1.0.0.md", "docs/RELEASE_CHECKLIST_v1.0.0.md"),
    ("OPS_RUNBOOK.md", "docs/OPS_RUNBOOK.md"),
    ("PRODUCTION_DEPLOYMENT.md", "docs/PRODUCTION_DEPLOYMENT.md"),
    ("FINAL_ACCEPTANCE_REPORT.md", "docs/FINAL_ACCEPTANCE_REPORT.md"),
    ("AGENTS.md", "docs/AGENTS.md"),
    ("api/openapi/openapi.yaml", "api/openapi.yaml"),
    ("SSO_CONTRACT.md", "docs/SSO_CONTRACT.md"),
    ("config/default.yaml", "config/default.yaml"),
    (".env.example", ".env.example"),
]
DIRS = [
    ("adr", "docs/adr"),
    ("migrations", "migrations"),
    ("config/locales", "config/locales"),
    ("plugins", "plugins"),
    ("scripts", "scripts"),
]


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> int:
    missing = [src for src, _ in FILES if not (ROOT / src).is_file()]
    if missing:
        print("缺少文件:", missing)
        return 1
    DIST.mkdir(exist_ok=True)
    entries: list[tuple[Path, str]] = [(ROOT / src, dest) for src, dest in FILES]
    for folder, prefix in DIRS:
        for f in sorted((ROOT / folder).rglob("*")):
            if f.is_file():
                entries.append((f, f"{prefix}/{f.relative_to(ROOT / folder).as_posix()}"))

    sums = "".join(f"{sha256(src)}  {dest}\n" for src, dest in entries)
    with zipfile.ZipFile(OUT, "w", compression=zipfile.ZIP_DEFLATED) as z:
        for src, dest in entries:
            z.write(src, dest)
        z.writestr("SHA256SUMS", sums)
    print(f"package={OUT.relative_to(ROOT)}")
    print(f"files={len(entries)} size={OUT.stat().st_size}")
    print(f"sha256={sha256(OUT)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
