// Command conformance answers the conformance kit of the AppDimens family:
//
//	go build -o bin/conformance ./conformance
//	python3 ../appdimens/conformance/run.py -- bin/conformance
//
// Every answer comes from the public API. Nothing is computed here.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/bodenberg/appdimens-go"
	"github.com/bodenberg/appdimens-go/custom"
)

type screen struct {
	Width, Height, SmallestWidth, Density, FontScale float32
	Landscape, MultiWindow                           bool
	Device                                           string
}

func (s screen) metrics() appdimens.Metrics {
	device, ok := appdimens.ParseDevice(s.Device)
	if !ok {
		log.Fatalf("unknown device %q", s.Device)
	}
	orientation := appdimens.Portrait
	if s.Landscape {
		orientation = appdimens.Landscape
	}
	return appdimens.Metrics{
		Width: s.Width, Height: s.Height, SmallestWidth: s.SmallestWidth, Density: s.Density, FontScale: s.FontScale,
		Orientation: orientation, MultiWindow: s.MultiWindow, Device: device,
	}
}

type request struct {
	ID string
	Op string
	In struct {
		Screen                                    screen
		Strategy, Qualifier, Inverter, Name, Kind string
		Axis, Unit, From, To, Formula, Document   string
		AspectRatio, IgnoreMultiWindow, Px        bool
		Sensitivity                               *float32
		Base, Percent, Value                      float32
		Density, FontScale, PPI                   float32
		Min, Max, Step, Limit                     float32
	}
}

type answer = map[string]any

func pick[T any](names map[string]T, name string) T {
	v, ok := names[name]
	if !ok {
		log.Fatalf("unknown name %q", name)
	}
	return v
}

var (
	qualifiers = map[string]appdimens.Qualifier{
		"SMALL_WIDTH": appdimens.SmallWidth, "HEIGHT": appdimens.Height, "WIDTH": appdimens.Width,
	}
	inverters = map[string]appdimens.Inverter{
		"DEFAULT": appdimens.NoInverter, "PH_TO_LW": appdimens.PhToLw, "PW_TO_LH": appdimens.PwToLh,
		"LH_TO_PW": appdimens.LhToPw, "LW_TO_PH": appdimens.LwToPh, "SW_TO_LH": appdimens.SwToLh,
		"SW_TO_LW": appdimens.SwToLw, "SW_TO_PH": appdimens.SwToPh, "SW_TO_PW": appdimens.SwToPw,
	}
	kinds = map[string]appdimens.Kind{"dp": appdimens.Dp, "sp": appdimens.Sp, "em": appdimens.Em}
	units = map[string]appdimens.Unit{
		"mm": appdimens.UnitMM, "cm": appdimens.UnitCM, "inch": appdimens.UnitInch, "dp": appdimens.UnitDp,
	}
	strategies = map[string]appdimens.Strategy{}
	documents  = map[string]*custom.Set{}
)

// load reads a document, writes it and reads it again, which must not change a single answer.
func load(document string) (*custom.Set, error) {
	if set := documents[document]; set != nil {
		return set, nil
	}
	var first, again custom.Set
	if err := first.Load([]byte(document)); err != nil {
		return nil, err
	}
	text, err := json.Marshal(&first)
	if err != nil {
		return nil, err
	}
	documents[document] = &again
	return &again, again.Load(text)
}

func reply(r *request) (answer, error) {
	in := &r.In
	switch r.Op {
	case "factor":
		d := appdimens.New(in.Screen.metrics())
		token := appdimens.Token{
			Strategy: pick(strategies, in.Strategy), Qualifier: pick(qualifiers, in.Qualifier),
			Inverter: pick(inverters, in.Inverter), AspectRatio: in.AspectRatio, IgnoreMultiWindow: in.IgnoreMultiWindow,
		}
		if in.Sensitivity != nil && in.AspectRatio {
			return answer{"value": d.FactorSensitivity(token, *in.Sensitivity)}, nil
		}
		return answer{"value": d.Factor(token)}, nil
	case "name":
		token, err := appdimens.ParseToken(in.Name)
		return answer{"value": appdimens.New(in.Screen.metrics()).Resolve(in.Base, token)}, err
	case "size":
		token := appdimens.Token{Strategy: pick(strategies, in.Strategy), Kind: pick(kinds, in.Kind), Px: in.Px}
		return answer{"value": appdimens.New(in.Screen.metrics()).Resolve(in.Base, token)}, nil
	case "space":
		d := appdimens.New(in.Screen.metrics())
		space := pick(map[string]func(float32) float32{
			"SMALL_WIDTH": d.SpaceSw, "HEIGHT": d.SpaceH, "WIDTH": d.SpaceW,
		}, in.Axis)
		return answer{"value": space(in.Percent)}, nil
	case "unit", "radius":
		d := appdimens.New(appdimens.Metrics{
			Width: 300, Height: 533, Density: in.Density, FontScale: in.FontScale, PPI: in.PPI,
		})
		convert := pick(map[string]func(float32, appdimens.Unit) float32{
			"dp": d.ToDp, "px": d.ToPx, "sp": d.ToSp, "diameter": d.Radius, "circumference": d.RadiusFromCircumference,
		}, in.To+in.From)
		return answer{"value": convert(in.Value, pick(units, in.Unit))}, nil
	case "resize":
		size, _ := appdimens.NewResizeRange(in.Min, in.Max, in.Step).
			Largest(func(size float32) bool { return size <= in.Limit })
		return answer{"value": size}, nil
	case "resizeSteps":
		steps := appdimens.NewResizeRange(in.Min, in.Max, in.Step)
		return answer{"count": steps.Len(), "first": steps.At(0), "last": steps.At(steps.Len() - 1)}, nil
	case "expression":
		strategy, err := custom.New("formula", custom.Formula(in.Formula))
		if err != nil {
			return answer{"error": true}, nil
		}
		value := appdimens.New(in.Screen.metrics()).Cdp(in.Base, strategy)
		if v := float64(value); math.IsNaN(v) || math.IsInf(v, 0) {
			return answer{"nonFinite": true}, nil
		}
		return answer{"value": value}, nil
	case "document":
		return answer{"accepted": new(custom.Set).Load([]byte(in.Document)) == nil}, nil
	case "custom":
		set, err := load(in.Document)
		if err != nil {
			return nil, err
		}
		strategy, ok := set.Get(in.Strategy)
		if !ok {
			return nil, fmt.Errorf("there is no strategy %q", in.Strategy)
		}
		s := strategy.Resolve(in.Screen.metrics())
		return answer{"factor": s.Factor(), "dp": s.Dp(in.Base), "spDp": s.Sp(in.Base), "rules": append([]string{}, s.Rules()...)}, nil
	}
	return answer{"unsupported": r.Op}, nil
}

func run(requests, answers string) error {
	in, err := os.Open(requests)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(answers)
	if err != nil {
		return err
	}
	defer out.Close()
	for _, s := range appdimens.Strategies() {
		strategies[s.String()] = s
	}
	buffer := bufio.NewWriter(out)
	decoder, encoder := json.NewDecoder(in), json.NewEncoder(buffer)
	for decoder.More() {
		var r request
		if err := decoder.Decode(&r); err != nil {
			return err
		}
		a, err := reply(&r)
		if err != nil {
			return fmt.Errorf("%s: %w", r.ID, err)
		}
		a["id"] = r.ID
		if err := encoder.Encode(a); err != nil {
			return err
		}
	}
	return buffer.Flush()
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: conformance <requests.jsonl> <answers.jsonl>")
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}
