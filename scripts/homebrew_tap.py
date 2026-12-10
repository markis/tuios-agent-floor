#!/usr/bin/env python3
"""Write the tuios-agent-floor formula in a Homebrew tap checkout.

Usage: homebrew_tap.py --tap DIR --tag v0.2.0 --sums SHA256SUMS

The tag names the GitHub release; the sums file is that release's SHA256SUMS.
The formula points at the four platform archives and installs the binary.
"""
import argparse
import os
import re
import sys

FORMULA = """class TuiosAgentFloor < Formula
  desc "Animated pixel office for tuios panes"
  homepage "https://github.com/markis/tuios-agent-floor"
  license "MIT"
  # The binary embeds the hawkthorne theme's art, CC BY-NC 4.0; the archive
  # carries its credits.

  on_macos do
    on_arm do
      url "{base}/tuios-agent-floor_{version}_darwin_arm64.tar.gz"
      sha256 "{darwin_arm64}"
    end
    on_intel do
      url "{base}/tuios-agent-floor_{version}_darwin_amd64.tar.gz"
      sha256 "{darwin_amd64}"
    end
  end

  on_linux do
    on_arm do
      url "{base}/tuios-agent-floor_{version}_linux_arm64.tar.gz"
      sha256 "{linux_arm64}"
    end
    on_intel do
      url "{base}/tuios-agent-floor_{version}_linux_amd64.tar.gz"
      sha256 "{linux_amd64}"
    end
  end

  def install
    bin.install Dir["**/tuios-agent-floor"].first
  end

  test do
    assert_predicate bin/"tuios-agent-floor", :executable?
  end
end
"""

NAME = re.compile(r"^tuios-agent-floor_(?P<version>[^_]+)_(?P<os>darwin|linux)_(?P<arch>amd64|arm64)\.tar\.gz$")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--tap", required=True, help="homebrew-tap checkout")
    ap.add_argument("--tag", required=True, help="release tag, such as v0.2.0")
    ap.add_argument("--sums", required=True, help="the release's SHA256SUMS")
    a = ap.parse_args()

    version = a.tag[1:] if a.tag.startswith("v") else a.tag
    sums = {}
    with open(a.sums, encoding="utf-8") as f:
        for line in f:
            fields = line.split()
            if len(fields) != 2:
                continue
            digest, name = fields
            m = NAME.match(os.path.basename(name))
            if not m or m.group("version") != version:
                continue
            sums[(m.group("os"), m.group("arch"))] = digest

    need = [("darwin", "arm64"), ("darwin", "amd64"), ("linux", "arm64"), ("linux", "amd64")]
    missing = [f"{o}/{a_}" for o, a_ in need if (o, a_) not in sums]
    if missing:
        print("missing checksums for " + ", ".join(missing), file=sys.stderr)
        return 1

    body = FORMULA.format(
        version=version,
        base=f"https://github.com/markis/tuios-agent-floor/releases/download/{a.tag}",
        darwin_arm64=sums[("darwin", "arm64")],
        darwin_amd64=sums[("darwin", "amd64")],
        linux_arm64=sums[("linux", "arm64")],
        linux_amd64=sums[("linux", "amd64")],
    )
    path = os.path.join(a.tap, "Formula", "tuios-agent-floor.rb")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(body)
    print(path)
    return 0


if __name__ == "__main__":
    sys.exit(main())
