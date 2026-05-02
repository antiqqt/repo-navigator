package tools

import (
	"slices"
	"testing"
)

type stubTool struct {
	name string
}

func (s stubTool) Name() string                   { return s.name }
func (s stubTool) Description() string            { return "stub" }
func (s stubTool) Execute(string) (string, error) { return "out", nil }

func TestRegistry_RegisterGet(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(stubTool{name: "a"}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(stubTool{name: "a"}); err == nil {
		t.Fatal("want duplicate error")
	}
	tool, ok := reg.Get("a")
	if !ok {
		t.Fatal()
	}
	out, err := tool.Execute("")
	if err != nil || out != "out" {
		t.Fatal(out, err)
	}
}

func TestRegistry_All_unordered(t *testing.T) {
	reg := NewRegistry()
	_ = reg.Register(stubTool{name: "z"})
	_ = reg.Register(stubTool{name: "m"})
	got := reg.All()
	if len(got) != 2 {
		t.Fatal(len(got))
	}
	names := []string{got[0].Name(), got[1].Name()}
	slices.Sort(names)
	if slices.Compare(names, []string{"m", "z"}) != 0 {
		t.Fatal(names)
	}
}
