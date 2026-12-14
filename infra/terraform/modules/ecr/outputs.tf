output "repository_name" {
  description = "Nombre del repositorio ECR."
  value       = aws_ecr_repository.this.name
}

output "repository_url" {
  description = "URL del repositorio para docker push/pull."
  value       = aws_ecr_repository.this.repository_url
}

output "repository_arn" {
  description = "ARN del repositorio ECR."
  value       = aws_ecr_repository.this.arn
}
