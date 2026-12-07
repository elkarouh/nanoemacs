package editor

import (
	"strings"

	"github.com/Borderliner/nem/command"
	"github.com/Borderliner/nem/text"
	"github.com/Borderliner/nem/view"
)

// registerFoldCommands adds fold-toggle, fold-all and unfold-all.
func registerFoldCommands(e *Editor, reg *command.Registry) error {
	cmds := []command.Command{
		{Name: "fold-toggle", Doc: "Fold or unfold the Python def or class block at point.",
			Fn: func(command.Env) error { return e.foldToggle() }},
		{Name: "fold-all", Doc: "Fold every top-level and nested def or class block in this Python-like buffer.",
			Fn: func(command.Env) error { return e.foldAll() }},
		{Name: "fold-toggle-all", Doc: "Fold every def or class block in this Python-like buffer, or unfold all if any are folded.",
			Fn: func(command.Env) error { return e.foldToggleAll() }},
		{Name: "unfold-all", Doc: "Unfold every folded block in this buffer.",
			Fn: func(command.Env) error { return e.unfoldAll() }},
	}
	for _, c := range cmds {
		c.Interactive = true
		if err := reg.Register(c); err != nil {
			return err
		}
	}
	return nil
}

// foldToggle folds or unfolds the def or class block at or enclosing point.
func (e *Editor) foldToggle() error {
	w := e.active
	b := w.Buf
	if _, folded := b.FoldEnd(w.Pt.Line); folded {
		b.Unfold(w.Pt.Line)
		return nil
	}
	start, end, ok := findPythonFoldAt(b, w.Pt.Line)
	if !ok {
		e.Echo("No foldable def or class at point")
		return nil
	}
	if _, folded := b.FoldEnd(start); folded {
		b.Unfold(start)
		return nil
	}
	b.Fold(start, end)
	if w.Pt.Line > start {
		w.Pt = b.ClampPos(text.Pos{Line: start, Col: w.Pt.Col})
		w.GoalCol = view.GoalColUnset
	}
	return nil
}

// foldAll folds every foldable def and class block in the buffer.
func (e *Editor) foldAll() error {
	w := e.active
	b := w.Buf
	count := 0
	for ln := range b.NumLines() {
		ind, ok := isPythonFoldHeader(b.Line(ln).String())
		if !ok {
			continue
		}
		if end, ok := pythonBlockEnd(b, ln, ind); ok {
			b.Fold(ln, end)
			count++
		}
	}
	if b.IsHidden(w.Pt.Line) {
		top, _ := b.StepVisible(w.Pt.Line, 0)
		w.Pt = b.ClampPos(text.Pos{Line: top, Col: w.Pt.Col})
		w.GoalCol = view.GoalColUnset
	}
	if count == 0 {
		e.Echo("No foldable def or class blocks found")
		return nil
	}
	e.Echo("Folded %d block%s", count, plural(count))
	return nil
}

// unfoldAll unfolds every folded block in the buffer.
func (e *Editor) unfoldAll() error {
	b := e.active.Buf
	if !b.HasFolds() {
		return nil
	}
	b.UnfoldAll()
	e.Echo("Unfolded all blocks")
	return nil
}

// foldToggleAll unfolds all blocks if any are folded, otherwise folds all
// def and class blocks in the buffer.
func (e *Editor) foldToggleAll() error {
	if e.active.Buf.HasFolds() {
		return e.unfoldAll()
	}
	return e.foldAll()
}

// findPythonFoldAt returns the [start, end] range of the def or class block
// starting on line, or the innermost one enclosing line.
func findPythonFoldAt(b *text.Buffer, line int) (start, end int, ok bool) {
	if line < 0 || line >= b.NumLines() {
		return 0, 0, false
	}
	if ind, header := isPythonFoldHeader(b.Line(line).String()); header {
		if end, ok := pythonBlockEnd(b, line, ind); ok {
			return line, end, true
		}
	}
	for ln := line - 1; ln >= 0; ln-- {
		ind, header := isPythonFoldHeader(b.Line(ln).String())
		if !header {
			continue
		}
		if end, ok := pythonBlockEnd(b, ln, ind); ok && end >= line {
			return ln, end, true
		}
	}
	return 0, 0, false
}

// isPythonFoldHeader reports whether s starts a Python def, async def, or
// class statement, returning its indentation width.
func isPythonFoldHeader(s string) (indent int, ok bool) {
	i := 0
	for i < len(s) {
		switch s[i] {
		case ' ':
			indent++
			i++
		case '\t':
			indent += 8 - (indent % 8)
			i++
		default:
			rest := s[i:]
			if hasWordPrefix(rest, "def") || hasWordPrefix(rest, "class") {
				return indent, true
			}
			if after, ok := trimWordPrefix(rest, "async"); ok && hasWordPrefix(after, "def") {
				return indent, true
			}
			return 0, false
		}
	}
	return 0, false
}

func hasWordPrefix(s, kw string) bool {
	return strings.HasPrefix(s, kw) && len(s) > len(kw) && (s[len(kw)] == ' ' || s[len(kw)] == '\t')
}

func trimWordPrefix(s, kw string) (string, bool) {
	if !hasWordPrefix(s, kw) {
		return "", false
	}
	i := len(kw)
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return s[i:], true
}

func lineIndent(s string) int {
	indent := 0
	for i := range len(s) {
		switch s[i] {
		case ' ':
			indent++
		case '\t':
			indent += 8 - (indent % 8)
		default:
			return indent
		}
	}
	return indent
}

func isBlankLine(s string) bool {
	for i := range len(s) {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}

// pythonBlockEnd finds the last non-blank line belonging to the block that
// starts at start with indentation headerIndent.
func pythonBlockEnd(b *text.Buffer, start, headerIndent int) (int, bool) {
	lastNonBlank := start
	depth := max(parenDelta(b.Line(start).String()), 0)
	for ln := start + 1; ln < b.NumLines(); ln++ {
		s := b.Line(ln).String()
		if isBlankLine(s) {
			continue
		}
		if depth > 0 {
			depth = max(depth+parenDelta(s), 0)
			lastNonBlank = ln
			continue
		}
		if lineIndent(s) <= headerIndent {
			break
		}
		lastNonBlank = ln
		depth = max(depth+parenDelta(s), 0)
	}
	return lastNonBlank, lastNonBlank > start
}

// parenDelta returns the net change in () [] {} nesting on s, ignoring
// single-line quotes and # comments.
func parenDelta(s string) int {
	delta := 0
	var quote byte
	escaped := false
	for i := range len(s) {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if c == '\\' {
				escaped = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '#':
			return delta
		case '\'', '"':
			quote = c
		case '(', '[', '{':
			delta++
		case ')', ']', '}':
			delta--
		}
	}
	return delta
}
