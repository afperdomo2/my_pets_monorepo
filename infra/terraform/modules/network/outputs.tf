output "vpc_id" {
  description = "ID de la VPC."
  value       = aws_vpc.this.id
}

output "vpc_cidr" {
  description = "CIDR de la VPC."
  value       = aws_vpc.this.cidr_block
}

output "public_subnet_ids" {
  description = "IDs de las subredes públicas."
  value       = aws_subnet.public[*].id
}

output "private_subnet_ids" {
  description = "IDs de las subredes privadas."
  value       = aws_subnet.private[*].id
}

output "alb_security_group_id" {
  description = "SG del ALB."
  value       = aws_security_group.alb.id
}

output "ecs_security_group_id" {
  description = "SG de las tareas ECS."
  value       = aws_security_group.ecs.id
}

output "rds_security_group_id" {
  description = "SG de RDS."
  value       = aws_security_group.rds.id
}

output "nat_gateway_id" {
  description = "ID del NAT Gateway."
  value       = aws_nat_gateway.this.id
}

output "nat_gateway_public_ip" {
  description = "IP pública del NAT Gateway."
  value       = aws_eip.nat.public_ip
}

output "s3_endpoint_id" {
  description = "ID del S3 Gateway Endpoint."
  value       = aws_vpc_endpoint.s3.id
}

output "availability_zones" {
  description = "AZs usadas por las subredes."
  value       = var.azs
}
