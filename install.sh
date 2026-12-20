#!/usr/bin/env bash
set -euo pipefail

REPO="KOPElan/mingyue"
VERSION="${MINGYUE_VERSION:-latest}"
LISTEN_ARG=""
INSTALL_ARGS=()

usage() {
  cat <<'EOF'
MingYue 一键安装 / 升级脚本

用法:
  curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
  curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- [选项]

选项:
  --version <tag>          指定安装版本（例如 v3.0.0），默认安装 latest
  --listen <addr>          自定义监听地址（默认 :7070）
  --user <username>        指定 Web 服务绑定的普通宿主用户（root 登录时推荐使用）
  --allow-terminal-sudo    允许网页终端内手输系统密码执行 sudo（默认关闭）
  -h, --help               显示帮助信息
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      [[ $# -ge 2 ]] || { echo "错误: --version 缺少参数" >&2; exit 1; }
      VERSION="$2"
      shift 2
      ;;
    --listen)
      [[ $# -ge 2 ]] || { echo "错误: --listen 缺少参数" >&2; exit 1; }
      LISTEN_ARG="$2"
      INSTALL_ARGS+=("$1" "$2")
      shift 2
      ;;
    --user)
      [[ $# -ge 2 ]] || { echo "错误: --user 缺少参数" >&2; exit 1; }
      INSTALL_ARGS+=("$1" "$2")
      shift 2
      ;;
    --allow-terminal-sudo)
      INSTALL_ARGS+=("$1")
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      INSTALL_ARGS+=("$1")
      shift
      ;;
  esac
done

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "错误: MingYue 仅支持 Linux 系统。" >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "错误: 暂不支持的 CPU 架构: $(uname -m)（仅支持 amd64 / arm64）" >&2
    exit 1
    ;;
esac

if [[ "$VERSION" == "latest" ]]; then
  BASE_URL="https://github.com/${REPO}/releases/latest/download"
else
  BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
fi

ASSET="mingyue-linux-${ARCH}"
TMP_DIR="$(mktemp -d -t mingyue-install.XXXXXX)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "==> 正在下载 ${ASSET} (${VERSION})..."
curl -fL --progress-bar "${BASE_URL}/${ASSET}" -o "${TMP_DIR}/${ASSET}"

if command -v sha256sum >/dev/null 2>&1; then
  if curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "${TMP_DIR}/SHA256SUMS.txt" 2>/dev/null; then
    echo "==> 正在校验 SHA256..."
    (cd "$TMP_DIR" && sha256sum -c --ignore-missing SHA256SUMS.txt)
  fi
fi

chmod +x "${TMP_DIR}/${ASSET}"

echo "==> 正在执行安装与服务注册..."
if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
  "${TMP_DIR}/${ASSET}" install "${INSTALL_ARGS[@]}"
else
  sudo "${TMP_DIR}/${ASSET}" install "${INSTALL_ARGS[@]}"
fi

PORT="${LISTEN_ARG##*:}"
if [[ -z "$PORT" || "$PORT" == "$LISTEN_ARG" && "$LISTEN_ARG" != *:* ]]; then
  PORT="7070"
fi

echo ""
echo "✔ MingYue 安装/升级完成！"
echo "  访问地址: http://<服务器IP>:${PORT}"
echo "  体检命令: mingyue doctor"
echo "  特权模块: sudo mingyue feature list"
