#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

state=/var/lib/surveyos
route=$state/routes/active.yaml
host=surveyos.techsolvd.com
action=${1:-}
export SLOT=${2:-blue}
RELEASE=$(git rev-parse HEAD)
export RELEASE
edge=(docker compose -p surveyos -f api/compose.yaml -f deploy/edge.yaml)
app=(docker compose -p "surveyos-$SLOT" -f deploy/slot.yaml)

fail() { echo "$*" >&2; exit 1; }
[[ $SLOT == blue || $SLOT == green ]] || fail "Choose blue or green."
[[ -d $state/routes ]] || fail "Create $state/routes first (see README)."
exec 9>"$state/rollout.lock"
flock -n 9 || fail "Another rollout is running."
active=none
if [[ -f $route ]]; then
  active=$(sed -n '1s/^# Active slot: //p' "$route")
  [[ $active == blue || $active == green ]] || fail "Cannot identify active slot."
fi

# Only a complete, renamed YAML file is visible to Traefik.
write_route() {
  printf '%s\n' "$1" > "$state/routes/active.new"
  mv "$state/routes/active.new" "$route"
}

check_slot() {
  local revision
  [[ $(docker inspect -f '{{.State.Health.Status}}' "surveyos-$SLOT") == healthy ]] ||
    fail "$SLOT is unavailable."
  revision=$(docker inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "surveyos-$SLOT")
  if [[ $action == stage && $revision != "$RELEASE" ]]; then
    fail "Unexpected image revision."
  fi
  "${edge[@]}" exec -T db psql -U surveyos -d surveyos -v ON_ERROR_STOP=1 \
    -c 'SELECT 1 FROM employees LIMIT 1' >/dev/null
}

check_https() {
  local path response
  for path in /health /; do
    response=$(curl -fs --max-time 5 --resolve "$host:443:127.0.0.1" \
      -i "https://$host$path") || return 1
    grep -iq "^x-surveyos-slot: $1[[:space:]]*$" <<< "$response" || return 1
    if [[ $path == /health ]]; then
      [[ ${response##*$'\n'} == OK ]] || return 1
    else
      [[ $response == *'id="root"'* ]] || return 1
    fi
  done
}

restore_route() {
  trap '' HUP INT TERM
  if [[ $active == none ]]; then
    if [[ -f $route ]]; then
      mv "$route" "$state/routes/active.failed"
    fi
    return
  fi
  write_route "$previous"
  sleep 3
  check_https "$active" || fail "Restored route could not be verified. Check Traefik immediately."
  echo "Restored $active." >&2
}

case "$action" in
  infra)
    if [[ ${CLAMAV_ENABLED:-true} == true ]]; then
      edge+=(--profile scan)
    fi
    "${edge[@]}" up -d --wait --wait-timeout 300
    ;;
  pull)
    "${app[@]}" pull
    ;;
  migrate)
    "${app[@]}" run --pull never --rm --no-deps --entrypoint goose app \
      -dir migrations postgres 'postgres://surveyos@db:5432/surveyos?sslmode=disable' up
    ;;
  bootstrap)
    "${app[@]}" run --pull never --rm --no-deps -e BOOTSTRAP_SUBJECT -e BOOTSTRAP_NAME \
      -e BOOTSTRAP_INITIALS -e BOOTSTRAP_EMAIL app bootstrap
    ;;
  stage)
    [[ -n ${2:-} && $SLOT != "$active" ]] || fail "Specify the inactive slot. Active: $active"
    [[ ${KINDE_CALLBACK_URL:-} == "https://$host/api/v1/callback" ]] || fail "Check KINDE_CALLBACK_URL."
    [[ ${#CONFIG_KEY} == 32 ]] || fail "CONFIG_KEY must be 32 bytes."
    "${app[@]}" up --pull never -d --wait --wait-timeout 90
    check_slot
    echo "$SLOT is ready with $RELEASE. Traffic is unchanged."
    ;;
  switch)
    [[ -n ${2:-} && $SLOT != "$active" ]] || fail "Specify the inactive slot. Active: $active"
    check_slot
    candidate=$(sed "s/SLOT/$SLOT/g" deploy/route.yaml)
    previous=
    if [[ $active != none ]]; then
      previous=$(cat "$route")
    fi
    trap restore_route EXIT
    trap 'exit 129' HUP
    trap 'exit 130' INT
    trap 'exit 143' TERM
    write_route "$candidate"
    for _ in {1..30}; do
      if check_https "$SLOT"; then
        trap - EXIT HUP INT TERM
        echo "Active: $SLOT"
        exit 0
      fi
      sleep 2
    done
    fail "Switch failed. Check DNS, TLS and Traefik logs."
    ;;
  status)
    echo "Active: $active"
    docker ps -a --filter name=surveyos- --format '{{.Names}} {{.Image}} {{.Status}}'
    ;;
  *) fail "Usage: rollout.sh infra|pull|migrate|bootstrap|stage SLOT|switch SLOT|status" ;;
esac
