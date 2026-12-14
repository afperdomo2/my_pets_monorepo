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
