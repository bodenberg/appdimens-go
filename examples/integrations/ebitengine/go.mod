module github.com/bodenberg/appdimens-go/examples/integrations/ebitengine

go 1.25.0

require (
	github.com/bodenberg/appdimens-go/ebitendimens v0.0.0-00010101000000-000000000000
	github.com/hajimehoshi/ebiten/v2 v2.10.7
	golang.org/x/image v0.45.0
)

require (
	github.com/bodenberg/appdimens-go v0.0.0-20261227040342-15e8ba408827 // indirect
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace (
	github.com/bodenberg/appdimens-go => ../../..
	github.com/bodenberg/appdimens-go/ebitendimens => ../../../ebitendimens
)
