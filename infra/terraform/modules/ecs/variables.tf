variable "name" {
  description = "Prefijo de nombres del cluster y servicios, por ejemplo my-pets-staging."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name))
    error_message = "name solo admite minúsculas, números y guiones."
  }
}

variable "private_subnet_ids" {
  description = "Subredes privadas donde corren las tareas Fargate."
  type        = list(string)

  validation {
    condition     = length(var.private_subnet_ids) == 2
    error_message = "private_subnet_ids debe contener exactamente 2 subredes privadas."
  }
}

variable "ecs_security_group_id" {
  description = "Security group de las tareas ECS creado por el módulo network."
  type        = string
}

variable "api_repository_url" {
  description = "URL del repositorio ECR de la API, sin tag."
  type        = string
}

variable "web_repository_url" {
  description = "URL del repositorio ECR del frontend, sin tag."
  type        = string
}

variable "image_tag" {
  description = "Tag SHA de la imagen inicial (bootstrap) al crear las task definitions. Los deploys posteriores los actualiza el CI; no se permite latest."
  type        = string

  validation {
    condition     = var.image_tag != "latest" && can(regex("^[A-Za-z0-9._-]+$", var.image_tag))
    error_message = "image_tag debe ser un tag inmutable (SHA o versión); no se permite latest."
  }
}

variable "db_secret_arn" {
  description = "ARN del secreto de Secrets Manager con DATABASE_URL."
  type        = string
}

variable "app_url" {
  description = "URL pública de la API (usada para redirects OAuth)."
  type        = string
}

variable "frontend_url" {
  description = "URL pública del frontend (usada para redirects post-OAuth)."
  type        = string
}

variable "api_target_group_arn" {
  description = "ARN del target group de la API."
  type        = string
}

variable "web_target_group_arn" {
  description = "ARN del target group de web."
  type        = string
}

variable "desired_count" {
  description = "Cantidad de tareas por servicio."
  type        = number
  default     = 1

  validation {
    condition     = var.desired_count >= 1
    error_message = "desired_count debe ser mayor o igual a 1."
  }
}

variable "cpu" {
  description = "CPU Fargate por tarea (unidades de 1024 = 1 vCPU)."
  type        = number
  default     = 256

  validation {
    condition     = var.cpu >= 256
    error_message = "cpu debe ser como mínimo 256."
  }
}

variable "memory" {
  description = "Memoria Fargate por tarea en MB."
  type        = number
  default     = 512

  validation {
    condition     = var.memory >= 512
    error_message = "memory debe ser como mínimo 512 MB."
  }
}

variable "log_retention_days" {
  description = "Días de retención de los log groups de CloudWatch."
  type        = number
  default     = 7

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.log_retention_days)
    error_message = "log_retention_days debe ser un valor admitido por CloudWatch Logs."
  }
}

variable "secret_recovery_window_days" {
  description = "Días de recuperación del secreto de app. 0 = borrado inmediato (staging)."
  type        = number
  default     = 0

  validation {
    condition     = var.secret_recovery_window_days == 0 || (var.secret_recovery_window_days >= 7 && var.secret_recovery_window_days <= 30)
    error_message = "secret_recovery_window_days debe ser 0 o estar entre 7 y 30."
  }
}

variable "google_client_id" {
  description = "Google OAuth Client ID (vacío hasta tener credenciales)."
  type        = string
  default     = ""
}

variable "google_client_secret" {
  description = "Google OAuth Client Secret (vacío hasta tener credenciales)."
  type        = string
  default     = ""
  sensitive   = true
}
