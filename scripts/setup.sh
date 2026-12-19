#!/bin/sh
set -eu
unset REQABLE_TOKEN
cd "$(dirname "$0")/.."
export PATH="$PWD/.tools/bin:$PATH"
mkdir -p .tools/bin

# Bootstrap mise locally when the host has no installation.
if ! command -v mise >/dev/null 2>&1; then
    version=2026.5.1
    case "$(uname -s)-$(uname -m)" in
        Linux-x86_64) platform=linux-x64; hash=6fce8bb60f8497e7bf2ed802cfd9e1e7384643be4434bf5be929b508fe603ccb ;;
        Linux-aarch64) platform=linux-arm64; hash=011ac91e669fc55b42c922263f7ec6973d80a7d325dba77eba2225f03140e76a ;;
        Darwin-x86_64) platform=macos-x64; hash=ed6c715d359bf2313fe793bc44269e38df24246c91a453fffbd0b9d94642af8f ;;
        Darwin-arm64) platform=macos-arm64; hash=0eeb03e5f64f2c8fa2b0bcdb3a57fae11057d84d1f24381eb34b90663c68ffa3 ;;
        *) echo "Install mise for this platform and run make setup again." >&2; exit 1 ;;
    esac
    archive=$(mktemp .tools/mise.XXXXXX)
    trap 'unlink "$archive"' EXIT
    curl -fsSL --retry 3 "https://github.com/jdx/mise/releases/download/v$version/mise-v$version-$platform.tar.gz" -o "$archive"
    if command -v sha256sum >/dev/null 2>&1; then
        echo "$hash  $archive" | sha256sum -c -
    else
        echo "$hash  $archive" | shasum -a 256 -c -
    fi
    tar -xzf "$archive" -C .tools --strip-components=1 mise/bin/mise
fi

mise install go node uv direnv
for tool in go gofmt uv direnv; do
    binary=$(mise which "$tool")
    ln -sf "$binary" ".tools/bin/$tool"
done
ln -sfn "$(dirname "$(mise which node)")" .tools/node-bin
export PATH="$PWD/.tools/node-bin:$PATH"
uv run --locked --isolated --managed-python openapi-generator-cli version
npm ci --include=dev --ignore-scripts --no-audit --no-fund
