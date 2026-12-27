# Integrations

## The window is followed by itself

| Toolkit | Package | Works in | Example |
|---|---|---|---|
| Fyne | [`fynedimens`](../fynedimens/fynedimens.go) | logical pixels | [gallery](../examples/gallery/window.go) |
| Gio | [`giodimens`](../giodimens/giodimens.go) | logical pixels (`unit.Dp`) | [gio](../examples/integrations/gio/main.go) |
| Ebitengine | [`ebitendimens`](../ebitendimens/ebitendimens.go) | physical pixels, the names ending in `Px` | [ebitengine](../examples/integrations/ebitengine/main.go) |

They follow resizes, rotation and another monitor or scale. On Linux these toolkits need cgo and the development
packages of the system. The list is in [CONTRIBUTING](../CONTRIBUTING.md).

### Fyne

Make a `fynedimens.New()`, write the sizes of your own objects in its `Changed`, and give `Wrap(content)` to the window.
Fyne has no resize event, so the package listens to the layout of the outermost object.

- `Scale` changes the theme inside the window, and with it every widget. The gallery does this.
- `FontScale` is for a text size chosen in your app, because Fyne does not tell the one of the system. Call `Refresh`
  after a change.
- `Min` is the smallest size of the window. It does not grow with the sizes: otherwise the content would push the window,
  and the window the content.

### Gio

Keep a `giodimens.Window` and call `Frame(gtx)` at the start of each frame, before anything makes the constraints
smaller. It also reads the font size of the user.

Gio multiplies `unit.Sp` by that font size itself. Use the names ending in `em` for it, and `Resolved.SpUnscaled` with
custom strategies. With `sp` the font size would count twice.

### Ebitengine

Embed `ebitendimens.Screen` in the game. It gives the game its `LayoutF`, so the screen has the physical pixels of the
window and text and lines stay sharp. Draw with the `Px` names of `g.Sizes`. For a HUD, `FtsdpPx` ("fit") keeps
everything on the screen.

## Another toolkit

1. Make one `Dimens` per window, from its size in **logical** pixels and its scale factor.
2. Call `Update` when the window is resized or moves to another screen. It is cheap when nothing changed, so you can also
   call it in each frame.
3. Pass the `dp` and `sp` names to toolkits that work in logical pixels, and the names ending in `Px` to those that work
   in physical pixels. Never both: the size would be multiplied twice.

If you know the window only in physical pixels:

```go
width, height, scale := 1080, 2400, float32(2.625)
d := appdimens.New(appdimens.FromPixels(width, height, scale))
padding := d.AsdpPx(16)
```

## Servers and command-line tools

There is no window to follow here, so the size is always given. A server that draws images or PDFs can pass the size of the page:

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
