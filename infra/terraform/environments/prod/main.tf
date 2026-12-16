# Red, RDS, ECR, ALB, ECS, CloudFront y observabilidad de prod.

data "aws_ec2_managed_prefix_list" "cloudfront_origin_facing" {
  name = "com.amazonaws.global.cloudfront.origin-facing"
}

module "network" {
  source = "../../modules/network"

  name                       = local.name_prefix
  vpc_cidr                   = "10.30.0.0/16"
  azs                        = ["us-east-2a", "us-east-2b"]
  public_subnet_cidrs        = ["10.30.0.0/24", "10.30.1.0/24"]
  private_subnet_cidrs       = ["10.30.10.0/24", "10.30.11.0/24"]
  alb_ingress_prefix_list_id = data.aws_ec2_managed_prefix_list.cloudfront_origin_facing.id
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

  name            = local.name_prefix
  db_name         = "my_pets"
  master_username = "my_pets_admin"
  # Plan Free de AWS: RDS solo admite db.t4g.micro single-AZ y backups de 1 día.
  # Al pasar a plan Paid, subir a db.t4g.small y backup_retention_period = 7.
  instance_class              = "db.t4g.micro"
  allocated_storage           = 20
  multi_az                    = false
  backup_retention_period     = 1
  deletion_protection         = true
  skip_final_snapshot         = false
  apply_immediately           = false
  secret_recovery_window_days = 7

  private_subnet_ids    = module.network.private_subnet_ids
  rds_security_group_id = module.network.rds_security_group_id
}

module "alb" {
  source = "../../modules/alb"

  name                       = local.name_prefix
  vpc_id                     = module.network.vpc_id
  public_subnet_ids          = module.network.public_subnet_ids
  alb_security_group_id      = module.network.alb_security_group_id
  deletion_protection        = true
  drop_invalid_header_fields = true
}

module "cloudfront" {
  source = "../../modules/cloudfront"

  name         = local.name_prefix
  alb_dns_name = module.alb.alb_dns_name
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
  app_url                     = "https://${module.cloudfront.domain_name}"
  frontend_url                = "https://${module.cloudfront.domain_name}"
  api_target_group_arn        = module.alb.api_target_group_arn
  web_target_group_arn        = module.alb.web_target_group_arn
  desired_count               = 2
  cpu                         = 512
  memory                      = 1024
  log_retention_days          = 30
  secret_recovery_window_days = 7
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

  create_budget    = true
  budget_name      = "${var.project_name}-monthly-budget"
  budget_limit_usd = var.monthly_budget_usd
}
