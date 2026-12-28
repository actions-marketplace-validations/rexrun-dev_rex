# Release and distribution checklist

This change prepares the proposed v0.6.0 feature release. It does not publish
it. The known published version remains v0.5.0; the Homebrew formula in this
repository deliberately refers to those actual, checksummed assets until the
next release exists. The old external tap is not an endorsed installation route.

## Before tagging

- Run `go test ./... -count=1`, `go build ./cmd/rex` and `go vet ./...`.
- Build from a trusted checkout, check `rex --version` (development builds
  report `0.6.0-dev`) and `rex prove -h`. Replay ordinary regression tests.
- Run `goreleaser check` using the pinned workflow version, and validate a local
  snapshot with `goreleaser release --snapshot --clean --skip=publish`. A
  snapshot is not the final release, even if its archives pass verification.
- Confirm each of the six OS/architecture archives, the manifest hashes and
  Windows ZIP/Linux+macOS tar.gz names. Smoke-test version and help on supported
  actual platforms; cross-compilation is not equivalent to running on them.
- Obtain explicit approval before a tag or release. No automated cross-repo
  Homebrew push is configured. The release workflow needs only the repository's
  existing ephemeral GitHub token. The Go module path remains `rexrun.dev/rex`.

## After a separately authorized release

- Verify the newly public release tag and archive URLs, download all published
  archives, and check `checksums.txt` (do not substitute local snapshot hashes).
  Keep each version-specific URL and exact SHA-256 digest paired.
- Verify `go install rexrun.dev/rex/cmd/rex@v0.6.0` and `rex --version` in a
  fresh temporary GOBIN, and independently confirm Go's versioned module and
  public `@latest` are available. Update the deployed vanity site if it still
  points to the historical redirect; the committed site already uses the
  CroviaTrust repository. Tagged Go installs obtain their version from Go
  build information; release binaries obtain it from GoReleaser's linker flag.
- Update the in-repository formula's version, all four URLs, and matching
  SHA-256 digests using *published* release bytes. Never put zero hashes,
  unverified digests, snapshot archives or nonexistent releases in a tap.
- Prepare a separate review in the CroviaTrust-owned `homebrew-tap` for Rex.
  Ensure its existing Causari renderer and audits are not modified or replaced;
  run Homebrew install/test on the appropriate macOS and Linux runners. Do not
  advertise a tap command before actual tap installation works. Publish the tap
  update and change installation documentation only after specific approval.
- Confirm the GitHub release, Go installation, Homebrew installation and help
  independently; distinguish a published binary from availability in all
  distribution channels. Keep stable previous releases independently usable.
