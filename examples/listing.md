# A listing that fits the screen

The usual output of a command line tool: one line per row, no grid,
as wide as the terminal, long cells shortened instead of wrapped.

```go
titles := []string{"KIND", "ID", "NAME", "PATH"}
rows := [][]string{
    {"policy", "sbom-author", "SBOM names its author", "policies/sbom/author.json"},
    {"policy", "slsa-builder-id", "Provenance was built by the expected builder", "policies/slsa/builder-id.json"},
    {"set", "release", "Checks to run before a release is published", "sets/release/policy.json"},
}

t := termtable.NewTable(
    // No grid. The header asks for its rule below.
    termtable.WithTableStyle("border: none"),
    // Use the whole terminal, not the default 90%.
    termtable.WithMaxWidthPercent(100),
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

// What a row is picked by is never shortened: the other columns
// give way when the terminal is narrow.
t.Column(0).SetMin(widest[0])
t.Column(1).SetMin(widest[1])
// A path is told apart by both of its ends.
t.Column(3).Style("text-overflow-position: middle")

_, err := t.WriteTo(os.Stdout)
```

On a terminal 110 columns wide:

```
  KIND      ID                 NAME                                            PATH
 ────────────────────────────────────────────────────────────────────────────────────────────────────────────
  policy    sbom-author        SBOM names its author                           policies/sbom/author.json
  policy    slsa-builder-id    Provenance was built by the expected builder    policies/slsa/builder-id.json
  set       release            Checks to run before a release is published     sets/release/policy.json
```

and on one of 64:

```
  KIND     ID                NAME              PATH
 ──────────────────────────────────────────────────────────────
  policy   sbom-author       SBOM names its…   policie…or.json
  policy   slsa-builder-id   Provenance was…   policie…id.json
  set      release           Checks to run …   sets/re…cy.json
```

## What each part is for

- **The floors choose what gives way.** With room for everything,
  every column gets what its content needs and no configuration is
  required. On a narrow terminal the shortage is shared, and a
  single-line column has a content minimum of one cell: without
  `SetMin` a long `ID` is cut like any other cell.
  See [columns](../docs/columns.md#sizing-columns-by-their-content).
- **`DisplayWidth`, not `len`.** It counts terminal cells: wide
  characters count two, ANSI escapes none.
- **Written to a pipe or a file the table is 80 columns wide**,
  shortened cells included: with no terminal, `100%` is of `COLUMNS`
  or of 80. A tool whose output is parsed should offer another format
  for that; to render wider, set `WithMaxWidth(n)` or
  `WithTargetWidth(n)`.
- **In tests, pin the width** with `WithTargetWidth(n)` *instead of*
  `WithMaxWidthPercent(100)`: an explicit maximum also bounds a pinned
  width. See
  [the guide](../docs/guide.md#rendering-at-a-known-width-in-tests).
