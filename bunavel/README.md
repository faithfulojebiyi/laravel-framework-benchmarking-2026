# Chirper on bunavel

The chirper API (10 authors, 200 chirps, a paginated feed and a detail route) on
[bunavel](https://github.com/faithfulojebiyi/bunavel), a decorator, module and DI framework built on
Bun. It runs on Bun 1.4 and talks to MySQL through `Bun.SQL`. Its responses match the reference
app byte for byte, checked with the conformance suite from
[laravel-ts](https://github.com/JLarky/laravel-ts) (`conformance/`, 26/26 fixtures).

| Route                        | Queries                                                                         |
| ---------------------------- | ------------------------------------------------------------------------------- |
| `GET /api/v1/chirps?page=N`  | 3: `count(*)`, one page of 50 (`order by id desc`), authors `where id in (...)` |
| `GET /api/v1/chirps/{chirp}` | 2: the chirp, then its author                                                   |
| `GET /up`                    | none: 200, empty body                                                           |

Every query runs on the shared `Bun.SQL` pool; with the hand-written SQL, each is a prepared
statement.

Requests no route matches get bunavel's own 404 and 405, rendered by the app's error filter like any
other error. The filter rewrites the 405's `Allow` (`GET, HEAD, OPTIONS`) to the reference app's
`GET,HEAD`, which the fixtures check byte for byte. A plain `OPTIONS` (not a CORS preflight) gets
bunavel's 204 with `Allow`, where the reference app answers 200; no fixture or benchmark sends one.

## Data layers

`CHIRPER_DATA`, read once at boot, picks how the app reaches MySQL. Routes, middleware, the paginator
and the JSON are the same either way, and so are the query counts above.

| `CHIRPER_DATA`  | Data layer                                                                                           |
| --------------- | ---------------------------------------------------------------------------------------------------- |
| `sql` (default) | Hand-written SQL on `Bun.SQL`                                                                        |
| `drizzle`       | Drizzle ORM `1.0.0-rc.6` (a release candidate) through `bunavel/drizzle`, on the same `Bun.SQL` pool |

The two are `src/chirps/sql-chirps.repository.ts` and `src/chirps/drizzle-chirps.repository.ts`
(Drizzle schema in `src/database/schema.ts`), behind the abstract `ChirpsRepository`.

Drizzle needs 1.0 for its `Bun.SQL` MySQL driver (`drizzle-orm/bun-sql/mysql`); 0.45 only runs
Postgres on `Bun.SQL`. The repository uses Drizzle's query builder and loads the authors with one
`where id in (...)`. Drizzle's relational queries (`with: { author: true }`) would instead send one
statement with a `left join lateral` and `json_object()`, a different query shape from the other
apps. Drizzle selects named columns rather than `*`, and sends `count(*)` without parameters over
the text protocol; the other statements are prepared, like the hand-written ones. Both layers are
in both builds, so one Cloud app switches with the variable and a redeploy. Drizzle loads with
`import()` only when selected; the default never evaluates it.

## What is not like-for-like

The SQL statements, query counts, schema (`datetime(6)` timestamps) and JSON bytes match the other
apps. With `CHIRPER_DATA=sql`, the work around them does not: the Laravel apps go through an ORM
(model hydration, eager loading, a framework paginator, a connection lease per statement and
diagnostics hooks), while this app writes its SQL by hand, runs it on the shared pool, and builds
the page with a paginator in the app. Read those numbers as bunavel's HTTP, DI and middleware stack
plus Bun's SQL client. With `CHIRPER_DATA=drizzle`, an ORM builds the queries, maps the rows and
eager-loads the authors, as in the Laravel apps; the paginator is still the app's own.

## Vendored framework packages

bunavel is not published to npm, so `packages/` holds the parts of it this app uses, vendored from
bunavel commit `8fe59c6ff6afe76e68b14ceb16f7e6924b871d6d` as a Bun workspace:

- `@bunavel/core`, `@bunavel/http`, `@bunavel/sql`, `@bunavel/testing`, `@bunavel/drizzle`:
  sources and manifests unchanged, except that the manifests list only `src` and `LICENSE` in
  `files` (the READMEs are left out).
- `bunavel`: the umbrella package, cut down to the three entry points the app imports (`bunavel`,
  `bunavel/sql` and `bunavel/drizzle`) and the five packages above.

Each package keeps its MIT `LICENSE`; the package READMEs are left out. The only third-party
dependency is `drizzle-orm`, pinned to `1.0.0-rc.6`, so the install downloads one package (about
10 MB).

## Laravel Cloud

Set the application's root directory to `bunavel`. Cloud detects the Bun runtime from `bun.lock`.

| Setting         | Value                                                                                                                                          |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| Build command   | `bun install --frozen-lockfile --production && bun build src/main.ts --target=bun --splitting --outdir=dist`                                   |
| Deploy command  | `bun dist/main.js migrate --force`                                                                                                             |
| Start command   | `bun dist/main.js serve`                                                                                                                       |
| Custom env vars | `APP_ENV=production`, `APP_DEBUG=false`, `DB_MAX_CONNECTIONS=20`, `APP_URL` set to the public HTTPS origin; `CHIRPER_DATA=drizzle` for Drizzle |

- **Build**: the install links the workspace packages and fetches `drizzle-orm`; `bun build` bundles
  the app and the framework into `dist/main.js`, so nothing is transpiled when an instance starts or
  wakes. `--splitting` puts Drizzle in chunks next to it that only `CHIRPER_DATA=drizzle` loads, so
  the default data layer starts as fast as it did without Drizzle.
- **Deploy**: creates the schema and seeds 10 authors and 200 chirps, recording each migration in a
  `migrations` table. Running it again prints `Nothing to migrate.`
- **Start**: listens on `$PORT`. Without `HOST` it binds every interface, IPv4 and IPv6, which
  Cloud's IPv6 startup probes need (a `0.0.0.0` bind would refuse them). Idle keep-alive
  connections stay open (`idleTimeout: 0`), as in the other apps.
- **Database**: attaching a Laravel MySQL database injects `DATABASE_URL` (`mysql://...`), which the
  app uses as is. TLS mode `prefer` encrypts the connection when the server offers TLS, without
  verifying the certificate (Cloud encrypts traffic up to its database proxy). Set
  `DB_SSL_MODE=verify-full` to also verify it, or put `ssl-mode`/`sslmode` in the URL.
- **Health checks**: keep Cloud's defaults. Don't point them at `/up`: in production the app
  answers 400 to a Host other than `APP_URL`'s, and the probe's Host isn't documented.
- **Page links** use `APP_URL`'s scheme with the request's host, so behind Cloud's TLS-terminating
  edge the feed's `next_page_url` is `https://...`, as k6's preflight expects.
- In production, requests for a host other than `APP_URL`'s (or a subdomain) get 400
  `Bad request.`, `/up` included.

### Ahead-of-time build (experimental)

`scripts/build-aot.sh` builds `dist/chirper`, an executable compiled to machine code with Bun's
ahead-of-time compiler. The compiler is only in Bun canary builds (1.4.6-canary.1 or later), while
Cloud runs stable Bun 1.4. The script does the same install with the stable Bun, downloads the
current canary for the build machine (such as `bun-linux-aarch64`) into a temporary folder, checks
it has the compiler, compiles with `NODE_ENV=production`, and writes the canary's full revision to
`dist/aot-bun-version.txt`. The canary isn't shipped and the executable needs no Bun at runtime.
Same root directory and environment variables; different commands:

| Setting        | Value                            |
| -------------- | -------------------------------- |
| Build command  | `sh scripts/build-aot.sh`        |
| Deploy command | `./dist/chirper migrate --force` |
| Start command  | `./dist/chirper serve`           |

- **Which Bun**: whatever canary GitHub serves at build time (verified with
  `1.5.0-canary.1+43496705e`). Quote the full revision from `dist/aot-bun-version.txt` with results.
- **Pinning**: GitHub replaces the canary's assets in place, so the same URL later gives a different
  build. To rebuild with one compiler, host a copy of the zip and set `BUN_AOT_ZIP_URL` to it and
  `BUN_AOT_SHA256` to its checksum (the build fails on a mismatch), or set `BUN_AOT` to a Bun you
  already have.
- **Not only AOT vs JIT**: the executable carries the canary's runtime (Bun 1.5), while the regular
  build runs on Cloud's Bun 1.4. A difference between the two rows mixes the compiler with a newer
  runtime.

## Environment

| Variable                                                          | Default                                       | Notes                                                          |
| ----------------------------------------------------------------- | --------------------------------------------- | -------------------------------------------------------------- |
| `DATABASE_URL`                                                    |                                               | `mysql://user:pass@host:3306/db`; else `DB_*`                  |
| `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, `DB_PASSWORD` | `127.0.0.1`, `3306`, `chirper`, `root`, empty |                                                                |
| `DB_MAX_CONNECTIONS`                                              | `10`                                          | Pool size                                                      |
| `DB_SSL_MODE`                                                     | `prefer`                                      | `disable`, `prefer`, `require`, `verify-ca`, `verify-full`     |
| `PORT`, `HOST`                                                    | `8000`, all interfaces                        |                                                                |
| `APP_ENV`                                                         | `production`                                  | Outside `local`/`testing`, `Host` must match `APP_URL`         |
| `APP_URL`                                                         | `http://localhost:$PORT`                      | Host check and the scheme of page links                        |
| `CHIRPER_DATA`                                                    | `sql`                                         | `sql` or `drizzle`: the data layer, read at boot               |
| `WEB_CONCURRENCY`                                                 | `1`                                           | Processes, splitting `DB_MAX_CONNECTIONS`; Linux balances them |

## Run it locally

```sh
docker run -d --name chirper-mysql -e MYSQL_ALLOW_EMPTY_PASSWORD=yes -e MYSQL_DATABASE=chirper \
  -p 127.0.0.1:33063:3306 mysql:8.4

bun install --frozen-lockfile --production && bun build src/main.ts --target=bun --splitting --outdir=dist
export DATABASE_URL=mysql://root@127.0.0.1:33063/chirper APP_ENV=production APP_DEBUG=false
bun dist/main.js migrate --force
PORT=18003 APP_URL=http://127.0.0.1:18003 DB_MAX_CONNECTIONS=20 bun dist/main.js serve &

git clone --depth 1 https://github.com/JLarky/laravel-ts /tmp/laravel-ts
bun /tmp/laravel-ts/conformance/run.ts http://127.0.0.1:18003   # Summary: 26/26 passed
```

`bun src/main.ts serve` runs the sources without the build step. `bun test` runs the unit tests
(paginator, error pages, `Allow`, pool size, data layer).
