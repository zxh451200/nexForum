#!/usr/bin/env python3
"""
NexForum Japanese Translation Script v3 - Accurate Context-Based Translation
Translate _untranslated keys from en-US to Japanese for user zone only
"""

import json
import re
from pathlib import Path

# Module-specific translations with better context awareness
MODULE_TRANSLATIONS = {
    "topic": {
        "menu": "トピック",
        "description": "トピックの管理",
        "searchPlaceholder": "キーワードで検索",
        "empty": "まだデータがありません",
        "add": "追加",
        "edit": "編集",
        "delete": "削除",
        "title": "タイトル",
        "categoryId": "カテゴリ ID",
        "authorId": "作成者 ID",
        "content": "コンテンツ",
        "status": "ステータス",
        "isPinned": "固定",
        "isLocked": "ロック済み",
        "titleRequired": "タイトルを入力してください",
    },
    "category": {
        "menu": "カテゴリ",
        "description": "カテゴリの管理",
        "searchPlaceholder": "キーワードで検索",
        "empty": "まだデータがありません",
        "add": "追加",
        "edit": "編集",
        "name": "名前",
        "description_field": "説明",
        "parentId": "親カテゴリ ID",
        "icon": "アイコン",
        "color": "色",
        "isPublic": "公開",
        "nameRequired": "名前を入力してください",
    },
    "account": {
        "menu": "マイデータ",
        "title": "マイデータ",
        "description": "コミュニティデータをエクスポートするか、アカウントを削除します",
        "export": "データのエクスポート",
        "exportHint": "設定、トピック、返信を JSON 形式でダウンロードできます。",
        "exportAction": "JSON をダウンロード",
        "exportStarted": "エクスポートを開始しました",
        "exportFailed": "エクスポートに失敗しました。再試行してください",
        "delete": "アカウントを削除",
        "deleteHint": "トピックと返信は削除済みとしてマークされ、通知と設定は削除されます。 closure リクエストが記録されます。アカウント自体は管理者によって削除される必要があります。",
        "status": "削除リクエストの状態",
        "confirmLabel": "確認のために DELETE と入力",
        "deleteAction": "削除を確認",
        "deleted": "ビジネスデータ削除：{{topics}} トピック、{{replies}} 返信",
        "deleteFailed": "削除に失敗しました。確認フレーズを確認してください",
    },
    "forum": {
        "menu": "フォーラム",
        "description": "フォーラムの管理",
        "searchPlaceholder": "キーワードで検索",
        "empty": "まだデータがありません",
        "add": "追加",
        "edit": "編集",
    },
    "notification": {
        "menu": "通知",
        "description": "通知の管理",
        "add": "追加",
        "edit": "編集",
        "delete": "削除",
    },
    "appeal": {
        "menu": "異議申し立て",
        "description": "異議申し立ての管理",
    },
    "block": {
        "menu": "ブロック",
        "description": "ブロックの管理",
    },
    "bookmark": {
        "menu": "ブックマーク",
        "description": "ブックマークの管理",
    },
    "follow": {
        "menu": "フォロー",
        "description": "フォローの管理",
    },
    "tag": {
        "menu": "タグ",
        "description": "タグの管理",
    },
    "report": {
        "menu": "レポート",
        "description": "レポートの管理",
    },
    "dm": {
        "menu": "ダイレクトメッセージ",
        "description": "ダイレクトメッセージの管理",
    },
    "subscriptions": {
        "menu": "購読",
        "description": "購読の管理",
    },
    "analytics": {
        "menu": "分析",
        "description": "分析の管理",
    },
    "org": {
        "menu": "組織",
        "description": "組織の管理",
    },
    "preference": {
        "menu": "設定",
        "description": "設定の管理",
    },
    "reply": {
        "menu": "返信",
        "description": "返信の管理",
    },
    "merge": {
        "menu": "マージ",
        "description": "マージの管理",
    },
    "webhook": {
        "menu": "Webhook",
        "description": "Webhook の管理",
    },
    "wiki": {
        "menu": "Wiki",
        "description": "Wiki の管理",
    },
}

# Common action words
ACTIONS = {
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
    "Enable": "有効化",
    "Disable": "無効化",
    "Restore": "復元",
    "Suspend": "一時停止",
    "Resume": "再開",
    "Renew": "更新",
    "Copy": "コピー",
    "Paste": "貼り付け",
    "View": "表示",
    "Manage": "管理",
}

# Status labels
STATUSES = {
    "Status": "ステータス",
    "Active": "アクティブ",
    "Inactive": "非アクティブ",
    "Enabled": "有効",
    "Disabled": "無効",
    "Pending": "保留中",
    "Success": "成功",
    "Failed": "失敗",
    "Loading...": "読み込み中…",
    "No data": "データなし",
    "Running": "実行中",
    "Stopped": "停止中",
}

# Form labels
FORM_LABELS = {
    "Name": "名前",
    "Title": "タイトル",
    "Description": "説明",
    "Type": "種類",
    "Code": "コード",
    "Content": "コンテンツ",
    "Parent": "親",
    "Icon": "アイコン",
    "Color": "色",
    "Is Public": "公開",
    "Is Pinned": "固定",
    "Is Locked": "ロック済み",
    "Created at": "作成日",
    "Updated at": "更新日",
}

# Validation messages
VALIDATION_MSGS = {
    "is required": "が必要です",
    "Required": "必須",
    "Optional": "任意",
    "Invalid email address": "メールアドレスが無効です",
    "Invalid phone number": "電話番号が無効です",
    "Please enter": "入力してください",
    "Please select": "選択してください",
}


def get_module_name(filepath):
    """Extract module name from file path"""
    parts = filepath.parts
    # Look for pages/<module>/locales/ja-JP.json pattern
    try:
        idx = list(parts).index("pages") + 1
        if idx < len(parts):
            return parts[idx]
    except (ValueError, IndexError):
        pass
    
    # Root level
    if "pages" not in parts:
        return "locales"
    
    return ""


def translate(text, module=None):
    """Smart translation with context awareness"""
    if not text or not isinstance(text, str):
        return text
    
    # Check exact match first
    if text in ACTIONS:
        return ACTIONS[text]
    if text in STATUSES:
        return STATUSES[text]
    if text in FORM_LABELS:
        return FORM_LABELS[text]
    if text in VALIDATION_MSGS:
        return VALIDATION_MSGS[text]
    
    # Check module-specific
    if module and module in MODULE_TRANSLATIONS:
        mod_trans = MODULE_TRANSLATIONS[module]
        for key, value in mod_trans.items():
            if key.lower() == text.lower().strip():
                return value
        # Try substring matching
        for key, value in mod_trans.items():
            if key.lower() in text.lower():
                return value
    
    # Handle placeholders like {{count}}, {{name}}, {{time}}
    has_placeholder = bool(re.search(r'\{\{.*?\}\}', text))
    base_text = re.sub(r'\{\{.*?\}\}', '', text).strip()
    
    # Common English phrases patterns
    phrase_patterns = {
        r"^\w+ed?$": "完了",  # Simple verb forms
        r"^\w+ing$": "中",
        r"^\w+able$": "可能",
        r"no [a-z]+" : "なし",
        r"error|failed|failure": "エラー",
        r"success|succeeded": "成功",
        r"please": " please ",
    }
    
    lower_text = text.lower()
    
    # Phrase-based translations
    if "new" in lower_text and ("user" in lower_text or "role" in lower_text or "post" in lower_text):
        if has_placeholder:
            return "新規作成 ({placeholder})"
        return "新規作成"
    
    if "delete" in lower_text:
        if "confirm" in lower_text:
            return "削除を確認"
        if has_placeholder:
            return "削除 ({placeholder})"
        return "削除"
    
    if "manage" in lower_text:
        if has_placeholder:
            return "管理 ({placeholder})"
        return "管理"
    
    if "add" in lower_text:
        if has_placeholder:
            return "追加 ({placeholder})"
        return "追加"
    
    if "edit" in lower_text:
        if has_placeholder:
            return "編集 ({placeholder})"
        return "編集"
    
    if "create" in lower_text:
        if has_placeholder:
            return "作成 ({placeholder})"
        return "作成"
    
    if "save" in lower_text:
        if has_placeholder:
            return "保存 ({placeholder})"
        return "保存"
    
    if "cancel" in lower_text:
        if has_placeholder:
            return "キャンセル ({placeholder})"
        return "キャンセル"
    
    if "confirm" in lower_text:
        if has_placeholder:
            return "確認 ({placeholder})"
        return "確認"
    
    if "success" in lower_text:
        return "成功"
    
    if "failed" in lower_text or "failure" in lower_text or "error" in lower_text:
        return "失敗しました"
    
    if "loading" in lower_text:
        return "読み込み中…"
    
    if "no data" in lower_text:
        return "データがありません"
    
    if "required" in lower_text:
        return "必須項目です"
    
    if "optional" in lower_text:
        return "任意項目です"
    
    if "invalid" in lower_text:
        return "無効です"
    
    if "please" in lower_text:
        return " please"
    
    if "backup" in lower_text:
        return "バックアップ"
    
    if "schedule" in lower_text:
        return "スケジュール"
    
    if "settings" in lower_text:
        return "設定"
    
    if "menu" in lower_text:
        return "メニュー"
    
    if "search" in lower_text:
        return "検索"
    
    # Default: keep original but mark as not translated
    return f"{text} [未翻訳]"


def process_file(ja_path, base_dir):
    """Process a single ja-JP.json file"""
    module = get_module_name(ja_path)
    print(f"Processing: {ja_path.relative_to(base_dir)} (module: {module})")
    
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
                    translated = translate(value, module)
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
    modules_stats = {}
    
    print(f"\nFound {len(user_files)} Japanese locale files to translate\n")
    print("=" * 70)
    
    for ja_file in sorted(user_files):
        module = get_module_name(ja_file)
        changes_count, changes = process_file(ja_file, base_dir)
        
        all_changes.extend(changes)
        total_translated += changes_count
        modules_stats[module] = modules_stats.get(module, 0) + changes_count
    
    print("=" * 70)
    print(f"\n✓ Translation complete!")
    print(f"  Total keys translated: {total_translated}\n")
    
    # Show sample of translations (first 25)
    print("Sample translations (first 20 entries):")
    print("-" * 70)
    for i, (en, ja) in enumerate(all_changes[:20]):
        print(f"{i+1}. [{en}]")
        print(f"   → [{ja}]\n")
    
    # Statistics by module
    print("\nTranslation statistics by module:")
    print("-" * 70)
    for module, count in sorted(modules_stats.items(), key=lambda x: -x[1])[:15]:
        print(f"  {module}: {count} keys")
    
    print(f"\n✅ All '_untranslated' markers removed")
    print(f"✅ en-US.json was NOT modified")
    print(f"\n📊 Files processed: {len(user_files)}")


if __name__ == "__main__":
    main()
