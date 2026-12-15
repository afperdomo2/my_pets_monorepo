variable "name" {
  description = "Prefijo de nombres de los recursos de CloudFront, por ejemplo my-pets-prod."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name))
    error_message = "name solo admite minúsculas, números y guiones."
  }
}

variable "alb_dns_name" {
  description = "DNS público del ALB que CloudFront usa como origen HTTP."
  type        = string

  validation {
    condition     = length(trimspace(var.alb_dns_name)) > 0
    error_message = "alb_dns_name no puede estar vacío."
  }
}

variable "price_class" {
  description = "Price class de CloudFront para controlar el costo de distribución."
  type        = string
  default     = "PriceClass_100"

  validation {
    condition     = contains(["PriceClass_100", "PriceClass_200", "PriceClass_All"], var.price_class)
    error_message = "price_class debe ser PriceClass_100, PriceClass_200 o PriceClass_All."
  }
}
