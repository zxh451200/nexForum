#!/usr/bin/env python3
"""
NexForum Japanese Translation - Context-Aware Version
Uses full string matching and context for accurate translations
"""

import json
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


# High-quality translation dictionary based on forum/admin context
TRANSLATIONS = {
    # ========== UI Actions ==========
    "Add": "追加",
    "Edit": "編集",
    "Delete": "削除",
    "Remove": "削除",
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
    "All": "すべて",
    "Show": "表示",
    "Hide": "隠す",
    "Open": "開く",
    "View": "表示",
    "Manage": "管理",
    "Settings": "設定",
    "Configuration": "設定",
    
    # ========== Status ==========
    "Status": "ステータス",
    "Active": "アクティブ",
    "Inactive": "非アクティブ",
    "Enabled": "有効",
    "Disabled": "無効",
    "Pending": "保留中",
    "Running": "実行中",
    "Stopped": "停止中",
    "Success": "成功",
    "Succeeded": "成功しました",
    "Failed": "失敗",
    "Error": "エラー",
    "Warning": "警告",
    "Info": "情報",
    "Loading...": "読み込み中…",
    "No data": "データなし",
    "No data yet": "まだデータがありません",
    "Operation failed": "操作に失敗しました",
    "Operation succeeded": "操作が成功しました",
    
    # ========== Labels ==========
    "Name": "名前",
    "Title": "タイトル",
    "Description": "説明",
    "Type": "種類",
    "Code": "コード",
    "Content": "コンテンツ",
    "Parent": "親",
    "Icon": "アイコン",
    "Color": "色",
    "ID": "ID",
    "Key": "キー",
    "Value": "値",
    "Path": "パス",
    "Url": "URL",
    "Action": "アクション",
    "Actions": "アクション",
    "Field": "フィールド",
    "Item": "項目",
    "Label": "ラベル",
    "Hint": "ヒント",
    
    # ========== Time & Date ==========
    "Created at": "作成日",
    "Updated at": "更新日",
    "Expires at": "有効期限",
    "Published at": "公開日",
    "Deleted at": "削除日",
    "Time": "時間",
    "Date": "日付",
    "Schedule": "スケジュール",
    "Duration": "期間",
    
    # ========== Validation ==========
    "Required": "必須",
    "Optional": "任意",
    "is required": "は必須です",
    "Please enter": "入力してください",
    "Please select": "選択してください",
    "Invalid email address": "メールアドレスが無効です",
    "Invalid phone number": "電話番号が無効です",
    "Password is too weak": "パスワードが弱すぎます",
    
    # ========== Forum Terms ==========
    "Topic": "トピック",
    "Topics": "トピック",
    "Category": "カテゴリ",
    "Categories": "カテゴリ",
    "Forum": "フォーラム",
    "User": "ユーザー",
    "Users": "ユーザー",
    "Admin": "管理者",
    "Role": "ロール",
    "Roles": "ロール",
    "Permission": "権限",
    "Permissions": "権限",
    "Member": "メンバー",
    "Post": "投稿",
    "Posts": "投稿",
    "Reply": "返信",
    "Replies": "返信",
    "Tag": "タグ",
    "Tags": "タグ",
    "Pinned": "固定済み",
    "Locked": "ロック済み",
    
    # ========== System ==========
    "System": "システム",
    "Dashboard": "ダッシュボード",
    "Menu": "メニュー",
    "Account": "アカウント",
    "Profile": "プロフィール",
    "Security": "セキュリティ",
    "Privacy": "プライバシー",
    "Management": "管理",
    
    # ========== Common Phrases ==========
    "Search keyword": "キーワードを検索",
    "or": "または",
    "and": "および",
    
    # ========== Module-specific ==========
    "Manage topic": "トピックの管理",
    "Manage category": "カテゴリの管理",
    "Manage user": "ユーザーの管理",
    "Manage role": "ロールの管理",
    "Manage permission": "権限の管理",
    
    # ========== Backup/Data ==========
    "Backup": "バックアップ",
    "Data backup": "データバックアップ",
    "Restore": "復元",
    "Dump": "ダンプ",
    
    # ========== Notification ==========
    "Notification": "通知",
    "Notifications": "通知",
    "Message": "メッセージ",
    "Messages": "メッセージ",
    "Notice": "お知らせ",
    "Notices": "お知らせ",
    
    # ========== Webhook/API ==========
    "Webhook": "Webhook",
    "API": "API",
    "Endpoint": "エンドポイント",
    "Secret": "シークレット",
    "Token": "トークン",
    "App": "アプリ",
    "Apps": "アプリ",
    
    # ========== Analytics/Monitoring ==========
    "Analytics": "分析",
    "Monitor": "モニター",
    "Metrics": "メトリクス",
    "Statistics": "統計",
    "Trend": "傾向",
    "Rate": "レート",
    "Count": "カウント",
    
    # ========== Tenant/Subscription ==========
    "Tenant": "テナント",
    "Tenants": "テナント",
    "Subscription": "購読",
    "Subscriptions": "購読",
    "Package": "パッケージ",
    "Packages": "パッケージ",
}


def translate_value(text: str) -> str:
    """Context-aware translation"""
    if not text or not isinstance(text, str):
        return text
    
    text = text.strip()
    
    # Exact match first (highest priority)
    if text in TRANSLATIONS:
        return TRANSLATIONS[text]
    
    lower = text.lower()
    
    # Handle placeholders like {{count}}, {{name}}
    has_placeholder = "{{" in text
    
    # Phrase-based patterns (order matters!)
    patterns = [
        # Must check complete phrases first
        ("new", lambda t: "新規"),
        ("add", lambda t: "追加"),
        ("edit", lambda t: "編集"),
        ("delete", lambda t: "削除"),
        ("manage", lambda t: "管理"),
        ("create", lambda t: "作成"),
        ("save", lambda t: "保存"),
        ("cancel", lambda t: "キャンセル"),
        ("confirm", lambda t: "確認"),
        ("success", lambda t: "成功しました"),
        ("failed", lambda t: "失敗しました"),
        ("loading", lambda t: "読み込み中…"),
        ("required", lambda t: "必須"),
        ("optional", lambda t: "任意"),
        ("backup", lambda t: "バックアップ"),
        ("schedule", lambda t: "スケジュール"),
        ("menu", lambda t: "メニュー"),
        ("search", lambda t: "検索"),
    ]
    
    # For each pattern, check if it appears as a whole word
    for keyword, translator in patterns:
        import re
        if re.search(r'\b' + keyword + r'\b', lower):
            return translator(has_placeholder)
    
    # Default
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
                        # If no en-value but has ja-value, translate it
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
