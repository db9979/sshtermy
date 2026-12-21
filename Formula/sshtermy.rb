# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.530"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.530/sshtermy_darwin_arm64"
      sha256 "d66bcee127cf8c7f2ecb21544828183e324b47be39c830659eb3d908b196815e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.530/sshtermy_darwin_amd64"
      sha256 "5c1e6daae8971fc63f68dc8ef6d416b69cea574ed1b2f8d87efae920659068ee"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.530/sshtermy_linux_arm64"
      sha256 "63d7c670330829848668df28ce2c26b5bfb7f84a467653183fc37428bdae1907"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.530/sshtermy_linux_amd64"
      sha256 "2a7419b37b2100a50570f887d6a71b5f72f6e53ea306fc5eb2e99859a230f694"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
