module github.com/bodenberg/appdimens-go/examples/integrations/gio

go 1.26.0

require (
	gioui.org v0.10.3
	github.com/bodenberg/appdimens-go/giodimens v0.0.0-00010101000000-000000000000
)

require (
	gioui.org/shader v1.0.9 // indirect
	github.com/bodenberg/appdimens-go v0.0.0-20261227040342-15e8ba408827 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	golang.org/x/exp/shiny v0.0.0-20250408133849-7e4ce0ab07d0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.48.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace (
	github.com/bodenberg/appdimens-go => ../../..
	github.com/bodenberg/appdimens-go/giodimens => ../../../giodimens
)
