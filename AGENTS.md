# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `hextra/` — Player's Guide and Handbook served at `/docs/`.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Legacy Sources

Read Channing Jones's original code from the sanitized reference repository `../mysticora` (clone `https://github.com/mdhender/mysticora.git` if it is missing):

- `vba/` — the Access VBA engine, one UTF-8 `.bas` file per module. Each dated `Modules_*` snapshot is a commit, so use `git -C ../mysticora log -p -- vba/<module>.bas` for a module's history.
- `schema/` — schema-only DDL for the game, mail, setup, and website databases.
- `web/` — the English and German websites, move forms, bug tracker, and Setup System.

mysticora holds no data. Read table rows, including the `tfix_*` rules tables, from the recovered databases in `data/*.sqlite`. Use the raw, gitignored `channing/` archive only for the rest of what mysticora drops: `.BAK` backups, rules and design documents (`.doc`, `.rtf`, `.pdf`), move and report archives, and the FAQ. Never copy files from `channing/` or `data/` into this repository; they hold personal and financial data.

### Building Channing's intended game

Build the game Channing was working towards, not a copy of what his code did. The VBA, game logs and archived reports show what he implemented, which was sometimes incomplete or incorrect. His notes, design documents, rules and handbook show what he intended, sometimes a different direction. Follow the implementation where the two agree. Where the evidence clearly shows a different intent, follow the intent without asking: mark the code `// INTENT:` with the source, cite it in the test, and add the divergence to the list on [issue #24](https://github.com/mdhender/shadowcairn/issues/24). Where the evidence is unclear, ask the owner on an issue instead of guessing. Mark simplifications and deferrals `// SIMPLIFIED:` and list them there too.

For player-visible changes, update the affected `/docs/` pages alongside the implementation and tests (see [hextra/AGENTS.md](hextra/AGENTS.md)). A mechanic is complete when the approved rule, tests, observed behavior and player documentation agree.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Dev Sign-In

With `APP_ENV=local`, `GET /__dev/log-me-in/<email>?returnTo=<path>` logs in as that email, creating the user and player account if needed, for example `/__dev/log-me-in/dev@example.com?returnTo=/reports`.
Open it in the browser session you test with; `curl` does not sign the browser in.
Elsewhere the route does not exist.

To screenshot a page of the running app, use `node tools/screenshot/screenshot.mjs` instead of an ad-hoc browser script.
It signs in through this route with `--as <email>`, waits for the page and its fonts, can capture one element (`--selector`, `--contains`, `--index`), and prints JSON; its header lists the options.
For example, `node tools/screenshot/screenshot.mjs --as wraith@example.com --path '/games/10/positions/5/report?lang=de' --selector 'article:has(h3)' --index 1 --out .amp/in/artifacts/gwynna-de.png` captures the second character card of a report.

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.
- Commit directly to `main`; do not create branches. Coding agents are authorized to commit after a change once all tests pass (`go test ./...`).
- Name the issue a commit works on in its message, in the trailer block above the Amp trailers: `Fixes #N` when the commit resolves the issue, `Refs #N` when it only advances it. When work spans several commits, only the last one says `Fixes`.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## Hugo and Hextra

Run these commands from `hextra/`.
Paths in this section are relative to `hextra/`.

| Task                                    | Command                                    |
| --------------------------------------- | ------------------------------------------ |
| Dev server with drafts at :1313/docs/   | `hugo server --buildDrafts`                |
| Production build into `../public/docs/` | `hugo --gc --minify`                       |
| Fetch or update Hextra                  | `hugo mod get -u github.com/imfing/hextra` |
| Tidy module requirements                | `hugo mod tidy`                            |

- `hugo --gc --minify` must finish with no errors and no warnings before work is done or committed.
  Then `go -C tools/checkdocs run .` must report no broken links and no lines with more than one sentence.
- Site configuration lives in `hugo.yaml`.
  Front matter is YAML too.
- Every page sets `title` and `weight`, with weights in gaps of 10.
  Set `linkTitle` when the title is too long for the sidebar.
- Use Hextra's shortcodes (`callout`, `cards`/`card`, `steps`, `tabs`, `details`, `filetree`) instead of raw HTML, and number procedures with `{{% steps %}}`.
- Cross-link with `{{< relref "..." >}}` so broken links fail the build.
  Never hard-code site URLs.
- Draw diagrams as Mermaid in fenced code blocks.
- Put images and downloads in the page bundle (`page/index.md` plus its assets).
  Use `static/` only for site-wide assets.
- `../public/docs/` (the build, served by the app at `/docs/`) and `resources/` are build output.
  Never edit or commit them.
- Do not override Hextra's layouts unless asked.
  Put a needed override under `layouts/` with a comment at its top saying why.

@TOOLING.md
