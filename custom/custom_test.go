package custom_test

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
)

// What the shared conformance kit does not cover.

var (
	phone  = appdimens.Metrics{Width: 360, Height: 800, Density: 3, FontScale: 1.5}
	tablet = appdimens.Metrics{Width: 1280, Height: 800}
	nan    = float32(math.NaN())
	inf    = float32(math.Inf(1))
)

func near(t *testing.T, what string, got, want float32) {
	t.Helper()
	if diff := math.Abs(float64(got - want)); !(diff <= 1e-5*max(1, math.Abs(float64(want)))) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func formula(t *testing.T, text string) *custom.Strategy {
	t.Helper()
	s, err := custom.New("formula", custom.Formula(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func get(t *testing.T, set *custom.Set, id string) *custom.Strategy {
	t.Helper()
	s, ok := set.Get(id)
	if !ok {
		t.Fatalf("there is no %q", id)
	}
	return s
}

func wantError(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Errorf("got the error %v, want one with %q", err, part)
	}
}

func TestCodeAndTextAgree(t *testing.T) {
	text := formula(t, "base * pow(sw / 360, 0.8)")
	code := custom.Must(custom.New("code", custom.ValueFunc(func(base float32, m appdimens.Metrics) float32 {
		return base * float32(math.Pow(float64(m.SmallestWidth/360), 0.8))
	})))
	factor := custom.Must(custom.New("factor", custom.FactorFunc(func(_ float32, m appdimens.Metrics) float32 {
		return float32(math.Pow(float64(m.SmallestWidth/360), 0.8))
	})))
	power := custom.Must(custom.New("power", custom.Reference(360, 640), custom.Power(0.8)))
	for _, width := range []float32{200, 360, 411.4, 1000} {
		d := appdimens.New(appdimens.Metrics{Width: width, Height: 2000})
		for _, s := range []*custom.Strategy{code, factor, power} {
			near(t, s.ID(), d.Cdp(16, s), d.Cdp(16, text))
		}
	}
}

func TestUnitsOfAResult(t *testing.T) {
	s := custom.Must(custom.New("s", custom.MaxFontScale(1.2)))
	r := s.Resolve(phone)
	near(t, "Dp", r.Dp(10), 12)
	near(t, "DpPx", r.DpPx(10), 36)
	near(t, "Sp", r.Sp(10), 14.4)
	near(t, "SpPx", r.SpPx(10), 43.2)
	near(t, "SpUnscaled, where the toolkit multiplies by the scale of the system", r.SpUnscaled(10)*1.5, 14.4)
	d := appdimens.New(phone)
	if d.CdpPx(10, s) != r.DpPx(10) || d.Csp(10, s) != r.Sp(10) || d.CspPx(10, s) != r.SpPx(10) {
		t.Error("the methods of Dimens differ")
	}
	for option, want := range map[string]float32{"follow": 18, "ignore": 12} {
		set := &custom.Set{}
		if err := set.Load([]byte(`{"id":"s","fontScale":"` + option + `"}`)); err != nil {
			t.Fatal(err)
		}
		near(t, option, d.Csp(10, get(t, set, "s")), want)
	}
}

func TestLimitsKeepTheSign(t *testing.T) {
	r := custom.Must(custom.New("s", custom.ClampValue(8, 20))).Resolve(appdimens.Metrics{Width: 300, Height: 533})
	for base, want := range map[float32]float32{1: 8, 10: 10, 50: 20, -1: -8, -50: -20, 0: 0} {
		if got := r.Dp(base); got != want {
			t.Errorf("%v became %v", base, got)
		}
	}
}

func TestOnlyTheChosenSideCountsAndTheStackStaysRight(t *testing.T) {
	d := appdimens.New(phone)
	for text, want := range map[string]float32{
		"1 + (1 ? 2 : 3) * 4":                           9,
		"1 + (0 ? 2 : 3) * 4":                           13,
		"(1 ? 0 ? 5 : 6 : 7) - 1":                       5,
		"min(9, 1 ? 4 : 5, 0 ? 1 : 8) + max(1, 2)":      6,
		"clamp(1 ? 9 : 0, lerp(0, 4, .5), step(1,2)*6)": 6,
		"0 ? ln(-1) : 7":                                7,
		"2 - -2 ^ 2 ^ 1 * 3":                            14,
		"2e1 + 2.e0 + 1E-1":                             22.1,
		"-7 % 4":                                        -3,
		"min(base)":                                     1,
	} {
		near(t, text, d.Cdp(1, formula(t, text)), want)
	}
	for _, wrong := range []string{
		"", " ", "5 > 3 == 0", "1 2", "2e", "1.2.3", ".", "1e99", "min()", "pow(1)", "sqrt(1, 2)", "nope(1)", "base(1)",
		"(1", "1)", "min(1,)", "1 ? 2", "é", "1 & 2", "= 1", "Base", "1 +", "0x10",
	} {
		if _, err := custom.New("s", custom.Formula(wrong)); err == nil {
			t.Errorf("%q was accepted", wrong)
		}
	}
	_, err := custom.New("s", custom.Formula("base * swidth"))
	wantError(t, err, `custom: s: formula: invalid formula at 7: unknown name "swidth"`)
}

func TestHostileTextIsRefused(t *testing.T) {
	const many = 100_000
	parse := func(text string) error {
		_, err := custom.New("s", custom.Formula(text))
		return err
	}
	nested := func(n int) string { return strings.Repeat("(", n) + "1" + strings.Repeat(")", n) }
	if err := parse(nested(150)); err != nil {
		t.Error(err)
	}
	for _, part := range []string{"-", "!", "2^", "1?", "1?1:", "min("} {
		wantError(t, parse(strings.Repeat(part, many)+"1"), "nested too deeply")
	}
	wantError(t, parse(nested(many)), "nested too deeply")

	// Long is fine, deep is not.
	if err := parse(strings.Repeat("1+", many) + "1"); err != nil {
		t.Error(err)
	}
	wantError(t, parse(strings.Repeat("1+2*(", 150)+"1"+strings.Repeat(")", 150)), "too complex")
	fits := formula(t, strings.Repeat("1+(", 150)+"1"+strings.Repeat(")", 150))
	if got := fits.Resolve(phone).Dp(0); got != 151 {
		t.Errorf("got %v", got)
	}

	for _, text := range []string{strings.Repeat("[", many), strings.Repeat(`{"a":`, many)} {
		if new(custom.Set).Load([]byte(text)) == nil {
			t.Error("it accepted a document that does not end")
		}
	}
	chain := func(n int) []byte {
		var items []string
		for i := range n {
			items = append(items, fmt.Sprintf(`{"id":"%d","extends":"%d"}`, i, i+1))
		}
		return []byte(fmt.Sprintf(`[%s,{"id":"%d"}]`, strings.Join(items, ","), n))
	}
	if err := new(custom.Set).Load(chain(50)); err != nil {
		t.Error(err)
	}
	wantError(t, new(custom.Set).Load(chain(5000)), "too long")
	wantError(t, new(custom.Set).Load([]byte(`[{"id":"a","extends":"b"},{"id":"b","extends":"c"},{"id":"c","extends":"b"}]`)), "circle")
}

func TestLoadingIsAllOrNothing(t *testing.T) {
	var s custom.Set
	if err := s.Load([]byte(`{"id":"old","multiplier":2}`)); err != nil {
		t.Fatal(err)
	}
	err := s.Load([]byte(`{"default":"new","strategies":[{"id":"new"},{"id":"old","multiplier":3},{"id":"bad","rules":[{"set":{"curve":"cubic"}}]}]}`))
	wantError(t, err, "custom: bad.rules[0].set.curve must be linear")
	wantError(t, s.Load([]byte(`{"default":"nope","strategies":[{"id":"new"}]}`)), `"nope"`)
	if _, ok := s.Get("new"); ok || get(t, &s, "old").Resolve(phone).Factor() != 2.4 || s.Default().ID() != "scaled" {
		t.Error("something changed")
	}
}

func TestIDs(t *testing.T) {
	var s custom.Set
	at := appdimens.Metrics{Width: 300, Height: 533}
	if n := len(custom.BuiltIn()); n != 13 {
		t.Errorf("%d built-in strategies", n)
	}
	if get(t, &s, "TABLETFRIENDLY").ID() != "tabletFriendly" {
		t.Error("the case matters")
	}
	if s.SetDefault("nope") == nil {
		t.Error("the default does not exist")
	}
	// A document may extend what an earlier one added, and hide a built-in strategy.
	for _, text := range []string{
		`{"id":"mine","multiplier":3}`,
		`[{"id":"child","extends":"mine"},{"id":"power","extends":"scaled","multiplier":5}]`,
	} {
		if err := s.Load([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if get(t, &s, "child").Resolve(at).Factor() != 3 || get(t, &s, "power").Resolve(at).Factor() != 5 {
		t.Error("wrong parent")
	}
	if err := s.SetDefault("child"); err != nil || s.Default().ID() != "child" {
		t.Error("the default is not the one chosen")
	}
	s.Remove("child")
	s.Remove("power")
	if s.Default().ID() != "scaled" || get(t, &s, "power").Resolve(at).Factor() != 1 {
		t.Error("what was removed is still there")
	}
}

func TestWhatIsBuiltInCodeCanBeWrittenAndRead(t *testing.T) {
	parent := custom.Must(custom.New("parent \"1\"\n",
		custom.Reference(360, 640), custom.By(custom.Diagonal),
		custom.Breakpoints(custom.Point{At: 600, Factor: 1.5}, custom.Point{At: 300, Factor: 1}),
		custom.Multiplier(1.1), custom.Clamp(0.5, 3), custom.ClampValue(4, 90), custom.AspectRatio(true),
		custom.Sensitivity(0.01), custom.MaxFontScale(1.3), custom.IgnoreMultiWindow(true),
		custom.Rule("large", custom.Match{
			Devices:       []appdimens.Device{appdimens.Tablet, appdimens.Desktop},
			Orientation:   appdimens.Landscape,
			SmallestWidth: custom.Between(600, 1200.5), AspectRatio: custom.Below(2), MultiWindow: custom.Off,
		}, custom.Logarithmic(0.3), custom.FollowFontScale()),
		custom.Rule("never", custom.Match{Devices: []appdimens.Device{}}, custom.Constant(99)),
	))
	child := custom.Must(parent.Extend("child", custom.Formula("max(scaled, base) < 9 ? 9 : scaled"),
		custom.Rule("", custom.Match{}, custom.Multiplier(2), custom.IgnoreFontScale(), custom.Expression("ratio * 2")),
	))
	var s, again custom.Set
	s.Add(parent)
	s.Add(child)
	if err := s.SetDefault("child"); err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(&s)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(text, &again); err != nil {
		t.Fatal(err)
	}
	if second, _ := json.Marshal(&again); string(second) != string(text) {
		t.Errorf("it changed:\n%s\n%s", text, second)
	}
	split := phone
	split.MultiWindow = true
	for _, m := range []appdimens.Metrics{phone, tablet, split} {
		for _, one := range []*custom.Strategy{parent, child} {
			a, b := one.Resolve(m), get(t, &again, one.ID()).Resolve(m)
			if a.Dp(16) != b.Dp(16) || a.Sp(1) != b.Sp(1) || a.String() != b.String() {
				t.Errorf("%s became %s", a, b)
			}
		}
	}
	if rules := child.Resolve(tablet).Rules(); !slices.Equal(rules, []string{"large", "#2"}) {
		t.Errorf("%q", rules)
	}
	for _, option := range []custom.Option{
		custom.FactorFunc(func(ratio float32, _ appdimens.Metrics) float32 { return ratio }),
		custom.ValueFunc(func(base float32, _ appdimens.Metrics) float32 { return base }),
	} {
		_, err := json.Marshal(custom.Must(custom.New("f", option)))
		wantError(t, err, "a function cannot be written to JSON")
		_, err = json.Marshal(custom.Must(custom.New("f", custom.Rule("r", custom.Match{}, option))))
		wantError(t, err, "a function cannot be written to JSON")
	}
}

// Two children of one parent must not write on the rules of each other.
func TestSiblingsAreIndependent(t *testing.T) {
	rule := func(factor float32) custom.Option { return custom.Rule("", custom.Match{}, custom.Constant(factor)) }
	parent := custom.Must(custom.New("p", rule(1)))
	for range 3 {
		parent = custom.Must(parent.Extend("p", rule(1)))
	}
	a, b := custom.Must(parent.Extend("a", rule(2))), custom.Must(parent.Extend("b", rule(3)))
	if a.Resolve(phone).Factor() != 2 || b.Resolve(phone).Factor() != 3 || parent.Resolve(phone).Factor() != 1 {
		t.Error("they share rules")
	}
}

func TestSettingsAreChecked(t *testing.T) {
	for name, bad := range map[string]custom.Option{
		"reference 0":       custom.Reference(0, 1),
		"reference inf":     custom.Reference(inf, 1),
		"axis":              custom.By(99),
		"multiplier":        custom.Multiplier(nan),
		"sensitivity":       custom.Sensitivity(inf),
		"clamp":             custom.Clamp(2, 1),
		"min factor":        custom.MinFactor(nan),
		"min value":         custom.MinValue(-1),
		"max value":         custom.MaxValue(-1),
		"font scale":        custom.MaxFontScale(0),
		"font scale inf":    custom.MaxFontScale(inf),
		"font scale nan":    custom.MaxFontScale(nan),
		"power":             custom.Power(nan),
		"no points":         custom.Breakpoints(),
		"negative point":    custom.Breakpoints(custom.Point{At: -1, Factor: 1}),
		"nan point":         custom.Breakpoints(custom.Point{At: 1, Factor: nan}),
		"expression":        custom.Expression("base"),
		"broken expression": custom.Expression("sw *"),
		"formula":           custom.Formula("("),
		"nil factor":        custom.FactorFunc(nil),
		"nil value":         custom.ValueFunc(nil),
	} {
		if _, err := custom.New("s", bad); err == nil {
			t.Errorf("%s was accepted", name)
		}
		if _, err := custom.New("s", custom.Rule("r", custom.Match{}, bad)); err == nil {
			t.Errorf("%s was accepted in a rule", name)
		}
	}
	for _, option := range []custom.Option{
		custom.Rule("r", custom.Match{Width: custom.AtLeast(nan)}, custom.Linear()),
		custom.Rule("r", custom.Match{}, custom.Rule("inner", custom.Match{}, custom.Linear())),
	} {
		if _, err := custom.New("s", option); err == nil {
			t.Error("a wrong rule was accepted")
		}
	}
	if _, err := custom.New(" "); err == nil {
		t.Error("a blank id was accepted")
	}
	low := custom.Rule("r", custom.Match{}, custom.MaxFactor(0.5))
	_, err := custom.New("s", custom.MinFactor(1), low)
	wantError(t, err, "rule r: clamp: the minimum 1 is above the maximum 0.5")
	// The same through inheritance: the rule is right until the child raises the minimum.
	_, err = custom.Must(custom.New("s", low)).Extend("t", custom.MinFactor(1))
	wantError(t, err, "t: rule r")

	defer func() {
		if recover() == nil {
			t.Error("Must accepted an error")
		}
	}()
	custom.Must(custom.New(""))
}

func TestABrokenFactorIsReportedAndDrawable(t *testing.T) {
	r := custom.Must(custom.New("s", custom.FactorFunc(func(float32, appdimens.Metrics) float32 { return nan }))).Resolve(phone)
	if r.IsFinite() || r.Dp(16) != 16 || !strings.Contains(r.String(), "not finite") {
		t.Error(r)
	}
	for _, s := range custom.BuiltIn() {
		if v := s.Resolve(appdimens.Metrics{}).Dp(16); v-v != 0 {
			t.Errorf("%s gives %v before the first layout", s.ID(), v)
		}
	}
}

// The edge of a rule must not depend on how 411.4 is rounded.
func TestRuleEdgesAreExact(t *testing.T) {
	var set custom.Set
	if err := set.Load([]byte(`{"id":"s","rules":[{"when":{"width":{"min":411.4}},"set":{"multiplier":2}}],"curve":"constant"}`)); err != nil {
		t.Fatal(err)
	}
	inFormula := formula(t, "width >= 411.4 ? 2 : 1")
	for width, want := range map[float32]float32{411.4: 2, 411.39: 1} {
		m := appdimens.Metrics{Width: width, Height: 900}
		if got := get(t, &set, "s").Resolve(m).Factor(); got != want {
			t.Errorf("rule at %v: %v", width, got)
		}
		if got := inFormula.Resolve(m).Dp(0); got != want {
			t.Errorf("formula at %v: %v", width, got)
		}
	}
}

func TestExplain(t *testing.T) {
	var s custom.Set
	text := get(t, &s, "tabletFriendly").Resolve(tablet).String()
	if want := "[tabletFriendly] tablet smallestWidth=800 / 300 -> power(exponent=0.5) = 1.6329932, at most 1.8 => factor 1.6329932, rules: large"; text != want {
		t.Errorf("got  %s\nwant %s", text, want)
	}
}

func FuzzFormula(f *testing.F) {
	for _, seed := range []string{"base * pow(sw / 360, 0.8)", "tv ? 1 : -2 ^ .5e1 % 3", "min(1, clamp(2, 3, 4)) && !0"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if s, err := custom.New("s", custom.Formula(text)); err == nil {
			s.Resolve(phone).Dp(16)
		}
	})
}

func FuzzDocument(f *testing.F) {
	f.Add(`{"version":1,"default":"a","strategies":[{"id":"a","extends":"b","clamp":null},{"id":"b","curve":{"type":"breakpoints","points":[{"at":1,"factor":2}]},"rules":[{"when":{"device":"tv"},"set":{"formula":"base"}}]}]}`)
	f.Fuzz(func(t *testing.T, text string) {
		var s, again custom.Set
		if s.Load([]byte(text)) != nil {
			return
		}
		written, err := json.Marshal(&s)
		if err != nil {
			t.Fatal(err)
		}
		if err := again.Load(written); err != nil {
			t.Fatalf("%s\nbecame %s\nwhich gives %v", text, written, err)
		}
		for _, strategy := range s.All() {
			strategy.Resolve(tablet).Dp(16)
		}
	})
}

func TestDrawingAllocatesNothing(t *testing.T) {
	d := appdimens.New(phone)
	for _, text := range []string{"base * 2", "tv ? base : base * pow(sw / 360, 0.8)"} {
		s := formula(t, text)
		r := s.Resolve(phone)
		if n := testing.AllocsPerRun(100, func() { sink += r.Dp(16) + d.Csp(16, s) }); n != 0 {
			t.Errorf("%s: %v allocations", text, n)
		}
	}
}

var sink float32

func BenchmarkResolvedDp(b *testing.B) {
	r := custom.Must(custom.New("s", custom.Power(0.8))).Resolve(phone)
	for i := 0; i < b.N; i++ {
		sink += r.Dp(float32(i & 63))
	}
}

func BenchmarkResolvedFormula(b *testing.B) {
	r := custom.Must(custom.New("s", custom.Formula("base * pow(sw / 360, 0.8)"))).Resolve(phone)
	for i := 0; i < b.N; i++ {
		sink += r.Dp(float32(i & 63))
	}
}

func BenchmarkResolve(b *testing.B) {
	s := custom.BuiltIn()[7] // tabletFriendly
	for i := 0; i < b.N; i++ {
		sink += s.Resolve(tablet).Factor()
	}
}

// Documents can come from the network, and in Go nothing can recover from a full stack.
func TestNestingIsLimited(t *testing.T) {
	kinds := map[string]func(levels int) string{
		"parentheses":  func(n int) string { return strings.Repeat("(", n) + "base" + strings.Repeat(")", n) },
		"signs":        func(n int) string { return strings.Repeat("-", n) + "base" },
		"negations":    func(n int) string { return strings.Repeat("!", n) + "base" },
		"powers":       func(n int) string { return "base" + strings.Repeat("^1", n) },
		"calls":        func(n int) string { return strings.Repeat("abs(", n) + "base" + strings.Repeat(")", n) },
		"then":         func(n int) string { return strings.Repeat("1 ? ", n) + "base" + strings.Repeat(" : 0", n) },
		"else":         func(n int) string { return strings.Repeat("0 ? 0 : ", n) + "base" },
		"signed group": func(n int) string { return strings.Repeat("-(", n) + "base" + strings.Repeat(")", n) },
	}
	for name, write := range kinds {
		if _, err := custom.New("deep", custom.Formula(write(50))); err != nil {
			t.Errorf("50 %s: %v", name, err)
		}
		for _, levels := range []int{1000, 1000000} {
			if _, err := custom.New("deep", custom.Formula(write(levels))); err == nil {
				t.Errorf("%d %s were accepted", levels, name)
			}
		}
	}
	long := custom.Must(custom.New("long", custom.Formula("base"+strings.Repeat(" + 1", 200))))
	if got := long.Resolve(appdimens.Metrics{Width: 411, Height: 914}).Dp(16); got != 216 {
		t.Errorf("200 operators in a row gave %v", got)
	}

	for levels, accepted := range map[int]bool{40: true, 1000: false, 1000000: false} {
		for _, pair := range [][2]string{{"[", "]"}, {`{"a":`, "}"}} {
			var set custom.Set
			ignored := strings.Repeat(pair[0], levels) + "1" + strings.Repeat(pair[1], levels)
			err := set.Load([]byte(`{"id": "deep", "notes": ` + ignored + `}`))
			if (err == nil) != accepted {
				t.Errorf("%d levels of %s: %v", levels, pair[0], err)
			}
		}
	}
}
