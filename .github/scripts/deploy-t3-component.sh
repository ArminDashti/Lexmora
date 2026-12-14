#!/usr/bin/env bash
# Deploy lexmora-api or lexmora-webui to Irancell-T3 from GitHub Actions.
# Uses the SERVER compose files in /cloud-admin/docker/lexmora as-is (they carry
# fixed IPs, restart policy and the ADMIN_EMAIL pin that the repo files lack —
# never overwrite them). Builds on the runner, ships the image tar, tags the
# running image for rollback, backs up the SQLite DB, recreates only that one
# service, then health-checks it. Never touches other stacks on the host.
set -euo pipefail

COMPONENT="${1:?Usage: deploy-t3-component.sh api|webui}"
: "${T3_HOST:?T3_HOST secret is required}"
: "${T3_SSH_USER:?T3_SSH_USER secret is required}"
: "${T3_SSH_PORT:=22}"

SHA_SHORT="${GITHUB_SHA:-localsource}"
SHA_SHORT="${SHA_SHORT:0:7}"
WORKSPACE="${GITHUB_WORKSPACE:-$PWD}"
DEPLOY_DIR=/cloud-admin/docker/lexmora
BACKUP_DIR=/cloud-admin/backups

DEPLOY_KEY="${HOME}/.ssh/deploy_key"
SSH_BASE=(ssh -i "$DEPLOY_KEY" -p "$T3_SSH_PORT" -o BatchMode=yes -o ConnectTimeout=30 -o StrictHostKeyChecking=yes)
SCP_BASE=(scp -i "$DEPLOY_KEY" -P "$T3_SSH_PORT" -o BatchMode=yes -o ConnectTimeout=30 -o StrictHostKeyChecking=yes)
REMOTE="${T3_SSH_USER}@${T3_HOST}"

case "$COMPONENT" in
  api)
    SUBDIR=lexmora-api
    IMAGE=lexmora-api
    DOCKERFILE=dockerfile
    SERVICE=lexmora-api
    COMPOSE_FILES="docker-compose.yml docker-compose.openrouter-proxy.yml"
    HEALTH_URL="http://127.0.0.1:8080/api/v1/health"
    ;;
  webui)
    SUBDIR=lexmora-webui
    IMAGE=lexmora-webui
    DOCKERFILE=Dockerfile
    SERVICE=lexmora-webui
    COMPOSE_FILES="docker-compose.webui.yml"
    HEALTH_URL="http://127.0.0.1/"
    ;;
  *)
    echo "Unknown component: $COMPONENT" >&2
    exit 1
    ;;
esac

ROOT="${WORKSPACE}/${SUBDIR}"
cd "$ROOT"

echo ">> Building ${IMAGE}:${SHA_SHORT}"
docker build -f "$DOCKERFILE" -t "${IMAGE}:${SHA_SHORT}" -t "${IMAGE}:latest" .

TAR_NAME="${IMAGE}_${SHA_SHORT}.tar"
TAR_PATH="${RUNNER_TEMP:-/tmp}/${TAR_NAME}"
echo ">> Saving image to ${TAR_PATH}"
docker save -o "$TAR_PATH" "${IMAGE}:${SHA_SHORT}" "${IMAGE}:latest"

echo ">> Uploading image to ${T3_HOST}:${T3_SSH_PORT}"
"${SCP_BASE[@]}" "$TAR_PATH" "${REMOTE}:/tmp/${TAR_NAME}"
rm -f "$TAR_PATH"

COMPOSE_ARGS=""
for f in $COMPOSE_FILES; do
  COMPOSE_ARGS+=" -f $f"
done

# Server-side steps run as one stdin script (reliable on SSH :22 and :443 alike).
echo ">> Deploying ${SERVICE} on server"
"${SSH_BASE[@]}" "$REMOTE" \
  "IMAGE='${IMAGE}' SHA='${SHA_SHORT}' TAR='/tmp/${TAR_NAME}' SERVICE='${SERVICE}' COMPOSE_ARGS='${COMPOSE_ARGS}' HEALTH_URL='${HEALTH_URL}' BACKUP_DIR='${BACKUP_DIR}' DEPLOY_DIR='${DEPLOY_DIR}' bash -s" <<'REMOTE_EOF'
set -euo pipefail
cd "$DEPLOY_DIR"

# Fail rather than guess if the expected server compose files are gone.
for f in $COMPOSE_ARGS; do
  [ "$f" = "-f" ] && continue
  [ -f "$f" ] || { echo "ERR missing server compose file: $f" >&2; exit 1; }
done

docker network inspect t3-net >/dev/null 2>&1 \
  || { echo "ERR external network t3-net missing" >&2; exit 1; }

# Rollback tag for the currently running image (no-op on first deploy).
docker tag "${IMAGE}:latest" "${IMAGE}:pre-${SHA}" 2>/dev/null || true

# Back up the SQLite DB (with WAL sidecars) before the API is recreated.
if [ "$SERVICE" = "lexmora-api" ] && docker inspect lexmora-api >/dev/null 2>&1; then
  TS="$(date +%Y%m%d-%H%M%S)"
  BDIR="${BACKUP_DIR}/lexmora-predeploy-${TS}-${SHA}"
  mkdir -p "$BDIR"
  docker cp lexmora-api:/data/lexmora.db "$BDIR/lexmora.db" \
    || echo "WARN lexmora.db not copied (first deploy?)"
  docker cp lexmora-api:/data/lexmora.db-wal "$BDIR/lexmora.db-wal" 2>/dev/null || true
  docker cp lexmora-api:/data/lexmora.db-shm "$BDIR/lexmora.db-shm" 2>/dev/null || true
  cp docker-compose.yml docker-compose.openrouter-proxy.yml docker-compose.webui.yml "$BDIR/" 2>/dev/null || true
  echo ">> DB backup: $BDIR"
fi

echo ">> Loading image"
docker load -i "$TAR"
rm -f "$TAR"

echo ">> Recreating ${SERVICE} (${IMAGE}:${SHA})"
# shellcheck disable=SC2086
IMAGE_TAG="${IMAGE}:${SHA}" DOCKER_NETWORK=t3-net \
  docker compose $COMPOSE_ARGS up -d --no-build --force-recreate "$SERVICE"

echo ">> Waiting for health: $HEALTH_URL"
for _ in $(seq 1 30); do
  if docker exec "$SERVICE" wget -qO- "$HEALTH_URL" >/dev/null 2>&1; then
    echo "OK ${SERVICE} healthy"
    exit 0
  fi
  sleep 2
done

echo "ERR ${SERVICE} did not become healthy; last logs:" >&2
docker logs --tail 50 "$SERVICE" >&2 || true
exit 1
REMOTE_EOF

echo "OK ${COMPONENT} deployed (${IMAGE}:${SHA_SHORT})"
