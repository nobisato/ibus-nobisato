package main

import (
	"ibus-bamboo/config"
	"testing"

	ibus "github.com/BambooEngine/goibus"
	"github.com/BambooEngine/bamboo-core"
)

// commitModeClient models a text field behind IBus: hiding the pre-edit keeps
// its text, and a reset commits that text when the mode is PREEDIT_COMMIT,
// as GTK4 apps do after every native BackSpace.
type commitModeClient struct {
	*fakeEngine
	doc     []rune
	preedit string
	mode    uint32
}

func (c *commitModeClient) CommitText(t *ibus.Text) { c.doc = append(c.doc, []rune(t.Text)...) }
func (c *commitModeClient) UpdatePreeditTextWithMode(t *ibus.Text, pos uint32, visible bool, mode uint32) {
	c.preedit, c.mode = t.Text, mode
}
func (c *commitModeClient) HidePreeditText() {}
func (c *commitModeClient) reset() {
	if c.mode == ibus.IBUS_ENGINE_PREEDIT_COMMIT && c.preedit != "" {
		c.doc = append(c.doc, []rune(c.preedit)...)
	}
	c.preedit = ""
}

func TestPreeditNotCommittedAgainOnReset(t *testing.T) {
	c := &commitModeClient{fakeEngine: NewFakeEngine()}
	var cfg = config.DefaultCfg()
	cfg.DefaultInputMode = config.PreeditIM
	im := bamboo.ParseInputMethod(cfg.InputMethodDefinitions, cfg.InputMethod)
	e := NewIbusBambooEngine("test", &cfg, c, bamboo.NewEngine(im, cfg.Flags))
	for _, k := range "vieetj \b\b\b" {
		kv := uint32(k)
		if k == '\b' {
			kv = IBusBackSpace
		}
		if ok, _ := e.ProcessKeyEvent(kv, kv, 0); !ok && k == '\b' {
			c.doc = c.doc[:len(c.doc)-1] // the app deletes, then resets the IM
			c.reset()
			e.Reset()
		}
	}
	if got := string(c.doc); got != "vi" {
		t.Errorf("got %q, want %q", got, "vi")
	}
}
