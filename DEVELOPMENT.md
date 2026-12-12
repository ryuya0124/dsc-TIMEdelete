# Build and test

Use Go 1.27.5. The binary embeds both translations from `lang.json`.

```sh
go mod download
go mod verify
go vet ./...
go test -count=1 -v ./...
go build -trimpath -o dist/dsc-TIMEdelete/dsc-TIMEdelete .
```

On Windows add `.exe` to the output path. The macOS launcher expects the `dsc-TIMEdelete` directory beside the `.command` file.

GitHub Actions tests the code and executes the compiled binary on Windows, Ubuntu and Apple Silicon macOS. Version tags such as `vX.Y.Z` also run Developer ID signing, notarization and stapling of the DMG before publishing the three archives.
