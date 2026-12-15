# Mysticora docs (`hextra/`)

This project writes a **player's handbook** and a **player's guide** for Mysticora.
Mysticora was a fantasy play-by-email game run by CJ Games (Channing Jones) from about 2003 to 2008.
Its 1996 design drafts call it "Mystic Realms" (SeaJay Games).
This folder is the documentation site inside the `shadowcairn` repository, whose application (the parent folder, `..`) is porting the game engine to Go.
In this file, paths starting with `../` are relative to `hextra/`, so `../data/` is the repository's `data/` folder.
The docs must be as faithful a copy of the original rules as the sources allow.
They are the standard for judging whether the port implemented a feature correctly or introduced a bug, and one goal of the port is to replay a turn from Channing's databases and get the same results.
So the new engine's code (`game/sim`, `game/reports`) is never a source of rules: where it differs from Channing's code, record the difference in a [GitHub issue](https://github.com/mdhender/shadowcairn/issues).

- **Handbook**: reference material, meaning the complete rules, the order list, skills, character classes, magic and the economy.
- **Guide**: tutorial and how-to material for a new player, meaning setting up a position, reading reports and writing a first move.

The `diataxis` skill fits this split.
Use it when deciding where material goes.

## The application: `..`

The parent folder is a Laravel for Go application (see `../AGENTS.md`) that ports Channing's Access/VBA and SQL Server 2000 engine.
Read only these parts:

- [Issue #24](https://github.com/mdhender/shadowcairn/issues/24) and its sub-issues track the current port plan.
  The retired `../docs/porting-burndown.md` still maps where everything is in Channing's material.
- `../docs/order-compiler.md` explains how move files are parsed.
- `../game/orders/`, `../game/calendar/` and `../game/random/` hold ported Go code.
  They are a quick guide to how orders, dates and dice work, but check anything that matters against Channing's VBA.
- Channing's VBA is in `../../mysticora/vba/`, a sanitized reference repository next to `shadowcairn` (clone `https://github.com/mdhender/mysticora.git` if it is missing).
  It holds one UTF-8 `.bas` file per module, and each dated `Modules_*` snapshot (2000 to 2008) is a commit, so `git -C ../../mysticora log -p -- vba/<module>.bas` shows a module's history.
  Its `schema/` folder holds the DDL for the game, mail, setup and website databases, with no rows.
- `../data/*.sqlite` holds the game databases recovered from the backups.
  `myr_nm_2008.sqlite` (May 2008, game 10) is the newest.
  Query its `tfix_*` reference tables with `sqlite3`.
  For example, `tfix_order` has 97 orders, each with its syntax, parameter help, difficulty, legality and danger, in English and German.
  Other useful tables are `tfix_skill`, `tfix_character_class`, `tfix_magic_school`, `tfix_terrain_type`, `tfix_month` and `tfix_order_constant`.

## Source material: `../../mysticora` and `../channing`

Read the code and the websites from `../../mysticora`, which is clean UTF-8 text with secrets and personal data replaced by `<REDACTED>`.
Go to `../channing` only for what mysticora leaves out: documents (`.doc`, `.rtf`, `.pdf`), zip files, backups, the FAQ app, older website copies, and move and report archives.
The `channing` tree holds about 11,700 files, many of them binary.
Most paths contain spaces, so quote them.
The relevant places, newest and most authoritative first (paths without a prefix are under `../channing`):

| Where | What | Era |
|---|---|---|
| `../../mysticora/web/mysticora.com/*.html` | The live English website rules: `thegame_rules.html` (index), `general.html`, `gamecomp.html`, `magic.html`, `orders.html`, `ordconst.html`, `skilltab.html`, `skill_info_table.html`, `tutorial_setup.html`, `tutorial_play.html`, `example.html`, `thegame_realms.html`, `hierarchy_*.html`, `FAQ.txt` | 2003–2008 |
| `mysticora.com/mysticora.com/player_orders.rtf` | The detailed order list, which mysticora leaves out | 2003–2008 |
| `../../mysticora/web/mysticora.de/` | The German website, the same pages in German | 2003–2008 |
| `mysticora.com/mysticora.com/faq/` | The PHP FAQ app. The questions are probably in `mysticora.com/myr_website.sql.zip` | 2000s |
| `mysproj/Rules/Player_Guides/` | Beginner's Guide chapters 1–3 (`.doc` and `.pdf`), German `Einsteigerhilfe`, sample moves `mymove*.txt` / `meinZug*.txt` | 2003 |
| `mysproj/Rules/*.doc` | Original rules drafts: `Intro`, `Setup`, `Hero`, `Magic`, `Economy`, `Economic Player Rules`, `MONSTER`, `ITEM`, `Circe_Magic-1_3`, `skills.htm`, `Ideas for Orders.txt`. Same contents as `mysticora/Rules_Documentation.zip` | 1996–2000 |
| `mysproj/Program & Game Mechanics/` | Internal design notes on character actions, movement, dungeons, hiring, loyalty, rumors and the turn cycle. Many are in German. `Code/` holds the raw VBA snapshots; read them from mysticora instead | 1997–2008 |
| `mysproj/Scenario/` | World background: realms, history, languages, monsters, magic. Mostly lore, some of it German | |
| `mysticora/Website English`, `Website German`, `PHP Website`, `mysproj/Backup/Webpage_2001` | Older copies of the website | 2001–2005 |
| `../../mysticora/web/setup/` | PHP setup app (2006 copy). It holds the setup-point costs players actually used. Older copies are in `mysticora/Setup System` | 2003–2006 |

**Out of scope unless the user asks:** `Mysticora Battles`, `Mysticora Baron`, `Strategy Game (outdated versions)`, `Battle` (an RTS prototype), and `Roleplaying Game` (FUDGE).
These are separate games that share the setting.

### Resolving conflicts between sources

The 1996–2000 drafts describe a design and often go beyond what was built.
When sources disagree, trust them in this order:

1. Channing's VBA and the `tfix_*` tables in the 2008 database.
   This is what the engine did.
   Ported Go code counts only where it matches the VBA.
2. The 2003–2008 website, `player_orders.rtf` and the Beginner's Guides.
   This is what players were told.
3. The `mysproj/Rules` drafts and the internal design notes.

Record any conflict that matters to a player rather than silently picking one side.
Bring it to the user if it changes a rule.

The legacy data has errors.
For example, `tfix_order` gives some parameter defaults wrongly, such as "True" as the default for a bribe amount.
Check help text against the code and the other sources before copying it.

## Privacy: hard rule

Channing's material contains personal and financial data, such as `Finanzamt & IRS`, `undeliverable_email.xls`, player accounts, e-mail addresses and passwords in the databases and move files.
The repository deliberately never commits `channing/`, `archives/` or `data/`.

- Never copy raw files from `channing/` or `data/` into this project.
  mysticora is sanitized, but treat any `<REDACTED>` value as unknown, and never try to recover it from `channing/`.
- Never put real player names, e-mail addresses, account names or passwords into the docs.
  Sample moves and reports must use placeholders, such as `begin_mys(mygame,myposition,"myname",myaccount,"mypassword")`.
- Write the rules in your own words, quoting where exact wording matters.
  Staging files with extracted text belong in an ignored folder, such as `extract/`, or in the scratchpad.
  Do not commit them.

## Extracting text

These tools are available on this machine:

- `.doc`, `.rtf`, `.html`: `textutil -convert txt -stdout FILE`.
  `pandoc` handles `.html` and `.rtf` to Markdown.
- `.pdf`: `pdftotext -layout FILE -`
- `.zip`: `unzip -l` to list, `unzip -p ZIP 'path/in/zip'` to read one entry.
- Databases: `sqlite3 ../data/myr_nm_2008.sqlite`.

Expect old Windows encodings (cp1252) and Word field codes in the output, such as `SYMBOL 183 \f "Symbol"`, which is a bullet, and `EMBED MSDraw`.

## Building tools instead of running shell commands

Prefer building reusable, dedicated tools over running ad-hoc shell commands (`bash`, `sh`, `exec`).
Keep them in `tools/`.

### When to create a tool

- **Repeated tasks:** if you need to run a command or a multi-step workflow more than once, put it in a structured tool or script with clear inputs and outputs.
  Generating the order reference from `tfix_order` is one example.
- **Complex logic:** use a proper programming language (for example Go, Python or TypeScript) whenever a task needs JSON parsing, error handling, retries or state management.
- **Data validation:** give tools strict input schemas, so arguments are checked before anything runs.
  This prevents silent failures and malformed commands.

### When shelling out is acceptable

- **One-off inspection:** checking basic state (for example `ls`, `pwd`, `git status`) or sampling a source file during exploration.
- **Running built tools:** running a newly created tool, a test suite or a build pipeline that has no native wrapper yet.

### Rules for tool design

1. **Atomic and predictable:** each tool does one job well and returns structured output (such as JSON) rather than raw terminal text.
2. **Safe by default:** avoid destructive side effects.
   Use explicit parameters instead of passing raw, unescaped strings to a shell.
3. **Self-documenting:** include clear docstrings, parameter descriptions and usage examples, so the tool can be used reliably later.

## Writing conventions

- All documents are Markdown.
- Put each sentence on its own line, so diffs show exactly which sentences changed.
  Never hard-wrap within a sentence.
  Continuation sentences in a list item or numbered step are indented to line up with the item's text.
  Tables, headings and code blocks are exempt.
- English is the primary language.
  German sources are often fuller than the English ones, so translate from them when needed.
- Use the game's own terms: position, main character, habitation, estate, group, setup points, order, executor, `$YES`/`$NO` constants, and `begin_mys`/`end_mys`.
  Use the game calendar the way `game/calendar` does, e.g. "1 Frost moon 501".
- Players submit orders only through the game's website.
  The old e-mail submission (to CJ Games) is gone: never describe e-mailing moves or move files as attachments.
  The website's move page works like this (`../handlers/moves/moves.go`, `../resources/js/pages/Moves/`):
  - After logging in, the player opens **Submit Moves**, which lists their positions with **English** and **Deutsch** links, and picks one.
  - The position's move page has an **Order Builder**, a **Move File** text box and a **Latest Compilation Report**.
    There is no file upload: players type or paste the move into the box.
  - The Order Builder fills in one order's parameters and **Add Order to Move** appends it to the box as a text line.
    It writes the same order syntax a player would type, so the builder and the box produce the same move.
  - The `begin_mys` header is optional.
    If the text has none, the website adds `begin_mys`/`end_mys` for the logged-in account.
    If it has one, its game and position must match the page; the name and password are not checked, and a compile date still postpones the move.
  - **Compile & Submit Move** compiles at once and reports one of three outcomes: compiled, postponed (compiled automatically when its day comes) or rejected.
    An unreadable header, or a game that is running a day, shows an error under the box instead.
  - After a compiled move, the next one is postponed until the game's move cycle has passed.

  Keep teaching the order syntax and the header, since the box takes the same text.
  The pages are a first version: recheck the labels in `content/guide/how-to/submit-a-move.md` when they change.
- Do not invent rules.
  If something is unknown or was never implemented, say so in the text or leave a clearly marked `TODO:` note.
- For anything that is not obvious, note the source in a comment (`<!-- source: mysproj/Rules/Hero.doc -->`) so it can be checked later.

## Site layout

The site is built with Hugo, with the Hextra theme loaded as a Hugo module (`go.mod`, `hugo.yaml`).
It is one site with two top-level sections, each split along Diataxis lines:

| Section | Diataxis types | Folder |
|---|---|---|
| Guide | tutorial, how-to | `content/guide/tutorial/`, `content/guide/how-to/` |
| Handbook | explanation, reference | `content/handbook/explanation/`, `content/handbook/reference/` |

```
content/
  _index.md                landing page (layout: hextra-home)
  guide/
    _index.md              cascades type: docs to the whole section
    tutorial/              one connected path, based on the 2003 Beginner's Guides
    how-to/                one task per page
  handbook/
    _index.md              cascades type: docs to the whole section
    explanation/           how and why the game works
    reference/             terse, uniform facts
      orders/              _index.md is the concise table; one page per order
tools/                     extraction and generation tools
```

- Keep each page to one Diataxis type.
  If a page starts to mix types, split it and link the parts.
- The sidebar order comes from `weight` in each page's front matter.
  The numbered file names in `tutorial/` only keep the files sorted.
- Link between sections freely, for example from a tutorial step to the order it uses.
- World lore is out of scope for now.
  If it is added later, it goes in a third section, `content/world/`.
- English only for now.
  German translations, if added, go next to the English page as `page.de.md`, so nothing needs restructuring.

### Generated reference pages

The large reference pages (orders, order constants, skills, character classes, terrain, ailments, advancements, building types, character traits, special abilities, races, soldier types, items, languages and titles) are generated from the `tfix_*` and `tkey_*` tables by a Go tool in `tools/genref/`.

- The generated Markdown is committed, so it can be diffed and read without a database.
- Every generated file starts with a "generated, do not edit" comment.
  Never edit a generated file by hand.
- Fixes to errors in the legacy data go in a corrections file (`tools/genref/corrections.yaml`), which the generator applies on every run.
  Its `tables:` section corrects single rows of any table the generator reads, by table and row id, and every correction needs a `reason`.
  This also records every place the docs depart from the source.
- Hand-written notes for an order's page go in `tools/genref/notes.yaml`, keyed by the order's name (such as `visit_taverns`).
  Each note is Markdown, one sentence per line, and may link with `relref`; the generator renders it under a "Notes" heading.
  A note for an unknown order stops the run.
  Use notes for what players need beyond the help text, such as where the engine and the help disagree.
- Generated text follows the same one-sentence-per-line rule.

Run it with `go -C tools/genref run .` and test it with `go -C tools/genref test ./...`.
It has its own `go.mod`, so `hextra/go.mod` stays Hugo's alone.
It writes only pages whose content changed, deletes order pages it no longer generates (only files carrying its "generated" notice), and prints a JSON summary.
Rerun it after changing the generator or `corrections.yaml`, then build the site.

It reads `../data/myr_nm_2008.sqlite`, read-only.
Pass `-db FILE` to read another database.

**Damaged text.**
Exports made before the backup reader was fixed ([#1](https://github.com/mdhender/shadowcairn/issues/1)) shifted some text values by two bytes, so they began with NUL bytes.
The current exports are clean.
As a guard, the generator still treats any value containing a NUL byte as damaged: it leaves it out of the page and lists it under `lost` in the JSON summary.
If `lost` is ever non-empty, the exports have regressed; report it in a [GitHub issue](https://github.com/mdhender/shadowcairn/issues) rather than working around it.

### Building

- Preview: `hugo server --buildDrafts`, at http://localhost:1313/docs/
- Build: `hugo --gc --minify`.
  `hugo.yaml` sets `publishDir: ../public/docs`, so the build goes into the application's web root, which serves it at `/docs/`.
  `../public/docs/` is ignored; never commit it.
  The build must finish with no errors and no warnings.
- Update Hextra: `hugo mod get -u github.com/imfing/hextra`, then `hugo mod tidy`

- Check: `go -C tools/checkdocs run .` after building.
  It reports broken internal links and anchors in the built site (the folder `publishDir` names, checked against `baseURL`), and lines in `content/` that hold more than one sentence, as JSON, and exits with status 1 if it finds any.
  Test it with `go -C tools/checkdocs test ./...`.

Build after changing content or config, fix any warnings, then run the check and fix what it reports.

## References

- Lindahl's PBM list entry: https://www.pbm.com/~lindahl/pbm_list/descriptions/mysticora.html

## Tracking work

The remaining docs work is tracked in [issue #10](https://github.com/mdhender/shadowcairn/issues/10) and its sub-issues.
Close a sub-issue from the commit that finishes it (`Fixes #N`), and keep `content/handbook/explanation/delayed-deliverables.md` in step.

## Bugs in the application

Record any bug found in the application as a [GitHub issue](https://github.com/mdhender/shadowcairn/issues), with evidence and a way to reproduce it.
Create it with `gh issue create --label bug --assignee @me`, and follow the layout of the existing issues (**Found**, **Where**, then the details).

## Git

- The docs, the archives and the code share the `shadowcairn` repository; there is no separate docs repository.
- Always commit directly to `main`.
  Do not create branches.
- Commit when a piece of work is finished, the site builds cleanly and `go -C tools/checkdocs run .` reports nothing.
- Never commit build output (`../public/docs/`, `public/`, `resources/`), extracted text (`extract/`), or anything from `../channing/` or `../data/` (see `.gitignore` here and at the repository root).
