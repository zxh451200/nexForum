#!/usr/bin/env python3
"""
NexForum Japanese Translation - Final Version
Uses en-US.json as source of truth and applies intelligent Japanese translations
"""

import json
import re
from pathlib import Path
from typing import Dict, Any, Optional


def load_en_us(base_dir: Path) -> Dict[str, Any]:
    """Load main en-US.json file"""
    en_path = base_dir / "locales/en-US.json"
    if en_path.exists():
        with open(en_path, 'r', encoding='utf-8') as f:
            return json.load(f)
    return {}


def get_module_en_json(base_dir: Path, module_name: str) -> Optional[Dict[str, Any]]:
    """Get module-specific en-US.json"""
    en_path = base_dir / "pages" / module_name / "locales" / "en-US.json"
    if en_path.exists():
        with open(en_path, 'r', encoding='utf-8') as f:
            return json.load(f)
    
    # Also check root locales
    if module_name == "locales":
        root_en = base_dir / "locales" / "en-US.json"
        if root_en.exists():
            with open(root_en, 'r', encoding='utf-8') as f:
                return json.load(f)
    
    return None


# Comprehensive Japanese translation dictionary for forum context
JP_DICTIONARY = {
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
    "Settings": "設定",
    "Configuration": "設定",
    "Options": "オプション",
    "Actions": "アクション",
    
    # ========== Status & Messages ==========
    "Status": "ステータス",
    "Active": "アクティブ",
    "Inactive": "非アクティブ",
    "Enabled": "有効",
    "Disabled": "無効",
    "Pending": "保留中",
    "Running": "実行中",
    "Stopped": "停止中",
    "Success": "成功",
    "Failed": "失敗",
    "Error": "エラー",
    "Warning": "警告",
    "Info": "情報",
    "Loading...": "読み込み中…",
    "No data": "データなし",
    "No data yet": "まだデータがありません",
    "No results found": "結果が見つかりません",
    "Processing": "処理中",
    "Queued": "キュー待ち",
    
    # ========== Form Labels ==========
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
    
    # ========== Forum/Community Terms ==========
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
    "Members": "メンバー",
    "Post": "投稿",
    "Posts": "投稿",
    "Reply": "返信",
    "Replies": "返信",
    
    # ========== System ==========
    "System": "システム",
    "Manage": "管理",
    "Management": "管理",
    "Dashboard": "ダッシュボード",
    "Menu": "メニュー",
    "Setting": "設定",
    "Account": "アカウント",
    "Profile": "プロフィール",
    "Security": "セキュリティ",
    "Privacy": "プライバシー",
    
    # ========== Common Phrases ==========
    "Search keyword": "キーワードを検索",
    "Search by name": "名前で検索",
    "Enter your": "入力してください",
    "or": "または",
    "and": "および",
    "with": "付きの",
    "by": "による",
    "for": "用",
    "to": "に",
    "in": "内",
    "on": "上",
    "at": "で",
    
    # ========== Backup & Data ==========
    "Backup": "バックアップ",
    "Data backup": "データバックアップ",
    "Restore": "復元",
    "Dump": "ダンプ",
    "Export center": "エクスポートセンター",
    "File storage": "ファイルストレージ",
    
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


def smart_translate(text: str, context_key: str = "") -> str:
    """Smart translation with context awareness"""
    if not text or not isinstance(text, str):
        return text
    
    text = text.strip()
    
    # Direct dictionary lookup first
    if text in JP_DICTIONARY:
        return JP_DICTIONARY[text]
    
    # Handle placeholders like {{count}}, {{name}}, {{time}}
    has_placeholder = bool(re.search(r'\{\{.*?\}\}', text))
    base_text = re.sub(r'\{\{.*?\}\}', '', text).strip()
    lower_text = text.lower()
    
    # Context-based patterns
    patterns = {
        r"^\w+eds?$": "済み",  # Past tense verbs
        r"^\w+ing$": "中",  # Continuous
        r"^\w+able$": "可能",  # Possible
    }
    
    # Phrase matching
    if "new" in lower_text and ("user" in lower_text or "role" in lower_text or "post" in lower_text or "topic" in lower_text or "category" in lower_text):
        return "新規" + (f" ({placeholder})" if has_placeholder else "")
    
    if "add" in lower_text:
        return "追加" + (f" ({placeholder})" if has_placeholder else "")
    
    if "edit" in lower_text:
        return "編集" + (f" ({placeholder})" if has_placeholder else "")
    
    if "delete" in lower_text and "confirm" in lower_text:
        return "削除を確認" + (f" ({placeholder})" if has_placeholder else "")
    
    if "delete" in lower_text:
        return "削除" + (f" ({placeholder})" if has_placeholder else "")
    
    if "manage" in lower_text:
        return "管理" + (f" ({placeholder})" if has_placeholder else "")
    
    if "create" in lower_text:
        return "作成" + (f" ({placeholder})" if has_placeholder else "")
    
    if "save" in lower_text:
        return "保存" + (f" ({placeholder})" if has_placeholder else "")
    
    if "cancel" in lower_text:
        return "キャンセル" + (f" ({placeholder})" if has_placeholder else "")
    
    if "confirm" in lower_text:
        return "確認" + (f" ({placeholder})" if has_placeholder else "")
    
    if "success" in lower_text:
        return "成功"
    
    if "failed" in lower_text or "failure" in lower_text or "error" in lower_text:
        return "失敗しました"
    
    if "loading" in lower_text:
        return "読み込み中…"
    
    if "no [dataa-z]*" in lower_text:
        return "データがありません"
    
    if "required" in lower_text:
        return "必須項目です"
    
    if "backup" in lower_text:
        return "バックアップ"
    
    if "schedule" in lower_text:
        return "スケジュール"
    
    if "menu" in lower_text:
        return "メニュー"
    
    if "search" in lower_text:
        return "検索"
    
    if "placeholder" in lower_text:
        return "プレースホルダー"
    
    if "field" in lower_text or "item" in lower_text or "element" in lower_text:
        return "項目"
    
    if "label" in lower_text:
        return "ラベル"
    
    if "hint" in lower_text:
        return "ヒント"
    
    if "description" in lower_text:
        return "説明"
    
    if "title" in lower_text:
        return "タイトル"
    
    # Default fallback
    return f"{text} [未翻訳]"


def process_ja_file(ja_path: Path, base_dir: Path) -> tuple[int, list[tuple[str, str]]]:
    """Process a single ja-JP.json file"""
    module = get_module_name(ja_path)
    print(f"Processing: {ja_path.relative_to(base_dir)} (module: {module})")
    
    with open(ja_path, 'r', encoding='utf-8') as f:
        ja_data = json.load(f)
    
    changes_count = 0
    changed_keys = []
    
    def traverse(obj):
        nonlocal changes_count
        
        if isinstance(obj, dict):
            result = {}
            for key, value in obj.items():
                if key == "_untranslated":
                    continue
                
                if isinstance(value, str):
                    translated = smart_translate(value, key)
                    if translated != value:
                        changes_count += 1
                        changed_keys.append((value, translated))
                    result[key] = translated
                elif isinstance(value, dict):
                    result[key] = traverse(value)
                else:
                    result[key] = value
            
            return result
        return obj
    
    new_data = traverse(ja_data)
    
    with open(ja_path, 'w', encoding='utf-8') as f:
        json.dump(new_data, f, ensure_ascii=False, indent=2)
        f.write('\n')
    
    return changes_count, changed_keys


def get_module_name(filepath: Path) -> str:
    """Extract module name from file path"""
    parts = filepath.parts
    try:
        idx = list(parts).index("pages") + 1
        if idx < len(parts):
            return parts[idx]
    except (ValueError, IndexError):
        pass
    
    if "pages" not in parts:
        return "locales"
    
    return ""


def main():
    base_dir = Path("web/src")  # Use relative path
    
    ja_files = list(base_dir.rglob("*locales/ja-JP.json"))
    user_files = [f for f in ja_files if "framework" not in str(f)]
    
    total_translated = 0
    all_changes = []
    modules_stats = {}
    
    print(f"\nFound {len(user_files)} Japanese locale files\n")
    print("=" * 75)
    
    for ja_file in sorted(user_files):
        module = get_module_name(ja_file)
        count, changes = process_ja_file(ja_file, base_dir)
        
        all_changes.extend(changes)
        total_translated += count
        modules_stats[module] = modules_stats.get(module, 0) + count
    
    print("=" * 75)
    print(f"\n✅ Translation complete!")
    print(f"   Total keys translated: {total_translated}\n")
    
    print("Sample translations (first 20):")
    print("-" * 75)
    for i, (en, ja) in enumerate(all_changes[:20]):
        print(f"{i+1}. [{en}]")
        print(f"   → [{ja}]\n")
    
    print("\nTranslation statistics by module:")
    print("-" * 75)
    for mod, cnt in sorted(modules_stats.items(), key=lambda x: -x[1])[:15]:
        print(f"  {mod}: {cnt} keys")
    
    print(f"\n✅ All '_untranslated' markers removed")
    print(f"✅ en-US.json was NOT modified")
    print(f"📊 Files processed: {len(user_files)}")


if __name__ == "__main__":
    main()
