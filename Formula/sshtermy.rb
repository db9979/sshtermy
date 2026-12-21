# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.536"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.536/sshtermy_darwin_arm64"
      sha256 "39975e5a0664e8444d200b210bcabc9c3a8000911b62e7020ed8b14b870e1e89"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.536/sshtermy_darwin_amd64"
      sha256 "cefcb753f2b6bb81ecb6394ccafa4c446e9534b17ccb973fc8443bed1a923054"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.536/sshtermy_linux_arm64"
      sha256 "487633601416fcc0eabba07932397a07859c73647cfc34590a327f7b5a34a6c3"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.536/sshtermy_linux_amd64"
      sha256 "e84bf19af75c77878284a71cd2b039957fbe9e9353d56ce61c6936445da82653"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
