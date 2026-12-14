# Red, RDS y repositorios ECR de prod.
# ECS, ALB, CloudFront y observabilidad se agregan en 2.6 y 5.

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

module "rds" {
  source = "../../modules/rds"

  name                        = local.name_prefix
  db_name                     = "my_pets"
  master_username             = "my_pets_admin"
  instance_class              = "db.t4g.small"
  allocated_storage           = 20
  multi_az                    = false
  backup_retention_period     = 7
  deletion_protection         = true
  skip_final_snapshot         = false
  apply_immediately           = false
  secret_recovery_window_days = 7

  private_subnet_ids    = module.network.private_subnet_ids
  rds_security_group_id = module.network.rds_security_group_id
}
