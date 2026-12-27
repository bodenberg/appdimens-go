---
name: appdimens-go
description: Use for responsive sizing in Go projects — Fyne, Gio, Ebitengine, image or PDF servers — and whenever the user mentions appdimens (Go), `github.com/bodenberg/appdimens-go`, `appdimens.New`, `Dimens`, `Metrics`, or Sdp/Ssp/Asdp sizes in Go code.
---

# appdimens (Go) — workflow

**Library:** module `github.com/bodenberg/appdimens-go`, Go 1.22+, no dependencies. No released version yet:
`go get github.com/bodenberg/appdimens-go@main`. Same names and math as the whole AppDimens family.

## Steps

1. Never pass or hard-code the size of the window when the toolkit has a package that follows it (`go get
   github.com/bodenberg/appdimens-go/<package>@main`):
   - Fyne: `sizes := fynedimens.New()`, new sizes in `sizes.Changed`, `window.SetContent(sizes.Wrap(content))`.
   - Gio: a `giodimens.Window` in the state, and `d := sizes.Frame(gtx)` first in each frame.
   - Ebitengine: embed `ebitendimens.Screen` in the game, delete its `Layout`, and use `g.Sizes`.
2. Another toolkit: one `Dimens` per window from **logical** pixels, `appdimens.New(appdimens.Metrics{Width: w, Height: h,
   Density: scale})`, or `appdimens.FromPixels(w, h, scale)`, and `d.Update(metrics)` in its resize event, which returns
   true when the layout must run again. Servers, PDF and tests: give the size of the page.
3. Replace fixed sizes. Spacing `d.Sdp(16)`, text `d.Ssp(14)`. For windows that can be large (desktop, TV) prefer
   `Asdp` / `Assp`. For games that must fit on the screen, `Ftsdp` / `Ftssp`.
4. Toolkits in logical pixels (Fyne, Gio's `unit.Dp`) take the plain names. Physical pixels (Ebitengine) take the names
   ending in `Px`.
5. Check at 360, 768 and 1440 wide, in both orientations.

docs/INTEGRATIONS.md has the details, and `examples` an app for each toolkit.

## Names

Methods are `<strategy><s|h|w><dp|sp|em>[Px]`, with a capital first letter. Flags and inverters exist only as tokens:
`var hero = appdimens.MustToken("hdpaLw")`, then `d.Resolve(200, hero)`. Keep tokens in package variables.

## Also

- Largest text that fits a box: `appdimens.NewResizeRange(from, to, step).FitBox(w, h, measure)`.
- Physical units: `d.MM(9)`. They need `Metrics.PPI` to be exact.
- Custom strategies only when the project has them: `set.Load(document)`, then `set.Get("id")` and `d.Cdp(16, strategy)`.
  Never invent ids. For many values, `strategy.Resolve(d.Metrics())` once.

## Don'ts

- Don't multiply a `Px` value by the scale factor again, and don't add a zoom of the toolkit on top.
- In Gio, don't give `Ssp` to `unit.Sp`: Gio applies the font scale itself. Use `Ssem`.
- Elsewhere, don't use `em` for text that people read: it ignores the text size that they chose.
- Don't make a `Dimens` for each value. Making one costs hundreds of times more than using it.

For other platforms, use the skill of that library: `npx appdimens-skills` (https://github.com/bodenberg/appdimens-skills).
