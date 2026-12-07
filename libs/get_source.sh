#!/usr/bin/env bash
set -euo pipefail
source libs/get_source_env.sh

fetch_pinned() {
  local dir="$1" url="$2" revision="$3" ref="$4"
  if [ ! -d "$dir/.git" ]; then
    git init -q "$dir"
    git -C "$dir" remote add origin "$url"
  fi
  if ! git -C "$dir" cat-file -e "$revision^{commit}" 2>/dev/null; then
    git -C "$dir" fetch --depth 1 "$url" "$ref"
  fi
  git -C "$dir" checkout -q --detach "$revision"
  [ "$(git -C "$dir" rev-parse HEAD)" = "$revision" ]
}
fetch_pinned ../sing-box-upstream https://github.com/SagerNet/sing-box.git "$COMMIT_SING_BOX" "refs/tags/v$SING_BOX_VERSION"
fetch_pinned ../libneko https://github.com/MatsuriDayo/libneko.git "$COMMIT_LIBNEKO" "$COMMIT_LIBNEKO"
