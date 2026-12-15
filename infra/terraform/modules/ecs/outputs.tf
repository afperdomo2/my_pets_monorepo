output "cluster_name" {
  description = "Nombre del cluster ECS."
  value       = aws_ecs_cluster.this.name
}

output "cluster_arn" {
  description = "ARN del cluster ECS."
  value       = aws_ecs_cluster.this.arn
}

output "api_service_name" {
  description = "Nombre del servicio ECS de la API."
  value       = aws_ecs_service.api.name
}

output "web_service_name" {
  description = "Nombre del servicio ECS de web."
  value       = aws_ecs_service.web.name
}

output "api_task_definition_arn" {
  description = "ARN de la task definition de la API."
  value       = aws_ecs_task_definition.api.arn
}

output "web_task_definition_arn" {
  description = "ARN de la task definition de web."
  value       = aws_ecs_task_definition.web.arn
}

output "api_log_group_name" {
  description = "Log group de CloudWatch de la API."
  value       = aws_cloudwatch_log_group.api.name
}

output "web_log_group_name" {
  description = "Log group de CloudWatch de web."
  value       = aws_cloudwatch_log_group.web.name
}

output "app_secret_arn" {
  description = "ARN del secreto de Secrets Manager con los secretos de la app."
  value       = aws_secretsmanager_secret.app.arn
}

output "app_secret_name" {
  description = "Nombre del secreto de Secrets Manager de la app."
  value       = aws_secretsmanager_secret.app.name
}

output "execution_role_arn" {
  description = "ARN del rol de ejecución de ECS."
  value       = aws_iam_role.execution.arn
}

output "task_role_arn" {
  description = "ARN del rol de tarea de ECS."
  value       = aws_iam_role.task.arn
}
