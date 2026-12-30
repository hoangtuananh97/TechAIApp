#!/bin/sh
# Fetches the engines of one system, checks them and unpacks them. Usage: scripts/get-engines.sh <mac|windows|linux> <folder> [engine|speech|vectors]
# It makes <folder>/engine, <folder>/speech and <folder>/vectors, which the build scripts take. With a name at the end it makes only that one. A second run only fetches what is missing.
set -eu
list="$(cd "$(dirname "$0")" && pwd)/engines.txt"
system="${1:?give mac, windows or linux}"
rows="^$system  *${3:-[a-z]*} "
mkdir -p "${2:?give a folder}" && cd "$2"
grep -q "$rows" "$list" || { echo "no engines for $system" >&2; exit 1; }
sum() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }
grep "$rows" "$list" | while read -r _ folder address want; do
  file=${address##*/}
  [ -f "$file" ] && [ "$(sum "$file")" = "$want" ] || curl -fsSL --retry 3 -o "$file" "$address"
  [ "$(sum "$file")" = "$want" ] || { echo "$file is not the file it should be" >&2; exit 1; }
  rm -rf "$folder.new" "$folder" && mkdir "$folder.new"
  case "$file" in *.zip) unzip -q "$file" -d "$folder.new" ;; *) tar xzf "$file" -C "$folder.new" ;; esac
  # Some archives hold one folder with everything in it, others do not.
  set -- "$folder.new"/*
  if [ $# -eq 1 ] && [ -d "$1" ]; then mv "$1" "$folder" && rmdir "$folder.new"; else mv "$folder.new" "$folder"; fi
done
