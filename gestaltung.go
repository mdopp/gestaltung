// Package gestaltung is the household's shared look: design tokens and base
// components as CSS (ADR 0001). A program embeds it at build time and puts
// CSS into its page's <style>; nothing loads it from another service at
// runtime.
package gestaltung

import (
	_ "embed"
	"encoding/json"
	"html/template"
)

// Tokens are the custom properties: colours for dark and light, type,
// spacing and radius.
//
//go:embed tokens.css
var Tokens string

// Components are the base components, written only in tokens.
//
//go:embed components.css
var Components string

// CSS is Tokens followed by Components: what a page puts in its <style>.
var CSS = Tokens + "\n" + Components

// Style returns CSS typed for html/template, so it can be placed inside a
// <style> element without being escaped.
func Style() template.CSS { return template.CSS(CSS) }

//go:embed displays.json
var displays []byte

// Display is what a room's page has in common on every device that shows it
// (ADR 0002 rule 29). Homes draws the Kobo's and the app draws the tablet's;
// each tests its own page against this.
type Display struct {
	Reiter  []string          `json:"reiter"`  // the tabs, in this order
	Zeichen map[string]string `json:"zeichen"` // a tab that is a sign, and still has its name
	Menue   []string          `json:"menue"`   // what stands behind „Menü“: a device may lack one, never reorder them
	Worte   map[string]string `json:"worte"`   // what a button is called
	Aufbau  []string          `json:"aufbau"`  // the page's parts from the top, where it stands upright
	Jetzt   []string          `json:"jetzt"`   // the one large thing at the bottom, the first there is
}

// Displays returns it.
func Displays() (d Display) {
	if err := json.Unmarshal(displays, &d); err != nil {
		panic(err) // embedded, and read by this package's test
	}
	return d
}
