variable "aws_region" {
  description = "Región AWS. El SCP de la organización solo permite us-east-2."
  type        = string
  default     = "us-east-2"

  validation {
    condition     = var.aws_region == "us-east-2"
    error_message = "La región debe ser us-east-2: el SCP bloquea ECR/EC2/RDS en otras regiones."
  }
}

variable "aws_account_id" {
  description = "Cuenta AWS del proyecto. Se usa con allowed_account_ids."
  type        = string

  validation {
    condition     = can(regex("^[0-9]{12}$", var.aws_account_id))
    error_message = "aws_account_id debe ser un ID de cuenta de 12 dígitos."
  }
}

variable "project_name" {
  description = "Nombre corto del proyecto, usado como prefijo de recursos."
  type        = string
  default     = "my-pets"

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.project_name))
    error_message = "project_name solo admite minúsculas, números y guiones."
  }
}

variable "environment" {
  description = "Entorno de despliegue."
  type        = string

  validation {
    condition     = contains(["staging", "prod"], var.environment)
    error_message = "environment debe ser staging o prod."
  }
}

variable "owner" {
  description = "Owner del proyecto para tags."
  type        = string
  default     = "afperdomo2"
}

variable "repository" {
  description = "Repositorio de origen para tags."
  type        = string
  default     = "afperdomo2/my_pets_monorepo"
}

variable "alarm_emails" {
  description = "Emails que reciben alertas de CloudWatch y del presupuesto."
  type        = list(string)
  default     = []

  validation {
    condition = alltrue([
      for email in var.alarm_emails : can(regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$", email))
    ])
    error_message = "alarm_emails debe contener direcciones de email válidas."
  }
}

variable "monthly_budget_usd" {
  description = "Límite mensual en USD del presupuesto account-wide de AWS Budgets."
  type        = number
  default     = 25

  validation {
    condition     = var.monthly_budget_usd > 0
    error_message = "monthly_budget_usd debe ser mayor que 0."
  }
}
