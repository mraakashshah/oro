# A1 catalog laboratory

This lab exercises a single trusted-owner repository containing only a root Go module and regular Go source files. Docker must use a trusted Linux daemon and an approved, locally installed Go Alpine image by immutable image ID. The lab uses separate disposable containers for building, repository tests and each behavioral probe. It shares no host directories and never pulls an image. The checker receives the process exit, stdout and stderr on the host.

Run from the project root on the qualified Linux arm64 Docker host.

```sh
ORO_MISSION_TEST_CONTEXT=colima-oro-factory \
ORO_MISSION_TEST_IMAGE=sha256:27f2d3b83cfc5803c8078f8e730af0f7c431bf067afaec8f60a36fb763187cba \
go test -race -count=1 -cover -v ./internal/mission/runner
```

Missing both variables skips live Docker tests. A skip cannot qualify the runner. Setting only one variable fails the live tests.

The base prints `null` for an empty store. Both correct fixes must print `[]` and preserve the two records. The always-empty patch must pass repository tests and fail the protected two-record check with `[]`. Table and invalid-format checks must stay unchanged. Separate controls exercise output overflow, forged success text, a host canary, a read-only root and a missing test suite.

## Why a separate runner

At experimental revision `5bb3c2cc`, `pkg/factory/managed_backend_execute.go` requires a granted managed owner, an admitted worker stage and a live managed journal. The candidate and source volume paths require scope keepers and managed lifetime limits. Adopting that control loop would duplicate mission authority. This implementation uses Git object reads and Docker CLI operations directly, adds no Go dependencies and copies no code from the experimental branch. No third-party source or image is redistributed.

The controller must pin the image and retain an effect identity in durable storage before unattended use. This lab only retires a returned container ID and reports uncertain execution or cleanup as an error. Process loss before acquisition or cleanup requires reconciliation by a later controller. It grants no publication authority or live model qualification.
