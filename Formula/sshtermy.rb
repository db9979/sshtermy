# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.482"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.482/sshtermy_darwin_arm64"
      sha256 "1d40697f3098ceba1f2dd2b16489e4050ce250b3e0f5f2c782618891e8b28d30"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.482/sshtermy_darwin_amd64"
      sha256 "ec970c121e54822ae48214f9a189d7de5ae15dd517513dc872feb4dda331488a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.482/sshtermy_linux_arm64"
      sha256 "53bc0d7f92a55b2cc03b42b3d76d84bc7cf8b040822f5abae124844e6903d0f8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.482/sshtermy_linux_amd64"
      sha256 "2ab197abb4c4065bc450a7ea9cede5829a19d8cbaf876fb2c15dd3103f2e8bc9"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
