# Getting Started with Golara: a help desk

The code of the video series "Getting Started with Golara". We build one
application from the first command to production: a help desk where customers
send tickets, agents answer them, and managers watch the deadlines.

Every video is **one commit** with **one tag**, so you can open the code of any
episode.

You need [Docker](https://docs.docker.com/get-docker/), [Go](https://go.dev/dl/),
git and the golara tool:

```sh
go install github.com/samehelhawary/golara-framework/cmd/golara@latest
```

## Open an episode

Commit your own changes first, stop the dock, then pick a tag:

```sh
golara dock stop
git switch --detach ep-01        # the code at the end of episode 1
```

Stop it because a running dock rebuilds the app when files change: after a switch to an episode with a newer Golara, its older `golara` would write the views again with its own compiler, and the next command fails to build (`undefined: __`). If that happened, run the command again once `golara dock up` has finished: the new dock writes them correctly.

The first time, and whenever you open another episode:

```sh
cp .env.example .env                        # the settings (replaces yours)
golara dock up -d --build --remove-orphans  # start what this episode needs
golara dock app key:generate                # your own secret key
golara dock npm ci                          # the packages for CSS and JavaScript
golara dock npm run build
golara dock app migrate:fresh --seed        # a new database (deletes the old data)
# or, with only the six tickets the episodes talk about:
# golara dock app migrate:fresh --seeder=StorySeeder
```

Open <http://localhost:8000>.

Other useful commands:

```sh
git diff ep-01 ep-02             # what one episode changed
git switch -c my-work ep-01      # continue from an episode yourself
git switch main                  # back to the newest episode
```

## Daily commands

| Command | What it does |
|---|---|
| `golara dock up -d` | Start everything in the background |
| `golara dock ps` | Show what is running |
| `golara dock logs -f app` | Follow the application's output |
| `golara dock logs -f worker` | Follow the queue worker: mail, chat messages and avatars (from episode 44) |
| `golara dock logs -f scheduler` | Follow the scheduler: deadline warnings every minute, the morning mail on weekdays at 07:30 (from episode 48) |
| `golara dock app schedule:test --name=morning-digest` | Send the morning mail now |
| `golara dock app db:seed --class=StaleSeeder` | Add 120 tickets from a month ago that wait for their customer (episode 49) |
| `golara dock app tickets:close-stale` | Close the tickets that waited more than 14 days; it asks first (`--force` doesn't) |
| `golara dock app tinker` | Look inside the running app: `config("app.name")`, `sql("select ...")`, `find("tickets", 1)` |
| `golara dock build app` then `golara dock up -d` | Rebuild the image after its Dockerfile changes, such as weasyprint in episode 50 |
| `golara dock app tickets:pdf 1003 1086 --limit=4` | Print tickets as PDFs into `storage/app/private/pdfs`, four weasyprints at a time |
| `golara dock app cache:clear --tags=help` | After you change an article in `resources/help`: the help centre remembers them (episode 51) |
| `golara dock app tickets:watch` | Prints each ticket an agent takes, as it happens, from Redis (episode 52); Ctrl+C stops it |
| `golara dock app customers:look-up` | Fill in the customers' company and time zone from the company directory, five requests at a time (episode 61); new customers are looked up when their first ticket arrives |
| `golara dock app workflow:list`, `workflow:show {id}` | The refunds' workflow runs (episode 57): which wait for a manager, and each step with its result |
| `golara dock stop` | Stop, and keep the data |
| `golara dock down` | Remove the containers, and keep the data (`down -v` deletes it) |
| `golara dock app migrate` | Run a console command (`golara dock app list` shows them all) |
| `golara dock psql` | Open the database |
| `golara dock npm run dev` | Update CSS and JavaScript while you work (on Windows from episode 5 on) |
| `golara dock test` | Run the tests |

| Address | What you find there |
|---|---|
| <http://localhost:8000> | The help desk |
| <http://localhost:8025> | Every mail it sends |
| <http://localhost:8065> | Teamchat, a stand-in for the team's chat tool: urgent tickets, and agents' own rooms |
| <http://localhost:8082> | The pretend company sign-in (from episode 36): pick a colleague, no password |
| <http://localhost:9001/rustfs/console/> | The files on S3 (from episode 39): user `golara`, password `password` |
| <http://localhost:8083> | The pretend company directory (from episode 61): `GET /v1/people/{email}` with `Authorization: Bearer local-only`; `/_control?slow=3000` makes it slow, `/_control?fail=2` fails the next two requests |
| <http://localhost:8084> | The pretend shop that receives Porter's webhooks (from episode 62): each one with its signature checked; `/_control?fail=2` fails the next two |
| <http://localhost:8000/status> | The public status page (from episode 65), rendered on the server by the `ssr` service, so it is all there in "view source" |
| <http://localhost:8000/manager> | The managers' dashboard (from episode 63): React pages through Golara Bridge; admins only, such as margaret.hamilton@northlight.test |
| <http://localhost:8000/webhooks/schema.json> | The JSON Schema of the webhooks (episode 62), generated by `golara gen schemas app/webhooks` |
| <http://harbour.localhost:8000> | Harbour Cycles, the second shop (from episode 69): its own tickets and team, such as hedy.lamarr@harbour.test (agent) and katherine.johnson@harbour.test (admin), password `password`. Browsers send any `*.localhost` address to this machine |
| <http://localhost:8000/health> | The load balancer's check (from episode 76): the database, the cache and the queue |
| <http://localhost:16686> | Jaeger (from episode 76): the traces of the service Porter |
| `ws://localhost:8080` | The WebSocket server (from episode 54): the agents' pages hear about new tickets; `GET /up` answers 200 |

### The managers' pages (from episode 63)

`/manager` is a React area next to the Katana pages, made with Golara Bridge: the controllers in `app/http/controllers/manager` answer with a component of `resources/js/Pages` and its props, and the Bridge client goes from page to page without loading them again. It has its own root view (`resources/views/app.katana.html`), CSS and JavaScript (`resources/css/manager.css`, `resources/js/manager.jsx`), so neither side loads the other's. After changing them, run `golara dock npm run build`. `migrate:fresh --seed` also seeds four weeks of history for the chart (`HistorySeeder`).

From episode 64, managers set the deadline rules and the holidays at <http://localhost:8000/manager/rules>. They live in the tables `desk_rules` and `holidays`, and the cache keeps them until a manager saves (`desk.Policy`), so the app and the worker see a change at once. New tickets get the new rules; tickets that have a deadline keep it. The "Right now" box reloads only its numbers every 15 seconds (a partial reload), so the forms keep what is typed.

### Updates without downtime (from episode 78)

`deploy/update.sh` puts a new version live while the old one serves: it builds the image, migrates, starts a second web server next to the running one, and stops the old one only when the new one is healthy. The old one finishes its requests first, and Caddy sends new ones to the new one. Then the worker, the scheduler, the WebSocket server and the SSR server are replaced; each finishes its work before it stops. If the new web server never gets healthy, it is removed and the old one keeps serving. The script leaves the proxy alone: reloading Caddy closes the connections open at that moment, so after changing `deploy/Caddyfile`, reload it at a quiet time (`prod exec proxy caddy reload --config /etc/caddy/Caddyfile`).

```sh
git pull
deploy/update.sh
curl -s localhost:8090/health   # "version": the tag that is live
```

Migrations run while the old version still serves, so each one must work with both versions: add a column in one version, use it in the next, drop the old one later. When that is not possible, `deploy/update.sh --down` puts the help desk in maintenance mode while it migrates and swaps (`APP_MAINTENANCE_DRIVER=cache`, so every web server sees it): visitors get the maintenance page, with `Retry-After`, and `/health` stays reachable. `BRIDGE_SSR_TIMEOUT=500ms` (Golara v1.7.29) keeps first visits fast while the SSR server restarts.

Northlight's web shop is still a Laravel application. When a customer asks about an order there, it queues `App\Jobs\ForwardQuestion` on the queue it shares with Porter, and Porter's worker runs it: `queue.RegisterPHP` reads the PHP object (`app/jobs/forward_question.go`, tested with a payload PHP wrote in `tests/feature/testdata`). So an app can move to Golara one part at a time.

To upgrade Golara itself: `go get github.com/samehelhawary/golara-framework@<version>`, the same version in `compose.yaml` (`GOLARA_VERSION`) and for the `golara` command, `golara dock build`, then the generators (`golara gen ...`, as in the workflow), the tests, and the CHANGELOG for anything to change. The help desk is on v1.7.29.

### In production (from episode 77)

One image (`Dockerfile`, about 480 MB, against 3.9 GB for the dock's) runs the web server, the queue worker, the scheduler, the WebSocket server and the SSR server. `compose.production.yaml` runs them behind Caddy (`deploy/Caddyfile`), with PostgreSQL and Redis, and a stand-in for the mail provider. The settings and secrets go in `.env.production`, which is not in git:

```sh
cp .env.production.example .env.production   # set DB_PASSWORD and PUSHER_APP_SECRET
alias prod='docker compose -f compose.production.yaml --env-file .env.production'
prod build
prod run --rm --no-deps web key:generate --show   # put it in APP_KEY
prod run --rm web migrate --force
prod run --rm web db:seed --force                 # the demo shops and people
prod up -d --wait
```

Then open <http://localhost:8090> (`PUBLIC_PORT`), and the mail at <http://localhost:8027>. `prod logs -f web worker` shows the logs, one JSON object per line; `prod down` stops it all and keeps the data.

### Health and traces (from episode 76)

<http://localhost:8000/health> is for a load balancer: it checks the database, the cache and the queue, each within 2 seconds, and answers 200, or 503 with the check that failed. It is outside the `web` group (no session, no cookie) and answers during maintenance too.

Traces go to Jaeger (`golara dock:add jaeger`): open <http://localhost:16686> and choose the service **Porter**. A new ticket gives one trace with the request, its queries, and the worker's jobs a moment later: their queries, the directory and webhook calls, and our own span around the mail (`mail TicketReceived`). The health checks are not traced. From this episode the help desk uses Golara v1.7.28: a health check inside a test's database transaction (`RefreshDatabase`) no longer waits for its timeout.

### Checks on GitHub (from episode 75)

`.github/workflows/tests.yml` runs on every push and every pull request: the generators must leave no change (`git diff --exit-code`), the code is formatted (`gofmt`) and vetted, the tests pass, the migrations and seeders work on PostgreSQL with Redis (the same images as `compose.yaml`), and the pages build. The same checks on your computer:

```sh
golara dock test
golara dock go vet ./...
golara dock npm run build
```

### A reminder after a week (from episode 74)

A ticket that waits for its customer for a week, with no message, gets a reminder: `tickets:remind` (every morning at 9:00) queues one `RemindCustomer` job per ticket, and the mail says the day the ticket closes (`tickets:close-stale`, after 14 days). An answer from the customer starts the week again. `tests/feature/reminders_test.go` freezes the clock and moves it by days, with fakes for the mail, the jobs and the webhook. To try it by hand: `golara dock app tickets:remind`.

### The life of a ticket, tested (from episode 73)

`tests/feature/ticket_life_test.go` sends a ticket, takes it, answers it from both sides and solves it, through the pages and the login form, in about 0.2 seconds. It runs in parallel with the other parallel tests (`t.Parallel()`): each test application has its own in-memory database, and from Golara v1.7.27 the events of its requests reach its own application, so `FakeEvents` sees them. `TestTheMigrationsGoBothWays` builds a fresh schema and rolls every migration back.

### Our own cache driver (from episode 72)

`app/cachestore` is a cache driver, `counting`, registered in `AppServiceProvider`: it wraps another store, Redis by default (`CACHE_COUNTED_STORE`), and counts the reads that find a value and those that don't. `CACHE_STORE=counted` makes it the default store; the managers' dashboard shows its counts, and the tests run on it with an array store inside. To go back to plain Redis, set `CACHE_STORE=redis`: the code doesn't change.

`stubs/test.go.stub` is our own copy of the test stub (`golara stub:publish`, the others deleted): `golara dock app make:test` writes a test that starts from `newApp` on a fresh database.

### Secrets and a new key (from episode 71)

An agent's chat room address is a secret: it is stored encrypted with `APP_KEY` (`strata.Encrypted`), and the database holds only the payload. After checking out this episode on a database that has addresses, run `golara dock app migrate`: the migration encrypts the ones saved before.

To change the key: put the old key in `APP_PREVIOUS_KEYS`, run `golara dock app key:generate --force`, restart with `golara dock restart app worker`, then run `golara dock app secrets:reencrypt`. When it is done, remove `APP_PREVIOUS_KEYS`. A new key signs everybody out.

### Saved replies (from episode 70)

Managers write their shop's saved replies at <http://localhost:8000/manager/replies>: Katana templates kept in the table `saved_replies` and rendered at run time with `katana/dynamic` (`app/desk/saved_replies.go`). A reply gets only plain data (`customer`, `ticket`, `agent`, `shop`) and Katana's own functions, with small limits and a 100 ms timeout. Saving checks it on a sample ticket, and the editor shows a preview as you type. On a ticket, the agents choose one under "Saved replies"; a reply that fails for that ticket shows its mistake instead, and the page still works. Remember that an `@` straight after a word is text, as in an e-mail address: start a directive on its own line.

### Two shops, and a second database (from episode 69)

The desk serves Northlight Bikes and Harbour Cycles (table `shops`). The first part of the address names the shop (`harbour.localhost` is Harbour; `localhost`, with none, is Northlight), and `SetShop` (`app/http/middleware`) puts it in the request's context with `tenant.With` (`app/tenant`). The global scope `tenant.Scope` limits every query of tickets to that shop, and finds nothing without a shop, so the scheduler and the commands run once per shop with `tenant.Each`. The query builder (`query.Table`) knows nothing of the scope: those queries add `tenant.Where`. Queued jobs get the shop with the context (Golara v1.7.26). Staff work only at their own shop's address; elsewhere they get 403.

The managers' chart reads the day reports from a second database, `reporting`: a SQLite file, `database/reporting.sqlite`, made at the first start (`REPORTING_DB_DATABASE`). `golara dock app reports:days --days=27` writes four weeks of them; the scheduler writes yesterday's at 00:15, and `migrate:fresh --seed` writes them too (`ReportsSeeder`).

### Feature flags (from episode 68)

Suggested replies, above the reply box of a ticket, are behind the feature flag `suggested-replies` (`app/desk/suggest.go`, defined in `DeskServiceProvider`): an agent's first check gives it to about one in ten, and `FEATURE_STORE=database` keeps each answer in the `features` table, the same for every process and across restarts. Managers turn it on for one agent, or for the whole desk, on the Agents page (http://localhost:8000/manager/agents). After changing the definition, `golara dock app feature:purge suggested-replies` makes everyone draw again.

### English and Arabic (from episode 67)

The customer pages are in English and Arabic. The language is the one chosen with the switch in the header (the `lang` cookie, `/language/ar`), else the browser's (`Accept-Language`). The texts are in `lang/`: `ar.json` translates the English sentences of the pages, `{en,ar}/tickets.json` and `dates.json` hold the plural forms and the names of days and months (Go writes them in English), and `{en,ar}/validation.json` the form's messages and the names of its fields. Arabic pages are read from the right (`dir="rtl"`) and use Arabic digits. Golara v1.7.25 or later is needed: it writes Arabic numbers in Arabic digits (v1.7.24) and lets `__()` give a layout its title (v1.7.25).

### Services and generated wiring (from episode 66)

The deadline rules (`desk.Rulebook`), the company directory (`desk.NewDirectory`) and the PDF printer (`pdf.Printer`, with `pdf.Weasyprint`) are services: `DeskServiceProvider` registers them, and the container builds each once when the app starts. Their wiring is generated from the `//golara:` comments: after changing one, run `golara gen di` in `app/desk`, `app/pdf` or `app/http/controllers` (which writes `TicketPDF.HandleHandler`, the route that gets its printer from the container). `golara gen di --check` fails when a `wire_gen.go` is out of date. In a test, `gtest.Swap[pdf.Printer](fakePrinter{})` replaces the printer: name the type the container resolves.

### Server-side rendering (from episode 65)

`golara dock:add ssr` added the `ssr` service, which runs `bootstrap/ssr/ssr.js`, and set `BRIDGE_SSR_ENABLED` and `BRIDGE_SSR_URL`. `golara dock npm run build` builds that bundle too (`vite build --ssr`). **After each build, run `golara dock restart ssr`**: the server keeps the bundle it started with, and a page it renders from an old bundle doesn't match the new JavaScript (React error #418 in the console). The status page is rendered there; the managers' pages are private, so they skip it (`bridge.WithoutSSR`). When the server is down, pages still work: the browser renders them, and the log says why, but each first visit waits up to 3 seconds for it.

### Webhooks (from episode 62)

Porter posts `ticket.opened` and `ticket.solved` to `WEBHOOK_URL`, signed with `WEBHOOK_SECRET`: the header `Porter-Signature: t=<unix time>,v1=<hex>` is the HMAC-SHA256 of the time, a dot and the body. A receiver checks the **bytes it received**, as they came: decoding the JSON and encoding it again changes them (Go writes `&` as `\u0026`). `Porter-Delivery` is the same for every retry of one webhook; a receiver that is down gets it again in 10 seconds, a minute, 10 minutes and an hour.

### The customers' API (from episode 59)

A customer's own program reads and writes their tickets with a token. Ask for one with the customer's email and password:

```sh
curl -X POST localhost:8000/api/tokens -H "Content-Type: application/json" \
  -d '{"email":"ada.lovelace@example.com","password":"a long bike ride","device_name":"my shop"}'
# {"token":"1|..."}: shown this once; only its hash is kept
curl localhost:8000/api/tickets -H "Authorization: Bearer 1|..."
```

| Route | What it does |
|---|---|
| `POST /api/tokens` | A token for `email`, `password` and `device_name`; five tries a minute |
| `GET /api/tickets` | The customer's tickets, newest first, 20 a page (`?page=2`) |
| `POST /api/tickets` | Open a ticket: `subject`, `message`, `priority` |
| `GET /api/tickets/{id}` | One ticket with its conversation |
| `POST /api/tickets/{id}/replies` | Answer on it: `message` |
| `DELETE /api/tokens/current` | The program revokes its own token (from episode 60) |

From episode 60, customers also make tokens on their profile page (<http://localhost:8000/profile#tokens>): a name, **Read** or **Read and write**, and when it stops working. A read-only token gets 403 when it writes. The token is shown once, and starts with `porter_`. Expired tokens leave the table a day later (`tokens:prune-expired`, daily).

`database/samples/customers.csv` holds 10,000 made-up customers to try the import with (from episode 46): sign in as Margaret Hamilton, the admin (`margaret.hamilton@northlight.test`, password `password`, as for every seeded colleague), and open Team, then Import customers.

Is a port already in use on your computer? Set another one in `.env`, such as
`APP_PORT=8001` (or `FORWARD_MAILPIT_DASHBOARD_PORT`, `FORWARD_LOGIN_PORT`), change the port in `APP_URL` too, and run `golara dock up -d`
again. The S3 ports (`FORWARD_S3_PORT`, 9000) are the exception: the links to the
files are made for port 9000, so free that port instead. For the WebSocket server (`FORWARD_WS_PORT`, 8080), set
`VITE_PUSHER_PORT` to the same port and run `golara dock npm run build`: the pages are built with it.
