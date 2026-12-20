# Working on this application

This is a [Golara](https://github.com/samehelhawary/golara-framework) application: a Go web framework with routing, the Strata ORM, Katana templates, queues, mail and auth. The module path is `helpdesk`.

## Read the framework's docs

The docs of the framework version this application uses are on disk; read them instead of guessing an API:

```sh
golara docs                      # list the pages
golara docs basics/routing       # print a page (the path or its last part: "routing")
golara docs --search "route model binding"
```

They come from the framework module in the Go module cache, at the version in `go.mod`.

## Commands

```sh
go build ./...                       # compile; generated code must be up to date
go test ./...                        # run the tests
go vet ./...
go run ./cmd/app migrate             # run the migrations (migrate:rollback reverses the last batch)
go run ./cmd/app list                # every console command
golara serve ./cmd/app --watch       # serve on http://localhost:8000, rebuilding on changes
golara gen views resources/views     # after changing a .katana.html file
golara gen models app/models         # after changing a model's fields or tags
golara make:model Post -mfc          # model + migration + factory + controller (see golara make:model --help)
golara make:<kind> <Name>            # controller, request, job, event, listener, policy, test, ... (golara --help)
npm run dev                          # Vite with hot reloading
npm run build                        # build the assets into public/build
```

## Layout

| Path | What |
|---|---|
| `cmd/app` | the binary: serves HTTP, or runs a console command |
| `bootstrap` | `App()` configures the application; `providers.go` lists the service providers |
| `app/http/controllers` | controllers: methods with the signature `func(c *http.Ctx) error` |
| `app/http/requests` | form requests: a struct with `Rules()`, validated with `validation.Validated[T](c)` |
| `app/models` | Strata models: structs marked `//golara:model` |
| `app/providers` | service providers: register policies, route model bindings, listeners in `Boot` |
| `database/migrations`, `factories`, `seeders` | schema changes and test data |
| `resources/views` | Katana templates (`*.katana.html`), compiled to Go |
| `routes` | `web.go`, `auth.go`, `api.go` (under `/api`) and `console.go` |
| `tests/feature`, `tests/unit` | tests |

## Rules

- **Generated code:** files named `zz_*.go` are generated. Never edit them; change the source and run the generator again:
  - `golara gen models` for models;
  - `golara gen views` for views;
  - `golara gen policies` for policies.
- **Errors are values:** a handler returns an error, and the framework renders it. Use `errors.Abort(404)` for an HTTP error.
- **Context:** `*http.Ctx` is a `context.Context`. Pass `c` (or a job's `ctx`) to every database, cache, queue and HTTP-client call.
- **Database:** query with Strata, e.g. `strata.Query[*models.Post](c).Where("user_id", id).Latest().Get(c)`. Save with `strata.Save(c, m)`.
- **Validation:** use a form request with `validation.Validated[requests.X](c)`. On failure it redirects back with the errors, or answers 422 to a JSON request.
- **Migrations:** schema changes go in a new migration (`golara make:migration`), with an `up` and a `down` function. Never edit a migration that has run.
- **Tests:** feature tests boot the application with `gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())` and send in-process requests. Every change gets a test, and `go test ./...` must pass.

## Skills

Step-by-step guides for common tasks are in `.agents/skills/`: read the matching `SKILL.md` before starting the task.
