# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.476"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.476/sshtermy_darwin_arm64"
      sha256 "48efed0f23fb091f9fd3774b0b5cbe5f34f4a0c3a7b547fad23302f76b0dc452"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.476/sshtermy_darwin_amd64"
      sha256 "96f01c8206b8998f96b7f2f60c7107c261a0ead144adafe5bb9eba2ee746eb13"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.476/sshtermy_linux_arm64"
      sha256 "ae87b5dde9af57bf7f772fec7ef86485ff4c43ba27f59ea49cb6c09871d71012"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.476/sshtermy_linux_amd64"
      sha256 "bb35d33e8468188c5f25495a29b296ade2ac923741e044e4319c572caf2cc614"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
