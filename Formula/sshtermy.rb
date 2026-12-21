# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.516"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.516/sshtermy_darwin_arm64"
      sha256 "6bb9679b57f25c336018845a453e6b23fa31350e9a3adc85f51bc5b278ff1e75"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.516/sshtermy_darwin_amd64"
      sha256 "052149a8757887e9247308e966bc87e1c835baac752f96a9a5fc91dfa2225c33"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.516/sshtermy_linux_arm64"
      sha256 "1fd22e6b08b3d5bc3c08311bce7cc362c5b75457924ef51502b80c30ec08e30e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.516/sshtermy_linux_amd64"
      sha256 "108668abca64c65b71a86798fa0648874c98483ef8bc93b78ce3460f61160fd3"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
