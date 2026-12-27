package appdimens_test

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/bodenberg/appdimens-go"
)

// The behavior that the shared conformance kit does not cover.

func near(t *testing.T, what string, got, want float32) {
	t.Helper()
	if diff := math.Abs(float64(got - want)); !(diff <= 1e-5*max(1, math.Abs(float64(want)))) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func size(w, h float32) appdimens.Metrics { return appdimens.Metrics{Width: w, Height: h} }

func TestReferenceWindowChangesNothing(t *testing.T) {
	d := appdimens.New(size(300, 533))
	for _, name := range []string{"sdp", "hdpPw", "asdp", "psdp", "pwsdp", "isdp", "logsdp", "ftsdp", "flsdp", "prsdp"} {
		near(t, name, d.Resolve(16, appdimens.MustToken(name)), 16)
	}
	near(t, "fluid is 0.8 there", d.Fsdp(10), 8)
}

// Every method against the token with the same name, so that none of the 216 is wired to another strategy.
func TestMethodsMatchTheirTokens(t *testing.T) {
	// Every axis, the font scale and the density differ here.
	d := appdimens.New(appdimens.Metrics{Width: 700, Height: 1200, SmallestWidth: 800, Density: 2.5, FontScale: 1.3})
	count := 0
	for _, s := range appdimens.Strategies() {
		for _, q := range []appdimens.Qualifier{appdimens.SmallWidth, appdimens.Height, appdimens.Width} {
			for _, k := range []appdimens.Kind{appdimens.Dp, appdimens.Sp, appdimens.Em} {
				for _, px := range []bool{false, true} {
					token := appdimens.Token{Strategy: s, Qualifier: q, Kind: k, Px: px}
					name := token.String()
					method := reflect.ValueOf(d).MethodByName(strings.ToUpper(name[:1]) + name[1:])
					if !method.IsValid() {
						t.Fatalf("there is no method for %s", name)
					}
					got := method.Interface().(func(float32) float32)(16)
					if want := d.Resolve(16, token); got != want {
						t.Errorf("%s: got %v, want %v", name, got, want)
					}
					count++
				}
			}
		}
	}
	if count != 216 {
		t.Errorf("%d methods", count)
	}
}

func TestEveryNameReadsBack(t *testing.T) {
	own := map[appdimens.Qualifier][]appdimens.Inverter{
		appdimens.SmallWidth: {0, appdimens.SwToLh, appdimens.SwToLw, appdimens.SwToPh, appdimens.SwToPw},
		appdimens.Height:     {0, appdimens.PhToLw, appdimens.LhToPw},
		appdimens.Width:      {0, appdimens.PwToLh, appdimens.LwToPh},
	}
	names := map[string]bool{}
	for _, s := range appdimens.Strategies() {
		for q, inverters := range own {
			for _, i := range inverters {
				for bits := range 3 * 8 {
					token := appdimens.Token{
						Strategy: s, Qualifier: q, Inverter: i, Kind: appdimens.Kind(bits / 8),
						Px: bits&1 != 0, AspectRatio: bits&2 != 0, IgnoreMultiWindow: bits&4 != 0,
					}
					name := token.String()
					if got, err := appdimens.ParseToken(name); err != nil || got != token {
						t.Errorf("%s: %+v, %v", name, got, err)
					}
					names[name] = true
				}
			}
		}
	}
	if len(names) != 12*11*3*8 {
		t.Errorf("%d names", len(names))
	}
}

func TestNamesAcceptTheOrdersOfTheFamilyAndNothingElse(t *testing.T) {
	for a, b := range map[string]string{"sdpPxiaPh": "sdpPhiaPx", "sdpiaPh": "sdpPhia"} {
		if appdimens.MustToken(a) != appdimens.MustToken(b) {
			t.Errorf("%s and %s differ", a, b)
		}
	}
	for _, wrong := range []string{
		"", "s", "dp", "sd", "Sdp", "sdpp", "sdpai", "sdpaPha", "sdpPxPx", "hdpPh", "wdpLw", "xsdp", "sdp ", "sdpP",
		"sdpPhLh", "ção", "sdpé", "asdpPxaPx", "loggsdp", "sp s", "s sp", "sp e", "sdp sp",
	} {
		if token, err := appdimens.ParseToken(wrong); !errors.Is(err, appdimens.ErrName) {
			t.Errorf("%q became %v", wrong, token)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("MustToken accepted a wrong name")
		}
	}()
	appdimens.MustToken("sdpXy")
}

func TestTokensInJSON(t *testing.T) {
	var theme map[string]appdimens.Token
	if err := json.Unmarshal([]byte(`{"gap":"asdpLh"}`), &theme); err != nil {
		t.Fatal(err)
	}
	if text, err := json.Marshal(theme); err != nil || string(text) != `{"gap":"asdpLh"}` {
		t.Errorf("%s, %v", text, err)
	}
	if err := json.Unmarshal([]byte(`{"gap":"big"}`), &theme); err == nil {
		t.Error("it accepted a wrong name")
	}
}

func TestDimen(t *testing.T) {
	d := appdimens.New(appdimens.Metrics{Width: 600, Height: 1024, Density: 2, PPI: 320})
	for text, want := range map[string]float32{
		"16sdp": 32, " 16 sdp ": 32, "-8sdp": -16, "1.6e1sdp": 32, "16dp": 16, "16px": 8, "50spaceSw": 300, "50vw": 300,
		"10vh": 102.4, "1in": 160, "1inch": 160, "2.54cm": 160, "25.4mm": 160, "16sdpPx": 64,
	} {
		got, err := d.Dimen(text)
		if err != nil {
			t.Error(err)
		}
		near(t, text, got, want)
	}
	for _, wrong := range []string{
		"", "sdp", "16", "16 bananas", "1.2.3sdp", "1e99sdp", "NaNsdp", "infsdp", "16sdp4", "é", ".sdp",
	} {
		if got, err := d.Dimen(wrong); !errors.Is(err, appdimens.ErrName) {
			t.Errorf("%q became %v", wrong, got)
		}
	}
}

func TestStrangeWindowsGiveNoNaN(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	odd := []float32{0, -5, nan, inf, -inf, math.SmallestNonzeroFloat32, 1e-30, 1, 411, math.MaxFloat32}
	for _, w := range odd {
		for _, h := range odd {
			for _, other := range odd {
				m := appdimens.Metrics{Width: w, Height: h, Density: other, FontScale: other, SmallestWidth: other, PPI: other}
				d := appdimens.New(m)
				if d.Update(m) {
					t.Fatalf("%+v is different from itself, so the layout would run forever", m)
				}
				if full := m.Complete(); full != full.Complete() || full != d.Window() {
					t.Fatalf("%+v: complete metrics changed", full)
				}
				for _, s := range appdimens.Strategies() {
					for _, ar := range []bool{false, true} {
						v := d.Resolve(16, appdimens.Token{Strategy: s, AspectRatio: ar})
						if v != v {
							t.Fatalf("%v, aspect ratio %v, in %+v", s, ar, m)
						}
					}
				}
			}
		}
	}
}

func TestMetricsGuessWhatIsMissing(t *testing.T) {
	phone := size(411, 914).Complete()
	want := appdimens.Metrics{
		Width: 411, Height: 914, Density: 1, FontScale: 1, SmallestWidth: 411, PPI: 160,
		Orientation: appdimens.Portrait, Device: appdimens.Phone,
	}
	if phone != want {
		t.Errorf("%+v", phone)
	}
	if turned := size(914, 411).Complete(); !turned.IsLandscape() || turned.SmallestWidth != 411 {
		t.Errorf("%+v", turned)
	}
	if size(600, 960).Complete().Device != appdimens.Tablet {
		t.Error("600 is a tablet")
	}
	if size(500, 500).IsLandscape() || size(500, 500).Complete().IsLandscape() {
		t.Error("a square is portrait")
	}
	if got := appdimens.FromPixels(1080, 1920, 3); got != (appdimens.Metrics{Width: 360, Height: 640, Density: 3}) {
		t.Errorf("%+v", got)
	}
	if got := appdimens.FromPixels(1080, 1920, 0); got.Density != 1 || got.Width != 1080 {
		t.Errorf("%+v", got)
	}
}

func TestUpdate(t *testing.T) {
	d := appdimens.New(size(411, 914))
	if d.Update(size(411, 914)) {
		t.Error("nothing changed")
	}
	// What was guessed for one window must not stay for the next one.
	m := d.Metrics()
	m.Width, m.Height, m.FontScale = 1000, 700, 1.3
	if !d.Update(m) {
		t.Error("it changed")
	}
	if w := d.Window(); w.SmallestWidth != 700 || w.Device != appdimens.Tablet || !w.IsLandscape() {
		t.Errorf("%+v", w)
	}
	near(t, "ssp", d.Ssp(9), 21*1.3)
	near(t, "sem", d.Sem(9), 21)
	if *d != *appdimens.New(m) {
		t.Error("an updated Dimens and a new one differ")
	}
}

func TestChoices(t *testing.T) {
	d := appdimens.New(appdimens.Metrics{Width: 1280, Height: 800, Device: appdimens.TV})
	if got := appdimens.Rotate(d, "tall", "wide"); got != "wide" {
		t.Error(got)
	}
	if appdimens.Mode(d, 1, appdimens.TV, 2) != 2 || appdimens.Mode(d, 1, appdimens.Car, 2) != 1 {
		t.Error("mode")
	}
	type from = appdimens.From[rune]
	rules := []from{{1200, 'c'}, {600, 'b'}, {2000, 'd'}}
	if got := appdimens.Qualify(d, 'a', appdimens.Width, rules...); got != 'c' {
		t.Errorf("%c: the order does not matter", got)
	}
	if got := appdimens.Qualify(d, 'a', appdimens.Height, rules...); got != 'b' {
		t.Errorf("%c", got)
	}
	if got := appdimens.Qualify(d, 'a', appdimens.Height, from{801, 'b'}); got != 'a' {
		t.Errorf("%c", got)
	}
}

func TestPhysicalSizeDoesNotDependOnTheWindow(t *testing.T) {
	for _, window := range []appdimens.Metrics{size(411, 914), size(1280, 800)} {
		window.Density, window.PPI, window.FontScale = 2.625, 420, 1.5
		d := appdimens.New(window)
		near(t, "an inch in mm", d.ToPx(25.4, appdimens.UnitMM), 420)
		near(t, "sp", d.ToSp(1, appdimens.UnitInch)*1.5, d.Inch(1))
		near(t, "px", d.ToDp(21, appdimens.UnitPx), 8)
	}
}

func TestResizeSearchEqualsTryingEverySize(t *testing.T) {
	nan := float32(math.NaN())
	for _, c := range [][3]float32{
		{12, 40, 0.5}, {40, 12, 0.5}, {10, 11, 0.3}, {0.1, 0.9, 0.1}, {5, 5, 1}, {5, 9, 0}, {5, 9, -1}, {5, 9, nan},
		{0, 1e9, 1}, {8, 9, 1e-9}, {0, 1, 5}, {0, math.MaxFloat32, 1e-30}, {nan, 5, 1},
	} {
		r := appdimens.NewResizeRange(c[0], c[1], c[2])
		sizes := make([]float32, r.Len())
		for i := range sizes {
			sizes[i] = r.At(i)
			if i > 0 && sizes[i] < sizes[i-1] {
				t.Fatalf("%v goes down at %d", c, i)
			}
		}
		if len(sizes) > appdimens.MaxSteps || r.At(-1) != sizes[0] && sizes[0] == sizes[0] || r.At(1<<40) != sizes[len(sizes)-1] && sizes[0] == sizes[0] {
			t.Errorf("%v: wrong ends", c)
		}
		if c[2] > 0 && c[0] == c[0] && len(sizes) < appdimens.MaxSteps && sizes[len(sizes)-1] != max(c[0], c[1]) {
			t.Errorf("%v: the maximum must always be there", c)
		}
		for _, limit := range []float32{-1, 0.5, 5, 10.6, 25.3, 1e9} {
			var want float32
			found := false
			for _, s := range sizes {
				if s <= limit {
					want, found = s, true
				}
			}
			if got, ok := r.Largest(func(s float32) bool { return s <= limit }); got != want || ok != found {
				t.Errorf("%v up to %v: got %v, want %v", c, limit, got, want)
			}
		}
	}
	calls := 0
	appdimens.NewResizeRange(0, 1e9, 1).Largest(func(float32) bool { calls++; return true })
	if calls > 13 {
		t.Errorf("%d measures", calls)
	}
	square := func(s float32) (float32, float32) { return s, s }
	if got := appdimens.NewResizeRange(9, 20, 1).FitBox(1, 1, square); got != 9 {
		t.Errorf("%v: the smallest when none fits", got)
	}
	if got := (appdimens.ResizeRange{}).FitBox(1, 1, square); got != 0 {
		t.Errorf("the zero range gave %v", got)
	}
}

func TestSharedBetweenGoroutines(t *testing.T) {
	d := appdimens.New(size(600, 1066))
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 1000 {
				if d.Sdp(16) != 32 {
					t.Error("wrong")
				}
			}
		}()
	}
	group.Wait()
}

func TestDrawingAllocatesNothing(t *testing.T) {
	d, m := appdimens.New(size(411, 914)), size(500, 900)
	if n := testing.AllocsPerRun(100, func() {
		m.Width++
		d.Update(m)
		sink += d.Asdp(16) + d.Resolve(16, appdimens.Token{Px: true})
	}); n != 0 {
		t.Errorf("%v allocations", n)
	}
}

var sink float32

func BenchmarkSdp(b *testing.B) {
	d := appdimens.New(size(411, 914))
	for i := 0; i < b.N; i++ {
		sink += d.Sdp(float32(i & 63))
	}
}

func BenchmarkResolve(b *testing.B) {
	d, token := appdimens.New(size(411, 914)), appdimens.MustToken("asdpPhia")
	for i := 0; i < b.N; i++ {
		sink += d.Resolve(float32(i&63), token)
	}
}

func BenchmarkUpdate(b *testing.B) {
	d, m := appdimens.New(size(411, 914)), size(411, 914)
	for i := 0; i < b.N; i++ {
		m.Width = float32(400 + i&63)
		d.Update(m)
	}
}
