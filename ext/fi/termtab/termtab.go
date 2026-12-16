// Package termtab is the source and the kind "term_tab" of goda-fi.vim
// (https://github.com/Shougo/goda-fi.vim), as ddt.vim's ddu source and kind
// ddt_tab: the tab pages, with the directory of their last UI.
//
// Add them in your configuration of goda-fi.vim:
//
//	import "github.com/Shougo/goda-term.vim/ext/fi/termtab"
//
//	b.AddSource(termtab.NewSource(termtab.Params{}))
//	b.AddKind(termtab.NewKind())
package termtab

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Shougo/goda-fi.vim/fi"
	"github.com/Shougo/goda.vim/sdk"
)

// Name is that of the source and of the kind.
const Name = "term_tab"

// ActionData is the action of an item.
type ActionData struct {
	Cwd   string `json:"cwd"`
	TabNr int    `json:"tabNr"`
}

type source struct{ p Params }

// NewSource returns the source with p; the source params of the options go
// over them.
func NewSource(p Params) fi.Source { return source{p} }

func (source) Name() string { return Name }
func (source) Kind() string { return Name }

func (s source) Gather(ctx context.Context, h sdk.Host, a fi.GatherArgs, emit func([]fi.Item) error) error {
	marks, err := paramMarks(s.p, a.SourceParams)
	if err != nil {
		return err
	}
	v, err := h.Call(ctx, "goda_term#fi#_tabs")
	if err != nil {
		return err
	}
	var tabs []tab
	if err := sdk.Decode(v, &tabs); err != nil {
		return err
	}
	// The marks, when a tab page has one: the others get spaces instead, as
	// many as the longest mark has characters.
	width := 0
	for _, t := range tabs {
		width = max(width, utf8.RuneCountInString(marks[t.State].Text))
	}
	items := make([]fi.Item, len(tabs))
	for i, t := range tabs {
		items[i] = fi.Item{Word: t.Word, Action: t.ActionData}
		if width == 0 {
			continue
		}
		m := marks[t.State]
		pad := strings.Repeat(" ", width-utf8.RuneCountInString(m.Text)+1)
		items[i].Display = m.Text + pad + t.Word
		if m.Text != "" && m.HlGroup != "" {
			items[i].Highlights = []fi.Highlight{{Name: "term_tab-state", HlGroup: m.HlGroup, Col: 1, Width: len(m.Text)}}
		}
	}
	return emit(items)
}

// tab is a tab page of goda_term#fi#_tabs(): State is that of the program
// of its terminals that matters most ("": none).
type tab struct {
	Word  string `json:"word"`
	State string `json:"state"`
	ActionData
}

// Mark is how a state is shown before the directory of a tab page: Text
// ("": nothing) in HlGroup.
type Mark struct {
	Text    string `json:"text"`
	HlGroup string `json:"hlGroup"`
}

// Params are the source params.
type Params struct {
	// Marks of the states ("working", "blocked", "error", "done" not seen
	// yet), over DefaultMarks: a field not given is the default.
	Marks map[string]MarkParam `json:"marks"`
}

// MarkParam is a Mark of the params: nil fields are the defaults.
type MarkParam struct {
	Text    *string `json:"text"`
	HlGroup *string `json:"hlGroup"`
}

// DefaultMarks are the marks of the states.
func DefaultMarks() map[string]Mark {
	return map[string]Mark{
		"working": {"…", "Comment"},
		"blocked": {"?", "WarningMsg"},
		"error":   {"!", "ErrorMsg"},
		"done":    {"●", "Special"},
	}
}

// paramMarks is DefaultMarks with the marks of base (those of NewSource),
// then those of the source params, over them.
func paramMarks(base Params, params fi.Params) (map[string]Mark, error) {
	var p Params
	if err := fi.Decode(params, &p); err != nil {
		return nil, err
	}
	marks := DefaultMarks()
	if err := overMarks(marks, base.Marks); err != nil {
		return nil, err
	}
	if err := overMarks(marks, p.Marks); err != nil {
		return nil, err
	}
	return marks, nil
}

// overMarks puts the fields of ms that are not nil over marks.
func overMarks(marks map[string]Mark, ms map[string]MarkParam) error {
	for state, m := range ms {
		d, ok := marks[state]
		if !ok {
			return fmt.Errorf("marks: unknown state %q (working, blocked, error or done)", state)
		}
		if m.Text != nil {
			d.Text = *m.Text
		}
		if m.HlGroup != nil {
			d.HlGroup = *m.HlGroup
		}
		marks[state] = d
	}
	return nil
}

type kind struct{}

// NewKind returns the kind.
func NewKind() fi.Kind { return kind{} }

func (kind) Name() string { return Name }

func data(items []fi.Item) []ActionData {
	var out []ActionData
	for _, it := range items {
		var d ActionData
		if it.Action != nil && sdk.Decode(it.Action, &d) == nil && d.TabNr > 0 {
			out = append(out, d)
		}
	}
	return out
}

// each runs the Vim function fn for each item.
func each(desc, fn string, args func(ActionData) []any) fi.Action {
	return fi.Action{
		Description: desc,
		Run: func(ctx context.Context, h sdk.Host, a fi.ActionArgs) (fi.ActionResult, error) {
			for _, d := range data(a.Items) {
				if _, err := h.Call(ctx, fn, args(d)...); err != nil {
					return fi.ActionResult{}, err
				}
			}
			return fi.ActionResult{}, nil
		},
	}
}

func (kind) Actions() map[string]fi.Action {
	tabnr := func(d ActionData) []any { return []any{d.TabNr} }
	return map[string]fi.Action{
		"delete": {
			Description: "Close the tab pages.",
			Run: func(ctx context.Context, h sdk.Host, a fi.ActionArgs) (fi.ActionResult, error) {
				tabnrs := []int{}
				for _, d := range data(a.Items) {
					tabnrs = append(tabnrs, d.TabNr)
				}
				_, err := h.Call(ctx, "goda_term#fi#_tab_delete", tabnrs)
				return fi.ActionResult{Flags: fi.Persist | fi.RefreshItems}, err
			},
		},
		"edit":   each("Change the directory of the tab page.", "goda_term#fi#_tab_edit", tabnr),
		"switch": each("Go to the tab page.", "goda_term#fi#_tab_switch", tabnr),
		"new": each("A new tab page in another directory.", "goda_term#fi#_tab_new",
			func(d ActionData) []any { return []any{d.TabNr, d.Cwd} }),
	}
}
