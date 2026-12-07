package text

import "slices"

// FoldRange is a folded block of lines: Start is the visible header line, and
// lines (Start+1)..End are hidden.
type FoldRange struct {
	Start, End int
}

// HasFolds reports whether any lines in the buffer are folded.
func (b *Buffer) HasFolds() bool {
	return len(b.folds) > 0
}

// Folds returns a copy of the buffer's active fold ranges, sorted by Start.
func (b *Buffer) Folds() []FoldRange {
	return slices.Clone(b.folds)
}

// Fold hides lines (start+1)..end, keeping start visible.
func (b *Buffer) Fold(start, end int) {
	if start < 0 || end <= start || end >= len(b.lines) {
		return
	}
	for i := range b.folds {
		if b.folds[i].Start == start {
			b.folds[i].End = end
			return
		}
	}
	b.folds = append(b.folds, FoldRange{Start: start, End: end})
	slices.SortFunc(b.folds, func(a, b FoldRange) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return a.End - b.End
	})
}

// Unfold removes the fold starting at start, reporting whether one was found.
func (b *Buffer) Unfold(start int) bool {
	for i, f := range b.folds {
		if f.Start == start {
			b.folds = slices.Delete(b.folds, i, i+1)
			return true
		}
	}
	return false
}

// UnfoldAll removes every fold in the buffer.
func (b *Buffer) UnfoldAll() {
	b.folds = nil
}

// UnfoldContaining removes any fold whose hidden body contains line.
func (b *Buffer) UnfoldContaining(line int) bool {
	if len(b.folds) == 0 {
		return false
	}
	changed := false
	out := b.folds[:0]
	for _, f := range b.folds {
		if f.Start < line && line <= f.End {
			changed = true
			continue
		}
		out = append(out, f)
	}
	b.folds = out
	return changed
}

// FoldEnd returns the end line of a fold starting at start, if one exists.
func (b *Buffer) FoldEnd(start int) (int, bool) {
	for _, f := range b.folds {
		if f.Start == start {
			return f.End, true
		}
		if f.Start > start {
			break
		}
	}
	return 0, false
}

// IsHidden reports whether line is hidden inside a fold.
func (b *Buffer) IsHidden(line int) bool {
	for _, f := range b.folds {
		if f.Start >= line {
			break
		}
		if line <= f.End {
			return true
		}
	}
	return false
}

// LastVisibleLine returns the last line index in the buffer that is not hidden.
func (b *Buffer) LastVisibleLine() int {
	ln := len(b.lines) - 1
	for ln > 0 && b.IsHidden(ln) {
		ln--
	}
	return ln
}

// StepVisible moves line by delta visible (non-hidden) lines, clamping at the
// buffer ends. It reports whether all |delta| steps were taken.
func (b *Buffer) StepVisible(line, delta int) (int, bool) {
	last := len(b.lines) - 1
	if last < 0 {
		return 0, false
	}
	line = min(max(line, 0), last)
	if len(b.folds) == 0 {
		target := line + delta
		full := true
		if target < 0 {
			target, full = 0, false
		}
		if target > last {
			target, full = last, false
		}
		return target, full
	}
	for b.IsHidden(line) && line > 0 {
		line--
	}
	if delta > 0 {
		for range delta {
			next := line + 1
			for next <= last && b.IsHidden(next) {
				next++
			}
			if next > last {
				return line, false
			}
			line = next
		}
		return line, true
	}
	if delta < 0 {
		for range -delta {
			prev := line - 1
			for prev >= 0 && b.IsHidden(prev) {
				prev--
			}
			if prev < 0 {
				return line, false
			}
			line = prev
		}
		return line, true
	}
	return line, true
}

// VisibleBetween counts visible lines from a to bLine (assuming a <= bLine),
// stopping once the count exceeds limit.
func (b *Buffer) VisibleBetween(a, bLine, limit int) int {
	if bLine <= a {
		return 0
	}
	if len(b.folds) == 0 {
		return bLine - a
	}
	n := 0
	for ln := a + 1; ln <= bLine && n <= limit; ln++ {
		if !b.IsHidden(ln) {
			n++
		}
	}
	return n
}

// adjustFolds updates fold ranges after an edit at line changing the line
// count by delta.
func (b *Buffer) adjustFolds(line, delta int) {
	if len(b.folds) == 0 {
		return
	}
	last := len(b.lines) - 1
	out := b.folds[:0]
	for _, f := range b.folds {
		switch {
		case f.Start > line:
			f.Start += delta
			f.End += delta
		case f.Start == line && delta < 0:
			continue
		case f.Start < line && line <= f.End:
			// An edit inside a fold unfolds it so nothing is lost out of sight.
			continue
		}
		if f.Start < 0 || f.End <= f.Start || f.End > last {
			continue
		}
		out = append(out, f)
	}
	b.folds = out
}
