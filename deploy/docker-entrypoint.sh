#!/bin/sh
set -e

mkdir -p /data/gitfox-community

for f in prod.env prod.yaml; do
  if [ -d "/data/gitfox-community/$f" ]; then
    rm -rf "/data/gitfox-community/$f"
  fi
  if [ ! -f "/data/gitfox-community/$f" ]; then
    cp "/app/defaults/$f" "/data/gitfox-community/$f"
  fi
done

# 每个安装生成独立的流水线认证密码；仅在缺失或仍为已公开旧默认值时生成。
ENV_FILE="/data/gitfox-community/prod.env"
LEGACY_PIPELINE_AUTH_PASSWORD_SHA256="24825f1a70b6b4833a7782b2d98912cd9edd9ae5d3c604f4e1e24c889a600cdb"
if [ -z "${GITFOX_PIPELINE_AUTH_PASSWORD:-}" ]; then
  current_password=$(sed -n 's/^[[:space:]]*\(export[[:space:]][[:space:]]*\)\?GITFOX_PIPELINE_AUTH_PASSWORD=[[:space:]]*//p' "$ENV_FILE" | tail -n 1)
  current_password_sha256=""
  if [ -n "$current_password" ]; then
    current_password_sha256=$(printf '%s' "$current_password" | sha256sum | cut -d' ' -f1)
  fi
  if [ -z "$current_password" ] || [ "$current_password_sha256" = "$LEGACY_PIPELINE_AUTH_PASSWORD_SHA256" ]; then
    new_password=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
    tmp_file=$(mktemp)
    grep -v '^[[:space:]]*\(export[[:space:]][[:space:]]*\)\?GITFOX_PIPELINE_AUTH_PASSWORD=' "$ENV_FILE" > "$tmp_file" || true
    printf '\nGITFOX_PIPELINE_AUTH_PASSWORD=%s\n' "$new_password" >> "$tmp_file"
    cat "$tmp_file" > "$ENV_FILE"
    rm -f "$tmp_file"
  fi
fi

chmod 600 "$ENV_FILE" 2>/dev/null || true

exec /app/gitfox "$@"
