variable "name" {
  description = "Prefijo de nombres de los recursos de observabilidad, por ejemplo my-pets-staging."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name))
    error_message = "name solo admite minúsculas, números y guiones."
  }
}

variable "aws_region" {
  description = "Región AWS usada en los widgets del dashboard."
  type        = string
}

variable "alarm_emails" {
  description = "Lista de emails suscriptos al topic SNS de alarmas y a las notificaciones del presupuesto."
  type        = list(string)
  default     = []

  validation {
    condition = alltrue([
      for email in var.alarm_emails : can(regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$", email))
    ])
    error_message = "alarm_emails debe contener direcciones de email válidas."
  }
}

variable "ecs_cluster_name" {
  description = "Nombre del cluster ECS monitoreado."
  type        = string
}

variable "ecs_api_service_name" {
  description = "Nombre del servicio ECS de la API."
  type        = string
}

variable "ecs_web_service_name" {
  description = "Nombre del servicio ECS de web."
  type        = string
}

variable "alb_arn_suffix" {
  description = "ARN suffix del ALB para las dimensiones de CloudWatch."
  type        = string
}

variable "alb_api_target_group_arn_suffix" {
  description = "ARN suffix del target group de la API."
  type        = string
}

variable "alb_web_target_group_arn_suffix" {
  description = "ARN suffix del target group de web."
  type        = string
}

variable "db_identifier" {
  description = "Identifier de la instancia RDS monitoreada."
  type        = string
}

variable "ecs_cpu_threshold" {
  description = "Umbral de CPU promedio (%) para las alarmas de ECS."
  type        = number
  default     = 80
}

variable "ecs_memory_threshold" {
  description = "Umbral de memoria promedio (%) para las alarmas de ECS."
  type        = number
  default     = 80
}

variable "alb_5xx_threshold" {
  description = "Cantidad de errores 5xx en 5 minutos que dispara la alarma del ALB."
  type        = number
  default     = 5
}

variable "alb_latency_threshold_seconds" {
  description = "Latencia promedio máxima (segundos) del ALB antes de alertar."
  type        = number
  default     = 1.5

  validation {
    condition     = var.alb_latency_threshold_seconds > 0
    error_message = "alb_latency_threshold_seconds debe ser mayor que 0."
  }
}

variable "rds_cpu_threshold" {
  description = "Umbral de CPU promedio (%) para la alarma de RDS."
  type        = number
  default     = 80
}

variable "rds_free_storage_threshold_bytes" {
  description = "Espacio libre mínimo de RDS en bytes antes de disparar la alarma (2 GiB por defecto)."
  type        = number
  default     = 2147483648
}

variable "create_budget" {
  description = "Crear el presupuesto mensual account-wide de AWS Budgets. Solo debe ser true en un entorno."
  type        = bool
  default     = false
}

variable "budget_name" {
  description = "Nombre del presupuesto. Si está vacío se usa <name>-monthly-budget."
  type        = string
  default     = ""
}

variable "budget_limit_usd" {
  description = "Límite mensual del presupuesto en USD."
  type        = number
  default     = 25

  validation {
    condition     = var.budget_limit_usd > 0
    error_message = "budget_limit_usd debe ser mayor que 0."
  }
}
