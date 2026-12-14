# Red y repositorios ECR de staging.
# RDS, ECS, ALB y observabilidad se agregan en 2.5–2.6.

module "network" {
  source = "../../modules/network"

  name                 = local.name_prefix
  vpc_cidr             = "10.20.0.0/16"
  azs                  = ["us-east-2a", "us-east-2b"]
  public_subnet_cidrs  = ["10.20.0.0/24", "10.20.1.0/24"]
  private_subnet_cidrs = ["10.20.10.0/24", "10.20.11.0/24"]
}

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
