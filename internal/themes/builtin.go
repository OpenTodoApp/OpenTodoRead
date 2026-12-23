package themes

import (
	_ "embed"
	"encoding/json"
)

// Theme is a theme the app has, without its colours.
type Theme struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Author string `json:"author"`
	Kind   string `json:"kind"`
}

//go:embed builtin.json
var builtin []byte

// Builtin lists the themes that come with the app: for each side OpenTodo's own, then the palettes by name.
var Builtin = func() (list []Theme) {
	if err := json.Unmarshal(builtin, &list); err != nil {
		panic(err) // the file is part of the program
	}
	return list
}()
