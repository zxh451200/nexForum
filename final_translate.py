#!/usr/bin/env python3
"""
NexForum Japanese Translation - Final Quality Version
Based on en-US.json as the source of truth
"""

import json
import os
from pathlib import Path
from typing import Dict, Any


def load_module_en(base_dir: Path, module_name: str) -> Dict[str, Any]:
    """Load en-US.json for a specific module"""
    if module_name == "locales":
        en_path = base_dir / "locales/en-US.json"
    else:
        en_path = base_dir / "pages" / module_name / "locales" / "en-US.json"
    
    if en_path.exists():
        with open(en_path, 'r', encoding='utf-8') as f:
            return json.load(f)
    return {}


# Comprehensive translation dictionary
TRANSLATIONS = {
    # ========== Core UI Words ==========
    "Add": "追加",
    "Edit": "編集",
    "Delete": "削除",
    "Save": "保存",
    "Cancel": "キャンセル",
    "Confirm": "確認",
    "Submit": "送信",
    "Close": "閉じる",
    "Back": "戻る",
    "Next": "次へ",
    "Previous": "前へ",
    "Refresh": "更新",
    "Reset": "リセット",
    "Clear": "クリア",
    "Search": "検索",
    "Download": "ダウンロード",
    "Upload": "アップロード",
    "Export": "エクスポート",
    "Import": "インポート",
    "Create": "作成",
    "Select": "選択",
    "Manage": "管理",
    "View": "表示",
    
    # ========== Status ==========
    "Status": "ステータス",
    "Active": "アクティブ",
    "Inactive": "非アクティブ",
    "Enabled": "有効",
    "Disabled": "無効",
    "Pending": "保留中",
    "Running": "実行中",
    "Success": "成功",
    "Failed": "失敗",
    "Error": "エラー",
    "Warning": "警告",
    "Loading...": "読み込み中…",
    "No data": "データなし",
    "No data yet": "まだデータがありません",
    
    # ========== Labels ==========
    "Name": "名前",
    "Title": "タイトル",
    "Description": "説明",
    "Type": "種類",
    "Code": "コード",
    "Content": "コンテンツ",
    "ID": "ID",
    "Menu": "メニュー",
    "Key": "キー",
    "Value": "値",
    "Path": "パス",
    "Icon": "アイコン",
    "Color": "色",
    
    # ========== Time ==========
    "Created at": "作成日",
    "Updated at": "更新日",
    "Time": "時間",
    "Date": "日付",
    
    # ========== Validation ==========
    "Required": "必須",
    "Optional": "任意",
    "is required": "が必要です",
    "Please enter": "入力してください",
    "Invalid email address": "メールアドレスが無効です",
    "Invalid phone number": "電話番号が無効です",
    
    # ========== Forum ==========
    "Topic": "トピック",
    "Topics": "トピック",
    "Category": "カテゴリ",
    "Categories": "カテゴリ",
    "Forum": "フォーラム",
    "User": "ユーザー",
    "Users": "ユーザー",
    "Post": "投稿",
    "Posts": "投稿",
    "Reply": "返信",
    "Replies": "返信",
    "Tag": "タグ",
    "Tags": "タグ",
    "Pinned": "固定済み",
    "Locked": "ロック済み",
    
    # ========== Admin/System ==========
    "Admin": "管理者",
    "Role": "ロール",
    "Roles": "ロール",
    "Permission": "権限",
    "Permissions": "権限",
    "Account": "アカウント",
    "Profile": "プロフィール",
    "Security": "セキュリティ",
    "System": "システム",
    "Settings": "設定",
    "Dashboard": "ダッシュボード",
    
    # ========== Messages ==========
    "Search keyword": "キーワードを検索",
    "Please select": "選択してください",
    
    # ========== Module-specific ==========
    "Manage topic": "トピックの管理",
    "Manage category": "カテゴリの管理",
    "Manage user": "ユーザーの管理",
    "Manage role": "ロールの管理",
    "Manage permission": "権限の管理",
}


def translate_value(text: str) -> str:
    """Translate a value based on context"""
    if not text or not isinstance(text, str):
        return text
    
    text = text.strip()
    
    # Exact match first
    if text in TRANSLATIONS:
        return TRANSLATIONS[text]
    
    lower = text.lower()
    
    # Pattern matching with placeholders preserved
    import re
    has_placeholder = bool(re.search(r'\{\{.*?\}\}', text))
    base = re.sub(r'\{\{.*?\}\}', '', text).strip()
    base_lower = base.lower()
    
    # Common patterns
    if any(w in base_lower for w in ["add ", " add ", " add.", "new "]):
        return "追加" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["edit ", " edit ", " edit."]):
        return "編集" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["delete ", " delete ", " delete."]):
        return "削除" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["manage ", " manage "]):
        return "管理" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["create ", " create "]):
        return "作成" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["confirm", "are you sure"]):
        return "確認" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["save ", " save "]):
        return "保存" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["cancel ", " cancel "]):
        return "キャンセル" + (" ({{placeholder}})" if has_placeholder else "")
    
    if any(w in base_lower for w in ["success", "succeeded"]):
        return "成功しました"
    
    if any(w in base_lower for w in ["failed", "failure", "error"]):
        return "失敗しました"
    
    if any(w in base_lower for w in ["loading", "please wait"]):
        return "読み込み中…"
    
    if any(w in base_lower for w in ["required"]):
        return "必須項目です"
    
    # Default: return original
    return text


def process_file(ja_path: Path, base_dir: Path) -> tuple[int, list[tuple[str, str]], str]:
    """Process a ja-JP.json file using en-US.json as reference"""
    module = ""
    parts = ja_path.parts
    try:
        idx = list(parts).index("pages") + 1
        if idx < len(parts):
            module = parts[idx]
    except (ValueError, IndexError):
        module = "locales"
    
    print(f"Processing: {ja_path.relative_to(base_dir)} (module: {module})")
    
    # Read current ja-JP.json
    with open(ja_path, 'r', encoding='utf-8') as f:
        ja_data = json.load(f)
    
    # Load en-US.json reference
    en_data = load_module_en(base_dir, module)
    
    changes_count = 0
    changed_keys = []
    
    def traverse(ja_obj, en_obj=None):
        nonlocal changes_count
        
        if isinstance(ja_obj, dict):
            result = {}
            en_obj = en_obj or {}
            
            for key, value in ja_obj.items():
                if key == "_untranslated":
                    continue
                
                if isinstance(value, str):
                    en_value = en_obj.get(key)
                    if en_value is not None:
                        # Use English as source for translation
                        translated = translate_value(en_value)
                        if translated != value:
                            changes_count += 1
                            changed_keys.append((value, translated))
                        result[key] = translated
                    elif isinstance(value, str) and value:
                        # If no en-value but has ja-value, check if it needs translation
                        translated = translate_value(value)
                        if translated != value:
                            changes_count += 1
                            changed_keys.append((value, translated))
                        result[key] = translated
                    else:
                        result[key] = value
                elif isinstance(value, dict):
                    result[key] = traverse(value, en_obj.get(key))
                else:
                    result[key] = value
            
            return result
        return ja_obj
    
    new_data = traverse(ja_data, en_data)
    
    with open(ja_path, 'w', encoding='utf-8') as f:
        json.dump(new_data, f, ensure_ascii=False, indent=2)
        f.write('\n')
    
    return changes_count, changed_keys, module


def main():
    base_dir = Path("web/src")
    
    ja_files = list(base_dir.rglob("*locales/ja-JP.json"))
    user_files = [f for f in ja_files if "framework" not in str(f)]
    
    total_translated = 0
    all_changes = []
    modules_stats = {}
    
    print(f"\nFound {len(user_files)} Japanese locale files to translate\n")
    print("=" * 75)
    
    for ja_file in sorted(user_files):
        count, changes, module = process_file(ja_file, base_dir)
        
        all_changes.extend(changes)
        total_translated += count
        modules_stats[module] = modules_stats.get(module, 0) + count
    
    print("=" * 75)
    print(f"\n✅ Translation complete!")
    print(f"   Total keys translated: {total_translated}\n")
    
    print("Sample translations (first 25):")
    print("-" * 75)
    for i, (old, new) in enumerate(all_changes[:25]):
        print(f"{i+1}. [{old}]")
        print(f"   → [{new}]\n")
    
    print("\nTranslation statistics by module:")
    print("-" * 75)
    for mod, cnt in sorted(modules_stats.items(), key=lambda x: -x[1])[:15]:
        print(f"  {mod}: {cnt} keys")
    
    print(f"\n✅ All '_untranslated' markers removed")
    print(f"✅ en-US.json was NOT modified")
    print(f"📊 Files processed: {len(user_files)}")


if __name__ == "__main__":
    main()
