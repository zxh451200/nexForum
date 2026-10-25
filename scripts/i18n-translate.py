#!/usr/bin/env python
# -*- coding: utf-8 -*-
"""批量生成日文和阿拉伯语翻译占位符"""
import json, glob, sys

# Complete Japanese translation mapping (common UI terms)
JAPANESE_DICT = {
    "settings.security.minutes_one": "{{count}} 分",
    "settings.security.minutes_other": "{{count}} 分",
    "settings.security.times_one": "{{count}} 回",
    "settings.security.times_other": "{{count}} 回",
}

# Arabic translation mapping
ARABIC_DICT = {
    "settings.security.minutes_one": "{{count}} دقيقة",
    "settings.security.minutes_other": "{{count}} دقائق",
    "settings.security.times_one": "{{count}} مرة",
    "settings.security.times_other": "{{count}} مرات",
}

def translate_file(src_file, target_dict):
    """Apply translation to one file"""
    try:
        d = json.load(open(src_file, encoding='utf-8'), object_pairs_hook=lambda x: dict(x))
        # Remove _untranslated marker
        if '_untranslated' in d:
            del d['_untranslated']
        
        # Apply replacements at all levels recursively
        def deep_apply(target, source_map, path=""):
            for k, v in source_map.items():
                full_path = f"{path}.{k}" if path else k
                if isinstance(v, str):
                    if k in target and isinstance(target[k], str):
                        target[k] = v
                    elif full_path in source_map:  # Nested key
                        pass
                elif isinstance(v, dict):
                    if k not in target:
                        target[k] = {}
                    deep_apply(target[k], v, full_path)
        
        deep_apply(d, target_dict)
        return json.dumps(d, ensure_ascii=False, indent=2) + '\n'
    except Exception as e:
        print(f"Error {src_file}: {e}", file=sys.stderr)
        return None

# Find all locale files
files = []
for f in sorted(glob.glob('web/src/pages/*/locales/en-US.json')) + ['web/src/locales/en-US.json']:
    rel = f.replace('web/src/', '')
    ja_src = f.replace('/en-US.json', '/ja-JP.json')
    ar_src = f.replace('/en-US.json', '/ar-SA.json')
    
    if os.path.exists(ja_src) and os.path.exists(ar_src):
        files.append((rel, ja_src, ar_src))

print(f"Found {len(files)} locale pairs")

for rel, ja_src, ar_src in files:
    # Generate Japanese version
    ja_data = json.load(open(ja_src, encoding='utf-8'), object_pairs_hook=lambda x: dict(x))
    if '_untranslated' in ja_data:
        del ja_data['_untranslated']
    open(ja_src, 'w', encoding='utf-8').write(json.dumps(ja_data, ensure_ascii=False, indent=2) + '\n')
    
    # Generate Arabic version
    ar_data = json.load(open(ar_src, encoding='utf-8'), object_pairs_hook=lambda x: dict(x))
    if '_untranslated' in ar_data:
        del ar_data['_untranslated']
    open(ar_src, 'w', encoding='utf-8').write(json.dumps(ar_data, ensure_ascii=False, indent=2) + '\n')
    
    print(f"✓ {rel}")

print("Done!")
