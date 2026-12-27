<div align="center">

# AppDimens for Go

**Write `16` once. AppDimens makes it the right size on phones, desktops, TVs and browsers.**

[![CI](https://github.com/bodenberg/appdimens-go/actions/workflows/ci.yml/badge.svg)](https://github.com/bodenberg/appdimens-go/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.22%2B-1d4ed8.svg)](go.mod)
[![License](https://img.shields.io/badge/license-Apache%202.0-15803d.svg)](LICENSE)

Part of the [AppDimens family](https://github.com/bodenberg/appdimens): the same names and the same math on every platform.

🇧🇷 [Resumo em português](#-resumo-em-português)

</div>

---

With Fyne, Gio and Ebitengine the sizes [follow the window by themselves](#follow-the-window). Any other toolkit works
too: you tell it the size of the window, and it gives numbers back. The core is plain Go, without dependencies, cgo or
global state.

## Install

```bash
go get github.com/bodenberg/appdimens-go@main
```

Go 1.22 or later. There is no released version yet ([publishing](docs/PUBLISHING.md)).

## Follow the window

One small package per toolkit reads the size, the rotation and the scale of the window, and keeps up when they change.
The app never passes a size.

| Toolkit | Package | In the app |
|---|---|---|
| Fyne | [`fynedimens`](fynedimens) | `sizes := fynedimens.New()`, then `window.SetContent(sizes.Wrap(content))` |
| Gio | [`giodimens`](giodimens) | `d := sizes.Frame(gtx)` at the start of each frame, with a `giodimens.Window` |
| Ebitengine | [`ebitendimens`](ebitendimens) | embed `ebitendimens.Screen` in the game, and read `g.Sizes` |

```bash
go get github.com/bodenberg/appdimens-go/giodimens@main   # or fynedimens, or ebitendimens
```

Each one is a module of its own, so the core stays without dependencies. [Integrations](docs/INTEGRATIONS.md) has the
details.

## Use

For another toolkit, a server or a test, give the size yourself:

```go
import "github.com/bodenberg/appdimens-go"

// Logical pixels, and the scale factor of the window.
d := appdimens.New(appdimens.Metrics{Width: 411, Height: 914, Density: 2.625})

d.Sdp(16)                     // 21.92: spacing that follows the smallest side
d.Ssp(14)                     // text, follows the font scale of the user
d.Asdp(16)                    // "auto": linear on phones, gentle on large screens
d.SdpPx(16)                   // 57.54 physical pixels
size, err := d.Dimen("16asdp") // the same as Asdp(16), from text

// When the window changes:
m := d.Metrics()
m.Width, m.Height = 914, 411
changed := d.Update(m) // true: run your layout again
```

Keep one `Dimens` per window. [Integrations](docs/INTEGRATIONS.md) shows where to put it in each toolkit.

## Names

Every name of the family works, with a capital letter: `<strategy><s|h|w><dp|sp|em>`.

| Prefix | Strategy | Prefix | Strategy | Prefix | Strategy |
|---|---|---|---|---|---|
| none | scaled | `A` | auto | `I` | interpolated |
| `P` | percent | `Dg` | diagonal | `Log` | logarithmic |
| `Pw` | power | `Fl` | fill | `Pr` | perimeter |
| `F` | fluid | `Ft` | fit | `D` | density |

`s` follows the smallest side, `h` the height and `w` the width. `dp` is for layout, `sp` for text that follows the font
scale, and `em` for text that ignores it. The methods ending in `Px` give physical pixels.

The flags `a` (aspect ratio) and `i` (ignore multi-window) and the inverters `Ph` `Lh` `Pw` `Lw` go in a token:

```go
// Height in portrait, width in landscape, corrected by the aspect ratio.
var hero = appdimens.MustToken("hdpaLw")

height := d.Resolve(200, hero)
```

`MustToken` panics on a wrong name, so keep tokens in package variables, where a mistake appears at the start. For names
from a file use `ParseToken`, which returns an error.

## Your own strategy

```go
import "github.com/bodenberg/appdimens-go/custom"

hud := custom.Must(custom.New("hud", custom.Formula("base * pow(sw / 360, 0.8)")))
d.Cdp(16, hud)

wide := custom.Must(custom.New("wide", custom.By(custom.Width), custom.Reference(360, 640), custom.Clamp(0.85, 1.8)))
d.Cdp(16, wide)

var set custom.Set
if err := set.Load([]byte(`{ "id": "brand", "curve": { "type": "power", "exponent": 0.8 }, "clamp": { "max": 1.6 } }`)); err != nil {
	log.Fatal(err)
}
if brand, ok := set.Get("brand"); ok {
	d.Csp(14, brand) // text
}
```

The JSON is the same document that every AppDimens library reads. Details: [Custom strategies](docs/CUSTOM.md).

## Also included

- `NewResizeRange(12, 72, 0.5).FitBox(…)` finds the largest text that fits in a box.
- `d.MM(10)`, `CM`, `Inch`, `ToDp` and `ToPx` convert physical units.
- `Rotate`, `Mode` and `Qualify` choose a value by orientation, device or size.

## See it working

```bash
go run ./examples/tour             # in the terminal
cd examples/gallery && go run .    # in a window
```

![The gallery: one card with fixed numbers and the same card with AppDimens, in a desktop window](docs/images/gallery.png)

The [gallery](examples/gallery) shows the 12 strategies, custom strategies from code and JSON, resize, physical units, font
scale and rotation, for its own window or for a screen that you choose. There are also small apps for
[Gio and Ebitengine](examples/integrations).

## Precision and speed

- All 15,360 cases of the [shared conformance kit](https://github.com/bodenberg/appdimens/tree/main/conformance) pass on
  64-bit x86, 64-bit ARM and 32-bit x86.
- `Sdp(16)` takes about 3 ns, a value of a custom strategy the same, and `Update` for a new window 1 µs, without
  allocations (x86-64 cloud machine). Run `go test -bench . ./...` on yours.
- The built-in factors are computed in 64 bits and rounded once.

## Docs

[Integrations](docs/INTEGRATIONS.md) · [Custom strategies](docs/CUSTOM.md) · [Publishing](docs/PUBLISHING.md) · [Theory (hub)](https://github.com/bodenberg/appdimens/blob/main/DOCS/THEORY.md) · [AI skill](skills/appdimens-go/SKILL.md) · [LLMS.txt](LLMS.txt) · [Changelog](CHANGELOG.md)

---

<!-- appdimens-family:begin (maintained in bodenberg/appdimens tools/family_block.py) -->
## 🌍 AppDimens family

Same token names and the same math on every platform — [hub](https://github.com/bodenberg/appdimens) · [AI agent skills](https://github.com/bodenberg/appdimens-skills) · [custom strategies](https://github.com/bodenberg/appdimens/blob/main/DOCS/CUSTOM.md) (one JSON for every platform).

| Platform | Library | Scaled `16` |
|---|---|---|
| Android — Jetpack Compose, Views, Java | [appdimens-dynamic](https://github.com/bodenberg/appdimens-dynamic) | `16.sdp` · `16.sdp(context)` |
| Android — XML resources | [appdimens-sdps](https://github.com/bodenberg/appdimens-sdps) | `@dimen/_16sdp` |
| Android — XML text sizes | [appdimens-ssps](https://github.com/bodenberg/appdimens-ssps) | `@dimen/_16ssp` |
| Kotlin / Compose Multiplatform | [appdimens-kmp](https://github.com/bodenberg/appdimens-kmp) | `16.sdp` |
| iOS · macOS — SwiftUI, UIKit, AppKit, Metal | [appdimens-ios](https://github.com/bodenberg/appdimens-ios) | `16.sdp` |
| Flutter | [appdimens-flutter](https://github.com/bodenberg/appdimens-flutter) | `16.sdp` |
| React Native / Expo | [appdimens-react-native](https://github.com/bodenberg/appdimens-react-native) | `sdp(16)` |
| Web — HTML/CSS, React, Vue, Svelte, Angular | [appdimens-web](https://github.com/bodenberg/appdimens-web) | `sdp(16)` · `16sdp` |
| .NET — MAUI, WPF, WinForms, WinUI, Android | [appdimens-net-binding](https://github.com/bodenberg/appdimens-net-binding) | `16.Sdp()` · `{sdp:16}` |
| Qt 5/6 — QML, Widgets | [appdimens-qt](https://github.com/bodenberg/appdimens-qt) | `AppDimens.sdp(16)` · `16_sdp` |
| GTK 3/4 and portable C99 | [appdimens-gtk](https://github.com/bodenberg/appdimens-gtk) | `16sdp` (CSS) · `ad_sdp(&m, 16)` |
| LVGL 8/9 — MCUs, embedded Linux | [appdimens-lvgl](https://github.com/bodenberg/appdimens-lvgl) | `lv_ad_sdp(16)` |
| Roku — BrightScript / SceneGraph | [appdimens-roku](https://github.com/bodenberg/appdimens-roku) | `sdp(16)` · `ad.sdp(16)` |
| Python — Tkinter, Qt, Kivy, pygame, Blender | [appdimens-py](https://github.com/bodenberg/appdimens-py) | `ad.sdp(16)` |
| PHP — Laravel, Symfony, WordPress | [appdimens-php](https://github.com/bodenberg/appdimens-php) | `$d->sdp(16)` · `16sdp` |
| Rust — egui, iced, Slint, Bevy, embedded | [appdimens-rust](https://github.com/bodenberg/appdimens-rust) | `d.sdp(16.0)` |
| HarmonyOS — ArkTS, ArkUI | [appdimens-harmonyos](https://github.com/bodenberg/appdimens-harmonyos) | `sdp(16)` |
| Go — Fyne, Gio, Ebitengine | **appdimens-go** (this repository) | `d.Sdp(16)` |
| Games — Unity, Unreal, Godot, C/C++, .NET, Android | [appdimens-games](https://github.com/bodenberg/appdimens-games) | `64f.ASdp()` · `AppDimens.asdp(64)` · `appdimens::asdp(64)` |

<!-- appdimens-family:end -->

## 🇧🇷 Resumo em português

**AppDimens para Go** ajusta tamanhos (espaçamentos, fontes, ícones) ao tamanho da janela. Com Fyne, Gio e
Ebitengine, os tamanhos [acompanham a janela sozinhos](#follow-the-window). Em outra biblioteca de interface, você informa
o tamanho da janela e recebe os números.

- `appdimens.New(appdimens.Metrics{Width: 411, Height: 914}).Sdp(16)` devolve 21,92. Use `Sdp` para layout e `Ssp` para
  texto. Em janelas que podem ser grandes, prefira `Asdp` e `Assp`.
- Tem as 12 estratégias da família e as estratégias personalizadas, por código, por fórmula ou pelo mesmo JSON das outras
  plataformas.
- O núcleo é Go puro, sem dependências, sem cgo e sem estado global.

Ainda não há versão publicada: instale como em [Install](#install). Para ver tudo funcionando, entre em
`examples/gallery` e rode `go run .`.

## Author

**Jean Bodenberg** — [@bodenberg](https://github.com/bodenberg) · Apache 2.0
