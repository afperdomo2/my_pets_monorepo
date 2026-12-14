# Repositorios ECR de staging.
# Los recursos de red, RDS, ECS, ALB y observabilidad se agregan en 2.4–2.6.

module "ecr_api" {
  source = "../../modules/ecr"

  name         = "${local.name_prefix}-api"
  force_delete = true
}

module "ecr_web" {
  source = "../../modules/ecr"

  name         = "${local.name_prefix}-web"
  force_delete = true
}
