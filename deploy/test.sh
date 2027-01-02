#!/usr/bin/env bash
# Run on a fresh GitHub runner with no access to the Vultr host or Doppler.
set -euo pipefail
[[ ${GITHUB_ACTIONS:-} == true && ${RUNNER_ENVIRONMENT:-} == github-hosted ]] || exit 1
cd "$(dirname "$0")/.."
RELEASE=$(git rev-parse HEAD)
export RELEASE
docker build --label "org.opencontainers.image.source=https://github.com/TechSolvd/SurveyOS" \
    --label "org.opencontainers.image.revision=$RELEASE" \
    -t "ghcr.io/techsolvd/surveyos:$RELEASE" .

export ACME_EMAIL=test@example.invalid KINDE_ISSUER=https://example.invalid
export KINDE_CLIENT_ID=test KINDE_CLIENT_SECRET=test CLAMAV_ENABLED=false
export KINDE_CALLBACK_URL=https://surveyos.techsolvd.com/api/v1/callback
PGPASSWORD=$(openssl rand -hex 24)
CONFIG_KEY=$(openssl rand -hex 16)
export PGPASSWORD CONFIG_KEY

sudo install -d -o "$(id -u)" -g "$(id -g)" /var/lib/surveyos /var/lib/surveyos/routes
edge=(docker compose -p surveyos -f api/compose.yaml -f deploy/edge.yaml)
"${edge[@]}" up -d --wait db
traefik=$("${edge[@]}" config --format json | jq -er '.services.traefik.image')
docker network inspect surveyos_edge >/dev/null 2>&1 || docker network create surveyos_edge

# Exercise HTTPS locally without contacting Let's Encrypt or the public host.
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=surveyos.techsolvd.com \
  -addext subjectAltName=DNS:surveyos.techsolvd.com \
  -keyout "$RUNNER_TEMP/key.pem" -out "$RUNNER_TEMP/cert.pem"
export CURL_CA_BUNDLE="$RUNNER_TEMP/cert.pem"
sed -i 's/tls: { certResolver: le }/tls: {}/' deploy/route.yaml
cat > /var/lib/surveyos/routes/tls.yaml <<'YAML'
tls:
  certificates:
    - certFile: /cert.pem
      keyFile: /key.pem
YAML
docker run -d --network surveyos_edge -p 127.0.0.1:443:443 \
  -v /var/lib/surveyos/routes:/routes:ro -v "$RUNNER_TEMP/key.pem:/key.pem:ro" \
  -v "$RUNNER_TEMP/cert.pem:/cert.pem:ro" "$traefik" \
  --entrypoints.https.address=:443 --providers.file.directory=/routes --providers.file.watch=true
bash deploy/rollout.sh migrate
BOOTSTRAP_SUBJECT=demo BOOTSTRAP_NAME=Demo BOOTSTRAP_INITIALS=DE BOOTSTRAP_EMAIL=test@example.invalid \
  bash deploy/rollout.sh bootstrap
bash deploy/rollout.sh stage blue
bash deploy/rollout.sh switch blue
host=surveyos.techsolvd.com
# Exercise named time zones through the actual runtime image.
"${edge[@]}" exec -T db psql -U surveyos -d surveyos -v ON_ERROR_STOP=1 <<'SQL'
INSERT INTO sessions(digest,employee_id,expires)
SELECT sha256('synthetic'::bytea),id,now()+interval '5 minutes' FROM employees WHERE subject='demo';
SQL
status=$(curl -fsS --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' \
  -b '__Host-session=synthetic' --json '{"name":"East","zone":"America/New_York"}' \
  "https://$host/api/v1/offices")
[[ $status == 204 ]]
for path in / /health; do
  headers=$(curl -fsS --resolve "$host:443:127.0.0.1" -D - -o /dev/null "https://$host$path")
  grep -iq '^strict-transport-security: max-age=31536000[[:space:]]*$' <<< "$headers"
  grep -iq '^x-content-type-options: nosniff[[:space:]]*$' <<< "$headers"
done
page=$(curl -fsS --resolve "$host:443:127.0.0.1" "https://$host/")
bundle=$(grep -oE '/assets/[^"]+\.js' <<< "$page" | head -1)
curl -fsSI --resolve "$host:443:127.0.0.1" "https://$host$bundle" | grep -i 'content-type: .*javascript'
if bash deploy/rollout.sh stage blue; then
  echo "Active slot was overwritten" >&2
  exit 1
fi
bash deploy/rollout.sh stage green
# Simulate losing SSH after installing green but before accepting it.
(
  curl() {
    if grep -qx '# Active slot: green' /var/lib/surveyos/routes/active.yaml; then
      kill -HUP "$$"
      return 1
    fi
    command curl "$@"
  }
  export -f curl
  status=0
  bash deploy/rollout.sh switch green || status=$?
  [[ $status == 129 ]]
  grep -qx '# Active slot: blue' /var/lib/surveyos/routes/active.yaml
  curl -fsS --resolve "$host:443:127.0.0.1" -D - -o /dev/null "https://$host/health" | grep -i "^x-surveyos-slot: blue"
)
bash deploy/rollout.sh switch green
bash deploy/rollout.sh switch blue
