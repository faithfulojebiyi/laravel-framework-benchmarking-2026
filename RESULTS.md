# bunavel results on Laravel Cloud

These results come from running bunavel against Laravel Rust on Laravel Cloud on 16 December 2026,
following this repository's [reproduction steps](README.md#reproduce-the-http-benchmarks). They are
this fork's results, not Laravel's. Laravel's published numbers are in the
[blog post](https://laravel.com/blog/laravel-rust-benchmark).

## Update: the last round and memory

After the runs below, we fixed the gaps the port found in bunavel, removed the app's workarounds
(`6e4bd5f`, bunavel `8fe59c6`) and ran a last round of Laravel Rust, bunavel, bunavel AOT and
bunavel + Drizzle. We then measured memory inside each app's container, twice per app, to find out
what Cloud's memory metric counts. The sections after this one are the first runs, unchanged.

### Summary of the last round

Peak memory here is the app process's own peak memory, measured inside the container, the mean of
two separate runs per app. It replaces Cloud's container metric, which the first runs used (see
[Memory](#memory)).

| App                        |   Peak req/s |    Peak memory | Median / p99 at peak | Median / p99 at 50 req/s |
| -------------------------- | -----------: | -------------: | -------------------: | -----------------------: |
| Laravel Rust               |        1,460 |        183 MiB |          59 / 116 ms |              58 / 158 ms |
| bunavel                    | 1,976 (+35%) |  97 MiB (−47%) |         157 / 330 ms |              57 / 202 ms |
| bunavel AOT (experimental) | 1,969 (+35%) |  61 MiB (−67%) |         128 / 285 ms |              86 / 208 ms |
| bunavel + Drizzle ORM      | 1,981 (+36%) | 131 MiB (−28%) |         252 / 463 ms |              59 / 200 ms |

- bunavel AOT's throughput and latency are the mean of two runs; the others are one run each.
  Every bunavel build peaked in the last 40 seconds of the ramp, within 2% of the 2,000 req/s
  ceiling. Laravel Rust peaked about 14.5 minutes into the ramp, at 98% CPU.
- bunavel + Drizzle ran on 17 December. Its first attempt on 16 December was discarded: a client
  error ended our wait for its ramp early, so its steady run overlapped the ramp. bunavel + Drizzle
  AOT wasn't re-run.

### Peak req/s across all runs

Every bunavel build hit the ramp's 2,000 req/s ceiling, so single runs of the bunavel builds differ
only by noise: bunavel + Drizzle was the lowest bunavel build in the first runs and the highest in
the last round. The bunavel blog post and site quote the mean of every run of each app, across
both rounds and including the first runs below:

| App                        | Runs | Mean peak req/s | vs Laravel Rust |
| -------------------------- | ---: | --------------: | --------------: |
| Laravel Rust               |    3 |           1,455 |               — |
| bunavel                    |    3 |           1,978 |            +36% |
| bunavel AOT (experimental) |    4 |           1,970 |            +35% |
| bunavel + Drizzle ORM      |    4 |           1,965 |            +35% |

The ORM's cost shows at peak instead: in the last round, bunavel + Drizzle ran at 95% CPU with a
252 ms median, against 93% and 157 ms for bunavel and 89–90% and 125–131 ms for bunavel AOT.

### Throughput held after the fixes

Every app peaked within 1.1% of its first-run mean:

| App                   | First runs (mean of 2) | Last round |
| --------------------- | ---------------------: | ---------: |
| Laravel Rust          |                  1,452 |      1,460 |
| bunavel               |                  1,979 |      1,976 |
| bunavel AOT           |                  1,972 |      1,969 |
| bunavel + Drizzle ORM |      1,960 (mean of 3) |      1,981 |

### Memory

In the last round, Cloud's container metric gave bunavel AOT 122 and 143 MiB, against 55 and 56 MiB
in the first runs, and Laravel Rust 396 MiB, against 179 MB in Laravel's blog post. To find out why,
we ran a sampler inside each app's container during a ramp, twice per app. Every 10 seconds it
recorded the container's memory, the nginx process Laravel Cloud runs inside every app container in
front of the app, and the app process's peak resident memory (`VmHWM`, the kernel's high-water
mark):

| App               | Run | App process | Cloud's nginx | Container total | Cloud metric | Peak req/s |
| ----------------- | --: | ----------: | ------------: | --------------: | -----------: | ---------: |
| Laravel Rust      |   1 |   184.5 MiB |     215.1 MiB |       404.8 MiB |      402 MiB |    1,369.6 |
| Laravel Rust      |   2 |   182.2 MiB |     212.9 MiB |       397.8 MiB |      396 MiB |    1,376.2 |
| bunavel           |   1 |    89.9 MiB |     131.0 MiB |       172.9 MiB |      158 MiB |    1,961.0 |
| bunavel           |   2 |   104.5 MiB |     187.9 MiB |       231.9 MiB |      165 MiB |    1,977.5 |
| bunavel AOT       |   1 |    60.7 MiB |     103.8 MiB |       139.6 MiB |      130 MiB |    1,996.8 |
| bunavel AOT       |   2 |    61.6 MiB |      87.6 MiB |       133.5 MiB |      113 MiB |    2,009.4 |
| bunavel + Drizzle |   1 |   123.3 MiB |     199.8 MiB |       272.7 MiB |      216 MiB |    1,977.7 |
| bunavel + Drizzle |   2 |   138.9 MiB |     219.8 MiB |       308.6 MiB |      309 MiB |    1,987.4 |

Each column is its own peak over the run. The parts also don't add up to the container total
because the container doesn't appear to be charged for the app's file-backed pages, such as its
executable, which the app's resident memory includes.

- **Cloud's metric counts nginx.** nginx's peak was larger than the app's in every run, and it grew
  with load: Laravel Rust's, at full CPU, reached 213–215 MiB. Cloud's metric samples every 2
  minutes, so it can also miss the peak, as in bunavel's second run (165 against 232 MiB) and
  bunavel + Drizzle's first (216 against 273 MiB).
- **The app process varies less than nginx.** Laravel Rust's and bunavel AOT's peaks stayed within
  2.3 MiB between runs, and bunavel's and bunavel + Drizzle's within 16 MiB, while nginx varied by
  up to 57 MiB.
- **Laravel Rust's process, at about 183 MiB, is close to the 179 MB in Laravel's post.** That
  likely explains the memory gap in the caveats below: the post probably measured the app process.
- **bunavel AOT didn't regress.** Locally, 14 Bun canary builds from 15 and 16 December all peaked
  at 58–65 MiB under the same load, with and without `Bunavel.cluster`. The first runs' 55 MiB is
  below the process's own peak, which fits the container not being charged for file-backed pages:
  AOT's anonymous memory peaked at about 35 MiB, plus about 20 MiB for an idle nginx. We can't
  confirm that from the first runs' data, which is another reason not to rely on the metric.
- The sampler ran on the same vCPU as the app. Laravel Rust, at its CPU limit, peaked about 6% lower
  in these runs, so throughput comes from the last round and memory from these runs.
- Memory here leaves out Cloud's nginx, which still uses memory in the same container.

### Last round setup

- The same Cloud setup as below, with this fork at `6e4bd5f`. Before the run, each bunavel app's
  feed on Cloud was checked against Laravel Rust's. bunavel + Drizzle's 17 December runs deployed
  `3890285`, which changes only this file.
- `laravel-rust/` is unchanged from upstream, which locks the `laravel-rust` crate at 0.1.0. Laravel
  released 0.4.0 on 16 December; we haven't benchmarked it.
- bunavel AOT canaries: `dbe2e5710` in the last round, `9604beadf` and `8b504fbb8` in the two memory
  runs.

### Every run in the last round

| App               | Run | Peak req/s | Median / p95 / p99 at peak | Failed requests | Container memory | Peak CPU |
| ----------------- | --: | ---------: | -------------------------: | --------------: | ---------------: | -------: |
| Laravel Rust      |   1 |    1,459.6 |     59.4 / 94.7 / 116.2 ms |  0 of 1,069,226 |          396 MiB |    97.7% |
| bunavel           |   1 |    1,976.2 |   157.3 / 279.2 / 330.1 ms |  1 of 1,194,469 |          157 MiB |    93.1% |
| bunavel AOT       |   1 |    1,965.4 |   131.2 / 249.5 / 292.9 ms | 12 of 1,195,668 |          143 MiB |    89.3% |
| bunavel AOT       |   2 |    1,972.8 |   124.6 / 233.9 / 276.7 ms |  2 of 1,195,595 |          122 MiB |    90.2% |
| bunavel + Drizzle |   1 |    1,980.8 |   251.5 / 409.1 / 463.0 ms |  0 of 1,193,588 |          188 MiB |    95.0% |

| App               | Run | Median / p95 / p99 at 50 req/s, best window | Median / p95 / p99, whole run | Failed requests |
| ----------------- | --: | ------------------------------------------: | ----------------------------: | --------------: |
| Laravel Rust      |   1 |                     58.3 / 101.7 / 157.9 ms |        58.7 / 93.8 / 157.0 ms |     0 of 14,998 |
| bunavel           |   1 |                     57.1 / 140.2 / 201.9 ms |       56.3 / 113.3 / 158.5 ms |     0 of 14,999 |
| bunavel AOT       |   1 |                     85.8 / 162.6 / 210.3 ms |       86.0 / 122.5 / 166.9 ms |     0 of 14,998 |
| bunavel AOT       |   2 |                     86.3 / 149.9 / 205.5 ms |       85.2 / 120.1 / 160.6 ms |     0 of 14,996 |
| bunavel + Drizzle |   1 |                     59.4 / 138.2 / 199.5 ms |       57.7 / 107.2 / 155.1 ms |     0 of 14,997 |

## Summary

Mean of the runs: two for Laravel Rust, bunavel and bunavel AOT, three for the two Drizzle builds.
Each run put an app through the `ramp` and `steady` profiles, one app after another.

| App                        |   Peak req/s |    Peak memory | Median / p99 at peak | Median / p99 at 50 req/s |
| -------------------------- | -----------: | -------------: | -------------------: | -----------------------: |
| Laravel Rust               |        1,452 |        401 MiB |          53 / 108 ms |              52 / 160 ms |
| bunavel                    | 1,979 (+36%) | 206 MiB (−49%) |         135 / 306 ms |              52 / 144 ms |
| bunavel AOT (experimental) | 1,972 (+36%) |  56 MiB (−86%) |          86 / 163 ms |              80 / 205 ms |
| bunavel + Drizzle ORM      | 1,960 (+35%) | 279 MiB (−30%) |         282 / 501 ms |              60 / 154 ms |
| bunavel + Drizzle AOT      | 1,976 (+36%) | 198 MiB (−51%) |         183 / 366 ms |              85 / 211 ms |

- **Peak req/s** is the best 10-second window of the ramp without a failed request, as in the blog
  post. Every bunavel build peaked in the last 40 seconds of the ramp, within 2.5% of the profile's
  2,000 req/s ceiling, so the profile capped these figures and the builds' limits are at or above
  them. bunavel AOT had the most CPU left (81–83% peak); the Drizzle builds the least (93–98%).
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
  - **bunavel + Drizzle AOT:** the Drizzle build compiled ahead of time, Bun
    `1.5.0-canary.1+4635ab248`.
- **Order:** rounds 1 and 2 ran Laravel Rust, bunavel, bunavel AOT and bunavel + Drizzle in rotating
  order. The third bunavel + Drizzle run and the three bunavel + Drizzle AOT runs followed.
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
| bunavel + Drizzle |     3 |    1,953.5 |   312.6 / 482.3 / 549.1 ms | 11 of 1,190,982 |     299 MiB |    97.9% |
| Drizzle AOT       |     1 |    1,987.2 |   169.7 / 311.3 / 355.1 ms |  9 of 1,192,990 |     232 MiB |    96.5% |
| Drizzle AOT       |     2 |    1,959.0 |   184.6 / 309.5 / 348.5 ms | 13 of 1,195,255 |     184 MiB |    93.4% |
| Drizzle AOT       |     3 |    1,980.6 |   195.3 / 344.9 / 393.6 ms |  2 of 1,192,477 |     179 MiB |    96.1% |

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
| bunavel + Drizzle |     3 |         63.2 / 116.9 / 162.9 ms |       65.2 / 116.5 / 164.1 ms |     1 of 14,997 |
| Drizzle AOT       |     1 |         83.0 / 152.0 / 206.9 ms |       81.4 / 114.6 / 183.4 ms |     0 of 14,997 |
| Drizzle AOT       |     2 |         85.8 / 160.0 / 215.2 ms |       81.5 / 121.0 / 195.1 ms |     3 of 14,998 |
| Drizzle AOT       |     3 |         86.1 / 153.7 / 210.1 ms |       83.4 / 112.1 / 169.1 ms |     0 of 14,997 |

The best window is the 10-second window with the most requests and no failure, about 500 requests,
so its p95 and p99 are noisier than the whole-run figures. Both exclude failed requests.

## Caveats

- **Two or three runs.** Peak throughput varied by about 1.5% between runs of the same app; latency
  varied more.
- **Laravel Rust is below the blog's figure.** Laravel's blog post reports 1,774 req/s for Laravel
  Rust; it peaked at 1,444 and 1,460 req/s here, and we haven't explained the difference. The
  percentages above use this fork's runs. Against the blog's 1,774, bunavel's 1,979 would be +12%.
- **The 2,000 req/s ceiling.** The `ramp` profile stops at 2,000 req/s, so it can't rank the bunavel
  builds against each other on throughput, and the gap to Laravel Rust could be larger than shown.
- **AOT at light load.** Both AOT builds' medians at 50 req/s are about 20 to 30 ms higher than the
  JIT builds', in every run, although at peak each has lower latency than its JIT counterpart.
  The cause is unknown. It appears on both dedicated AOT apps and with three canary builds, but an
  earlier AOT run on the plain bunavel app had a 50.7 ms median, and locally the AOT executable and
  the plain build match within about 0.5 ms at light load.
- **AOT and the canary.** An earlier AOT build, Bun `1.5.0-canary.1+b0951e1b4`, peaked at 114 and
  134 MiB in two runs, with higher latency at peak than the `cb9ded06a` build above. AOT results
  depend on the canary build.
- **Drizzle failures.** bunavel + Drizzle's first steady run had 95 failed requests (0.6%); its
  other two had 0 and 1. No other steady run had more than 3.
- **The hand-written build skips an ORM.** The default bunavel build uses hand-written SQL, while
  Laravel Rust uses its ORM. The Drizzle row is the closer comparison.
- **CPU at 50 req/s** isn't reported: Cloud's CPU metric lags, so the steady runs' readings include
  the end of the preceding ramp.
