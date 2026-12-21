# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.505"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.505/sshtermy_darwin_arm64"
      sha256 "87e645b748fa4685807c7db5214e13e03bd233d45ff932ffaa534625f87cde4a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.505/sshtermy_darwin_amd64"
      sha256 "752304735f5a0dd1fb0e6850e6225474db13df40113aa3b3f7437708f1194fae"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.505/sshtermy_linux_arm64"
      sha256 "1bd94a7f40da604ccde4b185f1c0348303e8a2b3b760a5315246951c738435e0"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.505/sshtermy_linux_amd64"
      sha256 "c8f9b8010072fd2513ccb20b2a7a38dfdc11c7f36b1fd9e35e57d0f368d64fdc"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
