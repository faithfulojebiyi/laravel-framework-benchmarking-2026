# bunavel results on Laravel Cloud

These results come from running bunavel against Laravel Rust on Laravel Cloud on 16 December 2026,
following this repository's [reproduction steps](README.md#reproduce-the-http-benchmarks). They are
this fork's results, not Laravel's. Laravel's published numbers are in the
[blog post](https://laravel.com/blog/laravel-rust-benchmark).

## Summary

Mean of two rounds. Each round ran every app through the `ramp` and `steady` profiles, one after
another.

| App                        |   Peak req/s |    Peak memory | Median / p99 at peak | Median / p99 at 50 req/s |
| -------------------------- | -----------: | -------------: | -------------------: | -----------------------: |
| Laravel Rust               |        1,452 |        401 MiB |          53 / 108 ms |              52 / 160 ms |
| bunavel                    | 1,979 (+36%) | 206 MiB (−49%) |         135 / 306 ms |              52 / 144 ms |
| bunavel AOT (experimental) | 1,972 (+36%) |  56 MiB (−86%) |          86 / 163 ms |              80 / 205 ms |
| bunavel + Drizzle ORM      | 1,963 (+35%) | 270 MiB (−33%) |         267 / 477 ms |              58 / 149 ms |

- **Peak req/s** is the best 10-second window of the ramp without a failed request, as in the blog
  post. Every bunavel build peaked in the last 40 seconds of the ramp, within 2% of the profile's
  2,000 req/s ceiling, so the profile capped these figures and the builds' limits are at or above
  them. bunavel AOT had the most CPU left (81–83% peak), bunavel + Drizzle the least (95–97%).
  Laravel Rust peaked about 14.5 minutes into the ramp and reached 98% CPU; k6 dropped 10–11% of its
  arrivals, against under 1% for each bunavel build.
- **Latency at peak** is measured at each app's own peak. bunavel's peaks are about 500 req/s higher
  than Laravel Rust's, so these latencies are not at equal load. The `steady` columns compare equal
  load.
- **Latency at 50 req/s** is from the `steady` run's best 10-second window without a failed request,
  the window method this repository uses. Whole-run figures are in the steady table below.
- **Peak memory** is the highest reading of Cloud's container memory metric (2-minute samples) from
  2 minutes before the ramp to 2 minutes after it, measured the same way for every app. Laravel
  Rust's 401 MiB here is well above the 179 MB in Laravel's blog post, and we haven't explained the
  gap, so compare memory within this table only.
- Percentages compare with Laravel Rust from the same runs, not with the blog post's figures.

## Setup

- **Region:** Canada Central (`ca-central-1`).
- **Apps:** one fixed `pro.m-1vcpu-4gb` replica each, no autoscaling or scale-to-zero, edge cache
  bypassed.
- **Databases:** one dedicated MySQL 8.4 Pro 4 GiB cluster per app, seeded with 10 authors and 200
  chirps.
- **Generator:** a separate `pro.m-2vcpu-8gb` app running k6 v2.3.0 (linux/arm64) with this
  repository's unchanged `k6/benchmark.js`.
- **Code:** this fork at `5df2b7a`. `laravel-rust/` is unchanged from upstream.
- **bunavel builds:**
  - **bunavel:** Bun 1.4 (Cloud's runtime), hand-written SQL on Bun.SQL, `DB_MAX_CONNECTIONS=20`.
  - **bunavel AOT:** the same code compiled to a native executable by Bun's experimental
    ahead-of-time compiler, Bun `1.5.0-canary.1+cb9ded06a`. It runs the canary's newer runtime, so
    the difference from the plain build isn't AOT alone.
  - **bunavel + Drizzle:** `CHIRPER_DATA=drizzle`, Drizzle ORM `1.0.0-rc.6` (a release candidate) on
    Bun.SQL, eager-loading authors with the same query counts as Laravel Rust.
- Every bunavel build returns responses byte-identical to Laravel Rust's (the 26
  [laravel-ts](https://github.com/JLarky/laravel-ts) conformance fixtures) and runs the same number
  of queries: 3 per feed page and 2 per chirp.

## Every run

Failed requests are counted over each whole run, out of its load-phase requests. k6's own summaries
count 2 more requests per run, from its setup step.

### Ramp (1 to 2,000 req/s over 20 minutes)

| App               | Round | Peak req/s | Median / p95 / p99 at peak | Failed requests | Peak memory | Peak CPU |
| ----------------- | ----: | ---------: | -------------------------: | --------------: | ----------: | -------: |
| Laravel Rust      |     1 |    1,460.1 |     54.1 / 84.0 / 108.5 ms | 12 of 1,076,037 |     401 MiB |    98.0% |
| Laravel Rust      |     2 |    1,444.0 |     52.8 / 80.4 / 107.3 ms |  0 of 1,063,505 |     401 MiB |    97.7% |
| bunavel           |     1 |    1,973.8 |   153.8 / 292.0 / 338.8 ms | 12 of 1,194,806 |     210 MiB |    90.7% |
| bunavel           |     2 |    1,985.0 |   116.6 / 229.4 / 273.0 ms |  3 of 1,193,622 |     202 MiB |    87.1% |
| bunavel AOT       |     1 |    1,964.9 |    84.8 / 142.8 / 174.5 ms | 11 of 1,199,402 |      55 MiB |    80.9% |
| bunavel AOT       |     2 |    1,978.7 |    86.5 / 132.4 / 151.9 ms |  7 of 1,198,744 |      56 MiB |    82.6% |
| bunavel + Drizzle |     1 |    1,960.4 |   258.4 / 406.0 / 457.5 ms |  9 of 1,190,109 |     286 MiB |    96.5% |
| bunavel + Drizzle |     2 |    1,965.8 |   275.0 / 442.1 / 497.0 ms |  6 of 1,192,329 |     253 MiB |    94.6% |

### Steady (50 req/s for 5 minutes)

| App               | Round | Median / p95 / p99, best window | Median / p95 / p99, whole run | Failed requests |
| ----------------- | ----: | ------------------------------: | ----------------------------: | --------------: |
| Laravel Rust      |     1 |          51.0 / 97.6 / 160.2 ms |        51.0 / 83.6 / 138.5 ms |     1 of 14,998 |
| Laravel Rust      |     2 |          53.9 / 99.0 / 159.8 ms |        52.4 / 86.6 / 148.8 ms |     0 of 14,998 |
| bunavel           |     1 |         50.8 / 111.6 / 142.6 ms |       51.1 / 113.4 / 144.5 ms |     0 of 14,998 |
| bunavel           |     2 |         52.8 / 108.8 / 144.8 ms |       52.9 / 110.6 / 153.9 ms |     0 of 14,998 |
| bunavel AOT       |     1 |         77.6 / 145.1 / 198.8 ms |       78.3 / 111.5 / 160.5 ms |     0 of 14,998 |
| bunavel AOT       |     2 |         81.6 / 147.7 / 212.1 ms |       80.1 / 112.9 / 149.1 ms |     0 of 15,000 |
| bunavel + Drizzle |     1 |         56.7 / 115.2 / 154.7 ms |       59.0 / 114.7 / 190.4 ms |    95 of 14,998 |
| bunavel + Drizzle |     2 |         59.0 / 108.6 / 144.0 ms |       59.6 / 109.2 / 167.3 ms |     0 of 14,998 |

The best window is the 10-second window with the most requests and no failure, about 500 requests,
so its p95 and p99 are noisier than the whole-run figures. Both exclude failed requests.

## Caveats

- **Two rounds.** Peak throughput varied by about 1% between rounds; latency varied more.
- **Laravel Rust is below the blog's figure.** Laravel's blog post reports 1,774 req/s for Laravel
  Rust; it peaked at 1,444 and 1,460 req/s here, and we haven't explained the difference. The
  percentages above use this fork's runs. Against the blog's 1,774, bunavel's 1,979 would be +12%.
- **The 2,000 req/s ceiling.** The `ramp` profile stops at 2,000 req/s, so it can't rank the bunavel
  builds against each other on throughput, and the gap to Laravel Rust could be larger than shown.
- **AOT at light load.** bunavel AOT's median at 50 req/s is roughly 20 to 29 ms higher than the
  other apps' in both rounds, although it has the lowest latency at peak of the bunavel builds. It
  looks like placement, not AOT: an earlier AOT steady run on the plain bunavel app and its database
  had a 50.7 ms median, and locally the AOT executable, the plain build and the plain build on the
  canary runtime match within about 0.5 ms at light load. The dedicated AOT app's database may sit
  farther away; each feed request makes 3 sequential queries.
- **Drizzle failures.** bunavel + Drizzle's first steady run had 95 failed requests (0.6%); the
  second had none.
- **The hand-written build skips an ORM.** The default bunavel build uses hand-written SQL, while
  Laravel Rust uses its ORM. The Drizzle row is the closer comparison.
- **CPU at 50 req/s** isn't reported: Cloud's CPU metric lags, so the steady runs' readings include
  the end of the preceding ramp.
