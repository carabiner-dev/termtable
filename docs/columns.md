# Column configuration

Columns are virtual objects. `termtable` creates them on demand as
cells land in new grid positions, but you can also retrieve a
column directly via `Table.Column(i)` — that will extend the column
list if needed so it's safe to call before any rows are added.

Configuration is imperative and chainable:

```go
t.Column(1).SetWidth(8).SetAlign(termtable.AlignCenter)
```

or declarative via CSS-style declarations:

```go
t.Column(1).Style("width: 8; text-align: center")
```

Both paths share the same storage — mix and match freely.

## The layout solver in one paragraph

The table's target width is allocated to columns in five passes.
First, each column's **effective minimum** is set to
`max(contentMinimum, userMin)`. Second, columns with an explicit
`SetWidth` are **pinned** (min and max both equal the requested
width). Third, the remaining budget is **water-filled** by `weight`
into the flex columns, no further than the width each needs to show
its content on one line: a column that needs little passes its share
on to the ones still short. Fourth, what is left once every column
fits is water-filled by `weight` again, as padding, capped at each
column's `SetMax`. Fifth, any multi-span cell's minimum-width
constraint is satisfied by borrowing from outside-span slack columns.

The upshot:

- `SetWidth(n)` **pins** — column is always exactly `n` wide.
- `SetMin(n)` **floors** — column is never narrower than `n`, unless
  the floors and pins of the table do not fit the target together.
- `SetMax(n)` **caps** — column is never wider than `n`.
- `SetWeight(w)` **distributes** — larger weights claim more of the
  budget while columns are short of their content, and more of the
  leftover once they fit. Default is `1.0`; `0` opts the column out
  of both: it stays at its minimum.

## Sizing columns by their content

Columns are filled to their content before any padding is handed
out, so a table with room for everything shows everything without
configuration. When the table is too narrow, the budget is shared by
weight and the columns that need less than their share are whole; the
others wrap, or are cut when their cells are single lines
(`white-space: nowrap`).

To choose which columns give way, floor the ones that must stay
whole. The content minimum of a single-line column is four cells
(`abc…`), or its content when that is shorter: enough to never be
left with a bare ellipsis, but only a floor guarantees it is never
cut.
Measure with `DisplayWidth`, which counts terminal cells and ignores
ANSI escapes:

```go
widest := make([]int, len(titles))
for _, row := range rows {
    for i, content := range row {
        widest[i] = max(widest[i], termtable.DisplayWidth(content))
    }
}

t.Column(0).SetMin(widest[0]) // never shortened
t.Column(1).SetMin(widest[1])
```

Weights then say how the columns that are cut share the shortage:
`SetWeight(float64(widest[i]))` cuts them in proportion to what each
holds instead of to the same width.

## Methods and CSS equivalents

| Method                | CSS equivalent          | Effect                                               |
|:----------------------|:------------------------|:-----------------------------------------------------|
| `SetWidth(n)`         | `width: n`              | Pin content width to exactly `n`.                    |
| `SetWidthPercent(p)`  | `width: p%`             | Pin content width to `p`% of the table target.       |
| `SetMin(n)`           | `min-width: n`          | Floor — combined with content minimum via `max`.     |
| `SetMinPercent(p)`    | `min-width: p%`         | Floor expressed as `p`% of the table target.         |
| `SetMax(n)`           | `max-width: n`          | Cap — content wraps when it would exceed.            |
| `SetMaxPercent(p)`    | `max-width: p%`         | Cap expressed as `p`% of the table target.           |
| `SetWeight(w)`        | `flex: w`               | Share of leftover budget.                            |
| `SetAlign(a)`         | `text-align: left\|center\|right` | Default horizontal alignment for cells in the column. |
| `SetVAlign(v)`        | `vertical-align: top\|middle\|bottom` | Default vertical alignment for cells in the column.   |
| `SetID(id)`           | —                       | Register the column with `Table.GetElementByID`.     |

Absolute and percent forms of the same property (e.g. `SetMax` and
`SetMaxPercent`) are mutually exclusive — whichever is set last
wins. CSS `width: N` / `min-width: N` / `max-width: N` similarly
accept either form.

Percent forms resolve against the table's target width at layout
time, so a declaration like `max-width: 20%` always means 20 % of
however wide the table ends up. When combined with
`white-space: nowrap` on the same column, long content is clipped
with an ellipsis instead of forcing the column wider than the cap.

CSS also forwards the style-only properties (`color`, `background`,
`font-weight`, `font-style`, `text-decoration`) into a column-level
`Style` that cascades to every cell in the column. `border-color`
at column level is accepted by the parser but ignored at render
time — border glyphs are a table-wide concern.

Passing `n <= 0` to any of the numeric setters **clears** the
override, restoring the solver's defaults.

## Gallery

Every sample uses `WithTargetWidth(60)` and the same 3-column body,
so the effects are directly comparable. The configuration shown
above each sample is the **only** difference between runs.

### Default — content first, then an equal split

All three columns have `weight=1` and no bounds. Each first gets the
width its content needs, so the message is not wrapped while its
neighbours sit half empty; what is left over is divided equally.

```go
t := termtable.NewTable(termtable.WithTargetWidth(60))
```

```
┌────────────────┬────────────┬────────────────────────────┐
│ Check          │ Status     │ Message                    │
├────────────────┼────────────┼────────────────────────────┤
│ OSPS-BR-05     │ PASS       │ all criteria satisfied     │
├────────────────┼────────────┼────────────────────────────┤
│ OSPS-DO-02     │ FAIL       │ needs attention soon       │
└────────────────┴────────────┴────────────────────────────┘
```

### `SetWidth(8)` on column 1 — pinned

Column 1 is locked at 8 content columns regardless of the target
width; columns 0 and 2 take what their content needs and share the
remainder equally.

```go
t.Column(1).SetWidth(8)
```

```
┌─────────────────┬──────────┬─────────────────────────────┐
│ Check           │ Status   │ Message                     │
├─────────────────┼──────────┼─────────────────────────────┤
│ OSPS-BR-05      │ PASS     │ all criteria satisfied      │
├─────────────────┼──────────┼─────────────────────────────┤
│ OSPS-DO-02      │ FAIL     │ needs attention soon        │
└─────────────────┴──────────┴─────────────────────────────┘
```

### `SetMin(14)` on column 0 — floor

Column 0's content ("OSPS-BR-05" = 10 columns) is not enough to
exercise the floor naturally; the user-min starts it at 14, and it
takes its share of the leftover on top of that.

```go
t.Column(0).SetMin(14)
```

```
┌───────────────────┬───────────┬──────────────────────────┐
│ Check             │ Status    │ Message                  │
├───────────────────┼───────────┼──────────────────────────┤
│ OSPS-BR-05        │ PASS      │ all criteria satisfied   │
├───────────────────┼───────────┼──────────────────────────┤
│ OSPS-DO-02        │ FAIL      │ needs attention soon     │
└───────────────────┴───────────┴──────────────────────────┘
```

### `SetMax(6)` on column 1 — cap

Column 1's natural content would easily fit more space, but the cap
holds it narrow. The leftover budget flows to the remaining flex
columns.

```go
t.Column(1).SetMax(6)
```

```
┌──────────────────┬────────┬──────────────────────────────┐
│ Check            │ Status │ Message                      │
├──────────────────┼────────┼──────────────────────────────┤
│ OSPS-BR-05       │ PASS   │ all criteria satisfied       │
├──────────────────┼────────┼──────────────────────────────┤
│ OSPS-DO-02       │ FAIL   │ needs attention soon         │
└──────────────────┴────────┴──────────────────────────────┘
```

### `SetWeight(3)` on column 2 — flex

Columns 0 and 1 keep `weight=1`. Once every column fits its content,
column 2 claims three times as much of the leftover budget, producing
a wide message area with shorter sibling columns.

```go
t.Column(2).SetWeight(3)
```

```
┌───────────────┬──────────┬───────────────────────────────┐
│ Check         │ Status   │ Message                       │
├───────────────┼──────────┼───────────────────────────────┤
│ OSPS-BR-05    │ PASS     │ all criteria satisfied        │
├───────────────┼──────────┼───────────────────────────────┤
│ OSPS-DO-02    │ FAIL     │ needs attention soon          │
└───────────────┴──────────┴───────────────────────────────┘
```

### Column alignment cascade

Cells inherit their column's alignment unless they set their own
via `WithAlign`. Here column 1 pins its width **and** cascades a
center alignment to its body cells (the header "Status" is also
centered because it too inherits).

```go
t.Column(1).SetWidth(8).SetAlign(termtable.AlignCenter)
```

```
┌─────────────────┬──────────┬─────────────────────────────┐
│ Check           │  Status  │ Message                     │
├─────────────────┼──────────┼─────────────────────────────┤
│ OSPS-BR-05      │   PASS   │ all criteria satisfied      │
├─────────────────┼──────────┼─────────────────────────────┤
│ OSPS-DO-02      │   FAIL   │ needs attention soon        │
└─────────────────┴──────────┴─────────────────────────────┘
```

### Vertical alignment — `SetVAlign` / `vertical-align`

When a row is taller than a cell's own wrapped content (commonly
because a neighbour wrapped to more lines), the cell's content sits
at the top by default. `SetVAlign` places it middle or bottom;
cascade works the same way as horizontal alignment.

```go
t.Column(0).SetVAlign(termtable.VAlignMiddle) // or VAlignBottom / VAlignTop
```

Top (default):

```
┌───────┬──────────────────────────────┐
│ short │ this is a much longer        │
│       │ message that must wrap       │
│       │ across three whole lines     │
└───────┴──────────────────────────────┘
```

Middle:

```
┌───────┬──────────────────────────────┐
│       │ this is a much longer        │
│ short │ message that must wrap       │
│       │ across three whole lines     │
└───────┴──────────────────────────────┘
```

Bottom:

```
┌───────┬──────────────────────────────┐
│       │ this is a much longer        │
│       │ message that must wrap       │
│ short │ across three whole lines     │
└───────┴──────────────────────────────┘
```

### CSS combination

The imperative and CSS paths produce identical layouts. This is the
same table as the cascade example above plus a wide message column.

```go
t.Column(0).Style("min-width: 12")
t.Column(1).Style("width: 8; text-align: center")
t.Column(2).Style("flex: 3")
```

```
┌────────────────┬──────────┬──────────────────────────────┐
│ Check          │  Status  │ Message                      │
├────────────────┼──────────┼──────────────────────────────┤
│ OSPS-BR-05     │   PASS   │ all criteria satisfied       │
├────────────────┼──────────┼──────────────────────────────┤
│ OSPS-DO-02     │   FAIL   │ needs attention soon         │
└────────────────┴──────────┴──────────────────────────────┘
```

## Interactions worth knowing

**Content minimum wins over `SetWidth`.** If a column has content
whose unbreakable minimum exceeds the requested pin, the column
overflows rather than truncating content. Use `SetMax` if you
actively want content clipped to a cap; the wrapper will trim with
an ellipsis.

**Single-line columns have a content minimum too.** A cell that
does not wrap asks for four cells (`abc…`), or for its content when
that is shorter, so a column is never reduced to a bare ellipsis
while the table has room for every minimum. A `SetWidth` or `SetMax`
below four is raised to it for longer content.

**`SetWeight(0)` anchors the column.** A zero weight opts the
column out of both distribution passes. Combined with the
default content minimum (the longest word of a wrapping column), that
effectively pins the column at the narrowest width its content
allows — useful for ID columns that you want as narrow as possible
while letting the message column absorb slack.

**Caps can shrink the whole table.** If every column's `SetMax`
leaves the solver unable to consume the full target width, the
rendered output is narrower than the terminal. That's by design —
the alternative would be to silently ignore the user's caps.

**Alignment override precedence.** Cell `WithAlign` > row
`text-align` > column `SetAlign`/`text-align` > table
`text-align`. In a header row with `WithRowStyle("text-align:
center")`, every header cell centers regardless of column
alignment. Body cells in the same column keep inheriting from the
column.

## Registering columns by ID

```go
t.Column(1).SetID("status")
// ...elsewhere:
switch e := t.GetElementByID("status").(type) {
case *termtable.Column:
    e.SetMax(8)
}
```

IDs are unique across the whole table — a collision records a
`DuplicateIDEvent` on `tbl.Warnings()` and the column's ID is left
empty. `SetID` returns the column so calls can chain. Clear a
column's ID by passing the empty string; reassigning a new ID
unregisters the old one first.
