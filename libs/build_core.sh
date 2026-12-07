#!/usr/bin/env bash
set -euo pipefail
source libs/get_source_env.sh
source libs/env_deploy.sh

output="${1:?usage: libs/build_core.sh /absolute/path/to/nekobox_core}"
core="$(cd ../sing-box-upstream && pwd -P)"
libneko="$(cd ../libneko && pwd -P)"
test "$(git -C "$core" rev-parse HEAD)" = "$COMMIT_SING_BOX"
test "$(git -C "$libneko" rev-parse HEAD)" = "$COMMIT_LIBNEKO"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export GOWORK="$work/go.work"
(
  cd "$work"
  go work init "$core" "$SRC_ROOT/go" "$libneko"
  go work edit -replace="github.com/matsuridayo/libneko@v1.0.0=$libneko"
)
python3 - "$core" "$SRC_ROOT" "$work/overlay.json" <<'PY'
import json, sys
with open(sys.argv[3], "w", encoding="utf-8") as f:
    json.dump({"Replace": {sys.argv[1] + "/cmd/sing-box/main.go": sys.argv[2] + "/go/cli/main.go.in"}}, f)
PY

# Use the official release feature set and pure-Go build for desktop targets.
tags="$(cat "$core/release/DEFAULT_BUILD_TAGS")"
if [ "$(go env GOOS)" = windows ]; then
  tags="$(cat "$core/release/DEFAULT_BUILD_TAGS_WINDOWS")"
else
  tags="$tags,with_purego"
fi
(
  cd "$core"
  CGO_ENABLED=0 go build -trimpath -overlay "$work/overlay.json" -tags "$tags" \
    -ldflags "$(cat release/LDFLAGS) -s -w -X github.com/sagernet/sing-box/constant.Version=$SING_BOX_VERSION -X github.com/matsuridayo/libneko/neko_common.Version_neko=$version_standalone" \
    -o "$output" ./cmd/sing-box
)
