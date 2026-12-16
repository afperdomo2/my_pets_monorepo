variable "name" {
  description = "Prefijo de nombres del ALB, por ejemplo my-pets-staging."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name))
    error_message = "name solo admite minúsculas, números y guiones."
  }
}

variable "vpc_id" {
  description = "ID de la VPC donde viven los target groups."
  type        = string
}

variable "public_subnet_ids" {
  description = "Subredes públicas donde se ubica el ALB."
  type        = list(string)

  validation {
    condition     = length(var.public_subnet_ids) == 2
    error_message = "public_subnet_ids debe contener exactamente 2 subredes públicas."
  }
}

variable "alb_security_group_id" {
  description = "Security group del ALB creado por el módulo network."
  type        = string
}

variable "deletion_protection" {
  description = "Proteger el ALB contra destrucción accidental."
  type        = bool
  default     = false
}

variable "drop_invalid_header_fields" {
  description = "Eliminar headers HTTP inválidos antes de reenviarlos a los targets."
  type        = bool
  default     = false
}
