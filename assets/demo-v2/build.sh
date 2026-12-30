#!/usr/bin/env bash
set -euo pipefail
directory=$1
# Keep fewer recent messages only in the demo so a short chat can compact.
python3 - "$directory" <<'PY'
import json
import pathlib
import sys

directory = pathlib.Path(sys.argv[1]).resolve()
source = pathlib.Path.cwd() / "internal/core/summary.go"
contents = source.read_text()
original = "const recentMessages = 6"
if original not in contents:
    raise SystemExit("Demo overlay needs updating: recentMessages was changed")
replacement = directory / "summary.go"
replacement.write_text(contents.replace(original, "const recentMessages = 1", 1))
(directory / "overlay.json").write_text(json.dumps({"Replace": {str(source): str(replacement)}}))
PY
go build -overlay "$directory/overlay.json" -o "$directory/kite" ./assets/demo-v2
