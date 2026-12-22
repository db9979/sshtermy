# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.587"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.587/sshtermy_darwin_arm64"
      sha256 "76d9d586d8aff6c2fdfd073632742df9f95aa4c02d77f871aa803e3f3c7a3836"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.587/sshtermy_darwin_amd64"
      sha256 "f397530eddf49dd24bc79ac419cb9c80e29a5110f560e0efcfc643baada0cfa8"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.587/sshtermy_linux_arm64"
      sha256 "0ed552773cb3e80e99e3c9a0fa95b720b4ef484ec9cca421b8276d5347f4a8d8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.587/sshtermy_linux_amd64"
      sha256 "8552c9a5a71173eefc4d5d031662f8f77f5869222e5dac7e16ba02bc69c10042"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
