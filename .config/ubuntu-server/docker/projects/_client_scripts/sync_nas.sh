#!/usr/bin/env bash
# Usage: sync_nas.sh [options] <operation> [target-dir | date-prefix]
#   operation:  init | dryrun | run | check | grep | tail | ls
#   -t <n>  --transfers の値 (デフォルト: 2)
#   -m <n>  --multi-thread-streams の値 (デフォルト: 2)
#   -n <n>  nice -n の値 (デフォルト: 指定なし、省略時は nice なし)
#   --src-base <path> コピー元のベースディレクトリ
#   --dst-base <path> コピー先のベースディレクトリ
#   --log-file <path> ログファイル
set -euo pipefail

# ── デフォルト値 ─────────────────────────────────────────
TRANSFERS=2
MULTI_THREAD_STREAMS=2
CHECKERS=1
NICE_VAL=""
SRC_BASE=""
DST_BASE=""
LOG_FILE=""

# ── オプション解析 ────────────────────────────────────────
while [[ $# -gt 0 ]]; do
  case "$1" in
    -t|-m|-n|--src-base|--dst-base|--log-file)
      if [[ $# -lt 2 || -z "$2" ]] || { [[ "$2" == -* ]] && ! { [[ "$1" == -n && "$2" =~ ^-[0-9]+$ ]]; }; }; then
        echo "Error: $1 には値が必要です" >&2
        exit 1
      fi
      case "$1" in
        -t) TRANSFERS="$2" ;;
        -m) MULTI_THREAD_STREAMS="$2" ;;
        -n) NICE_VAL="$2" ;;
        --src-base) SRC_BASE="$2" ;;
        --dst-base) DST_BASE="$2" ;;
        --log-file) LOG_FILE="$2" ;;
      esac
      shift 2
      ;;
    -t?*) TRANSFERS="${1#-t}"; shift ;;
    -m?*) MULTI_THREAD_STREAMS="${1#-m}"; shift ;;
    -n?*) NICE_VAL="${1#-n}"; shift ;;
    --) shift; break ;;
    -*) echo "Error: 不明なオプション: $1" >&2; exit 1 ;;
    *) break ;;
  esac
done

# ── 設定 ────────────────────────────────────────────────
OPERATION="${1:-}"
TARGET_DIR="${2:-}"
SRC="${SRC_BASE}/${TARGET_DIR}"
DST="${DST_BASE}/${TARGET_DIR}"
# nice コマンドプレフィックス (NICE_VAL が空なら素の rclone)
if [[ -n "${NICE_VAL}" ]]; then
  RCLONE_CMD=(nice -n "${NICE_VAL}" rclone)
else
  RCLONE_CMD=(rclone)
fi

RCLONE_COMMON_OPTS=(
  --progress
  --checksum
  --log-file="${LOG_FILE}"
  -v
  --bwlimit="30M"
  --transfers="${TRANSFERS}"
  --checkers="${CHECKERS}"
  --multi-thread-streams="${MULTI_THREAD_STREAMS}"
)
# ────────────────────────────────────────────────────────

usage() {
  cat <<EOF
Usage: $0 [options] <operation> [target-dir | date-prefix]

Options:
  -t <n>  --transfers の値 (デフォルト: 2)
  -m <n>  --multi-thread-streams の値 (デフォルト: 2)
  -n <n>  nice -n の値 (デフォルト: 指定なし、省略時は nice なし)
  --src-base <path>  コピー元のベースディレクトリ
  --dst-base <path>  コピー先のベースディレクトリ
  --log-file <path>  ログファイル

Operations:
  init    コピー先ディレクトリの作成・権限設定
  dryrun  ドライラン (rclone copy --dry-run)
  run     本番コピー (rclone copy) + chown/chmod
  check   整合性確認 (rclone check --one-way)
  grep    ログから ERROR/NOTICE を抽出
  tail    ログ末尾 10 行を表示
  ls      SRC_BASE と DST_BASE の内容を表示

必須オプション:
  init         --dst-base
  dryrun, run  --src-base --dst-base --log-file
  check, ls    --src-base --dst-base
  grep, tail   --log-file

target-dir: 対象ディレクトリ名 ※ init/dryrun/run/check は必須
           ※ grep/tail/ls には不要

grep の date-prefix:
  ログ行の先頭タイムスタンプに対する絞り込み文字列
  例: "2026/03/10 07:"  → 特定の時刻帯
      "2026/03/10"      → その日すべて
  省略すると日時フィルタなしで全件抽出

Example:
  $0 --src-base /path/to/source --dst-base /path/to/destination --log-file /path/to/rclone.log dryrun 841_VIDEO
  $0 --src-base /path/to/source --dst-base /path/to/destination --log-file /path/to/rclone.log -t 8 -m 8 run 841_VIDEO
  $0 --dst-base /path/to/destination init 841_VIDEO
  $0 --log-file /path/to/rclone.log tail
EOF
  exit 1
}

op_init() {
  echo "==> [init] ディレクトリ作成・権限設定: ${DST}"
  sudo mkdir -p "${DST}"
  sudo chown -R 1000:1000 "${DST}"
  sudo find "${DST}" -type d -exec chmod 755 {} +
  echo "Done: init"
}

op_dryrun() {
  echo "==> [dryrun] ドライラン: ${SRC} → ${DST}"
  echo "    transfers=${TRANSFERS}, checkers=${CHECKERS}, multi-thread-streams=${MULTI_THREAD_STREAMS}, nice=${NICE_VAL:-none}"
  "${RCLONE_CMD[@]}" copy "${SRC}" "${DST}" \
    "${RCLONE_COMMON_OPTS[@]}" \
    --dry-run
  echo "Done: dryrun"
}

op_run() {
  echo "==> [run] 本番コピー: ${SRC} → ${DST}"
  echo "    transfers=${TRANSFERS}, checkers=${CHECKERS}, multi-thread-streams=${MULTI_THREAD_STREAMS}, nice=${NICE_VAL:-none}"

  "${RCLONE_CMD[@]}" copy "${SRC}" "${DST}" \
    "${RCLONE_COMMON_OPTS[@]}"

  echo ""
  echo "==> [run] chown -R 1000:1000 ${DST}"
  sudo chown -R 1000:1000 "${DST}"
  echo ""
  echo "==> [run] chmod 755 (ディレクトリ): ${DST}"
  sudo find "${DST}" -type d -exec chmod 755 {} +
  echo "Done: run"
}

op_check() {
  echo "==> [check] 整合性確認: ${SRC} → ${DST}"
  echo "    transfers=${TRANSFERS}, checkers=${CHECKERS}, multi-thread-streams=${MULTI_THREAD_STREAMS}, nice=${NICE_VAL:-none}"
  "${RCLONE_CMD[@]}" check "${SRC}" "${DST}" \
    --one-way \
    --transfers "${TRANSFERS}" \
    --checkers "${CHECKERS}" \
    --multi-thread-streams "${MULTI_THREAD_STREAMS}" \
    --progress
  echo "Done: check"
}

op_grep() {
  local date_prefix="${1:-}"
  if [[ -n "${date_prefix}" ]]; then
    echo "==> [grep] ERROR/NOTICE 抽出 (${LOG_FILE}, フィルタ: \"${date_prefix}\")"
    grep -E "ERROR|NOTICE" "${LOG_FILE}" \
      | grep -v "dry-run is set" \
      | grep -vE 'NOTICE:.*\.config/rclone/rclone\.conf" not found - using defaults$' \
      | grep "${date_prefix}" \
      || echo "(該当行なし)"
  else
    echo "==> [grep] ERROR/NOTICE 抽出 (${LOG_FILE}, 日時フィルタなし)"
    grep -E "ERROR|NOTICE" "${LOG_FILE}" \
      | grep -v "dry-run is set" \
      | grep -vE 'NOTICE:.*\.config/rclone/rclone\.conf" not found - using defaults$' \
      || echo "(該当行なし)"
  fi
}

op_tail() {
  echo "==> [tail] ログ末尾 10 行 (${LOG_FILE})"
  tail -n 10 "${LOG_FILE}"
}

op_ls() {
  echo "==> [ls] SRC_BASE: ${SRC_BASE}"
  ls -a --color=auto "${SRC_BASE}"
  echo ""
  echo "==> [ls] DST_BASE: ${DST_BASE}"
  ls -a --color=auto "${DST_BASE}"
}

# ── エントリポイント ──────────────────────────────────────
if [[ -z "${OPERATION}" ]]; then
  usage
fi

# target-dir が必要な operation では第2引数を必須チェック
case "${OPERATION}" in
  init|dryrun|run|check)
    if [[ -z "${TARGET_DIR}" ]]; then
      echo "Error: target-dir が指定されていません" >&2
      usage
    fi
    ;;
esac

# サブコマンドが使用する設定だけを必須とする
case "${OPERATION}" in
  dryrun|run|check|ls)
    : "${SRC_BASE:?Error: --src-base でコピー元のベースディレクトリを指定してください}"
    ;;
esac
case "${OPERATION}" in
  init|dryrun|run|check|ls)
    : "${DST_BASE:?Error: --dst-base でコピー先のベースディレクトリを指定してください}"
    ;;
esac
case "${OPERATION}" in
  dryrun|run|grep|tail)
    : "${LOG_FILE:?Error: --log-file でログファイルを指定してください}"
    ;;
esac

case "${OPERATION}" in
  init)   op_init              ;;
  dryrun) op_dryrun            ;;
  run)    op_run               ;;
  check)  op_check             ;;
  grep)   op_grep "${2:-}"     ;;
  tail)   op_tail              ;;
  ls)     op_ls                ;;
  *)
    echo "Error: 不明な operation: '${OPERATION}'" >&2
    usage
    ;;
esac
