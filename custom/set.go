package custom

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// known has the built-in strategies and then the presets, in the format of the documents.
const known = `[
{"id":"scaled"},
{"id":"power","curve":"power"},
{"id":"logarithmic","curve":"logarithmic"},
{"id":"interpolated","curve":"interpolated"},
{"id":"diagonal","axis":"diagonal"},
{"id":"perimeter","axis":"perimeter"},
{"id":"fixed","curve":"constant"},
{"id":"tabletFriendly","clamp":{"max":1.8},"rules":[{"name":"large","when":{"device":["tablet","desktop"]},"set":{"curve":{"type":"power","exponent":0.5}}}]},
{"id":"compactFirst","reference":{"width":360,"height":640},"curve":"interpolated","clamp":{"min":0.9,"max":1.4}},
{"id":"tvSafe","rules":[{"name":"tv","when":{"device":"tv"},"set":{"axis":"height","reference":{"width":960,"height":540},"clamp":{"min":1,"max":2}}}]},
{"id":"wearable","rules":[{"name":"watch","when":{"device":"watch"},"set":{"axis":"min","reference":{"width":192,"height":192},"clamp":{"min":0.85,"max":1.15}}}]},
{"id":"gameHud","axis":"min","curve":{"type":"power","exponent":0.85},"aspectRatio":true,"clamp":{"min":0.75,"max":2.5},"fontScale":"ignore"},
{"id":"readableText","curve":"logarithmic","fontScale":{"max":1.3}}
]`

var builtIn = sync.OnceValue(func() []*Strategy {
	list, _, err := decode([]byte(known), func(string) (*Strategy, bool) { return nil, false })
	if err != nil {
		panic(err) // the text is a constant of this package and a test reads it
	}
	return list
})

// BuiltIn returns the strategies that always exist: scaled, power, logarithmic, interpolated, diagonal, perimeter and
// fixed, and the presets tabletFriendly, compactFirst, tvSafe, wearable, gameHud and readableText.
func BuiltIn() []*Strategy { return slices.Clone(builtIn()) }

// Set keeps strategies by id: yours and the built-in ones. The zero value has only the built-in ones.
//
// There is no global set. Keep one where your theme lives. Goroutines can read a set at the same time, but not while
// one of them changes it.
type Set struct {
	own      map[string]*Strategy
	fallback string
}

// Load adds the strategies of a JSON document and uses its default, when it has one. The format is in the [guide].
//
// Either everything is valid, or nothing changes and the error says where the problem is.
//
// [guide]: https://github.com/bodenberg/appdimens-go/blob/main/docs/CUSTOM.md#json
func (s *Set) Load(document []byte) error {
	list, fallback, err := decode(document, s.Get)
	if err != nil {
		return fmt.Errorf("custom: %w", err)
	}
	next := Set{own: maps.Clone(s.own), fallback: s.fallback}
	for _, strategy := range list {
		next.Add(strategy)
	}
	if fallback != "" {
		if err := next.SetDefault(fallback); err != nil {
			return err
		}
	}
	*s = next
	return nil
}

// UnmarshalJSON is [Set.Load], for a set inside another document.
func (s *Set) UnmarshalJSON(document []byte) error { return s.Load(document) }

// Add adds one strategy, in the place of another with the same id.
func (s *Set) Add(strategy *Strategy) {
	if s.own == nil {
		s.own = make(map[string]*Strategy)
	}
	s.own[strategy.id] = strategy
}

// Remove takes out a strategy of yours.
func (s *Set) Remove(id string) { delete(s.own, id) }

// Get returns the strategy with this id. Yours come first and may hide a built-in one. The built-in ids ignore case.
func (s *Set) Get(id string) (*Strategy, bool) {
	if strategy, ok := s.own[id]; ok {
		return strategy, true
	}
	for _, strategy := range builtIn() {
		if strings.EqualFold(strategy.id, id) {
			return strategy, true
		}
	}
	return nil, false
}

// All returns your strategies, sorted by id.
func (s *Set) All() []*Strategy {
	all := make([]*Strategy, 0, len(s.own))
	for _, strategy := range s.own {
		all = append(all, strategy)
	}
	slices.SortFunc(all, func(a, b *Strategy) int { return strings.Compare(a.id, b.id) })
	return all
}

// Default returns the strategy to use when nobody names one: the one chosen, or scaled.
func (s *Set) Default() *Strategy {
	if strategy, ok := s.Get(s.fallback); ok {
		return strategy
	}
	return builtIn()[0]
}

// SetDefault chooses the default strategy.
func (s *Set) SetDefault(id string) error {
	if _, ok := s.Get(id); !ok {
		return fmt.Errorf("custom: there is no strategy %q to be the default", id)
	}
	s.fallback = id
	return nil
}
