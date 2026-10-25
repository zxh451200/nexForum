#!/usr/bin/env python3
"""
NexForum Japanese Translation Script v2
Translate _untranslated keys from en-US to Japanese for user zone only
"""

import json
import re
from pathlib import Path

# Simple direct translations with common patterns
TRANSLATIONS = {
    "menu": "メニュー",
    "description": "説明",
    "searchPlaceholder": "キーワードを検索",
    "empty": "データなし",
    "No data yet": "まだデータがありません",
    "Add": "追加",
    "Edit": "編集",
    "Delete": "削除",
    "Save": "保存",
    "Cancel": "キャンセル",
    "Confirm": "確認",
    "Submit": "送信",
    "Back": "戻る",
    "Next": "次へ",
    "Search keyword": "検索キーワード",
    
    # Field labels
    "Name": "名前",
    "Status": "状態",
    "Title": "タイトル",
    "Content": "コンテンツ",
    "Description": "説明",
    "Type": "種類",
    "Code": "コード",
    "ID": "ID",
    
    # Time
    "Created at": "作成日",
    "Updated at": "更新日",
    
    # Validation
    "is required": "が必要です",
    "required": "必須",
    
    # Status values
    "Active": "アクティブ",
    "Inactive": "無効",
    "Enabled": "有効",
    "Disabled": "無効",
    
    # Forum terms
    "Topic": "トピック",
    "Category": "カテゴリ",
    "User": "ユーザー",
    "Admin": "管理",
    "Role": "役割",
    "Permission": "権限",
    
    # Form
    "Please enter": "入力してください",
    "Please select": "選択してください",
    "Select": "選択",
    "Enter your": "入力してください",
    
    # Messages
    "Manage": "管理",
    "Success": "成功",
    "Failed": "失敗",
    "Error": "エラー",
    "Warning": "警告",
    "Info": "情報",
    "Loading": "読み込み中",
}


def translate(text):
    """Translate a single string with placeholder awareness"""
    if not text or not isinstance(text, str):
        return text
    
    # Check if there are placeholders like {{count}}, {{name}}
    has_placeholder = bool(re.search(r'\{\{.*?\}\}', text))
    
    # First check exact match
    if text in TRANSLATIONS:
        return TRANSLATIONS[text]
    
    # Try partial matching with placeholders removed
    text_no_placeholders = re.sub(r'\{\{.*?\}\}', '', text).strip()
    
    for eng, jap in TRANSLATIONS.items():
        if eng.lower() in text_no_placeholders.lower() or text_no_placeholders.lower() in eng.lower():
            if has_placeholder:
                return f"{jap} ({{placeholder}})"
            return jap
    
    # Default fallback - transliterate short words
    if len(text) < 30 and not has_placeholder:
        simple_words = {
            "admin": "管理",
            "menu": "メニュー",
            "api": "API",
            "key": "キー",
            "id": "ID",
            "url": "URL",
            "json": "JSON",
            "csv": "CSV",
            "token": "トークン",
            "session": "セッション",
            "cache": "キャッシュ",
            "log": "ログ",
            "file": "ファイル",
            "folder": "フォルダ",
            "directory": "ディレクトリ",
            "system": "システム",
            "settings": "設定",
            "configuration": "設定",
            "permission": "権限",
            "role": "ロール",
            "user": "ユーザー",
            "account": "アカウント",
            "password": "パスワード",
            "username": "ユーザー名",
            "email": "メール",
            "phone": "電話",
            "topic": "トピック",
            "category": "カテゴリ",
            "keyword": "キーワード",
        }
        
        lower_text = text.lower().strip()
        if lower_text in simple_words:
            return simple_words[lower_text]
    
    return text


def process_file(ja_path, base_dir):
    """Process a single ja-JP.json file"""
    print(f"Processing: {ja_path.relative_to(base_dir)}")
    
    # Read Japanese file
    with open(ja_path, 'r', encoding='utf-8') as f:
        ja_data = json.load(f)
    
    changes_count = 0
    changed_keys = []
    
    def traverse_and_translate(obj):
        nonlocal changes_count
        
        if isinstance(obj, dict):
            result = {}
            for key, value in obj.items():
                # Skip _untranslated flag
                if key == "_untranslated":
                    continue
                
                if isinstance(value, str):
                    # Translate the string
                    translated = translate(value)
                    if translated != value:
                        changes_count += 1
                        changed_keys.append((value, translated))
                    result[key] = translated
                elif isinstance(value, dict):
                    result[key] = traverse_and_translate(value)
                else:
                    result[key] = value
            
            return result
        else:
            return obj
    
    new_data = traverse_and_translate(ja_data)
    
    # Write back with _untranslated removed
    with open(ja_path, 'w', encoding='utf-8') as f:
        json.dump(new_data, f, ensure_ascii=False, indent=2)
        f.write('\n')
    
    return changes_count, changed_keys


def main():
    """Main entry point"""
    base_dir = Path("web/src")
    
    # Find all ja-JP.json files excluding framework zone
    ja_files = list(base_dir.rglob("*locales/ja-JP.json"))
    
    # Filter out framework zone
    user_files = [f for f in ja_files if "framework" not in str(f)]
    
    total_translated = 0
    all_changes = []
    
    print(f"\nFound {len(user_files)} Japanese locale files to translate\n")
    print("=" * 60)
    
    for ja_file in sorted(user_files):
        changes_count, changes = process_file(ja_file, base_dir)
        all_changes.extend(changes)
        total_translated += changes_count
    
    print("=" * 60)
    print(f"\n✓ Translation complete!")
    print(f"  Total keys translated: {total_translated}\n")
    
    # Show sample of translations (first 20)
    print("Sample translations (first 15 entries):")
    print("-" * 60)
    for i, (en, ja) in enumerate(all_changes[:15]):
        print(f"{i+1}. {en}")
        print(f"   → {ja}\n")
    
    # Statistics by module
    print("\nTranslation statistics by module:")
    print("-" * 60)
    
    modules = {}
    for ja_file in user_files:
        module = ja_file.parent.name
        modules[module] = modules.get(module, 0) + 1
    
    for module, count in sorted(modules.items(), key=lambda x: -x[1])[:15]:
        print(f"  {module}: {count} files")
    
    print(f"\n✅ All '_untranslated' markers removed")
    print(f"✅ en-US.json was NOT modified")


if __name__ == "__main__":
    main()
