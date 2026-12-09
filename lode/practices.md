# practices

## Tooling

- The library requires Go 1.22. The lodectl v0.9.1 verification tool
  requires Go 1.27.3.
- The library pins the Goldmark v1.8.7 fork containing both parser fixes.

## First setup

For private review, set `review_proxy` to the file or HTTP URL of the
review bundle's Go module proxy. Use the archive proxy, not a Go
workspace or a local replacement:

```sh
export GOWORK=off
export GOPROXY="$review_proxy"
export GONOSUMDB=gitlab.com/khazlabz/goldmark
go mod download
```

Use the default proxy and checksum service again once the modules are hosted.

## Running

Keep each Goldmark fix and its regression test in one fork commit. Apply
the patches with `git apply` to clean upstream before changing the module
path. Keep the path and import changes in a separate commit. Pin the exact
fork revision in mdsource's go.mod. The adapter in `goldmark.go` is the
only file that imports Goldmark.

For an update, check each regression on the new upstream revision. Drop
the patch for a regression that already passes. Apply any remaining
patches to the new base, run Goldmark's suite, and update the mdsource pin.
When upstream carries both fixes, switch the adapter imports and pin back
to upstream. Review changes to go.mod and go.sum together.

## Testing

- Run `go build ./...`, `go vet ./...`, `go test -race ./...`,
  `test -z "$(gofmt -l .)"`, and `lodectl check .`.
- Run `make test` in the fork. Run the review bundle's independent
  consumer with a fresh module cache, `GOWORK=off`, and no replacements.
- After separately authorized publication, verify that the exact module
  revisions resolve with the normal Go proxy and checksum configuration.
  The later lodectl migration must run its suite and a clean versioned
  `go install` against that hosted dependency.
