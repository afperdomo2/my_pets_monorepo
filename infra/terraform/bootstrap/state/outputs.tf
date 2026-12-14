output "state_bucket_name" {
  description = "Bucket S3 que usan los backends de staging y prod."
  value       = aws_s3_bucket.state.id
}

output "state_bucket_arn" {
  description = "ARN del bucket de state."
  value       = aws_s3_bucket.state.arn
}

output "aws_region" {
  description = "Región del bucket."
  value       = var.aws_region
}
