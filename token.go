package appdimens

import (
	"errors"
	"fmt"
	"strings"
)

// Kind is what the size is for.
type Kind uint8

const (
	Dp Kind = iota // Dp is layout.
	Sp             // Sp is text that follows the font scale of the user.
	Em             // Em is text that ignores the font scale.
)

// String returns the letters in the short names, such as "dp".
func (k Kind) String() string { return nameOf([]string{"dp", "sp", "em"}, int(k)) }

// Token is a short name of the family, such as asdpPhia, already understood. The zero value is sdp.
//
// Make one with [MustToken] when the name is in your code, with [ParseToken] when it comes from a file, or by hand:
//
//	appdimens.Token{Strategy: appdimens.Auto, AspectRatio: true} // asdpa
type Token struct {
	Strategy  Strategy  // How it scales.
	Qualifier Qualifier // The side of the window that drives it.
	Inverter  Inverter  // Another side for one orientation.
	Kind      Kind      // Layout or text.
	// Px gives the result in physical pixels.
	Px bool
	// AspectRatio makes the factor also follow the aspect ratio (flag a).
	AspectRatio bool
	// IgnoreMultiWindow makes the factor 1 while the app shares the screen (flag i).
	IgnoreMultiWindow bool
}

// ErrName is the error of a name that is not in the family.
var ErrName = errors.New("not an AppDimens name; expected <strategy><s|h|w><dp|sp|em>[Px][a|i|ia][Ph|Lh|Pw|Lw]")

func nameError(name string) error { return fmt.Errorf("appdimens: %q: %w", name, ErrName) }

// ParseToken reads a name. The flags may come before or after the inverter, and Px after the kind or at the end, as in
// the other libraries of the family.
func ParseToken(name string) (Token, error) {
	for s := range strategies {
		if t, rest, ok := parseStart(Strategy(s), name); ok {
			// Only one strategy matches up to the kind, so there is nothing else to try.
			if t.parseEnd(rest) {
				return t, nil
			}
			break
		}
	}
	return Token{}, nameError(name)
}

// MustToken is like [ParseToken] and panics when the name is wrong. Use it for the variables of a package, so that a
// mistake appears as soon as the program or its tests start.
func MustToken(name string) Token {
	t, err := ParseToken(name)
	if err != nil {
		panic(err)
	}
	return t
}

func parseStart(s Strategy, name string) (t Token, rest string, ok bool) {
	rest, ok = strings.CutPrefix(name, s.Prefix())
	if !ok || len(rest) < 3 {
		return t, "", false
	}
	qualifier := strings.IndexByte("shw", rest[0])
	kind := strings.Index("dp sp em", rest[1:3])
	if qualifier < 0 || kind%3 != 0 {
		return t, "", false
	}
	return Token{Strategy: s, Qualifier: Qualifier(qualifier), Kind: Kind(kind / 3)}, rest[3:], true
}

func (t *Token) parseEnd(rest string) bool {
	take := func(text string) bool {
		var found bool
		rest, found = strings.CutPrefix(rest, text)
		return found
	}
	flags := func() {
		if !t.IgnoreMultiWindow && !t.AspectRatio {
			t.IgnoreMultiWindow = take("i")
			t.AspectRatio = take("a")
		}
	}
	t.Px = take("Px")
	flags()
	for i := PhToLw; i <= SwToPw; i++ {
		if inverters[i].on == t.Qualifier && take(inverters[i].suffix) {
			t.Inverter = i
			break
		}
	}
	flags()
	if !t.Px {
		t.Px = take("Px")
	}
	return rest == ""
}

// String returns the name in the spelling of the reference, such as sdpPhia. An inverter that belongs to another axis
// does nothing, so it has no name.
func (t Token) String() string {
	name := t.Strategy.Prefix() + nameOf([]string{"s", "h", "w"}, int(t.Qualifier)) + t.Kind.String()
	if t.Px {
		name += "Px"
	}
	if int(t.Inverter) < len(inverters) && inverters[t.Inverter].on == t.Qualifier {
		name += inverters[t.Inverter].suffix
	}
	if t.IgnoreMultiWindow {
		name += "i"
	}
	if t.AspectRatio {
		name += "a"
	}
	return name
}

// MarshalText writes the name, so that a token can be a value or a key in JSON and similar formats.
func (t Token) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

// UnmarshalText reads a name, as [ParseToken] does.
func (t *Token) UnmarshalText(text []byte) error {
	parsed, err := ParseToken(string(text))
	if err == nil {
		*t = parsed
	}
	return err
}
