output "db_instance_id" {
  description = "ID de la instancia RDS."
  value       = aws_db_instance.this.id
}

output "db_identifier" {
  description = "Identifier de la instancia RDS."
  value       = aws_db_instance.this.identifier
}

output "db_address" {
  description = "Host privado de la instancia RDS."
  value       = aws_db_instance.this.address
}

output "db_endpoint" {
  description = "Endpoint host:puerto de RDS."
  value       = aws_db_instance.this.endpoint
}

output "db_port" {
  description = "Puerto de PostgreSQL."
  value       = aws_db_instance.this.port
}

output "db_name" {
  description = "Nombre de la base de datos."
  value       = aws_db_instance.this.db_name
}

output "db_username" {
  description = "Usuario maestro de la base de datos."
  value       = aws_db_instance.this.username
}

output "db_secret_arn" {
  description = "ARN del secreto de Secrets Manager con DATABASE_URL."
  value       = aws_secretsmanager_secret.database_url.arn
}

output "db_secret_name" {
  description = "Nombre del secreto de Secrets Manager."
  value       = aws_secretsmanager_secret.database_url.name
}

output "db_subnet_group_name" {
  description = "Nombre del DB subnet group."
  value       = aws_db_subnet_group.this.name
}
