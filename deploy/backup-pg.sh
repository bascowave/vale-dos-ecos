#!/usr/bin/env bash
# Backup diário compactado do PostgreSQL (pg_dump -Fc) com retenção 7 diários + 4 semanais.
#
# Uso (via Docker Compose na VPS):
#   ./deploy/backup-pg.sh
#
# Uso (via DATABASE_URL direta, fora do Docker):
#   DATABASE_URL="postgres://vale:senha@127.0.0.1:5432/vale?sslmode=disable" ./deploy/backup-pg.sh
#
# Cron diário recomendado (03:15 UTC):
#   15 3 * * * cd /opt/vale-dos-ecos && ./deploy/backup-pg.sh >> /var/log/vale-backup.log 2>&1

set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-/var/backups/vale-dos-ecos}"
COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.vps.yml}"
ENV_FILE="${ENV_FILE:-deploy/.env}"
PG_USER="${POSTGRES_USER:-vale}"
PG_DB="${POSTGRES_DB:-vale}"
RETENCAO_DIARIA="${RETENCAO_DIARIA:-7}"
RETENCAO_SEMANAL="${RETENCAO_SEMANAL:-4}"

DAILY_DIR="${BACKUP_DIR}/daily"
WEEKLY_DIR="${BACKUP_DIR}/weekly"
mkdir -p "${DAILY_DIR}" "${WEEKLY_DIR}"

STAMP="$(date -u +%Y-%m-%d_%H%M%SZ)"
DOW="$(date -u +%u)" # 7 = domingo
TMP_FILE="${DAILY_DIR}/vale-${STAMP}.dump.tmp"
FINAL_FILE="${DAILY_DIR}/vale-${STAMP}.dump"

cleanup() {
	rm -f "${TMP_FILE}"
}
trap cleanup EXIT

echo "[$(date -u +%FT%TZ)] Iniciando backup PostgreSQL (${PG_DB})..."

if [[ -n "${DATABASE_URL:-}" ]]; then
	pg_dump -Fc --no-owner --no-privileges --dbname="${DATABASE_URL}" > "${TMP_FILE}"
	pg_restore --list "${TMP_FILE}" > /dev/null
else
	COMPOSE_ARGS=(-f "${COMPOSE_FILE}")
	if [[ -f "${ENV_FILE}" ]]; then
		COMPOSE_ARGS+=(--env-file "${ENV_FILE}")
	fi
	docker compose "${COMPOSE_ARGS[@]}" exec -T postgres \
		sh -c 'pg_dump -Fc --no-owner --no-privileges -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > "${TMP_FILE}"
	docker compose "${COMPOSE_ARGS[@]}" exec -T postgres \
		pg_restore --list < "${TMP_FILE}" > /dev/null
fi

chmod 600 "${TMP_FILE}"
mv -f "${TMP_FILE}" "${FINAL_FILE}"
SIZE="$(du -h "${FINAL_FILE}" | cut -f1)"
echo "[$(date -u +%FT%TZ)] Backup diário verificado: ${FINAL_FILE} (${SIZE})"

if [[ "${DOW}" == "7" ]]; then
	WEEKLY_FILE="${WEEKLY_DIR}/vale-week-${STAMP}.dump"
	cp -p "${FINAL_FILE}" "${WEEKLY_FILE}"
	echo "[$(date -u +%FT%TZ)] Cópia semanal salva: ${WEEKLY_FILE}"
fi

# Retenção segura para disco de 100 GB: mantém apenas os N arquivos mais recentes.
podar() {
	local dir="$1"
	local manter="$2"
	local i=0
	while IFS= read -r arq; do
		[[ -z "${arq}" ]] && continue
		i=$((i + 1))
		if (( i > manter )); then
			rm -f "${arq}"
			echo "[$(date -u +%FT%TZ)] Removido backup antigo: ${arq}"
		fi
	done < <(ls -1t "${dir}"/*.dump 2>/dev/null || true)
}

podar "${DAILY_DIR}" "${RETENCAO_DIARIA}"
podar "${WEEKLY_DIR}" "${RETENCAO_SEMANAL}"

echo "[$(date -u +%FT%TZ)] Backup concluído."
