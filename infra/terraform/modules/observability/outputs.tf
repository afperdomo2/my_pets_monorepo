output "alarm_topic_arn" {
  description = "ARN del topic SNS de alarmas."
  value       = aws_sns_topic.alarms.arn
}

output "alarm_topic_name" {
  description = "Nombre del topic SNS de alarmas."
  value       = aws_sns_topic.alarms.name
}

output "dashboard_name" {
  description = "Nombre del dashboard de CloudWatch."
  value       = aws_cloudwatch_dashboard.this.dashboard_name
}

output "budget_name" {
  description = "Nombre del presupuesto mensual, si se creó en este entorno."
  value       = try(aws_budgets_budget.this[0].name, null)
}

output "alarm_names" {
  description = "Nombres de las alarmas de CloudWatch creadas."
  value = sort(concat(
    [for alarm in aws_cloudwatch_metric_alarm.ecs_cpu : alarm.alarm_name],
    [for alarm in aws_cloudwatch_metric_alarm.ecs_memory : alarm.alarm_name],
    [
      aws_cloudwatch_metric_alarm.alb_elb_5xx.alarm_name,
      aws_cloudwatch_metric_alarm.alb_target_5xx.alarm_name,
      aws_cloudwatch_metric_alarm.alb_latency.alarm_name,
      aws_cloudwatch_metric_alarm.rds_cpu.alarm_name,
      aws_cloudwatch_metric_alarm.rds_free_storage.alarm_name,
    ],
    [for alarm in aws_cloudwatch_metric_alarm.alb_unhealthy_hosts : alarm.alarm_name],
  ))
}
