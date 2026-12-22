# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.603"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.603/sshtermy_darwin_arm64"
      sha256 "673db842efe2272a1ec2c32e5d069c96bc32090dc2dfbaa079174381a2065d3c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.603/sshtermy_darwin_amd64"
      sha256 "a346315de0011ef2b8c66c8beb4feb69ac1b2527fc61e726e04a2bc2adadd08b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.603/sshtermy_linux_arm64"
      sha256 "9c33014ba58bc5a95444549d065c0af2f49d657796e3c3f3f94ee6e305fc0f2b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.603/sshtermy_linux_amd64"
      sha256 "e4c10432db6ecbace052281cbc421a19f400f8f6a299edc50bfb9a590de5b2c8"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
