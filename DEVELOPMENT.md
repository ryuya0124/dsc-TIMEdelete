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

GitHub Actions tests the code and executes the compiled binary on Windows x64 and ARM64, Ubuntu x64 and Intel and Apple Silicon Macs. Both Windows jobs verify the PE machine type. Run the workflow on main with `notarize` enabled to obtain a Developer ID signed, notarized and stapled DMG through fastlane without publishing a release. Version tags such as `vX.Y.Z` also run Developer ID signing, notarization and stapling of the DMG before publishing the five artifacts.

To rebuild an existing release from main, set `release_tag` to its published tag. The Intel build runs and tests on `macos-26-intel` and checks the binary for `x86_64`.
