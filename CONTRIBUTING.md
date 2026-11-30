# Contributing to siloarr

Thanks for helping improve the Silo plugin. This project is maintained by [@codenamefez](https://github.com/codenamefez) and [@JosephMcGrath1999](https://github.com/JosephMcGrath1999).

## Before you open a PR

1. Search [existing issues](https://github.com/codenamefez/siloarr/issues) so work is not duplicated.
2. For larger changes, open an issue first so maintainers can agree on direction.

## Development setup

- Go **1.23+** (see [README](README.md))
- Clone the repo and ensure `go.mod` does not contain a machine-local `replace` for `silo-plugin-sdk` (CI rejects it).

```sh
make test
go vet ./...
make build   # optional: local ./plugin binary
```

Pull requests run the same checks in [`.github/workflows/ci.yml`](.github/workflows/ci.yml).

## Pull requests

1. Fork and create a branch from `main`.
2. Keep changes focused; match existing package layout under `internal/`.
3. Update docs or README when behavior or configuration changes.
4. Fill out the pull request template and list what you tested.

Reviews: [CODEOWNERS](.github/CODEOWNERS) requests review from the maintainers listed there. At least one maintainer approval is required if the repo uses branch protection with required CODEOWNERS review.

## Releases and binaries

Tagged releases (`v*`) are built by [`.github/workflows/build.yml`](.github/workflows/build.yml). Most users install prebuilt Linux `amd64` artifacts from Actions or Releases—not a locally built Mac binary.

## License

By contributing, you agree that your contributions are licensed under the same [MIT license](LICENSE) as the project.