package termtab

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/Shougo/goda-fi.vim/fi"
	"github.com/Shougo/goda.vim/sdk"
)

type host struct{ calls []string }

func (h *host) Meta() sdk.Meta { return sdk.Meta{} }
func (h *host) Call(_ context.Context, fn string, args ...any) (any, error) {
	h.calls = append(h.calls, fmt.Sprintln(fn, args)[:len(fmt.Sprintln(fn, args))-1])
	if fn == "goda_term#fi#_tabs" {
		return []any{
			map[string]any{"word": "/a", "cwd": "/a", "tabNr": int64(1)},
			map[string]any{"word": "[no goda-term] /b", "cwd": "/b", "tabNr": int64(2)},
		}, nil
	}
	return nil, nil
}
func (h *host) Notify(context.Context, string, ...any) error { return nil }
func (h *host) Eval(context.Context, string) (any, error)    { return nil, nil }
func (h *host) Cmd(context.Context, string) error            { return nil }

func TestTermTab(t *testing.T) {
	var items []fi.Item
	h := &host{}
	err := NewSource(Params{}).Gather(context.Background(), h, fi.GatherArgs{},
		func(it []fi.Item) error { items = append(items, it...); return nil })
	if err != nil || len(items) != 2 || items[1].Word != "[no goda-term] /b" {
		t.Fatalf("%+v %v", items, err)
	}
	acts := NewKind().Actions()
	h.calls = nil
	res, err := acts["delete"].Run(context.Background(), h, fi.ActionArgs{Items: items})
	if err != nil || res.Flags != fi.Persist|fi.RefreshItems {
		t.Errorf("delete %+v %v", res, err)
	}
	if _, err := acts["new"].Run(context.Background(), h, fi.ActionArgs{Items: items[1:]}); err != nil {
		t.Fatal(err)
	}
	if _, err := acts["switch"].Run(context.Background(), h, fi.ActionArgs{Items: items[:1]}); err != nil {
		t.Fatal(err)
	}
	want := []string{"goda_term#fi#_tab_delete [[1 2]]", "goda_term#fi#_tab_new [2 /b]", "goda_term#fi#_tab_switch [1]"}
	if !slices.Equal(h.calls, want) {
		t.Errorf("calls %q", h.calls)
	}
}

// tabsHost answers goda_term#fi#_tabs() with tabs.
type tabsHost struct{ tabs []any }

func (h *tabsHost) Meta() sdk.Meta                                    { return sdk.Meta{} }
func (h *tabsHost) Call(context.Context, string, ...any) (any, error) { return h.tabs, nil }
func (h *tabsHost) Notify(context.Context, string, ...any) error      { return nil }
func (h *tabsHost) Eval(context.Context, string) (any, error)         { return nil, nil }
func (h *tabsHost) Cmd(context.Context, string) error                 { return nil }

func gather(t *testing.T, tabs ...map[string]any) []fi.Item {
	t.Helper()
	return gatherWith(t, nil, tabs...)
}

func gatherWith(t *testing.T, params fi.Params, tabs ...map[string]any) []fi.Item {
	t.Helper()
	h := &tabsHost{}
	for _, tb := range tabs {
		h.tabs = append(h.tabs, tb)
	}
	var items []fi.Item
	err := NewSource(Params{}).Gather(context.Background(), h, fi.GatherArgs{SourceParams: params}, func(is []fi.Item) error {
		items = append(items, is...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// The state of a tab page (OSC 7501) is a mark before its directory, the
// others have spaces; without any, the directories alone.
func TestStates(t *testing.T) {
	items := gather(t,
		map[string]any{"word": "/a", "cwd": "/a", "tabNr": 1, "state": "blocked"},
		map[string]any{"word": "/b", "cwd": "/b", "tabNr": 2, "state": ""},
		map[string]any{"word": "/c", "cwd": "/c", "tabNr": 3, "state": "done"})
	var got []string
	for _, it := range items {
		got = append(got, it.Display)
	}
	if want := []string{"? /a", "  /b", "● /c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("displays = %q, want %q", got, want)
	}
	if hl := items[2].Highlights; len(hl) != 1 || hl[0].HlGroup != "Special" || hl[0].Col != 1 || hl[0].Width != len("●") {
		t.Errorf("highlights of done = %+v", hl)
	}
	if items[0].Word != "/a" || items[0].Action != (ActionData{Cwd: "/a", TabNr: 1}) {
		t.Errorf("item = %+v", items[0])
	}
	items = gather(t, map[string]any{"word": "/a", "cwd": "/a", "tabNr": 1, "state": ""})
	if items[0].Display != "" || items[0].Highlights != nil {
		t.Errorf("no state: %+v", items[0])
	}
}

// The marks of the params: a field not given is the default; an empty text
// shows nothing; the spaces are as wide as the longest mark.
func TestMarks(t *testing.T) {
	params := fi.Params{"marks": map[string]any{
		"done":    map[string]any{"text": "✓"},
		"blocked": map[string]any{"text": "[?]", "hlGroup": "Todo"},
		"working": map[string]any{"text": ""},
	}}
	items := gatherWith(t, params,
		map[string]any{"word": "/a", "cwd": "/a", "tabNr": 1, "state": "done"},
		map[string]any{"word": "/b", "cwd": "/b", "tabNr": 2, "state": "blocked"},
		map[string]any{"word": "/c", "cwd": "/c", "tabNr": 3, "state": "working"})
	var got []string
	for _, it := range items {
		got = append(got, it.Display)
	}
	if want := []string{"✓   /a", "[?] /b", "    /c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("displays = %q, want %q", got, want)
	}
	if hl := items[0].Highlights; len(hl) != 1 || hl[0].HlGroup != "Special" || hl[0].Width != len("✓") {
		t.Errorf("done keeps its highlight: %+v", hl)
	}
	if hl := items[1].Highlights; len(hl) != 1 || hl[0].HlGroup != "Todo" || hl[0].Width != 3 {
		t.Errorf("blocked: %+v", hl)
	}
	if items[2].Highlights != nil {
		t.Errorf("working without a mark: %+v", items[2].Highlights)
	}
	err := NewSource(Params{}).Gather(context.Background(), &tabsHost{}, fi.GatherArgs{SourceParams: fi.Params{
		"marks": map[string]any{"idle": map[string]any{"text": "-"}}}}, func([]fi.Item) error { return nil })
	if err == nil {
		t.Error("an unknown state: no error")
	}
}

// The marks of NewSource, under those of the source params.
func TestNewSourceParams(t *testing.T) {
	text, hl, sp := "B", "Todo", "S"
	src := NewSource(Params{Marks: map[string]MarkParam{
		"blocked": {Text: &text, HlGroup: &hl},
		"done":    {Text: &text},
	}})
	h := &tabsHost{tabs: []any{
		map[string]any{"word": "/a", "cwd": "/a", "tabNr": 1, "state": "blocked"},
		map[string]any{"word": "/b", "cwd": "/b", "tabNr": 2, "state": "done"},
		map[string]any{"word": "/c", "cwd": "/c", "tabNr": 3, "state": "error"},
	}}
	var items []fi.Item
	if err := src.Gather(context.Background(), h, fi.GatherArgs{SourceParams: fi.Params{
		"marks": map[string]any{"done": map[string]any{"text": sp}}}}, func(is []fi.Item) error {
		items = append(items, is...)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range items {
		got = append(got, it.Display)
	}
	if want := []string{"B /a", "S /b", "! /c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("displays = %q, want %q", got, want)
	}
	if hl := items[0].Highlights; len(hl) != 1 || hl[0].HlGroup != "Todo" {
		t.Errorf("blocked: %+v", hl)
	}
}
