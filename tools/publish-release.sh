#!/usr/bin/env bash
# Publishes a Gitee release and uploads the packages in dist/.
#
#   GITEE_TOKEN=xxxxxxx tools/publish-release.sh 1.0.0
#
# Needs a Gitee personal access token with the "projects" scope: 设置 → 私人令牌.
# A password does not work here — the API only accepts tokens.
set -euo pipefail

version="${1:-1.0.0}"
: "${GITEE_TOKEN:?set GITEE_TOKEN to a Gitee personal access token}"
owner="${GITEE_OWNER:-zhaogl17}"
repo="${GITEE_REPO:-mygoclip}"
api="https://gitee.com/api/v5/repos/$owner/$repo"
root="$(cd "$(dirname "$0")/.." && pwd)"
notes="$root/docs/RELEASE-$version.md"

if [ ! -f "$notes" ]; then
	echo "missing release notes: $notes" >&2
	exit 1
fi

json_field() { # json_field <field> : read one top-level string out of stdin
	python3 -c 'import json,sys; print(json.load(sys.stdin).get(sys.argv[1], ""))' "$1"
}

existing="$(curl -sS --max-time 30 "$api/releases/tags/v$version?access_token=$GITEE_TOKEN")"
id="$(printf '%s' "$existing" | json_field id 2>/dev/null || true)"

if [ -n "$id" ]; then
	echo "release v$version already exists (id=$id)"
else
	resp="$(curl -sS --max-time 60 -X POST "$api/releases" \
		--data-urlencode "access_token=$GITEE_TOKEN" \
		--data-urlencode "tag_name=v$version" \
		--data-urlencode "name=mygoclip $version" \
		--data-urlencode "target_commitish=master" \
		--data-urlencode "body@$notes")"
	id="$(printf '%s' "$resp" | json_field id)"
	if [ -z "$id" ]; then
		echo "could not create the release: $resp" >&2
		exit 1
	fi
	echo "created release v$version (id=$id)"
fi

for f in "$root"/dist/*.zip; do
	name="$(basename "$f")"
	resp="$(curl -sS --max-time 300 -X POST "$api/releases/$id/attach_files" \
		-F "access_token=$GITEE_TOKEN" \
		-F "file=@$f")"
	if printf '%s' "$resp" | grep -q '"browser_download_url"'; then
		echo "uploaded $name"
	else
		echo "upload failed for $name: $resp" >&2
		exit 1
	fi
done

echo "done: https://gitee.com/$owner/$repo/releases/tag/v$version"
