# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.478"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.478/sshtermy_darwin_arm64"
      sha256 "8522cabbd26b1f9cb6d91209126ad3d28969a08754cfd6f579da8f25b32fb162"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.478/sshtermy_darwin_amd64"
      sha256 "ca270e1e55dfe857a889a8825f1295a2c52097c11498ebe735e434b15299b5f4"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.478/sshtermy_linux_arm64"
      sha256 "b5b7959f51651f723430970ef23aab5f0292a3276c2ac941b9227222590d7366"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.478/sshtermy_linux_amd64"
      sha256 "0c6bcdcb3eb06b5469769875cc81684b20b54b3599b12dd0b13b71152d147ae7"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
