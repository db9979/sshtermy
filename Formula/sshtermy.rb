# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.607"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.607/sshtermy_darwin_arm64"
      sha256 "a7885e88dfd221e38dc8cc03585c9b096e81d14133db63167f1a80c83240cf40"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.607/sshtermy_darwin_amd64"
      sha256 "80ea9b7b2879b43d5fba179347113ab39b07dcc49d6eaa70fa7b701a23c976e6"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.607/sshtermy_linux_arm64"
      sha256 "b618e848dbec400d79aaa681944cda0de75e7ad0967b3b27dccefff051841a76"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.607/sshtermy_linux_amd64"
      sha256 "ec52c0a30464c257f2a401c8c6444a920b272e4d3feec0c9ab2f2acbde42fb48"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
