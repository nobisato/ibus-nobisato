package config

import (
	"encoding/json"
	"testing"
)

func TestSavedConfigKeepsDefaultModeMapping(t *testing.T) {
	var c = DefaultCfg()
	saved := `{"DefaultInputMode": 3, "InputModeMapping": {"code:code": 1, "org.gnome.Nautilus:org.gnome.Nautilus": 2}}`
	if err := json.Unmarshal([]byte(saved), &c); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{
		"code:code":                             PreeditIM,
		"gnome-text-editor:gnome-text-editor":   PreeditIM,
		"org.gnome.Nautilus:org.gnome.Nautilus": SurroundingTextIM, // the user's choice wins
	}
	for k, v := range want {
		if c.InputModeMapping[k] != v {
			t.Errorf("%s = %d, want %d", k, c.InputModeMapping[k], v)
		}
	}
}
