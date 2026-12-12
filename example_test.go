// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package termtable_test

import (
	"fmt"
	"strings"

	"github.com/fatih/color"

	"github.com/carabiner-dev/termtable"
)

// Example demonstrates the minimal usage pattern: build a table,
// add headers and rows, print the result.
func Example() {
	// Suppress ANSI codes so the expected output below is stable
	// regardless of where `go test` is run.
	color.NoColor = true

	t := termtable.NewTable(termtable.WithTargetWidth(30))

	h := t.AddHeader()
	h.AddCell(termtable.WithContent("Name"))
	h.AddCell(termtable.WithContent("Count"))

	r1 := t.AddRow()
	r1.AddCell(termtable.WithContent("alpha"))
	r1.AddCell(termtable.WithContent("1"))

	r2 := t.AddRow()
	r2.AddCell(termtable.WithContent("beta"))
	r2.AddCell(termtable.WithContent("2"))

	fmt.Print(t.String())
	// Output:
	// ┌──────────────┬─────────────┐
	// │ Name         │ Count       │
	// ├──────────────┼─────────────┤
	// │ alpha        │ 1           │
	// ├──────────────┼─────────────┤
	// │ beta         │ 2           │
	// └──────────────┴─────────────┘
}

// Example_columns shows configuring column widths and alignment with
// the CSS-style Column.Style helper.
func Example_columns() {
	color.NoColor = true

	t := termtable.NewTable(termtable.WithTargetWidth(40))
	t.Column(0).Style("min-width: 10")
	t.Column(1).Style("width: 6; text-align: center")
	t.Column(2).Style("flex: 2")

	h := t.AddHeader()
	h.AddCell(termtable.WithContent("Check"))
	h.AddCell(termtable.WithContent("Sts"))
	h.AddCell(termtable.WithContent("Message"))

	r := t.AddRow()
	r.AddCell(termtable.WithContent("lookup"))
	r.AddCell(termtable.WithContent("OK"))
	r.AddCell(termtable.WithContent("all good"))

	fmt.Print(t.String())
	// Output:
	// ┌───────────────┬────────┬─────────────┐
	// │ Check         │  Sts   │ Message     │
	// ├───────────────┼────────┼─────────────┤
	// │ lookup        │   OK   │ all good    │
	// └───────────────┴────────┴─────────────┘
}

// Example_borderStyle shows selecting an alternate border glyph set
// through the table's CSS-style configuration.
func Example_borderStyle() {
	color.NoColor = true

	t := termtable.NewTable(
		termtable.WithTargetWidth(30),
		termtable.WithTableStyle("border-style: rounded"),
	)

	h := t.AddHeader()
	h.AddCell(termtable.WithContent("Col A"))
	h.AddCell(termtable.WithContent("Col B"))

	r := t.AddRow()
	r.AddCell(termtable.WithContent("one"))
	r.AddCell(termtable.WithContent("two"))

	fmt.Print(t.String())
	// Output:
	// ╭──────────────┬─────────────╮
	// │ Col A        │ Col B       │
	// ├──────────────┼─────────────┤
	// │ one          │ two         │
	// ╰──────────────┴─────────────╯
}

// Example_listing shows the usual output of a command line tool: a
// line per row, no grid, long cells shortened to fit the width.
//
// On a terminal, replace WithTargetWidth with WithMaxWidthPercent(100)
// to fill the screen whatever its size.
func Example_listing() {
	color.NoColor = true

	titles := []string{"KIND", "ID", "NAME", "PATH"}
	rows := [][]string{
		{"policy", "sbom-author", "SBOM names its author", "policies/sbom/author.json"},
		{"policy", "slsa-builder-id", "Provenance was built by the expected builder", "policies/slsa/builder-id.json"},
		{"set", "release", "Checks to run before a release is published", "sets/release/policy.json"},
	}

	t := termtable.NewTable(
		// No grid. The header asks for its rule below.
		termtable.WithTableStyle("border: none"),
		termtable.WithTargetWidth(64),
	)

	// widest holds what each column needs to show everything.
	widest := make([]int, len(titles))

	h := t.AddHeader(termtable.WithRowBorderBottom(termtable.BorderEdgeSolid))
	for i, title := range titles {
		h.AddCell(termtable.WithContent(title), termtable.WithBold())
		widest[i] = termtable.DisplayWidth(title)
		// One line per cell: what does not fit is cut with an ellipsis.
		t.Column(i).Style("white-space: nowrap")
	}
	for _, row := range rows {
		r := t.AddRow()
		for i, content := range row {
			r.AddCell(termtable.WithContent(content))
			widest[i] = max(widest[i], termtable.DisplayWidth(content))
		}
	}

	// What a row is picked by is never shortened and takes no leftover.
	t.Column(0).SetMin(widest[0]).SetWeight(0)
	t.Column(1).SetMin(widest[1]).SetWeight(0)
	// The rest share the remaining width by what each needs.
	t.Column(2).SetWeight(float64(widest[2]))
	t.Column(3).SetWeight(float64(widest[3]))
	// A path is told apart by both of its ends.
	t.Column(3).Style("text-overflow-position: middle")

	// Lines are padded to the width of the table; the padding is
	// dropped here to keep the expected output free of trailing spaces.
	for line := range strings.SplitSeq(t.String(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	//   KIND     ID                NAME                 PATH
	//  ──────────────────────────────────────────────────────────────
	//   policy   sbom-author       SBOM names its au…   polic…r.json
	//   policy   slsa-builder-id   Provenance was bu…   polic…d.json
	//   set      release           Checks to run bef…   sets/…y.json
}
