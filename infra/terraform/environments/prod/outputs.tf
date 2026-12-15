output "aws_account_id" {
  description = "Cuenta AWS configurada."
  value       = var.aws_account_id
}

output "aws_region" {
  description = "Región AWS configurada."
  value       = var.aws_region
}

output "environment" {
  description = "Entorno de este root module."
  value       = var.environment
}

output "name_prefix" {
  description = "Prefijo estándar para recursos del entorno."
  value       = local.name_prefix
}

output "common_tags" {
  description = "Tags comunes inyectados por default_tags."
  value       = local.common_tags
}

output "ecr_api_repository_url" {
  description = "URL del repo ECR de la API."
  value       = module.ecr_api.repository_url
}

output "ecr_web_repository_url" {
  description = "URL del repo ECR del frontend."
  value       = module.ecr_web.repository_url
}

output "ecr_api_repository_arn" {
  description = "ARN del repo ECR de la API."
  value       = module.ecr_api.repository_arn
}

output "ecr_web_repository_arn" {
  description = "ARN del repo ECR del frontend."
  value       = module.ecr_web.repository_arn
}

output "vpc_id" {
  description = "ID de la VPC de prod."
  value       = module.network.vpc_id
}

output "vpc_cidr" {
  description = "CIDR de la VPC de prod."
  value       = module.network.vpc_cidr
}

output "public_subnet_ids" {
  description = "IDs de las subredes públicas de prod."
  value       = module.network.public_subnet_ids
}

output "private_subnet_ids" {
  description = "IDs de las subredes privadas de prod."
  value       = module.network.private_subnet_ids
}

output "alb_security_group_id" {
  description = "SG del ALB de prod."
  value       = module.network.alb_security_group_id
}

output "ecs_security_group_id" {
  description = "SG de las tareas ECS de prod."
  value       = module.network.ecs_security_group_id
}

output "rds_security_group_id" {
  description = "SG de RDS de prod."
  value       = module.network.rds_security_group_id
}

output "nat_gateway_id" {
  description = "ID del NAT Gateway de prod."
  value       = module.network.nat_gateway_id
}

output "nat_gateway_public_ip" {
  description = "IP pública del NAT Gateway de prod."
  value       = module.network.nat_gateway_public_ip
}

output "s3_endpoint_id" {
  description = "ID del S3 Gateway Endpoint de prod."
  value       = module.network.s3_endpoint_id
}

output "availability_zones" {
  description = "AZs usadas por las subredes de prod."
  value       = module.network.availability_zones
}

output "db_instance_id" {
  description = "ID de la instancia RDS de prod."
  value       = module.rds.db_instance_id
}

output "db_identifier" {
  description = "Identifier de la instancia RDS de prod."
  value       = module.rds.db_identifier
}

output "db_address" {
  description = "Host privado de RDS de prod."
  value       = module.rds.db_address
}

output "db_endpoint" {
  description = "Endpoint host:puerto de RDS de prod."
  value       = module.rds.db_endpoint
}

output "db_port" {
  description = "Puerto de PostgreSQL de prod."
  value       = module.rds.db_port
}

output "db_name" {
  description = "Nombre de la base de datos de prod."
  value       = module.rds.db_name
}

output "db_username" {
  description = "Usuario maestro de la base de datos de prod."
  value       = module.rds.db_username
}

output "db_secret_arn" {
  description = "ARN del secreto de Secrets Manager con DATABASE_URL de prod."
  value       = module.rds.db_secret_arn
}

output "db_secret_name" {
  description = "Nombre del secreto de Secrets Manager de prod."
  value       = module.rds.db_secret_name
}

output "db_subnet_group_name" {
  description = "Nombre del DB subnet group de prod."
  value       = module.rds.db_subnet_group_name
}

output "alb_arn" {
  description = "ARN del ALB de prod."
  value       = module.alb.alb_arn
}

output "alb_dns_name" {
  description = "DNS público del ALB de prod."
  value       = module.alb.alb_dns_name
}

output "alb_zone_id" {
  description = "Zone ID del ALB de prod."
  value       = module.alb.alb_zone_id
}

output "cloudfront_distribution_id" {
  description = "ID de la distribución de CloudFront de prod."
  value       = module.cloudfront.distribution_id
}

output "cloudfront_domain_name" {
  description = "Dominio HTTPS por defecto de CloudFront de prod."
  value       = module.cloudfront.domain_name
}

output "cloudfront_hosted_zone_id" {
  description = "Hosted zone ID de CloudFront para futuros alias DNS."
  value       = module.cloudfront.hosted_zone_id
}

output "api_url" {
  description = "URL pública HTTPS de la API de prod."
  value       = "https://${module.cloudfront.domain_name}"
}

output "frontend_url" {
  description = "URL pública HTTPS del frontend de prod."
  value       = "https://${module.cloudfront.domain_name}"
}

output "ecs_cluster_name" {
  description = "Nombre del cluster ECS de prod."
  value       = module.ecs.cluster_name
}

output "ecs_cluster_arn" {
  description = "ARN del cluster ECS de prod."
  value       = module.ecs.cluster_arn
}

output "ecs_api_service_name" {
  description = "Nombre del servicio ECS de la API de prod."
  value       = module.ecs.api_service_name
}

output "ecs_web_service_name" {
  description = "Nombre del servicio ECS de web de prod."
  value       = module.ecs.web_service_name
}

output "ecs_api_log_group_name" {
  description = "Log group de CloudWatch de la API de prod."
  value       = module.ecs.api_log_group_name
}

output "ecs_web_log_group_name" {
  description = "Log group de CloudWatch de web de prod."
  value       = module.ecs.web_log_group_name
}

output "app_secret_arn" {
  description = "ARN del secreto de Secrets Manager con los secretos de la app de prod."
  value       = module.ecs.app_secret_arn
}

output "app_secret_name" {
  description = "Nombre del secreto de Secrets Manager de la app de prod."
  value       = module.ecs.app_secret_name
}

output "alarm_topic_arn" {
  description = "ARN del topic SNS de alarmas de prod."
  value       = module.observability.alarm_topic_arn
}

output "alarm_topic_name" {
  description = "Nombre del topic SNS de alarmas de prod."
  value       = module.observability.alarm_topic_name
}

output "cloudwatch_dashboard_name" {
  description = "Nombre del dashboard de CloudWatch de prod."
  value       = module.observability.dashboard_name
}

output "alarm_names" {
  description = "Nombres de las alarmas de CloudWatch de prod."
  value       = module.observability.alarm_names
}

output "budget_name" {
  description = "Nombre del presupuesto mensual account-wide de AWS Budgets."
  value       = module.observability.budget_name
}
