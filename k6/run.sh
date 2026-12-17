#!/bin/sh
set -eu

if [ "$#" -lt 2 ]; then
  printf 'Usage: %s <https-origin> <ramp|steady|ramp6k> [k6 run flags...]\n' "$0" >&2
  exit 2
fi

base_url=$1
profile=$2
shift 2
case "$base_url" in
  https://*) ;;
  *) printf 'Use the benchmark app’s HTTPS origin.\n' >&2; exit 2 ;;
esac
case "$profile" in
  ramp|steady|ramp6k) ;;
  *) printf 'Unknown benchmark profile: %s\n' "$profile" >&2; exit 2 ;;
esac

runtime=$(CDPATH= cd "$(dirname "$0")" && pwd)
k6="$runtime/bin/k6"
run=$(mktemp -d "/tmp/chirper-$profile.XXXXXX")

if ! ulimit -n 65536; then
  printf 'Could not set the open-file limit to 65536; using %s.\n' \
    "$(ulimit -n)" >&2
fi

cp "$runtime/benchmark.js" "$run/benchmark.js"
cd "$run"
printf '{}\n' > k6-config.json
"$k6" version > k6-version.txt
printf '%s\n' "${LARAVEL_CLOUD_COMMIT_SHA:-}" > generator-commit.txt
date -u +%Y-%m-%dT%H:%M:%S.%3NZ > start-utc.txt

status=0
env -i PATH="$PATH" HOME=/tmp TMPDIR=/tmp \
  K6_WEB_DASHBOARD=true K6_WEB_DASHBOARD_PORT=-1 K6_WEB_DASHBOARD_PERIOD=1s \
  K6_WEB_DASHBOARD_EXPORT="$run/report.html" \
  "$k6" run --config "$run/k6-config.json" --include-system-env-vars=false \
  --quiet --no-color --log-output none --summary-mode full \
  --summary-trend-stats 'avg,min,med,max,p(50),p(90),p(95),p(99),p(99.9)' \
  --out "json=$run/samples.json.gz" \
  "$@" --env "BASE_URL=$base_url" --env "PROFILE=$profile" \
  "$run/benchmark.js" > summary.txt || status=$?

date -u +%Y-%m-%dT%H:%M:%S.%3NZ > end-utc.txt
printf 'Results: %s\n' "$run"
exit "$status"
