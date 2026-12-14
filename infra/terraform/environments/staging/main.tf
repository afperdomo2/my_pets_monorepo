# Red, RDS y repositorios ECR de staging.
# ECS, ALB y observabilidad se agregan en 2.6.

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

module "rds" {
  source = "../../modules/rds"

  name                        = local.name_prefix
  db_name                     = "my_pets"
  master_username             = "my_pets_admin"
  instance_class              = "db.t4g.micro"
  allocated_storage           = 20
  multi_az                    = false
  backup_retention_period     = 1
  deletion_protection         = false
  skip_final_snapshot         = true
  apply_immediately           = true
  secret_recovery_window_days = 0

  private_subnet_ids    = module.network.private_subnet_ids
  rds_security_group_id = module.network.rds_security_group_id
}
