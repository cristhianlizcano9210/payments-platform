variable "project" {
  description = "Project name"
  type        = string
}

variable "environment" {
  description = "Deployment environment"
  type        = string
}

variable "blockchain_url" {
  description = "URL of the blockchain validation service"
  type        = string
  sensitive   = true
}

variable "api_secret_key" {
  description = "Secret key for API signing"
  type        = string
  sensitive   = true
}

variable "kms_key_id" {
  description = "KMS key ID for SSM encryption (leave empty to use AWS managed key)"
  type        = string
  default     = ""
}

variable "tags" {
  description = "Common tags"
  type        = map(string)
  default     = {}
}
