# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.567"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.567/sshtermy_darwin_arm64"
      sha256 "28328f145bb3bce8d3cddbe9dcedb7dc8d8029cf7cf094d18300c66cf94dec4f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.567/sshtermy_darwin_amd64"
      sha256 "e0f336f5e1f1114978c641a0aa2f773c5576503798d91814b6a7c348d4c36f81"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.567/sshtermy_linux_arm64"
      sha256 "64302c3a98515b96269cd6202746088b98f375014bd6a113175d713cf5d018fe"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.567/sshtermy_linux_amd64"
      sha256 "7c173472091685085486e591752f9766014a0415c315b1f782ad1cd7094da984"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
