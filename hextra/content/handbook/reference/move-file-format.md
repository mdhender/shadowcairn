---
title: "Move File Format"
weight: 10
---

<!-- source: ../game/orders/move.go (ReadMove, readHeader), syntax.go (lex, parser, argument), compile.go (parseLine, label, prepare), catalog.go (lookup, lookupWords); ../docs/order-compiler.md; begin_Mys, end_Mys, ;, if, list and order_successful in tfix_order -->

The structure of a move file, from `begin_mys` to `end_mys`, and the rules the compiler applies to each line.
[Submit a Move]({{< relref "/guide/how-to/submit-a-move.md" >}}) shows how to write one.

## Layout

```text
begin_mys(mygame,myposition,"myname",myaccount,"mypassword")

; one order per line
examine_habitation("c#123")
visit_taverns("c#123",,,,10)

end_mys()
```

| Part | Rule |
|---|---|
| Before the header | Ignored. |
| Header | The first line containing `begin_mys`. Required. |
| Order lines | Every non-blank line after the header, up to `end_mys`. At most 10,000. |
| `end_mys` | Ends the move. If it is missing, the move ends at the end of the file. |
| After `end_mys` | Ignored. |

The header and end lines also work in German, as `beginne_Mys` and `beende_Mys`.

## The header

```text
begin_mys(<game>,<position>,<name>,<account>,<password>[,<compile date>])
```

| Parameter | Type | Meaning |
|---|---|---|
| `<game>` | number | The game number. |
| `<position>` | number | Your position number. |
| `<name>` | text | Your first name, last name or both. |
| `<account>` | number | Your account number. |
| `<password>` | text | Your account password. |
| `<compile date>` | date or number | Optional. Hold the move back until this game date, or for this many days after the earliest possible date. |

The header must fit on one line.
A header with fewer than five or more than six parameters, or with a non-number where a number belongs, is rejected, and the move is not read at all.
Reports never show the password: it appears as `"***"`.

On the game's website the header is optional:

- If the move has no header, the website adds one for the position whose page you are on.
- If it has one, its game and position must match that page.
- The website knows who you are from your login, so it doesn't check the name or the password.
- A compile date in the header still holds the move back.

<!-- source: ../handlers/moves/moves.go (ensureMoveFraming) and ../game/orders/accounting.go (VerifyHeader in VerifyWebAuthenticated mode skips the name and password checks; a game or position of 0 is not checked). -->

## Lines

- Put one order on each line.
- A semicolon starts a comment: the rest of the line is ignored.
- Blank lines are ignored.
- A line that doesn't end with `)` continues on the next line, joined with a space.
- A line ending in `_` continues on the next line with no space between the two.
- Spaces and tabs between the parts of an order are ignored, so you can line up your orders to make a move easier to read.

Reports number the non-blank lines from the header, which is line 0.
A line continued over several lines takes the number of its last part.

## Parts of an order line

```text
[<tag>:] [if <condition> then [<tag>:]] <order>
```

| Part | Rule |
|---|---|
| `<order>` | One action order, such as `buy(...)`, or a compiler control, such as `set_date(...)`. Only one action order is allowed per line. |
| `if <condition> then` | Optional. The order runs only if the condition is true on the order's day. Conditions cannot be nested; join them with `and`, `or`, `xor` and `not` instead. |
| `<tag>:` | Optional. A single word or number of at most 30 characters, followed by a colon. [order_successful]({{< relref "/handbook/reference/orders/order-successful.md" >}}) can test the tagged order later in the same move. A tag can't be used in a later move. |

```text
shopping: buy("c#124",10,2,4)
if order_successful("shopping") then transfer_item("c#124","c#123",,10,2)
if has_item("c#123",2)<5 and has_time_left("c#123") then buy("c#123",5,2,4)
```

A tag can be used on a line before the line that defines it.

## Order names

- Order names ignore case: `BUY`, `Buy` and `buy` are the same order.
  So do constants, tags and the letters of object references.
- Every order also has a German name, and both work in any move.
- You may write spaces instead of underscores, as in `exit building("c#123")`.

The [orders]({{< relref "/handbook/reference/orders/_index.md" >}}) section lists every order with its German name.

## Parameters

Parameters go between the parentheses, separated by commas.
An order's syntax gives their order.
Parameters in square brackets are optional: leave them out or empty, and the order uses its default, which the order's page gives.
To leave out a parameter in the middle, keep its comma.

| Write | Means | Example |
|---|---|---|
| nothing | the parameter's default | `visit_taverns("c#123",,,,10)` |
| `"text"` | text | `"Walter Freebeere"` |
| a number | a number | `10`, `2.5`, `-3` |
| a number and `%` | a fraction | `50%` is 0.5 |
| `$NAME` | an order constant | `$YES`, `$ALL` |
| `True`, `False`, `Null` | those values | `True` |
| `list(...)` | several values in one parameter, where the order allows it | `list("c#456","c#789")` |

A move has no variables: you can't name a value in one order and use it in a later one.
<!-- source: German FAQ.txt ("Kann man selber Variablen definieren?": not possible, not planned); neither morg_player_order_compilation nor ../game/orders has a way to define one. -->

Text without quotation marks is read as text if it isn't a number, so `move(c#93011,8)` works.
A number of ten or more digits is read as text.
Quote names and object references anyway: it avoids surprises.

Some constants share a value: `$YES` and `$TRUE` are the same, as are `$NO` and `$FALSE`, and `$NONE` and `$NOTHING`.
`$MONEY` is the item number of the shilling, 1.

<!-- source: tfix_order_constant.ds_order_constant_value (YES, TRUE = True; NO, FALSE = False; NONE, NOTHING = 0; MONEY = 1; tkey_item 1 is the shilling); the German FAQ.txt gives the same values. Tabs: ../game/orders/syntax.go lex treats tab as a space; FAQ.txt says tabs "should work". Case: Option Compare Database in morg_player_order_compilation, and fold() for names, constants, tags and object letters in ../game/orders/catalog.go and compile.go. -->

Constants are listed on [order constants]({{< relref "/handbook/reference/order-constants.md" >}}).
Most actions also take three optional [leading parameters]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}}) before the executor: date, retries and repeats.

### Calculations in parameters

A parameter can be a calculation that uses an [expression]({{< relref "/handbook/reference/orders/_index.md#expressions" >}}) or an order constant.
This order buys enough food for character 123 to have 10:

```text
buy("c#123",10-has_item("c#123",2),2,4)
```

- The calculation is made on the order's day, with that day's values.
- When the move is compiled, an expression counts as 0, so the compiler checks this amount as 10.
  A parameter that may not be 0, such as a maximum price, is rejected if its calculation gives 0 that way.
- A calculation with only numbers, such as `10*2`, doesn't work, even in parentheses.
  The compiler takes it for text without quotation marks, and the order reads only the number at its start, 10.
  Write the result instead.
- There are no functions such as `MIN` or `MAX`.
  The compiler reports them as unknown orders.

<!-- source: morg_player_order_compilation (2008): Compile_Line stores the line, and Execute_Single_Order in morg_player_order_execution evaluates it again with Eval on its day. Enclose_Parameters_In_Quotation_Marks (since 29.07.2003) quotes any parameter without quotation marks or parentheses that IsNumeric rejects, also inside parentheses; Is_String_Literal passes the Boolean result of Replace_Order_Constants to itself, so a parameter with a known constant is never quoted. Get_Optional_Parameters in morg_player_order_execution converts a non-numeric string with Val, which reads only the leading number. Replace_Function_Names rejects a name before "(" that is not an order or synonym (2001 and 2008). The expression orders in morg_player_expression_code (2004) set no return value when compiling. The German FAQ.txt (2001, before the quoting) answers "theoretically yes" for MIN($MONEY/2,1000); stored lines in myr_nm1_2004 from 2001 hold calculations such as 1+1/2. Check_Parameters_Correctness: the max price may not be 0. -->

## Referring to game objects

Refer to a game object by its letters, `#` and its ID number, in quotation marks: `"c#123"` is character 123.
You can also give a character's or group's name instead.

The letters players use most:

| Object | English | German |
|---|---|---|
| character | `c#` | `c#` |
| group | `g#` | `g#` |
| item | `i#` | `gg#` |
| building | `b#` | `gd#` |
| habitation | `h#` | `s#` |
| estate | `e#` | `l#` |
| area | `ar#` | `fe#` |
| dungeon | `d#` | `v#` |
| soldier unit | `so#` | `so#` |
| skill | `sk#` | `fr#` |
| spell symbol | `sy#` | `sy#` |
| deed | `de#` | `ta#` |
| position | `po#` | `po#` |

The compiler accepts the letters of either language.

<!-- source: tfix_game_object.ds_input_letters and ds_input_letters_german (2008), 39 objects in all; this table keeps the ones order syntax names. -->

## Conditions and expressions

A condition is built from [expressions]({{< relref "/handbook/reference/orders/_index.md#expressions" >}}), such as `has_item` and `in_same_area`, numbers and these operators, loosest first:

| Operators | Meaning |
|---|---|
| `xor` | exactly one is true |
| `or` | either is true |
| `and` | both are true |
| `not` | is not true |
| `=` `<>` `<` `>` `<=` `>=` | comparisons |
| `&` | joins text |
| `+` `-` | add, subtract |
| `\` | divide, dropping the remainder |
| `*` `/` | multiply, divide |
| `-` before a value | negative |
| `^` | power |

Use parentheses to group parts of a condition.

No expression tests whether a character is imprisoned, enslaved or in hospital.
[has_ableness]({{< relref "/handbook/reference/orders/has-ableness.md" >}}) reflects health, freshness and age, not captivity.

<!-- source: German FAQ.txt ("Gibt es eine Liste der sinnvollen Parameter wie 'imprisoned?'": not implemented yet). tfix_order (2008) has nine expressions, none about captivity; myr_HAS_Ableness returns Current_Ableness, which reads health, soul health, freshness and age but not db_imprisoned, db_enslaved or db_hospitalized. -->

## Slips the compiler forgives

The compiler fixes some common mistakes before it reads a line:

- In a line with no straight quotation marks, curly quotation marks (`“` and `”`) become straight ones.
- Square brackets outside quotation marks, copied from an order's syntax, are dropped.
- In a German move, letters in the old 7-bit form, such as `=FC` for `ü`, are restored.

<!-- source: game/orders/compile.go prepare -->

## What the compiler reports

The compilation report lists each line with its result: OK, or the error found.
A line with an error is dropped; the rest of the move still counts.
The compiler checks only the form of each line.
Whether an order can be carried out is checked on its day; see [Turns and the Calendar]({{< relref "/handbook/explanation/turns-and-the-calendar.md#orders-are-checked-twice" >}}).
