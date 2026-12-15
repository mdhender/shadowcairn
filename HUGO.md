# Adding Hugo/Hextra to the application

This outlines how to update the Laravel Go appl in this repository to use documentation from the `hextra/` folder.
It comes from a trial install on 2026-12-14 with Laravel CLI 0.5.0 and `go.laravel.com` v0.3.0 in a separate repository.
The framework is in beta, so check each step against its installed docs (`~/go/pkg/mod/go.laravel.com@<version>/docs/installation.md`) before following it.

The Hugo/Hextra site is located in the `hextra/` folder and expects documentation to be served on the `/docs/` route.

## What the trial showed

- The default app serves the Hugo build from `public/docs/` with no code changes.
  Pages, CSS, JavaScript, and the search index all load, and `/docs` redirects to `/docs/`.
- Static files skip the session middleware, so the docs load even before the database exists.
- `hextra/` has its own `go.mod`, so the app's root module excludes it.
  The root `go.mod` needs no `ignore ./hextra`.

## Prerequisites

- Go 1.27 or later.
- Node.js LTS with npm.
- The Laravel CLI (`curl -fsSL https://laravel.com/install.sh | sh`), which installs to `~/.laravel/bin`.
- Hugo extended, for the documentation.

## Outline

1. **Update the ignore rules.**
   Keep the app's rules (`.env`, `/app`, `/node_modules`, `/public/build`, `/public/hot`, and others).
   Add `/public/docs/`, which the docs build writes into.
   `/public/` must stay tracked, because it is the app's web root.
2. **Add the documentation build and publish step.**
   See [Building the documentation into the app](#building-the-documentation-into-the-app).
3. **Make the app migrate on start.**
   The rules say the application initializes and migrates its datastore every time it starts.
   Just in case the default app does not: it needs `laravel migrate` (or `./app migrate`) before its first request, and `/` returns 500 until then.
4. **Build and run.**
   `npm run build`, then the docs build, then `go build -o app .`, then `./app`.
   The default app listens on `http://127.0.0.1:8000`.

## Building the documentation into the app

The documentation is built separately from the app and published into its web root.
Run it after `npm run build` and before packaging:

```sh
cd hextra && hugo --gc --minify --destination ../public/docs
```

Alternatively, set `publishDir: ../public/docs` in `hextra/hugo.yaml` so a plain `hugo` writes there.
`hextra/hugo.yaml` already sets `baseURL: https://shadowcairn.pbbgaming.com/docs/`, so links, assets, and search work under `/docs/`.

> [!WARNING]
> **Open question: which 404 page do missing documentation pages show?**
> A request for a missing page under `/docs/` gets the app's 404 page, not Hugo's `public/docs/404.html`.
> Options include having Caddy serve `/docs/*` directly with `file_server` and a `handle_errors` block that returns `/docs/404.html`, or adding an app route that serves Hugo's 404 for unmatched `/docs/` paths.
