# Custom strategies

A custom strategy is your own rule for how sizes grow. The JSON document, the formula language and the presets are the
ones of the whole family, described in the
[hub](https://github.com/bodenberg/appdimens/blob/main/DOCS/CUSTOM.md). Everything here is in the package
`github.com/bodenberg/appdimens-go/custom`.

| You want | Use |
|---|---|
| Limits, rules per device, font-scale policy | `custom.New("id", options…)` |
| A factor from code | the option `custom.FactorFunc` |
| The final value from code | the option `custom.ValueFunc` |
| A formula in text | the option `custom.Formula` |
| One file for every platform | `Set.Load(document)` |

## From code

```go
product := custom.Must(custom.New("product",
	custom.FactorFunc(func(_ float32, m appdimens.Metrics) float32 { return min(max(m.Width/360, 0.85), 1.8) }),
))
d.Cdp(10, product)

brand, err := custom.New("brand",
	custom.Reference(360, 640),
	custom.Power(0.8),
	custom.Clamp(0.85, 1.6),
	custom.MaxFontScale(1.3),
	custom.Rule("large", custom.Match{SmallestWidth: custom.AtLeast(600)}, custom.Logarithmic(0.4)),
	custom.Rule("tv", custom.Match{Devices: []appdimens.Device{appdimens.TV}}, custom.Clamp(1, 2)),
)
if err != nil {
	log.Fatal(err) // the error says which setting is wrong
}

d.Cdp(16, brand)   // layout
d.Csp(16, brand)   // text, with the font-scale policy of the strategy
d.CdpPx(16, brand) // physical pixels

// For many values, resolve once per window. Each value is then one multiplication.
sizes := brand.Resolve(d.Metrics())
padding, title := sizes.Dp(16), sizes.Sp(24)
fmt.Println(sizes) // which rules applied and why the factor is what it is
```

`custom.Must` panics on an error. Use it for strategies written in your code, not for ones that come from outside.

Rules are read in order, and each one that matches changes only what it sets. `Between(600, 840)` includes 600 and not
840.

`strategy.Extend("id", options…)` makes a new strategy on top of another one. For example,
`brand.Extend("brandHeight", custom.By(custom.Height))` is the same strategy, following the height.

A function from code must be pure: the same window must always give the same number. It cannot be written to JSON.

## Text formulas

```go
hud := custom.Must(custom.New("hud", custom.Formula("tv ? base * 1.5 : base * clamp(shortSide / 360, 0.8, 1.6)")))
d.Cdp(16, hud) // 18.27 in a window of 411 × 914
```

| Names | Meaning |
|---|---|
| `base` | the value you pass, the 16 in `Cdp(16, …)` |
| `scaled` `factor` | the result and the factor of the settings, before the formula |
| `sw` `width` `height` `shortSide` `longSide` `diagonal` `perimeter` `aspectRatio` | the window, in logical pixels |
| `ratio` `axis` `ref` `refWidth` `refHeight` | the measure that the strategy follows, its reference, and `axis / ref` |
| `density` `fontScale` | pixels per logical pixel, and the text size of the user |
| `phone` `tablet` `desktop` `tv` `watch` `car` `vr` `landscape` `portrait` `multiWindow` | 1 or 0 |
| `pi` `e` `true` `false` | constants |

| Functions | |
|---|---|
| one value | `sqrt` `exp` `ln` (or `log`) `log10` `log2` `abs` `sign` `floor` `ceil` `round` |
| more values | `pow(x, y)` `min(…)` `max(…)` `clamp(x, min, max)` `lerp(a, b, t)` `step(edge, x)` `smoothstep(a, b, x)` |

Operators, from the last to the first to act: `? :`, `||`, `&&`, `== !=`, `< <= > >=`, `+ -`, `* / %`, signs and `!`, `^`.

## JSON

```go
import _ "embed"

//go:embed strategies.json
var document []byte

var set custom.Set // the zero value is ready, with the built-in strategies

func sizes(d *appdimens.Dimens) error {
	if err := set.Load(document); err != nil {
		return err
	}
	if touch, ok := set.Get("touch"); ok {
		fmt.Println(d.Cdp(24, touch)) // 44, the least that a finger needs
	}
	fmt.Println(d.Cdp(16, set.Default()))
	return nil
}
```

```json
{
  "version": 1,
  "default": "brand",
  "strategies": [
    {
      "id": "brand",
      "reference": { "width": 360, "height": 640 },
      "axis": "smallestWidth",
      "curve": { "type": "power", "exponent": 0.8 },
      "clamp": { "min": 0.85, "max": 1.6 },
      "fontScale": { "max": 1.3 },
      "rules": [
        { "name": "large", "when": { "smallestWidth": { "min": 600 } }, "set": { "multiplier": 0.9 } }
      ]
    },
    { "id": "touch", "extends": "brand", "valueClamp": { "min": 44 } }
  ]
}
```

| Field | Values |
|---|---|
| `extends` | the id of another strategy, in the document, already loaded or built in |
| `reference` | `{ "width", "height" }` of the design. The default is 300 × 533 |
| `axis` | `smallestWidth` `width` `height` `min` `max` `diagonal` `perimeter` |
| `curve` | `"linear"`, `"power"`, … or an object with `type`: `power` (`exponent`), `logarithmic` (`k`), `interpolated` (`t`), `constant` (`factor`), `breakpoints` (`points` of `at` and `factor`), `expression` (`expression`, a formula) |
| `multiplier` | multiplies the factor |
| `clamp` | `min` and `max` of the factor |
| `valueClamp` | `min` and `max` of the final value |
| `aspectRatio` | `true` or `false`; `sensitivity` sets how much it counts |
| `fontScale` | `"follow"`, `"ignore"` or `{ "max": 1.3 }` |
| `ignoreMultiWindow` | keeps the size of the design when the app shares the screen |
| `formula` | text, as above |
| `rules` | a list of `when` and `set`. `when` accepts `smallestWidth` `width` `height` `aspectRatio` (`min`, `max`), `device`, `orientation`, `multiWindow` |

A document loads as a whole or not at all, and the error says where the problem is. `json.Marshal` writes a strategy or
the whole set.

Always there: `scaled` `power` `logarithmic` `interpolated` `diagonal` `perimeter` `fixed`, and the presets
`tabletFriendly` `compactFirst` `tvSafe` `wearable` `gameHud` `readableText`.

## Goroutines

A `Strategy` and a `Resolved` never change, so goroutines can share them. A `Set` and a `Dimens` can be read at the same
time, but not while one goroutine changes them with `Load`, `Add` or `Update`.

## Safety

A document may come from the network. A formula has no loops and no access to your program, and the depth of formulas, of
JSON and of `extends` is limited. Put your own limit on the size of what you download.

A formula can still divide by zero. The result is then not finite, as in every library of the family: check it with
`math.IsInf` and `math.IsNaN` before you draw with a formula that you did not write.

A strategy that has only a factor never does that: when the factor is not finite it uses 1, and `Resolved.IsFinite`
returns false.
