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
	if len(d.Reiter) > 5 || !slices.Contains(d.Reiter, "Menü") || len(d.Zeichen) != 1 || d.Zeichen["Menü"] == "" {
		t.Errorf("tabs %q, signs %q: rule 3 allows five, and one of them only as a sign", d.Reiter, d.Zeichen)
	}
	for _, l := range [][]string{d.Reiter, d.Menue, d.Aufbau, d.Jetzt} {
		s := slices.Clone(l)
		slices.Sort(s)
		if len(l) == 0 || len(slices.Compact(s)) != len(l) || slices.Contains(l, "") {
			t.Errorf("%q: empty, or something twice", l)
		}
	}
	if d.Worte["weg"] == "" || d.Worte["drauf"] == "" {
		t.Errorf("words %q", d.Worte)
	}
}
