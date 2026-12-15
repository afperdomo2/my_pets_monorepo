#!/usr/bin/env bash
# Smoke test post-deploy: verifica que la web y la API respondan 200 después del rollout.
#
# Variables:
#   ENVIRONMENT          staging | prod (default: staging)
#   ALB_NAME             nombre del ALB (default: my-pets-${ENVIRONMENT})
#   SMOKE_BASE_URL       URL base opcional; si está definida no consulta AWS (útil localmente)
#   SMOKE_RETRIES        cantidad de intentos (default: 12)
#   SMOKE_DELAY_SECONDS  segundos entre intentos (default: 10)
#
# En staging se usa el DNS del ALB (HTTP). En prod el ALB solo acepta tráfico de CloudFront, así
# que se busca la distribución cuyo origen es ese ALB y se prueba por HTTPS.
# El endpoint público de la API es /api/v1/setup/status: /health se valida en el target group y
# por el listener del ALB cae en la SPA web.
set -euo pipefail

ENVIRONMENT="${ENVIRONMENT:-staging}"
ALB_NAME="${ALB_NAME:-my-pets-${ENVIRONMENT}}"
RETRIES="${SMOKE_RETRIES:-12}"
DELAY="${SMOKE_DELAY_SECONDS:-10}"

resolve_base_url() {
  if [[ -n "${SMOKE_BASE_URL:-}" ]]; then
    echo "${SMOKE_BASE_URL%/}"
    return
  fi

  local alb_dns
  alb_dns="$(aws elbv2 describe-load-balancers \
    --names "$ALB_NAME" \
    --query 'LoadBalancers[0].DNSName' \
    --output text)"

  if [[ -z "$alb_dns" || "$alb_dns" == "None" ]]; then
    echo "::error::No se encontró el ALB ${ALB_NAME}." >&2
    exit 1
  fi

  case "$ENVIRONMENT" in
    staging)
      echo "http://${alb_dns}"
      ;;
    prod)
      local cf_domain
      cf_domain="$(
        aws cloudfront list-distributions --output json \
          | jq -r --arg alb "$alb_dns" '
              .DistributionList.Items[]?
              | select(any(.Origins.Items[]?; .DomainName == $alb))
              | .DomainName
            ' \
          | head -n 1
      )"
      if [[ -z "$cf_domain" || "$cf_domain" == "null" ]]; then
        echo "::error::No se encontró una distribución CloudFront con origen ${alb_dns}." >&2
        exit 1
      fi
      echo "https://${cf_domain}"
      ;;
    *)
      echo "::error::ENVIRONMENT inválido: ${ENVIRONMENT} (usar staging o prod)." >&2
      exit 1
      ;;
  esac
}

fetch_200() {
  local url="$1"
  local output="$2"
  local status
  status="$(curl --silent --show-error --max-time 10 --output "$output" --write-out '%{http_code}' "$url")" || status="000"
  if [[ "$status" != "200" ]]; then
    echo "  GET ${url} devolvió HTTP ${status}" >&2
    return 1
  fi
}

BASE_URL="$(resolve_base_url)"
echo "Smoke test contra ${BASE_URL} (environment: ${ENVIRONMENT})"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

attempt=1
while (( attempt <= RETRIES )); do
  if fetch_200 "${BASE_URL}/" "${TMP_DIR}/web.html" \
    && grep -q 'id="app"' "${TMP_DIR}/web.html" \
    && fetch_200 "${BASE_URL}/api/v1/setup/status" "${TMP_DIR}/status.json" \
    && jq -e 'has("needs_setup")' "${TMP_DIR}/status.json" >/dev/null; then
    echo "✅ Smoke test OK: web y API responden 200."
    exit 0
  fi

  echo "Intento ${attempt}/${RETRIES} falló." >&2
  attempt=$((attempt + 1))
  if (( attempt <= RETRIES )); then
    sleep "$DELAY"
  fi
done

echo "::error::Smoke test falló: la web o la API no respondieron correctamente tras el deploy." >&2
exit 1
