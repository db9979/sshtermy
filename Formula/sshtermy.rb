# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.571"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.571/sshtermy_darwin_arm64"
      sha256 "2128f7ac58e73261ff470969874d1ede52c75979a0426353caef6393033889ab"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.571/sshtermy_darwin_amd64"
      sha256 "7cb2b0f8239c113c6f9799e335865f78331b9a93c45f554c4b98cc1738278a88"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.571/sshtermy_linux_arm64"
      sha256 "f1cc8be05073e974278c65a9533b6a5150b54b457c6d675ab1a3bfefbc39d5a6"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.571/sshtermy_linux_amd64"
      sha256 "8dcfaae5efc553b51a18ea168ae01b2b13a3792f455ec72122f238960cf20f46"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
