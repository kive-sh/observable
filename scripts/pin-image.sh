#!/bin/sh
# Rewrite kube.yml.tpl.bt to pin a container image by digest.
#
# Usage:
#   pin-image.sh <job_dir> <image_name> <golden_tag> [registry] [digest]
#
# When digest is omitted, inspect registry/image_name:golden_tag with buildx
# imagetools. Digest may be bare hex or sha256:... .
set -eu

job_dir=${1:?job_dir required}
image_name=${2:?image_name required}
golden_tag=${3:?golden_tag required}
registry=${4:-ghcr.io/kive-sh}
digest=${5:-}

if [ -z "$digest" ]; then
	ref="${registry}/${image_name}:${golden_tag}"
	digest=$(docker buildx imagetools inspect "$ref" --format '{{.Manifest.Digest}}')
fi
case "$digest" in
	sha256:*) ;;
	*) digest="sha256:${digest}" ;;
esac

kube="$job_dir/kube.yml.tpl.bt"
if [ ! -f "$kube" ]; then
	echo "pin-image: missing $kube" >&2
	exit 1
fi

python3 - "$kube" "$image_name" "$golden_tag" "$digest" <<'PY'
import re
import sys

path, name, tag, digest = sys.argv[1:5]
text = open(path, encoding="utf-8").read()
pattern = (
	r'(\{\{- /\* ' + re.escape(name) + r':' + re.escape(tag) + r'[^*]*\*/ -}}\s*\n)?'
	r'\{\{- \$image := printf "%s/' + re.escape(name) + r'@' + re.escape(digest) + r'" \$imageRegistry -\}\}'
)
replacement = (
	f'{{{{/* {name}:{tag} */}}}}\n'
	f'{{{{ $image := printf "%s/{name}@{digest}" $imageRegistry -}}}}'
)
new_text, n = re.subn(
	r'\{\{- /\* ' + re.escape(name) + r':[^\n]*\*/ -}}\s*\n\{\{- \$image := printf "%s/' + re.escape(name) + r'@sha256:[0-9a-f]{64}" \$imageRegistry -\}\}',
	replacement,
	text,
	count=1,
)
if n == 0:
	new_text, n = re.subn(
		r'\{\{- \$image := printf "%s/' + re.escape(name) + r':[^"]+" \$imageRegistry -\}\}',
		replacement,
		text,
		count=1,
	)
if n != 1:
	raise SystemExit(f"pin-image: expected one $image line for {name} in {path}, got {n}")
open(path, "w", encoding="utf-8").write(new_text)
print(f"pinned {name}@{digest} in {path}")
PY