# Candidate formula for the last published release. Do not update with
# unreleased URLs or checksums; follow RELEASING.md after publication.
class Rex < Formula
  desc "Zero-config universal project runner. Run anything, know nothing."
  homepage "https://rexrun.dev"
  version "0.5.0"
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "https://github.com/croviatrust/rex/releases/download/v0.5.0/rex_0.5.0_darwin_arm64.tar.gz"
      sha256 "27dc0f5d3e9ee341217a5bb9015d673cf5d7a2aa2a2f6ff70f44f61636293495"
    end
    on_intel do
      url "https://github.com/croviatrust/rex/releases/download/v0.5.0/rex_0.5.0_darwin_amd64.tar.gz"
      sha256 "6526571963d5e93d34264877b748265b16b3187133cb74aba4d1beaede4c8ec5"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/croviatrust/rex/releases/download/v0.5.0/rex_0.5.0_linux_arm64.tar.gz"
      sha256 "e36b66356c67822405fce3ddbe51465655f5a8811160b12ea8d111e8b5b762a7"
    end
    on_intel do
      url "https://github.com/croviatrust/rex/releases/download/v0.5.0/rex_0.5.0_linux_amd64.tar.gz"
      sha256 "d4408ede49273ffcf0b8a0bc99c1a7207e07fbc33e057d60e56d690432fd45ee"
    end
  end

  def install
    bin.install "rex"
  end

  test do
    assert_match "rex #{version} ", shell_output("#{bin}/rex --version")
    assert_match "rex test", shell_output("#{bin}/rex --help")
  end
end
