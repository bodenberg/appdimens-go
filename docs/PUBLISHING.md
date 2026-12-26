# Publishing

Nothing is published yet. Publishing is a decision of the owner of the project.

Go has no registry to send a package to: a Git tag is the release. Until there is one, `go get
github.com/bodenberg/appdimens-go@main` installs the latest commit and writes its exact version in `go.mod`.

## The first version

1. Merge into `main` with the CI green, and write the version and the date in `CHANGELOG.md`.
2. Create the tag and push it:

   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. Ask the public proxy for it once. The documentation then appears at
   <https://pkg.go.dev/github.com/bodenberg/appdimens-go> some minutes later.

   ```bash
   GOPROXY=https://proxy.golang.org go list -m github.com/bodenberg/appdimens-go@v1.0.0
   ```

4. Remove `@main` from the install sections of the README, of the skill and of `LLMS.txt`.

The proxy keeps a version forever. A tag must never be moved: to fix something, publish the next version. A bad version
can be marked with `retract` in `go.mod`.

## Why v1 and not v3

The rest of the family is at 3.3. In Go the first number is part of the import path: version 3 would have to be imported
as `github.com/bodenberg/appdimens-go/v3`, for no gain to who uses it. The changelog says which version of the family each
release follows.

`examples/gallery` and `examples/integrations/*` are modules of their own and are not published.
