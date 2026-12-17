from pathlib import Path

# 対象フォルダ（"." はこのスクリプトがあるフォルダ。必要ならパスを指定）
TARGET_DIR = Path(".")

# 先頭に付ける接頭辞
PREFIX = "XX_YY_"

# 対象末尾と置換ルール（長いものから順に判定・適用）
SUFFIX_MAP = {
    ".live_chat_parsed_chat.txt": "_parsed_chat.txt",
    ".ja_lrc.txt": "_lrc.txt",
}

# True: 変更予定の表示のみ / False: 実際にリネームを実行
DRY_RUN = True

def build_new_name(filename: str) -> str | None:
    # 対象末尾のいずれにも一致しない場合は None を返して対象外とする
    matched_suffix = next(
        (s for s in SUFFIX_MAP if filename.endswith(s)),
        None,
    )
    if matched_suffix is None:
        return None

    base_without_suffix = filename[: -len(matched_suffix)]
    new_name = base_without_suffix + SUFFIX_MAP[matched_suffix]

    # すでに PREFIX が付いている場合は二重付与を防ぐ
    if not new_name.startswith(PREFIX):
        new_name = PREFIX + new_name

    return new_name


def main() -> None:
    if not TARGET_DIR.exists() or not TARGET_DIR.is_dir():
        print(f"フォルダが見つかりません: {TARGET_DIR}")
        return

    renamed_count = 0
    for entry in sorted(TARGET_DIR.iterdir(), key=lambda p: p.name):
        if not entry.is_file():
            continue

        old_name = entry.name
        new_name = build_new_name(old_name)

        if new_name is None or old_name == new_name:
            continue

        target_path = entry.with_name(new_name)
        if target_path.exists():
            print(f"[SKIP: 衝突] {old_name} -> {new_name}")
            continue

        if DRY_RUN:
            print(f"[DRY-RUN] {old_name}  ==>  {new_name}")
        else:
            entry.rename(target_path)
            print(f"[RENAMED] {old_name}  ==>  {new_name}")

        renamed_count += 1

    print(f"\n完了: {renamed_count} 件対象")


if __name__ == "__main__":
    main()