package gestaltung

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestDisplays(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader(string(displays)))
	dec.DisallowUnknownFields()
	var streng Display
	if err := dec.Decode(&streng); err != nil {
		t.Fatal(err)
	}
	d := Displays()
	if len(d.Reiter) != 4 || !slices.Contains(d.Reiter, "Menü") {
		t.Errorf("tabs %q: rule 3 allows five, the page has room for four", d.Reiter)
	}
	for _, l := range [][]string{d.Reiter, d.Menue, d.Aufbau} {
		s := slices.Clone(l)
		slices.Sort(s)
		if len(l) == 0 || len(slices.Compact(s)) != len(l) || slices.Contains(l, "") {
			t.Errorf("%q: empty, or something twice", l)
		}
	}
	if d.Worte["sender"] == "" || d.Worte["drauf"] == "" {
		t.Errorf("words %q", d.Worte)
	}
}
