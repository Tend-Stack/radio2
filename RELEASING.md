# Releasing

Tags follow the specification version, for example `v0.2.4-draft`. That is valid SemVer, so Go modules accept it (`go install github.com/Tend-Stack/radio2/cmd/radio2@v0.2.4-draft`). A tag containing `-` is published as a pre-release.

1. Update the specification version text if it changes (`SPECIFICATION.md`, `manifest.SpecVersion`).
2. Add a `## vX.Y.Z-draft` section to [CHANGES-FROM-DRAFT.md](CHANGES-FROM-DRAFT.md). The release workflow uses the section whose heading matches the tag exactly as the release notes.
3. Update `version` and `date-released` in [CITATION.cff](CITATION.cff).
4. If a normative number changed (limits, sizes, timeouts), check the wiki articles that quote it; see the wiki Maintainer guide.
5. Run `go vet ./... && go test -count=1 ./...` and merge to `main`.
6. Tag and push the tag:

   ```sh
   git tag -a v0.2.4-draft -m "Radio 2.0 v0.2.4-draft"
   git push origin v0.2.4-draft
   ```

The `release` workflow then tests, builds Linux, macOS and Windows binaries (amd64 and arm64), writes `SHA256SUMS`, attests build provenance and creates the GitHub release. Check the run and the release page afterwards.
