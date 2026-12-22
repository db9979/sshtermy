# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.583"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.583/sshtermy_darwin_arm64"
      sha256 "f6c80fb352eb1cbe06c93923817c06ce35475a5fe322bf214fdc73c6cb6190d7"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.583/sshtermy_darwin_amd64"
      sha256 "a2daf879a9966ed7147935568f1d126d04b358c18463d2391c6b71213ffaec29"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.583/sshtermy_linux_arm64"
      sha256 "6deb60a7387e24d87f5a3f5ebd68a0656af95507b21232231899203dbcd7fe54"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.583/sshtermy_linux_amd64"
      sha256 "19a24afb8dab950ec620a84a87a7eed51a08f6c15321ece6ebd147a09f9cf94d"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
