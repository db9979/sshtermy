# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.468"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.468/sshtermy_darwin_arm64"
      sha256 "f175a6092933701cbbb1d2e2331f0efa8a360183d31dc100914b1d43fad96b0b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.468/sshtermy_darwin_amd64"
      sha256 "be41bc93116ba8b4cabb1e7d235c621cbea5a7f1825d31a169bfa369072f2eb9"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.468/sshtermy_linux_arm64"
      sha256 "15436288b284adc6c5ed5e146050b2ff8215d3140fcc4dfc5693afc5d29670ad"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.468/sshtermy_linux_amd64"
      sha256 "6846bbcdf221024c37b095c477ce218bd5d66d4418d7c536d01856ef166145aa"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
