# Red y repositorios ECR de prod.
# RDS, ECS, ALB, CloudFront y observabilidad se agregan en 2.5–2.6 y 5.

module "network" {
  source = "../../modules/network"

  name                 = local.name_prefix
  vpc_cidr             = "10.30.0.0/16"
  azs                  = ["us-east-2a", "us-east-2b"]
  public_subnet_cidrs  = ["10.30.0.0/24", "10.30.1.0/24"]
  private_subnet_cidrs = ["10.30.10.0/24", "10.30.11.0/24"]
}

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
