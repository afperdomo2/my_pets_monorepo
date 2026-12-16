output "alb_arn" {
  description = "ARN del Application Load Balancer."
  value       = aws_lb.this.arn
}

output "alb_dns_name" {
  description = "DNS público del ALB."
  value       = aws_lb.this.dns_name
}

output "alb_zone_id" {
  description = "Zone ID del ALB."
  value       = aws_lb.this.zone_id
}

output "alb_arn_suffix" {
  description = "ARN suffix del ALB para dimensiones de CloudWatch."
  value       = aws_lb.this.arn_suffix
}

output "api_target_group_arn_suffix" {
  description = "ARN suffix del target group de API para dimensiones de CloudWatch."
  value       = aws_lb_target_group.api.arn_suffix
}

output "web_target_group_arn_suffix" {
  description = "ARN suffix del target group de web para dimensiones de CloudWatch."
  value       = aws_lb_target_group.web.arn_suffix
}

output "listener_arn" {
  description = "ARN del listener HTTP :80."
  value       = aws_lb_listener.http.arn
}

output "web_target_group_arn" {
  description = "ARN del target group de web."
  value       = aws_lb_target_group.web.arn
}

output "api_target_group_arn" {
  description = "ARN del target group de api."
  value       = aws_lb_target_group.api.arn
}
