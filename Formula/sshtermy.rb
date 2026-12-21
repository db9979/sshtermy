# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.509"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.509/sshtermy_darwin_arm64"
      sha256 "7d51c425ecf60d59adcea8d169aa4f6948b99abfff035f6d3cf3332f1499b56a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.509/sshtermy_darwin_amd64"
      sha256 "f0a8de886c55b46eb84598ebde6e43754763d3a88c5a0ad35a57800fc94ccb65"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.509/sshtermy_linux_arm64"
      sha256 "f0906a503f0672b97352de90d4edbd47165c291bf7a621ca25b20c323e5663a1"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.509/sshtermy_linux_amd64"
      sha256 "80e22c8212a915afa480cdef2e9dc71936115284f42cb4f2030182b315edc045"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
