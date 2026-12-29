#!/usr/bin/env bash
set -euo pipefail

REPO="KOPElan/mingyue"
VERSION="${MINGYUE_VERSION:-latest}"
INSTALL_ARGS=()

# Match the CLI's locale precedence and Web locale aliases.
normalize_language() {
  local value="${1,,}"
  value="${value%%[.@]*}"
  case "${value//_/-}" in
    en|en-*) echo en-US ;;
    zh-tw|zh-hk|zh-mo|zh-hant*) echo zh-TW ;;
    zh|zh-cn|zh-sg|zh-hans*) echo zh-CN ;;
    *) return 1 ;;
  esac
}
language=$(normalize_language "${MINGYUE_LANG:-${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}}" || echo zh-CN)

# Arguments are translated literals. Never interpolate user input as a format.
say() {
  case "$language" in
    zh-TW) printf '%s\n' "$2" ;;
    en-US) printf '%s\n' "$3" ;;
    *) printf '%s\n' "$1" ;;
  esac
}

fail() {
  say "错误：$1" "錯誤：$2" "Error: $3" >&2
  exit 1
}

usage() {
  say "MingYue 一键安装 / 升级" "MingYue 安裝 / 升級" "Install or upgrade MingYue"
  echo
  echo "  curl -fsSL https://raw.githubusercontent.com/$REPO/main/install.sh | sudo bash"
  echo "  curl -fsSL https://raw.githubusercontent.com/$REPO/main/install.sh | sudo bash -s -- --lang $language"
  echo
  say "选项" "選項" "Options"
  option --lang '<locale>' "$(say '选择语言' '選擇語言' 'Language') (zh-CN, zh-TW, en-US)"
  option --version '<tag>' "$(say '指定安装版本，默认 latest' '指定安裝版本，預設 latest' 'Release tag (default latest)')"
  option --listen '<addr>' "$(say '监听地址（首次默认 :7070，升级保留）' '監聽位址（首次預設 :7070，升級保留）' 'Listen address (initial default :7070, preserved on upgrade)')"
  option --user '<username>' "$(say '首次安装指定 Web 服务用户，升级沿用原用户' '首次安裝指定 Web 服務使用者，升級沿用原使用者' 'Web service account for the first install, preserved on upgrade')"
  option --allow-terminal-sudo '' "$(say '允许网页终端输入密码执行 sudo（默认关闭）' '允許網頁終端機輸入密碼執行 sudo（預設關閉）' 'Allow password-based sudo in the web terminal (off by default)')"
  option '-h, --help' '' "$(say '显示帮助' '顯示說明' 'Show help')"
}

option() {
  printf '  %-24s %s\n' "$1 $2" "$3"
}

show_help=false
while [[ $# -gt 0 ]]; do
  case "$1" in
    --lang|--lang=*)
      if [[ "$1" == --lang ]]; then
        [[ $# -ge 2 ]] || fail "--lang 缺少参数" "--lang 缺少參數" "--lang requires a value"
        requested="$2"
        shift 2
      else
        requested="${1#*=}"
        shift
      fi
      if selected=$(normalize_language "$requested"); then
        language="$selected"
      else
        fail "语言无效，请使用 zh-CN、zh-TW 或 en-US" "語言無效，請使用 zh-CN、zh-TW 或 en-US" "Unsupported language. Use zh-CN, zh-TW or en-US"
      fi
      ;;
    --version|--listen|--user)
      [[ $# -ge 2 ]] || fail "$1 缺少参数" "$1 缺少參數" "$1 requires a value"
      if [[ "$1" == --version ]]; then
        VERSION="$2"
      else
        INSTALL_ARGS+=("$1" "$2")
      fi
      shift 2
      ;;
    -h|--help) show_help=true; shift ;;
    *) INSTALL_ARGS+=("$1"); shift ;;
  esac
done
if "$show_help"; then
  usage
  exit 0
fi

if [[ "$(uname -s)" != "Linux" ]]; then
  fail "MingYue 仅支持 Linux。" "MingYue 僅支援 Linux。" "MingYue requires Linux."
fi

arch=$(uname -m)
case "$arch" in
  x86_64|amd64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) fail "不支持的架构 $arch（仅支持 amd64 / arm64）" "不支援的架構 $arch（僅支援 amd64 / arm64）" "Unsupported architecture $arch (expected amd64 or arm64)" ;;
esac

if [[ "$VERSION" == "latest" ]]; then
  BASE_URL="https://github.com/${REPO}/releases/latest/download"
else
  BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
fi

ASSET="mingyue-linux-${ARCH}"
TMP_DIR="$(mktemp -d -t mingyue-install.XXXXXX)"
trap 'rm -rf "$TMP_DIR"' EXIT

say "==> 正在下载 $ASSET ($VERSION)..." "==> 正在下載 $ASSET ($VERSION)..." "==> Downloading $ASSET ($VERSION)..."
curl -fL --progress-bar "${BASE_URL}/${ASSET}" -o "${TMP_DIR}/${ASSET}" ||
  fail "下载失败" "下載失敗" "Download failed"

if command -v sha256sum >/dev/null 2>&1; then
  if curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "${TMP_DIR}/SHA256SUMS.txt" 2>/dev/null; then
    say "==> 正在校验 SHA256..." "==> 正在驗證 SHA256..." "==> Verifying SHA256..."
    (cd "$TMP_DIR" && sha256sum -c --ignore-missing SHA256SUMS.txt) ||
      fail "校验失败" "驗證失敗" "Checksum verification failed"
  else
    say "警告：无法下载 SHA256SUMS.txt，将继续安装未经校验的文件。" \
        "警告：無法下載 SHA256SUMS.txt，將繼續安裝未經驗證的檔案。" \
        "Warning: could not download SHA256SUMS.txt. Continuing without checksum verification." >&2
  fi
else
  say "警告：找不到 sha256sum，将继续安装未经校验的文件。" \
      "警告：找不到 sha256sum，將繼續安裝未經驗證的檔案。" \
      "Warning: sha256sum was not found. Continuing without checksum verification." >&2
fi

chmod +x "${TMP_DIR}/${ASSET}"
say "==> 正在安装并注册服务..." "==> 正在安裝並註冊服務..." "==> Installing and registering services..."
# Older releases ignore the environment variable but would reject a new flag.
if [[ "$EUID" -eq 0 ]]; then
  MINGYUE_LANG="$language" "$TMP_DIR/$ASSET" install "${INSTALL_ARGS[@]}"
else
  sudo env MINGYUE_LANG="$language" "$TMP_DIR/$ASSET" install "${INSTALL_ARGS[@]}"
fi

echo
say "✔ MingYue 安装/升级完成！" "✔ MingYue 安裝/升級完成！" "✔ MingYue installation or upgrade complete."
say "  体检命令: mingyue doctor" "  體檢指令: mingyue doctor" "  Health check: mingyue doctor"
say "  特权模块: sudo mingyue feature list" "  特權模組: sudo mingyue feature list" "  Privileged modules: sudo mingyue feature list"
