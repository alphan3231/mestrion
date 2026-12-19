#!/usr/bin/env bash
# Computes the next semantic version tag from Conventional Commits since the
# latest reachable stable tag (vMAJOR.MINOR.PATCH).
#
# Outputs written to $GITHUB_OUTPUT:
#   release=true|false, tag=vX.Y.Z, version=X.Y.Z, previous_tag=...
#
# MANUAL_BUMP=auto|patch|minor|major can override the commit-based bump.
set -euo pipefail

manual_bump="${MANUAL_BUMP:-auto}"

latest_tag="$(git tag --merged HEAD --list 'v*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n 1 || true)"

if [ -n "$latest_tag" ]; then
  range="${latest_tag}..HEAD"
else
  range="HEAD"
fi

breaking=0
has_feat=0
has_fix=0

while IFS= read -r sha; do
  subject="$(git log -1 --format='%s' "$sha")"
  body="$(git log -1 --format='%B' "$sha")"

  # Merge commits are not release notes.
  case "$subject" in
    Merge\ *) continue ;;
  esac

  if [[ "$subject" =~ ^[a-zA-Z]+(\([^\)]*\))?!: ]] ||
     printf '%s\n' "$body" | grep -qE '^[[:space:]]*BREAKING[ -]CHANGE:'; then
    breaking=1
  fi
  if [[ "$subject" =~ ^feat(\([^\)]*\))?!?: ]]; then
    has_feat=1
  fi
  if [[ "$subject" =~ ^(fix|perf)(\([^\)]*\))?!?: ]]; then
    has_fix=1
  fi
done < <(git rev-list "$range")

case "$manual_bump" in
  auto)
    if [ "$breaking" = 1 ]; then
      bump=major
    elif [ "$has_feat" = 1 ]; then
      bump=minor
    elif [ "$has_fix" = 1 ]; then
      bump=patch
    else
      bump=none
    fi
    ;;
  patch|minor|major)
    bump="$manual_bump"
    ;;
  *)
    echo "::error::bump inválido: $manual_bump (use auto, patch, minor ou major)"
    exit 1
    ;;
esac

if [ "$bump" = none ]; then
  echo "Nenhum commit feat/fix/perf/BREAKING CHANGE desde ${latest_tag:-o início}; nenhuma tag será criada."
  echo "release=false" >> "$GITHUB_OUTPUT"
  exit 0
fi

if [ -n "$latest_tag" ]; then
  base="${latest_tag#v}"
else
  base="0.0.0"
fi

IFS=. read -r major minor patch <<< "$base"
case "$bump" in
  major)
    major=$((major + 1))
    minor=0
    patch=0
    ;;
  minor)
    minor=$((minor + 1))
    patch=0
    ;;
  patch)
    patch=$((patch + 1))
    ;;
esac

version="${major}.${minor}.${patch}"
tag="v${version}"

if git rev-parse -q --verify "refs/tags/${tag}" >/dev/null; then
  echo "::error::tag ${tag} já existe"
  exit 1
fi

echo "Última tag: ${latest_tag:-nenhuma}; bump: ${bump}; próxima tag: ${tag}"
{
  echo "release=true"
  echo "tag=${tag}"
  echo "version=${version}"
  echo "previous_tag=${latest_tag}"
} >> "$GITHUB_OUTPUT"
