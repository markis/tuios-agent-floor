#!/bin/sh
# Regenerates the reference images in internal/refimg/testdata with the
# reference snapshot example.
#
# Build the tool once, in a throwaway folder, from the reference source at d2b74bb1
# with Rust 1.100.0:
#   cargo build --locked --release -p <package> --example snapshot --no-default-features --features portable
# then run:
#   SNAPSHOT=<source>/target/release/examples/snapshot scripts/reference.sh [outdir]
#
# --now-hour N means hour N on 2026-01-02; TZ=UTC keeps it independent of the host.
set -eu
: "${SNAPSHOT:?set SNAPSHOT to the built snapshot example}"
out=${1:-$(dirname "$0")/../internal/refimg/testdata}
mkdir -p "$out"
export TZ=UTC
"$SNAPSHOT" --cols 168 --rows 59 --empty --now-hour 10 --weather clear "$out/empty-day.png" >/dev/null
"$SNAPSHOT" --cols 226 --rows 75 --empty --now-hour 10 --weather clear "$out/empty-wide.png" >/dev/null
"$SNAPSHOT" --cols 168 --rows 59 --empty --now-hour 22 --weather rain "$out/empty-night.png" >/dev/null
"$SNAPSHOT" --cols 168 --rows 59 --empty --now-hour 17 --weather overcast --theme dracula "$out/empty-dracula.png" >/dev/null
"$SNAPSHOT" --cols 168 --rows 59 --empty --now-hour 10 --now-sec 1937 --weather clear "$out/empty-minute.png" >/dev/null
"$SNAPSHOT" --cols 100 --rows 40 --empty --now-hour 10 --weather clear "$out/empty-small.png" >/dev/null
"$SNAPSHOT" --cols 226 --rows 75 --empty --now-hour 22 --now-sec 2711 --weather snow --theme cyberpunk "$out/empty-cyber.png" >/dev/null
# Six seated agents of the tool's sample cast, the default --max-desks.
"$SNAPSHOT" --cols 168 --rows 59 --agents 6 --now-hour 10 --weather clear "$out/agents-day.png" >/dev/null
"$SNAPSHOT" --cols 168 --rows 59 --agents 6 --now-hour 22 --weather rain "$out/agents-night.png" >/dev/null
"$SNAPSHOT" --cols 168 --rows 59 --agents 6 --now-hour 17 --weather overcast --theme dracula "$out/agents-dracula.png" >/dev/null
"$SNAPSHOT" --cols 226 --rows 75 --agents 6 --now-hour 10 --weather clear "$out/agents-wide.png" >/dev/null
"$SNAPSHOT" --cols 226 --rows 75 --agents 6 --now-hour 22 --now-sec 2711 --weather snow --theme cyberpunk "$out/agents-cyber.png" >/dev/null
