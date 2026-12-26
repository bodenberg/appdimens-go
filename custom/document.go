package custom

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/bodenberg/appdimens-go"
)

// maxAncestors is how many strategies of one document may extend one another in a row.
const maxAncestors = 64

// maxNesting limits the objects and lists inside one another. A real document needs fewer than 10.
const maxNesting = 64

// decode reads a document. find gives the strategies that exist outside it.
func decode(document []byte, find func(string) (*Strategy, bool)) (list []*Strategy, fallback string, err error) {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber() // to round each number once, straight to 32 bits
	var root any
	if err := decoder.Decode(&root); err != nil {
		return nil, "", fmt.Errorf("invalid JSON: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, "", errors.New("invalid JSON: there is something after the document")
	}
	if nesting(root) > maxNesting {
		return nil, "", errors.New("invalid JSON: nested too deeply")
	}

	r := reader{}
	items, isList := root.([]any)
	if object, ok := root.(map[string]any); ok {
		items = []any{object}
		if object["strategies"] != nil {
			if number, ok := object["version"].(json.Number); ok {
				if version, _ := number.Float64(); version >= 2 {
					return nil, "", fmt.Errorf("version %s is newer than this library", number)
				}
			}
			fallback, _ = object["default"].(string)
			items = r.array(object["strategies"], "strategies")
		}
	} else if !isList {
		return nil, "", errors.New("a document is an object or a list")
	}

	family := family{r: &r, find: find, items: make(map[string]*member, len(items))}
	order := make([]*member, 0, len(items))
	for i, item := range items {
		path := fmt.Sprintf("strategies[%d]", i)
		object := r.object(item, path)
		id, ok := object["id"].(string)
		if !ok {
			r.fail(path, "an object with a text \"id\"")
		} else if family.items[id] != nil {
			r.set(fmt.Errorf("%s: the id %q is repeated", path, id))
		}
		if r.err != nil {
			return nil, "", r.err
		}
		m := &member{id: id, object: object}
		family.items[id] = m
		order = append(order, m)
	}
	for _, m := range order {
		list = append(list, family.build(m, 0))
		if r.err != nil {
			return nil, "", r.err
		}
	}
	return list, fallback, r.err
}

// nesting returns how many objects and lists are inside one another. encoding/json already stops at 10,000, so this
// recursion ends well before the stack does.
func nesting(value any) int {
	deepest := 0
	switch value := value.(type) {
	case map[string]any:
		for _, inside := range value {
			deepest = max(deepest, nesting(inside))
		}
	case []any:
		for _, inside := range value {
			deepest = max(deepest, nesting(inside))
		}
	default:
		return 0
	}
	return deepest + 1
}

type member struct {
	id     string
	object map[string]any
	busy   bool
	done   *Strategy
}

type family struct {
	r     *reader
	find  func(string) (*Strategy, bool)
	items map[string]*member
}

// build makes a strategy after its ancestors.
func (f *family) build(m *member, depth int) *Strategy {
	if m.done != nil {
		return m.done
	}
	parent := &Strategy{}
	if id, ok := m.object["extends"].(string); ok {
		sibling := f.items[id]
		switch {
		case sibling != nil && sibling.busy || id == m.id:
			f.r.set(fmt.Errorf("%s: \"extends\" goes around in a circle", m.id))
		case sibling != nil && depth >= maxAncestors:
			f.r.set(fmt.Errorf("%s: \"extends\" is too long", m.id))
		case sibling != nil:
			m.busy = true
			parent = f.build(sibling, depth+1)
			m.busy = false
		default:
			if parent, ok = f.find(id); !ok {
				f.r.set(fmt.Errorf("%s: it extends %q, which does not exist", m.id, id))
			}
		}
	}
	if f.r.err != nil {
		return nil
	}
	m.done = f.r.strategy(m, *parent)
	return m.done
}

// reader keeps the first error and gives empty values after it.
type reader struct{ err error }

func (r *reader) set(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) fail(path, expected string) { r.set(fmt.Errorf("%s must be %s", path, expected)) }

func (r *reader) object(value any, path string) map[string]any {
	object, ok := value.(map[string]any)
	if !ok {
		r.fail(path, "an object")
	}
	return object
}

func (r *reader) array(value any, path string) []any {
	array, ok := value.([]any)
	if !ok {
		r.fail(path, "a list")
	}
	return array
}

// The following read a field that may be missing. An explicit null counts as missing.

func (r *reader) number(of map[string]any, path, name string) opt[float32] {
	switch value := of[name].(type) {
	case nil:
	case json.Number:
		number, err := strconv.ParseFloat(value.String(), 32)
		if err == nil {
			return some(float32(number))
		}
		r.fail(path+"."+name, "a number that fits in 32 bits")
	default:
		r.fail(path+"."+name, "a number")
	}
	return opt[float32]{}
}

func (r *reader) boolean(of map[string]any, path, name string) opt[bool] {
	switch value := of[name].(type) {
	case nil:
	case bool:
		return some(value)
	default:
		r.fail(path+"."+name, "true or false")
	}
	return opt[bool]{}
}

func (r *reader) limits(of map[string]any, path, name string) limits {
	if of[name] == nil {
		return limits{}
	}
	path += "." + name
	object := r.object(of[name], path)
	return limits{r.number(object, path, "min"), r.number(object, path, "max")}
}

func (r *reader) strategy(m *member, parent Strategy) *Strategy {
	d := draft{set: r.settings(m.object, m.id)}
	if rules := m.object["rules"]; rules != nil {
		path := m.id + ".rules"
		for i, item := range r.array(rules, path) {
			d.rules = append(d.rules, r.rule(item, fmt.Sprintf("%s[%d]", path, i)))
		}
	}
	// An explicit null drops what the parent has.
	dropped := func(name string) bool {
		value, there := m.object[name]
		return there && value == nil
	}
	if dropped("clamp") {
		parent.set.factor = limits{}
	}
	if dropped("valueClamp") {
		parent.set.value = limits{}
	}
	if dropped("formula") {
		parent.set.final = opt[final]{}
	}
	if r.err != nil {
		return nil
	}
	s, err := d.build(m.id, &parent)
	if err != nil {
		r.set(err)
	}
	return s
}

// settings ignores a reference, an axis or an extends of the wrong type, as the reference library of the family does,
// so that a document loads here when it loads there. The same goes for the name and the orientation of a rule.
func (r *reader) settings(of map[string]any, path string) settings {
	var s settings
	if object, ok := of["reference"].(map[string]any); ok {
		width := r.number(object, path+".reference", "width").or(some(defaults.reference.v.width))
		height := r.number(object, path+".reference", "height").or(some(defaults.reference.v.height))
		s.reference = some(size{width.v, height.v})
	}
	if name, ok := of["axis"].(string); ok {
		for i, known := range axisNames {
			if strings.EqualFold(known, name) {
				s.axis = some(Axis(i))
			}
		}
		if strings.EqualFold(name, "smallest_width") {
			s.axis = some(SmallestWidth)
		}
		if !s.axis.ok {
			r.fail(path+".axis", "smallestWidth, width, height, min, max, diagonal or perimeter")
		}
	}
	if value := of["curve"]; value != nil {
		s.curve = some(r.curve(value, path+".curve"))
	}
	s.multiplier = r.number(of, path, "multiplier")
	s.factor = r.limits(of, path, "clamp")
	s.value = r.limits(of, path, "valueClamp")
	if object, ok := of["aspectRatio"].(map[string]any); ok {
		s.aspectRatio = r.boolean(object, path+".aspectRatio", "enabled").or(some(true))
		s.sensitivity = r.number(object, path+".aspectRatio", "sensitivity")
	} else {
		s.aspectRatio = r.boolean(of, path, "aspectRatio")
	}
	s.sensitivity = s.sensitivity.or(r.number(of, path, "sensitivity"))
	switch value := of["fontScale"].(type) {
	case nil:
	case map[string]any:
		highest := r.number(value, path+".fontScale", "max")
		if highest.v <= 0 {
			r.fail(path+".fontScale.max", "a number above 0")
		}
		s.font = some(fontPolicy{max: highest.v})
	default:
		switch value {
		case "follow":
			s.font = some(fontPolicy{max: infinity})
		case "ignore":
			s.font = some(fontPolicy{ignore: true})
		default:
			r.fail(path+".fontScale", `"follow", "ignore" or {"max": number}`)
		}
	}
	s.ignoreMulti = r.boolean(of, path, "ignoreMultiWindow")
	if value := of["formula"]; value != nil {
		s.final = some(final{formula: r.formula(value, path+".formula")})
	}
	return s
}

func (r *reader) formula(value any, path string) *formula {
	text, ok := value.(string)
	if !ok {
		r.fail(path, "a text")
		return nil
	}
	f, err := parseFormula(text)
	if err != nil {
		r.set(fmt.Errorf("%s: %w", path, err))
	}
	return f
}

func (r *reader) curve(value any, path string) curve {
	kind, isName := value.(string)
	var object map[string]any
	if !isName {
		object = r.object(value, path)
		kind, _ = object["type"].(string)
	}
	c := curve{kind: kind}
	switch kind {
	case linear:
	case power, logarithmic, interpolated, constant:
		n := numberOf[kind]
		c.number = r.number(object, path, n.name).or(some(n.value)).v
	case expression:
		c.formula = r.formula(object["expression"], path+".expression")
	case breakpoints:
		path += ".points"
		for i, item := range r.array(object["points"], path) {
			path := fmt.Sprintf("%s[%d]", path, i)
			point := r.object(item, path)
			at, factor := r.number(point, path, "at"), r.number(point, path, "factor")
			if !at.ok || !factor.ok {
				r.fail(path, `{"at": number, "factor": number}`)
			}
			c.points = append(c.points, Point{at.v, factor.v})
		}
	default:
		r.fail(path, "linear, power, logarithmic, interpolated, constant, breakpoints or expression")
	}
	return c
}

func (r *reader) rule(value any, path string) rule {
	object := r.object(value, path)
	out := rule{set: r.settings(r.object(object["set"], path+".set"), path+".set")}
	out.name, _ = object["name"].(string)
	if object["when"] == nil {
		return out
	}
	path += ".when"
	when := r.object(object["when"], path)
	out.when = condition{
		smallestWidth: Range(r.limits(when, path, "smallestWidth")),
		width:         Range(r.limits(when, path, "width")),
		height:        Range(r.limits(when, path, "height")),
		aspectRatio:   Range(r.limits(when, path, "aspectRatio")),
	}
	if value := when["device"]; value != nil {
		names, isList := value.([]any)
		if !isList {
			names = []any{value}
		}
		out.when.devices = some(uint16(0))
		for _, value := range names {
			name, _ := value.(string)
			device, ok := appdimens.ParseDevice(name)
			if !ok {
				r.fail(path+".device", "phone, tablet, desktop, tv, watch, car or vr, or a list of them")
			}
			out.when.devices.v |= 1 << device
		}
	}
	if name, ok := when["orientation"].(string); ok {
		switch name {
		case "portrait":
			out.when.orientation = appdimens.Portrait
		case "landscape":
			out.when.orientation = appdimens.Landscape
		default:
			r.fail(path+".orientation", `"portrait" or "landscape"`)
		}
	}
	if multi := r.boolean(when, path, "multiWindow"); multi.ok {
		out.when.multi = Off
		if multi.v {
			out.when.multi = On
		}
	}
	return out
}

// The types below give the document its fields and their order.

type jsonSize struct {
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
}

type jsonLimits struct {
	Min *float32 `json:"min,omitempty"`
	Max *float32 `json:"max,omitempty"`
}

type jsonSettings struct {
	Reference         *jsonSize      `json:"reference,omitempty"`
	Axis              string         `json:"axis,omitempty"`
	Curve             map[string]any `json:"curve,omitempty"`
	Multiplier        *float32       `json:"multiplier,omitempty"`
	Clamp             *jsonLimits    `json:"clamp,omitempty"`
	ValueClamp        *jsonLimits    `json:"valueClamp,omitempty"`
	AspectRatio       *bool          `json:"aspectRatio,omitempty"`
	Sensitivity       *float32       `json:"sensitivity,omitempty"`
	FontScale         any            `json:"fontScale,omitempty"`
	IgnoreMultiWindow *bool          `json:"ignoreMultiWindow,omitempty"`
	Formula           string         `json:"formula,omitempty"`
}

type jsonMatch struct {
	Device        *[]string   `json:"device,omitempty"`
	Orientation   string      `json:"orientation,omitempty"`
	SmallestWidth *jsonLimits `json:"smallestWidth,omitempty"`
	Width         *jsonLimits `json:"width,omitempty"`
	Height        *jsonLimits `json:"height,omitempty"`
	AspectRatio   *jsonLimits `json:"aspectRatio,omitempty"`
	MultiWindow   *bool       `json:"multiWindow,omitempty"`
}

type jsonRule struct {
	Name string       `json:"name,omitempty"`
	When jsonMatch    `json:"when"`
	Set  jsonSettings `json:"set"`
}

type jsonStrategy struct {
	ID string `json:"id"`
	jsonSettings
	Rules []jsonRule `json:"rules,omitempty"`
}

var errCode = errors.New("a function cannot be written to JSON")

func (l limits) json() *jsonLimits {
	if l == (limits{}) {
		return nil
	}
	return &jsonLimits{l.min.ptr(), l.max.ptr()}
}

func (s *settings) json() (jsonSettings, error) {
	out := jsonSettings{
		Multiplier: s.multiplier.ptr(), Clamp: s.factor.json(), ValueClamp: s.value.json(),
		AspectRatio: s.aspectRatio.ptr(), Sensitivity: s.sensitivity.ptr(), IgnoreMultiWindow: s.ignoreMulti.ptr(),
	}
	if s.reference.ok {
		out.Reference = &jsonSize{s.reference.v.width, s.reference.v.height}
	}
	if s.axis.ok {
		out.Axis = s.axis.v.String()
	}
	if c := s.curve.v; s.curve.ok {
		if c.kind == code {
			return out, errCode
		}
		out.Curve = map[string]any{"type": c.kind}
		if n, ok := numberOf[c.kind]; ok {
			out.Curve[n.name] = c.number
		}
		if c.kind == expression {
			out.Curve["expression"] = c.formula.source
		}
		if c.kind == breakpoints {
			points := make([]map[string]float32, len(c.points))
			for i, p := range c.points {
				points[i] = map[string]float32{"at": p.At, "factor": p.Factor}
			}
			out.Curve["points"] = points
		}
	}
	if f := s.font; f.ok {
		switch {
		case f.v.ignore:
			out.FontScale = "ignore"
		case f.v.max == infinity:
			out.FontScale = "follow"
		default:
			out.FontScale = jsonLimits{Max: &f.v.max}
		}
	}
	if f := s.final; f.ok {
		if f.v.code != nil {
			return out, errCode
		}
		out.Formula = f.v.formula.source
	}
	return out, nil
}

func (c *condition) json() jsonMatch {
	out := jsonMatch{
		SmallestWidth: limits(c.smallestWidth).json(), Width: limits(c.width).json(),
		Height: limits(c.height).json(), AspectRatio: limits(c.aspectRatio).json(),
	}
	if c.devices.ok {
		names := []string{}
		for _, d := range appdimens.Devices() {
			if c.devices.v&(1<<d) != 0 {
				names = append(names, d.String())
			}
		}
		out.Device = &names
	}
	if c.orientation != appdimens.AutoOrientation {
		out.Orientation = c.orientation.String()
	}
	if c.multi != Either {
		on := c.multi == On
		out.MultiWindow = &on
	}
	return out
}

func (s *Strategy) json() (out jsonStrategy, err error) {
	out.ID = s.id
	out.jsonSettings, err = s.set.json()
	s.each(func(_ int, r *rule) {
		set, ruleErr := r.set.json()
		if err == nil {
			err = ruleErr
		}
		out.Rules = append(out.Rules, jsonRule{Name: r.name, When: r.when.json(), Set: set})
	})
	if err != nil {
		err = fmt.Errorf("custom: %s: %w", s.id, err)
	}
	return out, err
}

// MarshalJSON writes the strategy as an object that every library of the family reads. It fails when a part of the
// strategy is a function. What it inherited is written with it, so it needs no parent.
func (s *Strategy) MarshalJSON() ([]byte, error) {
	out, err := s.json()
	if err != nil {
		return nil, err
	}
	return json.Marshal(out)
}

// MarshalJSON writes your strategies as a document that every library of the family reads. It fails when a part of them
// is a function.
func (s *Set) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Version    int         `json:"version"`
		Default    string      `json:"default,omitempty"`
		Strategies []*Strategy `json:"strategies"`
	}{1, s.fallback, s.All()})
}
