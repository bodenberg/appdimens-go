# Contributing

```bash
go test ./...                 # unit tests, examples, and the Go code of the docs
go vet ./... && gofmt -l .    # gofmt must print nothing
go generate ./...             # writes names.go again, after a change in internal/names
go test -bench . ./...        # speed
go run ./examples/tour        # everything, in the terminal
```

Conformance, with a clone of the [hub](https://github.com/bodenberg/appdimens) next to this one:

```bash
go build -o bin/conformance ./conformance
python3 ../appdimens/conformance/run.py -- bin/conformance
```

`fynedimens`, `giodimens`, `ebitendimens`, `examples/gallery` and `examples/integrations/*` are modules of their own, so that their dependencies stay out of the
library. Run `go test .` inside each one. On Linux they need:

```bash
sudo apt-get install gcc pkg-config libgl1-mesa-dev libegl1-mesa-dev libgles2-mesa-dev xorg-dev libx11-xcb-dev \
  libxkbcommon-x11-dev libwayland-dev libvulkan-dev libasound2-dev
```

- The core has no dependencies and no global state. Both must stay so.
- The oldest supported Go is in `go.mod`. The CI tests it.
- Products that are added later are written `float32(a*b) + c`. Without the conversion Go may join both operations, and the
  result would change from one processor to another.
- The math follows the [specification](https://github.com/bodenberg/appdimens/blob/main/conformance/SPEC.md). Propose a
  change to it in the hub first.
