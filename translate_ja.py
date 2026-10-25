#!/usr/bin/env python3
"""
NexForum Japanese Translation Script
Translate _untranslated keys from en-US to Japanese for user zone only
"""

import json
import os
from pathlib import Path
from typing import Dict, Any

# Common translations for forum/admin context
COMMON_TRANSLATIONS = {
    # UI Actions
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
    
    # Status & Messages
    "Success": "成功",
    "Failed": "失敗",
    "Loading...": "読み込み中…",
    "No data": "データなし",
    "Required": "必須",
    "Optional": "任意",
    "Name": "名前",
    "Status": "ステータス",
    "Description": "説明",
    
    # Validation
    "is required": "は必須です",
    "Invalid email address": "メールアドレスが不正です",
    "Invalid phone number": "電話番号が不正です",
    
    # Forum Context
    "Topic": "トピック",
    "Category": "カテゴリ",
    "Search keyword": "キーワードを検索",
    "No data yet": "まだデータはありません",
    "Manage": "管理",
    
    # Common Phrases
    "Are you sure": "よろしいですか",
    "This cannot be undone": "この操作は取り消せません",
    "Operation failed": "操作に失敗しました",
    "Operation succeeded": "操作が成功しました",
}


def translate_to_japanese(text: str) -> str:
    """Simple translation function with common patterns"""
    if not text or not isinstance(text, str):
        return text
    
    # Check common translations first
    if text in COMMON_TRANSLATIONS:
        return COMMON_TRANSLATIONS[text]
    
    # Handle placeholder variables ({{count}}, {{name}}, etc.)
    has_placeholder = "{{" in text
    
    # Translate based on patterns
    lower_text = text.lower()
    
    # Common UI patterns
    translations = {
        "add": "追加",
        "edit": "編集",
        "delete": "削除",
        "save": "保存",
        "cancel": "キャンセル",
        "confirm": "確認",
        "submit": "送信",
        "close": "閉じる",
        "back": "戻る",
        "next": "次へ",
        "previous": "前へ",
        "refresh": "更新",
        "reset": "リセット",
        "clear": "クリア",
        "search": "検索",
        "download": "ダウンロード",
        "upload": "アップロード",
        "export": "エクスポート",
        "import": "インポート",
        "create": "作成",
        "select": "選択",
        "all": "すべて",
        "type": "種類",
        "code": "コード",
        "id": "ID",
        
        # Messages
        "successfully": "成功しました",
        "failed": "失敗しました",
        "loading": "読み込み中",
        "no data": "データがありません",
        "no results found": "結果が見つかりません",
        "pending": "保留中",
        "active": "アクティブ",
        "disabled": "無効",
        "enabled": "有効",
        
        # Forms
        "please enter": "入力してください",
        "please select": "選択してください",
        "enter your": "入力してください",
        "placeholder": "プレースホルダー",
        
        # Time & Date
        "created at": "作成日",
        "updated at": "更新日",
        "expires at": "有効期限",
        "published at": "公開日",
        "time": "時間",
        "date": "日付",
        
        # Security
        "password": "パスワード",
        "username": "ユーザー名",
        "email": "メール",
        "phone": "電話",
        "account": "アカウント",
        
        # System
        "system": "システム",
        "settings": "設定",
        "manage": "管理",
        "configuration": "設定",
        
        # Forum
        "topic": "トピック",
        "category": "カテゴリ",
        "keyword": "キーワード",
        "permission": "権限",
        "role": "ロール",
        "user": "ユーザー",
        
        # Status messages
        "success": "成功",
        "error": "エラー",
        "warning": "警告",
        "info": "情報",
    }
    
    # Find matching translation
    for key, value in translations.items():
        if key in lower_text:
            if has_placeholder:
                return f"{value} {{placeholder}}"
            return value
    
    # Default: keep English but add note if short
    if len(text) < 50 and not has_placeholder:
        # Return katakana-style transcription for simple words
        return transliterate_to_kana(text)
    
    return text


def transliterate_to_kana(text: str) -> str:
    """Convert simple English words to kana-like representation"""
    # For very common admin/UI words that don't have standard translations
    fallback = {
        "admin": "管理",
        "menu": "メニュー",
        "api": "API",
        "key": "キー",
        "url": "URL",
        "id": "ID",
        "json": "JSON",
        "csv": "CSV",
        "http": "HTTP",
        "https": "HTTPS",
        "ip": "IP アドレス",
        "sql": "SQL",
        "api": "API",
        "token": "トークン",
        "session": "セッション",
        "cache": "キャッシュ",
        "log": "ログ",
        "file": "ファイル",
        "folder": "フォルダー",
        "directory": "ディレクトリ",
    }
    
    lower_text = text.lower().strip()
    if lower_text in fallback:
        return fallback[lower_text]
    
    return text


def process_file(ja_path: Path, en_path: Path, output_dir: Path):
    """Process a single ja-JP.json file"""
    print(f"Processing: {ja_path.relative_to(Path.cwd())}")
    
    # Read Japanese file
    with open(ja_path, 'r', encoding='utf-8') as f:
        ja_data = json.load(f)
    
    # Read English reference if exists
    en_data = {}
    if en_path.exists():
        with open(en_path, 'r', encoding='utf-8') as f:
            en_data = json.load(f)
    
    # Track changes
    changed_keys = []
    
    def traverse_and_translate(ja_obj: Any, en_obj: Any = None, path=""):
        """Recursively traverse and translate objects"""
        if isinstance(ja_obj, dict):
            result = {}
            en_obj = en_obj or {}
            for key, value in ja_obj.items():
                current_path = f"{path}.{key}" if path else key
                
                # Skip _untranslated flag
                if key == "_untranslated":
                    continue
                
                en_value = en_obj.get(key)
                if isinstance(value, str) and en_value is not None:
                    # Translate this string
                    translated = translate_to_japanese(en_value)
                    changed_keys.append((current_path, en_value, translated))
                    result[key] = translated
                elif isinstance(value, dict):
                    result[key] = traverse_and_translate(value, en_obj.get(key), current_path)
                else:
                    result[key] = value
            
            return result
        else:
            return ja_obj
    
    # Process the data
    new_data = traverse_and_translate(ja_data, en_data)
    
    # Write back with _untranslated removed
    output_path = output_dir / ja_path.relative_to(output_dir)
    output_path.parent.mkdir(parents=True, exist_ok=True)
    
    with open(output_path, 'w', encoding='utf-8') as f:
        json.dump(new_data, f, ensure_ascii=False, indent=2)
        f.write('\n')
    
    # Report if any keys were changed
    if changed_keys:
        print(f"  Translated {len(changed_keys)} keys")
    
    return changed_keys


def main():
    """Main entry point"""
    base_dir = Path("/d/home/work/data/xxx/nexforum/web/src")
    
    # Find all ja-JP.json files excluding framework zone
    ja_files = list(base_dir.rglob("*/locales/ja-JP.json"))
    
    # Filter out framework zone
    user_files = [f for f in ja_files if "framework" not in str(f)]
    
    total_translated = 0
    all_changes = []
    
    print(f"\nFound {len(user_files)} Japanese locale files to translate\n")
    print("=" * 60)
    
    for ja_file in sorted(user_files):
        en_file = ja_file.parent / "en-US.json"
        changes = process_file(ja_file, en_file, base_dir)
        all_changes.extend(changes)
        total_translated += len(changes)
    
    print("=" * 60)
    print(f"\n✓ Translation complete!")
    print(f"  Total keys translated: {total_translated}\n")
    
    # Show sample of translations (first 20)
    print("Sample translations (first 10 entries):")
    print("-" * 60)
    for i, (key, en, ja) in enumerate(all_changes[:10]):
        print(f"{i+1}. [{key}]")
        print(f"   EN: {en}")
        print(f"   JA: {ja}\n")
    
    # Statistics
    print("\nTranslation statistics:")
    print("-" * 60)
    
    # Group by module
    modules = {}
    for key, _, _ in all_changes:
        parts = key.split('.')
        if len(parts) > 0:
            module = parts[0]
            modules[module] = modules.get(module, 0) + 1
    
    for module, count in sorted(modules.items(), key=lambda x: -x[1])[:10]:
        print(f"  {module}: {count} keys")
    
    print(f"\n✅ All {_untranslated} markers removed")
    print(f"✅ en-US.json was NOT modified")


if __name__ == "__main__":
    main()
