# Repositorios ECR de prod.
# Los recursos de red, RDS, ECS, ALB, CloudFront y observabilidad se agregan en 2.4–2.6 y 5.

module "ecr_api" {
  source = "../../modules/ecr"

  name         = "${local.name_prefix}-api"
  force_delete = false
}

module "ecr_web" {
  source = "../../modules/ecr"

  name         = "${local.name_prefix}-web"
  force_delete = false
}
