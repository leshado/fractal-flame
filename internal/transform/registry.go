package transform

import (
	"fmt"
	"sort"
	"strings"
)

func NewRegistry() map[string]Variation {
	list := []Variation{Linear{}, Sinusoidal{}, Spherical{}, Swirl{}, Horseshoe{}}
	out := make(map[string]Variation, len(list))
	for _, v := range list {
		out[v.Name()] = v
	}
	return out
}

func Build(names []string) ([]Variation, error) {
	reg := NewRegistry()
	out := make([]Variation, 0, len(names))
	for _, name := range names {
		v, ok := reg[strings.ToLower(strings.TrimSpace(name))]
		if !ok {
			return nil, fmt.Errorf("unknown variation %q (known: %s)", name, strings.Join(KnownNames(), ", "))
		}
		out = append(out, v)
	}
	return out, nil
}

func KnownNames() []string {
	reg := NewRegistry()
	names := make([]string, 0, len(reg))
	for n := range reg {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
