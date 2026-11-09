#!/usr/bin/env bash
# Publishes a Gitee release and uploads the packages in dist/.
#
#   GITEE_TOKEN=xxxxxxx tools/publish-release.sh 1.0.0
#
# Needs a Gitee personal access token with the "projects" scope: 设置 → 私人令牌.
# A password does not work here — the API only accepts tokens. Without
# GITEE_TOKEN in the environment the token is read from ~/.gitee-token, which is
# where the project's own tooling keeps it (0600, outside the repository).
set -euo pipefail

version="${1:-1.0.0}"
if [ -z "${GITEE_TOKEN:-}" ] && [ -f "$HOME/.gitee-token" ]; then
	GITEE_TOKEN="$(tr -d '\r\n' <"$HOME/.gitee-token")"
fi
: "${GITEE_TOKEN:?set GITEE_TOKEN or put the token in ~/.gitee-token}"
owner="${GITEE_OWNER:-zhaogl17}"
repo="${GITEE_REPO:-mygoclip}"
api="https://gitee.com/api/v5/repos/$owner/$repo"
root="$(cd "$(dirname "$0")/.." && pwd)"
notes="$root/docs/RELEASE-$version.md"

if [ ! -f "$notes" ]; then
	echo "missing release notes: $notes" >&2
	exit 1
fi

# On Windows, curl is a native binary and cannot read an MSYS path such as
# /c/Users/...; hand it the Windows form instead.
winpath() {
	if command -v cygpath >/dev/null 2>&1; then
		cygpath -w "$1"
	else
		printf '%s' "$1"
	fi
}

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
		--data-urlencode "body@$(winpath "$notes")")"
	id="$(printf '%s' "$resp" | json_field id)"
	if [ -z "$id" ]; then
		echo "could not create the release: $resp" >&2
		exit 1
	fi
	echo "created release v$version (id=$id)"
fi

# A package that is already attached is replaced, not duplicated: uploading the
# same name again would leave two files with identical names on the release.
for f in "$root"/dist/*.zip; do
	name="$(basename "$f")"
	aid="$(curl -sS --max-time 30 "$api/releases/$id/attach_files?access_token=$GITEE_TOKEN" |
		python3 -c 'import json,sys; want=sys.argv[1]
print(next((a["id"] for a in json.load(sys.stdin) if a.get("name")==want), ""))' "$name")"
	if [ -n "$aid" ]; then
		curl -sS --max-time 60 -X DELETE "$api/releases/$id/attach_files/$aid?access_token=$GITEE_TOKEN" >/dev/null
		echo "replacing $name"
	fi
done

for f in "$root"/dist/*.zip; do
	name="$(basename "$f")"
	resp="$(curl -sS --max-time 300 -X POST "$api/releases/$id/attach_files" \
		-F "access_token=$GITEE_TOKEN" \
		-F "file=@$(winpath "$f")")"
	if printf '%s' "$resp" | grep -q '"browser_download_url"'; then
		echo "uploaded $name"
	else
		echo "upload failed for $name: $resp" >&2
		exit 1
	fi
done

echo "done: https://gitee.com/$owner/$repo/releases/tag/v$version"
