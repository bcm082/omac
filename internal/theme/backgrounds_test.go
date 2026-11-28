package theme

import (
	"reflect"
	"testing"
)

func TestAddBackgrounds(t *testing.T) {
	nord := &Theme{Name: "nord", Files: map[string]string{
		"colors.toml":         "c",
		"backgrounds/own.png": "own-sha",
	}}
	byName := map[string]*Theme{"nord": nord}
	var tr treeResp
	for _, p := range []struct{ typ, path string }{
		{"blob", "nord/1-fjord.webp"},
		{"blob", "nord/own.png"},            // theme's own file wins
		{"blob", "nord/intros/1-fjord.mp4"}, // not a still
		{"blob", "unknown/1-x.jpg"},         // no such theme
		{"blob", "README.md"},
		{"tree", "nord"},
	} {
		tr.Tree = append(tr.Tree, struct{ Path, Type, Sha string }{p.path, p.typ, "sha-" + p.path})
	}
	addBackgrounds(byName, BackgroundsRepo, "master", tr)

	if got, want := nord.Backgrounds(), []string{"backgrounds/1-fjord.webp", "backgrounds/own.png"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Backgrounds() = %v, want %v", got, want)
	}
	if e := nord.Remote["backgrounds/1-fjord.webp"]; e.Path != "nord/1-fjord.webp" || e.Repo != BackgroundsRepo {
		t.Fatalf("remote entry = %+v", e)
	}
	if _, ok := nord.Remote["backgrounds/own.png"]; ok {
		t.Fatal("remote entry shadows the theme's own background")
	}
	if !nord.Has("backgrounds/1-fjord.webp") {
		t.Fatal("Has() misses a remote background")
	}
}
