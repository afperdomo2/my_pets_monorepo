variable "name" {
  description = "Nombre del repositorio ECR."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9]+(?:[._/-][a-z0-9]+)*$", var.name))
    error_message = "name debe cumplir las reglas de nombres de ECR (minúsculas, números, ., _, -, /)."
  }
}

variable "image_tag_mutability" {
  description = "Mutabilidad de tags. IMMUTABLE evita sobrescribir un SHA ya publicado."
  type        = string
  default     = "IMMUTABLE"

  validation {
    condition     = contains(["MUTABLE", "IMMUTABLE", "IMMUTABLE_WITH_EXCLUSION"], var.image_tag_mutability)
    error_message = "image_tag_mutability debe ser MUTABLE, IMMUTABLE o IMMUTABLE_WITH_EXCLUSION."
  }
}

variable "scan_on_push" {
  description = "Escanear la imagen al hacer push (basic scanning)."
  type        = bool
  default     = true
}

variable "max_image_count" {
  description = "Cantidad máxima de imágenes que conserva la lifecycle policy."
  type        = number
  default     = 10

  validation {
    condition     = var.max_image_count >= 1
    error_message = "max_image_count debe ser mayor o igual a 1."
  }
}

variable "untagged_retention_days" {
  description = "Días antes de expirar imágenes sin tag."
  type        = number
  default     = 7

  validation {
    condition     = var.untagged_retention_days >= 1
    error_message = "untagged_retention_days debe ser mayor o igual a 1."
  }
}

variable "force_delete" {
  description = "Permite destruir el repo aunque tenga imágenes. true en staging; false en prod."
  type        = bool
  default     = false
}
