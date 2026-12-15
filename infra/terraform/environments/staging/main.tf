# Red, RDS, ECR, ALB, ECS y observabilidad de staging.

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

module "alb" {
  source = "../../modules/alb"

  name                  = local.name_prefix
  vpc_id                = module.network.vpc_id
  public_subnet_ids     = module.network.public_subnet_ids
  alb_security_group_id = module.network.alb_security_group_id
  deletion_protection   = false
}

module "ecs" {
  source = "../../modules/ecs"

  name                        = local.name_prefix
  private_subnet_ids          = module.network.private_subnet_ids
  ecs_security_group_id       = module.network.ecs_security_group_id
  api_repository_url          = module.ecr_api.repository_url
  web_repository_url          = module.ecr_web.repository_url
  image_tag                   = "a17c624"
  db_secret_arn               = module.rds.db_secret_arn
  app_url                     = "http://${module.alb.alb_dns_name}"
  frontend_url                = "http://${module.alb.alb_dns_name}"
  api_target_group_arn        = module.alb.api_target_group_arn
  web_target_group_arn        = module.alb.web_target_group_arn
  desired_count               = 1
  cpu                         = 256
  memory                      = 512
  log_retention_days          = 7
  secret_recovery_window_days = 0
}

module "observability" {
  source = "../../modules/observability"

  name                            = local.name_prefix
  aws_region                      = var.aws_region
  alarm_emails                    = var.alarm_emails
  ecs_cluster_name                = module.ecs.cluster_name
  ecs_api_service_name            = module.ecs.api_service_name
  ecs_web_service_name            = module.ecs.web_service_name
  alb_arn_suffix                  = module.alb.alb_arn_suffix
  alb_api_target_group_arn_suffix = module.alb.api_target_group_arn_suffix
  alb_web_target_group_arn_suffix = module.alb.web_target_group_arn_suffix
  db_identifier                   = module.rds.db_identifier
}
