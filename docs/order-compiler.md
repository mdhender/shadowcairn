# Order compiler

The order compiler reads a player's move file, checks each order line, and
turns the lines that pass into scheduled orders, writing a compilation report in
English and German. It is a port of the legacy VBA module
`morg_player_order_compilation` (newest copy:
`Modules_2008_01_06_00`), with the compile-mode branches of
`morg_player_expression_code`, `Get_Compiletime_Params`, and the report and
date helpers it calls.

| Package | Contents |
|---|---|
| `app/game/calendar` | Game-world dates ("2-Frost moon-501") and day numbers |
| `app/game/orders` | Catalog of the order language, move reader, parser, compiler, report |
| `app/legacy/movec` | Command that compiles a move file against the 2008 database export |

## Trying it

```sh
go run ./legacy/movec [-today N] [-german] data/myr_nm_2008.sqlite MOVE.txt
```

It loads the order tables (`tfix_order`, `tfix_order_synonym`,
`tfix_order_constant`, `tfix_game_object`, `tfix_month`) and prints the
report and the orders as they would be stored. The scenario table that fixed
the calendar's start was not in this database; the defaults (day 1 is
1 Frost moon 501) match game 10.

## How it works

1. `Catalog.ReadMove` finds the `begin_Mys(...)` header, then collects lines up
   to `end_Mys`. It drops `;` comments and joins a line that does not end in
   `)` with the next. Lines are numbered as the legacy reports number them.
2. The caller verifies the header (account, password, position, compile date).
   That part of `Get_Compiling_Player` is not ported: it needs the accounts
   and positions, which live elsewhere.
3. `Compiler.Compile` parses each line into an optional tag, an optional
   `if ... then` condition and an expression. It evaluates them in compile
   mode, as the legacy routines did: action orders take their date, retries and
   repeats, name an executor, and add their cost. Each successful action
   becomes a `Scheduled` order. Tags used before their line is compiled are
   resolved in a second pass.

The stored order text is canonical: order codes, constants replaced by their
values, `Null` for blank parameters, tags replaced by order IDs. For example,
`if has_item("c#123", 124)=0 then buy("c#123", 1, 124)` is stored as condition
`HASI("c#123", 124) = 0` and order `BUY("c#123", 1, 124)`. The legacy
compiler stored VBA source instead (`myr_BUY('c#123',1,124)`) and ran it
through `Eval()`. The order executor will need to parse this canonical form.

## Differences from the legacy compiler

The legacy compiler rewrote lines with string replacements and ran them through
Access's `Eval()`. The port parses them, so `Eval()`'s side effects and the
watchdog word list that guarded against them are gone: only orders in the
catalog can be called. Where the legacy code had an outright bug, the port
does what the code evidently meant:

- A conditional line continued over several lines keeps a space between the
  joined parts. The legacy code put the space at the front, so `... then` /
  `move(...)` became `thenmove(...)`.
- `50%` as a bare argument is 0.5. The legacy code quoted it before replacing
  `%`, which gave the string `"50/100"`.
- An unknown month or an impossible day in a date is a syntax error. The
  legacy code turned it into an arbitrary day number.
- Both curly quotation marks become straight ones in a line without straight
  ones. The legacy code replaced only the closing one.
- A tag (`label: order(...)`) must be a single word or number.
- Text inside grouping parentheses is parsed as an expression, not quoted as a
  string.
- Object-type letters (`c#`, `gd#`) are accepted in either language.
- The report shows the whole `If ... then ...` line even when the order after
  `then` fails.
- Two report texts were empty in the 2008 database and have new wording:
  "unknown order named" (508; wording taken from older reports) and "only one
  action order is allowed per line" (515).

## Not yet ported

- Per-order parameter checks: the `Check_Parameters_Correctness` and
  `GOB_by_Name` calls in each `myr_*` routine of `morg_player_order_code`
  (72 orders). The compiler checks only the compile-time parameters, the
  executor, and the form of object references.
- Header verification, compile-later postponement, billing, e-mail replies,
  and moving files to the archive (`Compile_Moves`, `Get_Compiling_Player`).
- Storing compiled orders and reports in the application database.
