output "distribution_id" {
  description = "ID de la distribución de CloudFront."
  value       = aws_cloudfront_distribution.this.id
}

output "distribution_arn" {
  description = "ARN de la distribución de CloudFront."
  value       = aws_cloudfront_distribution.this.arn
}

output "domain_name" {
  description = "Dominio HTTPS por defecto de CloudFront."
  value       = aws_cloudfront_distribution.this.domain_name
}

output "hosted_zone_id" {
  description = "Hosted zone ID de CloudFront para futuros alias DNS."
  value       = aws_cloudfront_distribution.this.hosted_zone_id
}
