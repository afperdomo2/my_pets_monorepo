variable "name" {
  description = "Prefijo de nombres de los recursos de RDS, por ejemplo my-pets-staging."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name))
    error_message = "name solo admite minúsculas, números y guiones."
  }
}

variable "private_subnet_ids" {
  description = "IDs de las 2 subredes privadas para el DB subnet group."
  type        = list(string)

  validation {
    condition     = length(var.private_subnet_ids) == 2
    error_message = "private_subnet_ids debe contener exactamente 2 subredes privadas."
  }
}

variable "rds_security_group_id" {
  description = "Security group de RDS creado por el módulo network."
  type        = string
}

variable "db_name" {
  description = "Nombre de la base de datos inicial."
  type        = string
  default     = "my_pets"

  validation {
    condition     = can(regex("^[a-zA-Z][a-zA-Z0-9_]{0,62}$", var.db_name))
    error_message = "db_name debe empezar con letra y usar solo letras, números o guiones bajos."
  }
}

variable "master_username" {
  description = "Usuario maestro de PostgreSQL."
  type        = string
  default     = "my_pets_admin"

  validation {
    condition     = can(regex("^[a-zA-Z][a-zA-Z0-9_]{1,62}$", var.master_username))
    error_message = "master_username debe empezar con letra y usar solo letras, números o guiones bajos."
  }
}

variable "engine_version" {
  description = "Versión mayor de PostgreSQL."
  type        = string
  default     = "16"
}

variable "instance_class" {
  description = "Clase de instancia RDS."
  type        = string
  default     = "db.t4g.micro"

  validation {
    condition     = can(regex("^db\\.[a-z0-9]+\\.[a-z0-9]+$", var.instance_class))
    error_message = "instance_class debe tener el formato db.<familia>.<tamaño>."
  }
}

variable "allocated_storage" {
  description = "Almacenamiento inicial en GB."
  type        = number
  default     = 20

  validation {
    condition     = var.allocated_storage >= 20
    error_message = "allocated_storage debe ser como mínimo 20 GB para PostgreSQL."
  }
}

variable "storage_type" {
  description = "Tipo de almacenamiento RDS."
  type        = string
  default     = "gp3"
}

variable "multi_az" {
  description = "Habilitar Multi-AZ."
  type        = bool
  default     = false
}

variable "backup_retention_period" {
  description = "Días de retención de backups automáticos."
  type        = number
  default     = 1

  validation {
    condition     = var.backup_retention_period >= 0 && var.backup_retention_period <= 35
    error_message = "backup_retention_period debe estar entre 0 y 35 días."
  }
}

variable "deletion_protection" {
  description = "Proteger la instancia contra destrucción accidental."
  type        = bool
  default     = false
}

variable "skip_final_snapshot" {
  description = "Omitir snapshot final al destruir la instancia."
  type        = bool
  default     = true
}

variable "apply_immediately" {
  description = "Aplicar cambios inmediatamente en lugar de esperar la ventana de mantenimiento."
  type        = bool
  default     = false
}

variable "secret_recovery_window_days" {
  description = "Días de recuperación del secreto en Secrets Manager. 0 = borrado inmediato (staging)."
  type        = number
  default     = 0

  validation {
    condition     = var.secret_recovery_window_days == 0 || (var.secret_recovery_window_days >= 7 && var.secret_recovery_window_days <= 30)
    error_message = "secret_recovery_window_days debe ser 0 o estar entre 7 y 30."
  }
}

variable "sslmode" {
  description = "Modo SSL incluido en el DATABASE_URL."
  type        = string
  default     = "require"

  validation {
    condition     = contains(["disable", "require", "verify-ca", "verify-full"], var.sslmode)
    error_message = "sslmode debe ser disable, require, verify-ca o verify-full."
  }
}
