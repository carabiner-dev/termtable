// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package termtable

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestMeasureSingleSpanColumnWidths(t *testing.T) {
	tbl := NewTable()
	r := tbl.AddRow()
	r.AddCell(WithContent("ab"))          // col 0: min=2, des=2
	r.AddCell(WithContent("hello world")) // col 1: min=5, des=11
	r.AddCell(WithContent("a\nbcd"))      // col 2: min=3, des=3

	m := Measure(tbl)
	wantMin := []int{2, 5, 3}
	wantDes := []int{2, 11, 3}
	for i := range wantMin {
		if m.colMin[i] != wantMin[i] {
			t.Errorf("colMin[%d] = %d, want %d", i, m.colMin[i], wantMin[i])
		}
		if m.colDesired[i] != wantDes[i] {
			t.Errorf("colDesired[%d] = %d, want %d", i, m.colDesired[i], wantDes[i])
		}
	}
	if len(m.multiSpans) != 0 {
		t.Errorf("multiSpans = %d, want 0", len(m.multiSpans))
	}
}

func TestMeasureMultiSpanRecorded(t *testing.T) {
	tbl := NewTable()
	r := tbl.AddRow()
	r.AddCell(WithContent("banner text here"), WithColSpan(3))

	m := Measure(tbl)
	// Single-column contributions should be zero — the multi-span
	// constraint is the only source of width for this cell.
	for i, v := range m.colMin {
		if v != 0 {
			t.Errorf("colMin[%d] = %d, want 0 (multi-span doesn't feed per-column)", i, v)
		}
	}
	if len(m.multiSpans) != 1 {
		t.Fatalf("multiSpans = %d, want 1", len(m.multiSpans))
	}
	cons := m.multiSpans[0]
	if cons.colStart != 0 || cons.colSpan != 3 {
		t.Errorf("span = [%d..%d), want [0..3)", cons.colStart, cons.colStart+cons.colSpan)
	}
	if cons.minWidth != MinUnbreakableWidth("banner text here") {
		t.Errorf("minWidth = %d", cons.minWidth)
	}
}

func TestMeasureConsumesReader(t *testing.T) {
	const want = "hello"
	tbl := NewTable()
	r := tbl.AddRow()
	c := r.AddCell(WithReader(strings.NewReader(want)))

	Measure(tbl)
	if !c.resolved {
		t.Error("cell should be marked resolved after Measure")
	}
	if c.Content() != want {
		t.Errorf("Content = %q, want %q", c.Content(), want)
	}
	if !c.hasContent {
		t.Error("hasContent should be true after reader consumption")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestMeasureReaderErrorRecorded(t *testing.T) {
	tbl := NewTable()
	r := tbl.AddRow()
	r.AddCell(WithReader(errReader{}))

	m := Measure(tbl)
	if len(m.readerErrs) != 1 {
		t.Fatalf("readerErrs = %d, want 1", len(m.readerErrs))
	}
}

func TestMeasureReaderContentAvailableForLaterCalls(t *testing.T) {
	tbl := NewTable()
	r := tbl.AddRow()
	c := r.AddCell(WithReader(io.NopCloser(strings.NewReader("cached"))))

	Measure(tbl)
	// Calling Measure again should not re-read (reader is drained).
	Measure(tbl)
	if c.Content() != "cached" {
		t.Errorf("Content = %q, want %q", c.Content(), "cached")
	}
}

func TestMeasureWalksAllSections(t *testing.T) {
	tbl := NewTable()
	hd := tbl.AddHeader()
	hd.AddCell(WithContent("H"))

	r := tbl.AddRow()
	r.AddCell(WithContent("B"))

	f := tbl.AddFooter()
	f.AddCell(WithContent("F"))

	m := Measure(tbl)
	if len(m.colMin) != 1 {
		t.Fatalf("colMin len = %d, want 1", len(m.colMin))
	}
	if m.colMin[0] != 1 || m.colDesired[0] != 1 {
		t.Errorf("single column widths = min=%d des=%d, want 1/1", m.colMin[0], m.colDesired[0])
	}
}

// A single-line cell asks for enough room to show the start of its
// content, not just an ellipsis; shorter content asks for all of it.
func TestMeasureSingleLineMinimum(t *testing.T) {
	tbl := NewTable()
	r := tbl.AddRow()
	r.AddCell(WithContent("identifier"), WithSingleLine())
	r.AddCell(WithContent("ok"), WithSingleLine())
	r.AddCell(WithContent(""), WithSingleLine())
	r.AddCell(WithContent("two words"))

	m := Measure(tbl)
	want := []int{singleLineMinWidth, 2, 0, 5}
	for i, w := range want {
		if m.colMin[i] != w {
			t.Errorf("colMin[%d] = %d, want %d", i, m.colMin[i], w)
		}
	}
}

// A single-line column left at its minimum shows the start of its
// content.
func TestSingleLineColumnAtMinimumShowsContent(t *testing.T) {
	tbl := NewTable(WithTargetWidth(40))
	tbl.Column(0).Style("white-space: nowrap").SetWeight(0)
	r := tbl.AddRow()
	r.AddCell(WithContent("policy"))
	r.AddCell(WithContent("a description of it"))

	if out := tbl.String(); !strings.Contains(out, "│ pol… │") {
		t.Errorf("want the column cut to %q:\n%s", "pol…", out)
	}
}

// The minimum is a content minimum: it gives way when the table has
// no room for the minimums of all its columns.
func TestSingleLineMinimumGivesWayWhenTooNarrow(t *testing.T) {
	// overhead = 13, 7 left for four columns asking for 4 each.
	tbl := NewTable(WithTargetWidth(20))
	r := tbl.AddRow()
	for range 4 {
		r.AddCell(WithContent("identifier"), WithSingleLine())
	}

	var buf strings.Builder
	if _, err := tbl.WriteTo(&buf); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if w := DisplayWidth(line); w != 20 {
			t.Errorf("line is %d wide, want 20: %q", w, line)
		}
	}
}

// A width or a cap below the single-line minimum is raised to it when
// the content is longer, as with any content minimum; content that
// fits keeps the width asked for.
func TestSingleLineMinimumWinsOverNarrowPin(t *testing.T) {
	widths := func(content string) []int {
		tbl := NewTable(WithTargetWidth(40))
		tbl.Column(0).Style("white-space: nowrap").SetWidth(2)
		r := tbl.AddRow()
		r.AddCell(WithContent(content))
		r.AddCell(WithContent("b"))
		return Layout(tbl, Measure(tbl)).colAssigned
	}
	if got := widths("identifier")[0]; got != singleLineMinWidth {
		t.Errorf("long content: width = %d, want %d", got, singleLineMinWidth)
	}
	if got := widths("ok")[0]; got != 2 {
		t.Errorf("short content: width = %d, want 2", got)
	}
}
