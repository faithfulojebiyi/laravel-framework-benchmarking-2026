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

Every query is a prepared statement on the shared `Bun.SQL` pool.

## What is not like-for-like

The SQL statements, query counts, schema (`datetime(6)` timestamps) and JSON bytes match the other
apps. The work around them does not. The Laravel apps go through an ORM: model hydration, eager
loading, a framework paginator, a connection lease per statement and diagnostics hooks. This app
writes its SQL by hand, runs it on the shared pool, and builds the page with a paginator in the
app. Read its numbers as bunavel's HTTP, DI and middleware stack plus Bun's SQL client, not as an
ORM comparison.

## Vendored framework packages

bunavel is not published to npm, so `packages/` holds the parts of it this app uses, vendored from
bunavel commit `6a8dfd355bc5673f2b41ce2acab641037b431911` as a Bun workspace:

- `@bunavel/core`, `@bunavel/http`, `@bunavel/sql`, `@bunavel/testing`: sources unchanged.
- `bunavel`: the umbrella package, cut down to the two entry points the app imports (`bunavel` and
  `bunavel/sql`) and the four packages above.

Each package keeps its MIT `LICENSE`; the package READMEs are left out. The workspace has no
third-party dependency, so `bun.lock` lists only these packages and the install downloads nothing.

## Laravel Cloud

Set the application's root directory to `bunavel`. Cloud detects the Bun runtime from `bun.lock`.

| Setting         | Value                                                                                                      |
| --------------- | ---------------------------------------------------------------------------------------------------------- |
| Build command   | `bun install --frozen-lockfile --production && bun build src/main.ts --target=bun --outdir=dist`           |
| Deploy command  | `bun dist/main.js migrate --force`                                                                         |
| Start command   | `bun dist/main.js serve`                                                                                   |
| Custom env vars | `APP_ENV=production`, `APP_DEBUG=false`, `DB_MAX_CONNECTIONS=20`, `APP_URL` set to the public HTTPS origin |

- **Build**: the install only links the workspace packages; `bun build` bundles the app and the
  framework into `dist/main.js`, so nothing is transpiled when an instance starts or wakes.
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

## Environment

| Variable                                                          | Default                                       | Notes                                                      |
| ----------------------------------------------------------------- | --------------------------------------------- | ---------------------------------------------------------- |
| `DATABASE_URL`                                                    |                                               | `mysql://user:pass@host:3306/db`; else `DB_*`              |
| `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, `DB_PASSWORD` | `127.0.0.1`, `3306`, `chirper`, `root`, empty |                                                            |
| `DB_MAX_CONNECTIONS`                                              | `10`                                          | Pool size                                                  |
| `DB_SSL_MODE`                                                     | `prefer`                                      | `disable`, `prefer`, `require`, `verify-ca`, `verify-full` |
| `PORT`, `HOST`                                                    | `8000`, all interfaces                        |                                                            |
| `APP_ENV`                                                         | `production`                                  | Outside `local`/`testing`, `Host` must match `APP_URL`     |
| `APP_URL`                                                         | `http://localhost:$PORT`                      | Host check and the scheme of page links                    |
| `WEB_CONCURRENCY`                                                 | `1`                                           | Linux only; splits `DB_MAX_CONNECTIONS` between processes  |

## Run it locally

```sh
docker run -d --name chirper-mysql -e MYSQL_ALLOW_EMPTY_PASSWORD=yes -e MYSQL_DATABASE=chirper \
  -p 127.0.0.1:33063:3306 mysql:8.4

bun install --frozen-lockfile --production && bun build src/main.ts --target=bun --outdir=dist
export DATABASE_URL=mysql://root@127.0.0.1:33063/chirper APP_ENV=production APP_DEBUG=false
bun dist/main.js migrate --force
PORT=18003 APP_URL=http://127.0.0.1:18003 DB_MAX_CONNECTIONS=20 bun dist/main.js serve &

git clone --depth 1 https://github.com/JLarky/laravel-ts /tmp/laravel-ts
bun /tmp/laravel-ts/conformance/run.ts http://127.0.0.1:18003   # Summary: 26/26 passed
```

`bun src/main.ts serve` runs the sources without the build step. `bun test` runs the unit tests
(paginator, error pages, connection quotas).
