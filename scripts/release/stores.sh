#!/usr/bin/env bash
# Writes what each of the project's own stores gets for a version, one folder per repository of OpenTodoApp:
# Homebrew, Scoop, Runtipi, Home Assistant and Unraid. It downloads and pushes nothing (publish-stores.sh does).
#   scripts/release/stores.sh <version> <SHA256SUMS> <output folder>
set -euo pipefail
version=$1 sums=$2 out=$3
root=$(cd "$(dirname "$0")/../.." && pwd)
base=https://github.com/OpenTodoApp/OpenTodoRead/releases/download/v$version
note="Made by scripts/release/stores.sh in https://github.com/OpenTodoApp/OpenTodoRead: do not edit by hand."
sum() { awk -v f="$1" '$2 == f || $2 == "*" f {print $1; n++} END {exit n != 1}' "$sums" || { echo "SHA256SUMS has no $1" >&2; exit 1; }; }

mkdir -p "$out"/{homebrew-tap/Formula,scoop-bucket/bucket,opentodo-runtipi/apps,opentodo-homeassistant-addons,opentodo-unraid/templates}

# Homebrew: the server as a service (brew services), and otr.
platform() {
  local server cli
  server=$(sum "opentodoread-$1") cli=$(sum "otr-$1")
  cat <<RB
      url "$base/opentodoread-$1"
      sha256 "$server"
      resource "otr" do
        url "$base/otr-$1"
        sha256 "$cli"
      end
RB
}
darwin_arm=$(platform darwin-arm64) darwin_intel=$(platform darwin-amd64)
linux_arm=$(platform linux-arm64) linux_intel=$(platform linux-amd64)
cat >"$out/homebrew-tap/Formula/opentodo-read.rb" <<RB
# $note
class OpentodoRead < Formula
  desc "Self-hosted reader: everything you follow, down to five articles a day"
  homepage "https://read.open-todo.app"
  version "$version"
  license "AGPL-3.0-only"

  on_macos do
    on_arm do
$darwin_arm
    end
    on_intel do
$darwin_intel
    end
  end

  on_linux do
    on_arm do
$linux_arm
    end
    on_intel do
$linux_intel
    end
  end

  def install
    bin.install Dir["opentodoread-*"].first => "opentodoread"
    resource("otr").stage { bin.install Dir["otr-*"].first => "otr" }
    chmod 0555, [bin/"opentodoread", bin/"otr"]
  end

  def caveats
    <<~EOS
      Start it with: brew services start opentodo-read
      Then open http://localhost:8082 and make your account with the code in the log:
        grep code= #{var}/log/opentodo-read.log
    EOS
  end

  service do
    run opt_bin/"opentodoread"
    environment_variables OTR_DATA_DIR: var/"opentodo-read", OTR_ADDR: "127.0.0.1:8082"
    keep_alive true
    log_path var/"log/opentodo-read.log"
    error_log_path var/"log/opentodo-read.log"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/opentodoread version")
    assert_match version.to_s, shell_output("#{bin}/otr version")
  end
end
RB

# Scoop: both programs on Windows.
windows() {
  jq -n --arg base "$base" --arg a "$1" --arg s "$(sum "opentodoread-windows-$1.exe")" --arg c "$(sum "otr-windows-$1.exe")" \
    '{url: ["\($base)/opentodoread-windows-\($a).exe#/opentodoread.exe", "\($base)/otr-windows-\($a).exe#/otr.exe"], hash: [$s, $c]}'
}
x64=$(windows amd64) arm=$(windows arm64)
jq -n --arg note "$note" --arg v "$version" --argjson x64 "$x64" --argjson arm "$arm" \
  '{"##": $note, version: $v, description: "Self-hosted reader: everything you follow, down to five articles a day",
    homepage: "https://read.open-todo.app", license: "AGPL-3.0-only", architecture: {"64bit": $x64, arm64: $arm},
    bin: ["opentodoread.exe", "otr.exe"], persist: "data", env_set: {OTR_DATA_DIR: "$dir\\data"}}' \
  >"$out/scoop-bucket/bucket/opentodo-read.json"

cp -R "$root/deploy/runtipi/opentodo-read" "$out/opentodo-runtipi/apps/"
cp -R "$root/deploy/homeassistant/opentodo-read" "$out/opentodo-homeassistant-addons/"
cp "$root/deploy/unraid/opentodo-read.xml" "$out/opentodo-unraid/templates/"
