#!/usr/bin/env bash
# Actualiza una task definition de ECS con una nueva imagen y actualiza el servicio.
#
# Variables requeridas:
#   ECS_CLUSTER, ECS_SERVICE, CONTAINER_NAME, REGISTRY, ECR_REPOSITORY, IMAGE_TAG
set -euo pipefail

required_vars=(ECS_CLUSTER ECS_SERVICE CONTAINER_NAME REGISTRY ECR_REPOSITORY IMAGE_TAG)
for var in "${required_vars[@]}"; do
  if [[ -z "${!var:-}" ]]; then
    echo "::error::Falta la variable de entorno ${var}." >&2
    exit 1
  fi
done

if [[ "$IMAGE_TAG" == "latest" ]]; then
  echo "::error::No se permite desplegar el tag 'latest'." >&2
  exit 1
fi

IMAGE="${REGISTRY}/${ECR_REPOSITORY}:${IMAGE_TAG}"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

SERVICE_JSON="$(
  aws ecs describe-services \
    --cluster "$ECS_CLUSTER" \
    --services "$ECS_SERVICE" \
    --output json
)"

SERVICE_TASK_DEF_ARN="$(jq -r '.services[0].taskDefinition // empty' <<<"$SERVICE_JSON")"
CURRENT_TARGET_GROUP_ARN="$(jq -r '.services[0].loadBalancers[0].targetGroupArn // empty' <<<"$SERVICE_JSON")"
CURRENT_CONTAINER_PORT="$(jq -r '.services[0].loadBalancers[0].containerPort // empty' <<<"$SERVICE_JSON")"

if [[ -z "$SERVICE_TASK_DEF_ARN" || "$SERVICE_TASK_DEF_ARN" == "None" ]]; then
  echo "::error::No se encontró el servicio ${ECS_SERVICE} en el clúster ${ECS_CLUSTER}." >&2
  exit 1
fi

if [[ -z "$CURRENT_TARGET_GROUP_ARN" || -z "$CURRENT_CONTAINER_PORT" ]]; then
  echo "::error::El servicio ${ECS_SERVICE} no tiene un load balancer/target group configurado." >&2
  exit 1
fi

# Usar la última revisión ACTIVE de la familia como plantilla. Si Terraform creó una
# revisión nueva (por ejemplo, cambio de puerto o filesystem read-only), el servicio
# puede seguir apuntando a la revisión anterior; el deploy debe partir de la nueva.
TASK_DEFINITION_FAMILY="${TASK_DEFINITION_FAMILY:-$ECS_SERVICE}"
CURRENT_TASK_DEF_ARN="$(
  aws ecs describe-task-definition \
    --task-definition "$TASK_DEFINITION_FAMILY" \
    --query 'taskDefinition.taskDefinitionArn' \
    --output text
)"

if [[ -z "$CURRENT_TASK_DEF_ARN" || "$CURRENT_TASK_DEF_ARN" == "None" ]]; then
  echo "::error::No se encontró una task definition activa para la familia ${TASK_DEFINITION_FAMILY}." >&2
  exit 1
fi

echo "Task definition actual del servicio ${ECS_SERVICE}: ${SERVICE_TASK_DEF_ARN}"
echo "Última revisión activa usada como plantilla: ${CURRENT_TASK_DEF_ARN}"

aws ecs describe-task-definition \
  --task-definition "$CURRENT_TASK_DEF_ARN" \
  --query 'taskDefinition' \
  --output json > "${TMP_DIR}/current.json"

jq \
  --arg container "$CONTAINER_NAME" \
  --arg image "$IMAGE" \
  'del(
      .taskDefinitionArn,
      .revision,
      .status,
      .requiresAttributes,
      .compatibilities,
      .registeredAt,
      .registeredBy,
      .deregisteredAt,
      .tags
    )
    | .containerDefinitions |= map(
        if .name == $container then .image = $image else . end
      )' "${TMP_DIR}/current.json" > "${TMP_DIR}/new.json"

if ! jq -e --arg container "$CONTAINER_NAME" --arg image "$IMAGE" \
  'any(.containerDefinitions[]; .name == $container and .image == $image)' \
  "${TMP_DIR}/new.json" >/dev/null; then
  echo "::error::No se encontró el contenedor ${CONTAINER_NAME} en la task definition de ${ECS_SERVICE}." >&2
  exit 1
fi

DESIRED_CONTAINER_PORT="$(
  jq -r --arg container "$CONTAINER_NAME" \
    '.containerDefinitions[] | select(.name == $container) | .portMappings[0].containerPort // empty' \
    "${TMP_DIR}/new.json"
)"
if [[ -z "$DESIRED_CONTAINER_PORT" ]]; then
  echo "::error::No se encontró el puerto del contenedor ${CONTAINER_NAME} en la task definition de ${ECS_SERVICE}." >&2
  exit 1
fi

# Si Terraform creó un target group nuevo para un cambio de puerto, su nombre sigue
# la convención ${ECS_SERVICE}-${puerto}. Actualizar el servicio con task definition
# y load balancer en la misma operación evita el error de container port mismatch.
TARGET_GROUP_ARN="$CURRENT_TARGET_GROUP_ARN"
CANDIDATE_TARGET_GROUP_NAME="${ECS_SERVICE}-${DESIRED_CONTAINER_PORT}"
CANDIDATE_TARGET_GROUP_ARN="$(
  aws elbv2 describe-target-groups \
    --names "$CANDIDATE_TARGET_GROUP_NAME" \
    --query 'TargetGroups[0].TargetGroupArn' \
    --output text 2>/dev/null || true
)"
if [[ -n "$CANDIDATE_TARGET_GROUP_ARN" && "$CANDIDATE_TARGET_GROUP_ARN" != "None" ]]; then
  TARGET_GROUP_ARN="$CANDIDATE_TARGET_GROUP_ARN"
fi

if [[ "$CURRENT_CONTAINER_PORT" != "$DESIRED_CONTAINER_PORT" && "$TARGET_GROUP_ARN" == "$CURRENT_TARGET_GROUP_ARN" ]]; then
  echo "::error::El servicio ${ECS_SERVICE} usa el puerto ${CURRENT_CONTAINER_PORT}, la task definition define ${DESIRED_CONTAINER_PORT} y no se encontró el target group ${CANDIDATE_TARGET_GROUP_NAME}." >&2
  exit 1
fi

NEW_TASK_DEF_ARN="$(
  aws ecs register-task-definition \
    --cli-input-json "file://${TMP_DIR}/new.json" \
    --query 'taskDefinition.taskDefinitionArn' \
    --output text
)"

if [[ -z "$NEW_TASK_DEF_ARN" || "$NEW_TASK_DEF_ARN" == "None" ]]; then
  echo "::error::No se pudo registrar la nueva revisión de la task definition de ${ECS_SERVICE}." >&2
  exit 1
fi

echo "Actualizando servicio ${ECS_SERVICE} con ${IMAGE} (${NEW_TASK_DEF_ARN}), target group ${TARGET_GROUP_ARN} y puerto ${DESIRED_CONTAINER_PORT}"

aws ecs update-service \
  --cluster "$ECS_CLUSTER" \
  --service "$ECS_SERVICE" \
  --task-definition "$NEW_TASK_DEF_ARN" \
  --load-balancers "targetGroupArn=${TARGET_GROUP_ARN},containerName=${CONTAINER_NAME},containerPort=${DESIRED_CONTAINER_PORT}" \
  --query 'service.serviceName' \
  --output text >/dev/null

POLL_INTERVAL_SECONDS="${POLL_INTERVAL_SECONDS:-15}"
TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-900}"
DEADLINE=$((SECONDS + TIMEOUT_SECONDS))

while (( SECONDS < DEADLINE )); do
  SERVICE_JSON="$(
    aws ecs describe-services \
      --cluster "$ECS_CLUSTER" \
      --services "$ECS_SERVICE" \
      --output json
  )"

  ROLLOUT_STATE="$(
    jq -r --arg arn "$NEW_TASK_DEF_ARN" \
      '[.services[0].deployments[]? | select(.taskDefinition == $arn) | .rolloutState // empty] | first // empty' \
      <<<"$SERVICE_JSON"
  )"
  CURRENT_TASK_DEF="$(jq -r '.services[0].taskDefinition // empty' <<<"$SERVICE_JSON")"
  RUNNING_COUNT="$(jq -r '.services[0].runningCount // 0' <<<"$SERVICE_JSON")"
  DESIRED_COUNT="$(jq -r '.services[0].desiredCount // 0' <<<"$SERVICE_JSON")"

  if [[ "$ROLLOUT_STATE" == "FAILED" ]]; then
    echo "::error::El deployment de ${ECS_SERVICE} falló; ECS circuit breaker hizo rollback." >&2
    jq -r '.services[0].events[:10][]? | .message' <<<"$SERVICE_JSON" >&2
    exit 1
  fi

  if [[ "$ROLLOUT_STATE" == "COMPLETED" && "$CURRENT_TASK_DEF" == "$NEW_TASK_DEF_ARN" && "$RUNNING_COUNT" == "$DESIRED_COUNT" ]]; then
    echo "Deployment de ${ECS_SERVICE} completado: ${NEW_TASK_DEF_ARN} (${RUNNING_COUNT}/${DESIRED_COUNT} tareas)."
    exit 0
  fi

  echo "${ECS_SERVICE}: rollout=${ROLLOUT_STATE:-sin estado}, tareas=${RUNNING_COUNT}/${DESIRED_COUNT}"
  sleep "$POLL_INTERVAL_SECONDS"
done

echo "::error::Timeout esperando estabilidad de ${ECS_SERVICE} después de ${TIMEOUT_SECONDS}s." >&2
exit 1
