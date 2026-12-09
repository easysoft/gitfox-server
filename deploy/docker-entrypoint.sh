#!/bin/sh
set -e

# 追加一行 env 配置；仅在文件末尾缺少换行时补一个换行，避免反复追加产生空行。
append_env_line() {
  file=$1
  line=$2

  if [ -s "$file" ] && [ -n "$(tail -c 1 "$file")" ]; then
    printf '\n' >> "$file"
  fi

  printf '%s\n' "$line" >> "$file"
}

# 安装根目录：优先使用环境变量，默认与 prod.env 保持一致。
WORKSPACE_DIR="${GITFOX_WORKSPACE_ROOT_DIR:-/data/gitfox-community}"
[ "$WORKSPACE_DIR" = "/" ] || WORKSPACE_DIR="${WORKSPACE_DIR%/}"

case "$WORKSPACE_DIR" in
  /*) ;;
  *)
    echo "GITFOX_WORKSPACE_ROOT_DIR must be an absolute path: $WORKSPACE_DIR" >&2
    exit 1
    ;;
esac

mkdir -p "$WORKSPACE_DIR"

for f in prod.env prod.yaml; do
  if [ -d "$WORKSPACE_DIR/$f" ]; then
    rm -rf "$WORKSPACE_DIR/$f"
  fi
  if [ ! -f "$WORKSPACE_DIR/$f" ]; then
    cp "/app/defaults/$f" "$WORKSPACE_DIR/$f"
  fi
done

ENV_FILE="$WORKSPACE_DIR/prod.env"

# 让 prod.env 中的工作目录与实际运行目录保持一致。
workspace_tmp_file=$(mktemp)
grep -v '^[[:space:]]*\(export[[:space:]][[:space:]]*\)\?GITFOX_WORKSPACE_ROOT_DIR=' "$ENV_FILE" > "$workspace_tmp_file" || true
append_env_line "$workspace_tmp_file" "GITFOX_WORKSPACE_ROOT_DIR=$WORKSPACE_DIR"
cat "$workspace_tmp_file" > "$ENV_FILE"
rm -f "$workspace_tmp_file"

# 每个安装生成独立的流水线认证密码；仅在缺失或仍为已公开旧默认值时生成。
LEGACY_PIPELINE_AUTH_PASSWORD_SHA256="24825f1a70b6b4833a7782b2d98912cd9edd9ae5d3c604f4e1e24c889a600cdb"
if [ -z "${GITFOX_PIPELINE_AUTH_PASSWORD:-}" ]; then
  current_password=$(sed -n 's/^[[:space:]]*\(export[[:space:]][[:space:]]*\)\?GITFOX_PIPELINE_AUTH_PASSWORD=[[:space:]]*//p' "$ENV_FILE" | tail -n 1)
  current_password_sha256=""
  if [ -n "$current_password" ]; then
    current_password_sha256=$(printf '%s' "$current_password" | sha256sum | cut -d' ' -f1)
  fi
  if [ -z "$current_password" ] || [ "$current_password_sha256" = "$LEGACY_PIPELINE_AUTH_PASSWORD_SHA256" ]; then
    new_password=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
    password_tmp_file=$(mktemp)
    grep -v '^[[:space:]]*\(export[[:space:]][[:space:]]*\)\?GITFOX_PIPELINE_AUTH_PASSWORD=' "$ENV_FILE" > "$password_tmp_file" || true
    append_env_line "$password_tmp_file" "GITFOX_PIPELINE_AUTH_PASSWORD=$new_password"
    cat "$password_tmp_file" > "$ENV_FILE"
    rm -f "$password_tmp_file"
  fi
fi

chmod 600 "$ENV_FILE" 2>/dev/null || true

# CMD 默认是 ["server"]，这里补上实际的绝对配置路径。
if [ "$#" -eq 1 ] && [ "$1" = "server" ]; then
  set -- server "$WORKSPACE_DIR/prod"
fi

exec /app/gitfox "$@"
