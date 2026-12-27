# Integrations

The library knows nothing about windows, so it works with any toolkit. The recipe is always the same:

1. Make one `Dimens` per window, from its size in **logical** pixels and its scale factor.
2. Call `Update` when the window is resized or moves to another screen. It is cheap when nothing changed, so you can also
   call it in each frame.
3. Pass the `dp` and `sp` names to toolkits that work in logical pixels, and the names ending in `Px` to those that work
   in physical pixels. Never both: the size would be multiplied twice.

| Toolkit | Works in | Where the size comes from | Example |
|---|---|---|---|
| Fyne | logical | the `Layout` method of a `fyne.Layout` around the content | [gallery](../examples/gallery/window.go) |
| Gio | logical (`unit.Dp`) | `gtx.Constraints.Max` and `gtx.Metric` in each frame | [gio](../examples/integrations/gio/main.go) |
| Ebitengine | physical | `LayoutF` of the game | [ebitengine](../examples/integrations/ebitengine/main.go) |
| Anything else | one of them | the resize event of the window | below |

```bash
cd examples/integrations/gio   # or ebitengine
go run .
```

On Linux these toolkits need cgo and the development packages of the system. The list is in
[CONTRIBUTING](../CONTRIBUTING.md).

## Fyne

Fyne has no resize event, but it calls the `Layout` of the outermost container. The gallery uses that in
[window.go](../examples/gallery/window.go): it calls `Update`, and gives the new sizes to a theme, so that every widget
follows them. You can copy that file.

## Gio

Gio multiplies `unit.Sp` by the font scale of the user itself. Use the names ending in `em` for it, and
`Resolved.SpUnscaled` with custom strategies. With `sp` the font scale would count twice.

## Ebitengine and other physical pixels

Return the physical size of the window in `LayoutF`, so that text and lines stay sharp, and draw with the `Px` names. For
a HUD, `FtsdpPx` ("fit") keeps everything on the screen.

If you know the window only in physical pixels:

```go
width, height, scale := 1080, 2400, float32(2.625)
d := appdimens.New(appdimens.FromPixels(width, height, scale))
padding := d.AsdpPx(16)
```

## Servers and command-line tools

The library does not need a window. A server that draws images or PDFs can pass the size of the page:

```go
card := appdimens.New(appdimens.Metrics{Width: 1200, Height: 630})
title := card.Ftsem(20)
```

## Font scale, device and real sizes

Toolkits rarely tell these, so fill them when you know them:

| Field of `Metrics` | Give it |
|---|---|
| `FontScale` | the text size chosen by the user, from the settings of the system or of your app |
| `Device` | `appdimens.Desktop`, `TV`, `Watch`… Without it a window is a phone, or a tablet from 600 |
| `PPI` | the real density of the panel, for `MM`, `CM` and `Inch`. Without it they are estimates |
| `SmallestWidth` | the shorter side of the whole screen, when the app has only a part of it |
| `MultiWindow` | `true` in split screen, for the names with the flag `i` |
