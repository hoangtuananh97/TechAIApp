#!/bin/sh
# Packs the folder of build-windows.sh and the engines into one installer. Needs NSIS ("makensis"), which runs on every system.
# Usage: VERSION=1.2.3 scripts/build-windows-setup.sh <LocalAI-windows folder> <engine folder> <speech folder> <vectors folder> <output .exe>
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
full() { (cd "$1" && pwd); }
app=$(full "${1:?give the folder of the app}"); engine=$(full "${2:?give the engine}"); speech=$(full "${3:?give the speech engine}"); vectors=$(full "${4:?give the folder with the library of Chroma}")
mkdir -p "$(dirname "${5:?give the installer to write}")"
setup="$(full "$(dirname "$5")")/$(basename "$5")"
brand="$here/../internal/brand"
field() { sed -n "s/.*\"$1\": *\"\([^\"]*\)\".*/\1/p" "$brand/brand.json"; }
name=$(field name)
[ -f "$app/$name.exe" ] && [ -f "$engine/llama-server.exe" ] && [ -f "$speech/transcribe.dll" ] && [ -f "$speech/ear.dll" ] && [ -f "$vectors/chroma_shim.dll" ] || { echo "the app or an engine is missing" >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/engine" "$work/speech" "$work/vectors" "$work/licences"
cp "$app/$name.exe" "$work/"
# Only the server and its libraries. The part that shares a model over the network stays out: it has a known flaw, and the app does not use it.
cp "$engine/llama-server.exe" "$engine"/*.dll "$work/engine/"
cp "$speech"/*.dll "$work/speech/"
cp "$vectors/chroma_shim.dll" "$work/vectors/"
rm -f "$work/engine/ggml-rpc.dll" "$work/speech/ggml-rpc.dll"
for f in "$work"/engine/llama-*-impl.dll; do [ "${f##*/}" = llama-server-impl.dll ] || rm "$f"; done # of the other tools
cp "$here/windows/llama.cpp-LICENSE.txt" "$here/chroma-LICENSE.txt" "$here/../docs/licences.md" "$work/licences/"
[ ! -f "$engine/LICENSE-LLVM-OpenMP" ] || cp "$engine/LICENSE-LLVM-OpenMP" "$work/licences/LLVM-OpenMP-LICENSE.txt"
cp "$here/../native/tinyasr/LICENSE" "$work/licences/TinyASR-LICENSE.txt"
cp "$here/../LICENSE" "$work/licences/LICENSE.txt"
cp "$here/../NOTICE" "$work/licences/NOTICE.txt"
cat "$speech/licenses/LICENSE" "$speech/licenses/ggml/LICENSE" "$speech"/licenses/src/third_party/*/LICENSE > "$work/licences/transcribe.cpp-LICENSE.txt"
version=${VERSION:?give a version such as 1.2.3}
makensis -V2 -INPUTCHARSET UTF8 -DNAME="$name" -DID="$(field id)" -DPUBLISHER="$(field publisher)" -DHOME="$(field home)" -DVERSION="$version" \
  -DSOURCE="$work" -DICON="$(full "$brand")/icon.ico" -DSETUP="$setup" "$here/windows/setup.nsi"
echo "$setup"
