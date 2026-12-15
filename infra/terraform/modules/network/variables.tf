variable "name" {
  description = "Prefijo de nombres de la red, por ejemplo my-pets-staging."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name))
    error_message = "name solo admite minúsculas, números y guiones."
  }
}

variable "vpc_cidr" {
  description = "CIDR de la VPC."
  type        = string

  validation {
    condition     = can(cidrhost(var.vpc_cidr, 0))
    error_message = "vpc_cidr debe ser un CIDR IPv4 válido."
  }
}

variable "azs" {
  description = "Dos zonas de disponibilidad para las subredes."
  type        = list(string)

  validation {
    condition     = length(var.azs) == 2
    error_message = "azs debe contener exactamente 2 zonas de disponibilidad."
  }
}

variable "public_subnet_cidrs" {
  description = "CIDRs de las 2 subredes públicas."
  type        = list(string)

  validation {
    condition     = length(var.public_subnet_cidrs) == 2 && alltrue([for cidr in var.public_subnet_cidrs : can(cidrhost(cidr, 0))])
    error_message = "public_subnet_cidrs debe contener 2 CIDRs IPv4 válidos."
  }
}

variable "private_subnet_cidrs" {
  description = "CIDRs de las 2 subredes privadas."
  type        = list(string)

  validation {
    condition     = length(var.private_subnet_cidrs) == 2 && alltrue([for cidr in var.private_subnet_cidrs : can(cidrhost(cidr, 0))])
    error_message = "private_subnet_cidrs debe contener 2 CIDRs IPv4 válidos."
  }
}

variable "alb_ingress_prefix_list_id" {
  description = "Prefix list permitido para ingresar al ALB por HTTP. Si es null, se permite 0.0.0.0/0."
  type        = string
  default     = null

  validation {
    condition     = var.alb_ingress_prefix_list_id == null || can(regex("^pl-[0-9a-f]+$", var.alb_ingress_prefix_list_id))
    error_message = "alb_ingress_prefix_list_id debe ser un ID de prefix list (pl-...) o null."
  }
}
