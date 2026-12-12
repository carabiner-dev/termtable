// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

// Package termtable provides a DOM-like model for composing and rendering
// text tables on a terminal. It handles Unicode width (including emoji and
// CJK), ANSI escape sequences, word-wrapping, trimming, and column/row
// spanning with configurable Unicode box-drawing borders.
//
// A table is composed of headers, body rows, and footers. Each row contains
// cells. Cells can span multiple columns (ColSpan) and multiple rows within
// the same section (RowSpan). Headers, body, and footers form separate
// sections in the grid; rowspans do not cross section boundaries.
//
// Elements can be addressed two ways:
//
//   - Logical: row.Cell(i) returns the i-th declared cell in that row.
//   - Grid: table.CellAt(r, c) returns the cell covering the absolute grid
//     coordinate (r, c); multiple (r, c) pairs map to the same cell when it
//     spans.
//
// Any element may be tagged with a unique ID via its With*ID option and
// looked up with table.GetElementByID.
//
// Rendering proceeds in three passes: measurement, layout, and paint.
// The table is fully buffered; there is no streaming output.
//
// Cells, rows, columns and the table are styled (colour, bold, borders,
// wrapping) through options or CSS declarations, cascading table →
// column → row → cell.
//
// # Width
//
// The screen is the terminal attached to stdout or stderr; when there
// is none it is the COLUMNS environment variable, and when that is not
// set either, 80 columns. The width of the table resolves in this order:
//
//   - WithTargetWidth or WithTargetWidthPercent pin it.
//   - COLUMNS, when set, pins it as well.
//   - Otherwise it is the width the content needs, kept between a
//     minimum of 80 and a maximum of 90% of the screen. WithMinWidth and
//     WithMaxWidth (and their percent forms) replace those defaults, and
//     also bound a pinned width.
//
// Percentages are of the screen. Whatever resolves is cut to the width
// of an attached terminal, so a table never overflows it. Writing to a
// pipe or a file with COLUMNS unset there is no screen to fit: a
// percentage maximum, the default one included, does not apply, and the
// table is as wide as its content needs (at least 80). Cells that wrap
// on a terminal are then single lines; WithMaxWidth sets a ceiling that
// holds everywhere. Tests that compare rendered output should pin the
// width with WithTargetWidth. A WithIndent margin is reserved from the screen
// before any of this applies and is emitted in front of every line.
//
// # Listings
//
// For the usual command line listing (a line per row, fitted to the
// screen, long cells shortened) see Example_listing and
// examples/listing.md.
//
// Known limitations:
//
//   - Right-to-left / bidirectional text is not supported.
package termtable
