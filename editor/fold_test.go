package editor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Borderliner/nem/text"
)

func newPythonTestEditor(t *testing.T, name string, src string) *Editor {
	t.Helper()
	dir := t.TempDir()
	e, _ := newTestEditor(t)
	p := filepath.Join(dir, name)
	writeFile(t, p, src)
	visiting(t, e, p)
	return e
}

func TestPythonFoldDefAndClass(t *testing.T) {
	src := strings.Join([]string{
		"class Foo:",
		"    def bar(self, x):",
		"        if x > 0:",
		"            return x",
		"        return 0",
		"",
		"    async def baz(self):",
		"        return 1",
		"",
		"",
		"def top(a,",
		"        b):",
		"    return a + b",
	}, "\n")
	e := newPythonTestEditor(t, "app.py", src)
	b := e.Buf()

	// Fold inner method bar from inside its body (line 3: "return x").
	e.Active().Pt = text.Pos{Line: 3, Col: 12}
	press(t, e, "C-x", "x", "f")
	if e.Active().Pt.Line != 1 {
		t.Fatalf("point moved to line %d, want 1 (def bar)", e.Active().Pt.Line)
	}
	end, ok := b.FoldEnd(1)
	if !ok || end != 4 {
		t.Fatalf("def bar fold = (%d, %v), want (4, true)", end, ok)
	}
	// Trailing blank line (5) and def baz (6) stay visible.
	if b.IsHidden(5) || b.IsHidden(6) {
		t.Fatalf("lines after def bar should stay visible")
	}

	// C-n from def bar (line 1) skips hidden lines 2..4 and lands on line 5.
	press(t, e, "C-n")
	if e.Active().Pt.Line != 5 {
		t.Fatalf("C-n landed on line %d, want 5", e.Active().Pt.Line)
	}
	// C-p returns to line 1.
	press(t, e, "C-p")
	if e.Active().Pt.Line != 1 {
		t.Fatalf("C-p landed on line %d, want 1", e.Active().Pt.Line)
	}

	// Unfold def bar.
	press(t, e, "C-x", "x", "f")
	if b.HasFolds() {
		t.Fatalf("expected def bar to unfold, still have %+v", b.Folds())
	}

	// Fold class Foo (lines 0..7, leaving blank lines 8..9 visible).
	e.Active().Pt = text.Pos{Line: 0, Col: 0}
	press(t, e, "C-x", "x", "f")
	if end, ok := b.FoldEnd(0); !ok || end != 7 {
		t.Fatalf("class Foo fold = (%d, %v), want (7, true)", end, ok)
	}
	if b.IsHidden(8) || b.IsHidden(10) {
		t.Fatalf("lines after class Foo should stay visible")
	}

	// Fold multi-line signature def top (lines 10..12).
	e.Active().Pt = text.Pos{Line: 10, Col: 0}
	press(t, e, "C-x", "x", "f")
	if end, ok := b.FoldEnd(10); !ok || end != 12 {
		t.Fatalf("def top fold = (%d, %v), want (12, true)", end, ok)
	}
}

func TestPythonFoldAllAndUnfoldAll(t *testing.T) {
	src := strings.Join([]string{
		"class A:",
		"    def m(self):",
		"        pass",
		"",
		"def f():",
		"    pass",
	}, "\n")
	e := newPythonTestEditor(t, "mod.py", src)
	b := e.Buf()

	e.Active().Pt = text.Pos{Line: 2, Col: 8}
	press(t, e, "C-x", "x", "F")
	if len(b.Folds()) != 3 {
		t.Fatalf("fold-all created %d folds, want 3 (class A, def m, def f)", len(b.Folds()))
	}
	if b.IsHidden(e.Active().Pt.Line) {
		t.Fatalf("point left on hidden line %d after fold-all", e.Active().Pt.Line)
	}

	press(t, e, "C-x", "x", "u")
	if b.HasFolds() {
		t.Fatalf("unfold-all left folds: %+v", b.Folds())
	}

	// C-+ (Ctrl-Shift-+) toggles fold-all / unfold-all.
	press(t, e, "C-+")
	if len(b.Folds()) != 3 {
		t.Fatalf("first C-+ created %d folds, want 3", len(b.Folds()))
	}
	press(t, e, "C-+")
	if b.HasFolds() {
		t.Fatalf("second C-+ left folds: %+v", b.Folds())
	}
}

func TestPythonFoldNoDefOrClass(t *testing.T) {
	e := newPythonTestEditor(t, "main.go", "package main\n\nfunc main() {}\n")
	press(t, e, "C-x", "x", "f")
	if e.Buf().HasFolds() {
		t.Fatalf("buffer without def/class should not fold")
	}
	wantEcho(t, e, "No foldable def or class")
}
