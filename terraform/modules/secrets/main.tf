# SSM Parameter Store for secrets — follows least privilege pattern.
# Parameters are stored under /{project}/{environment}/ prefix.

resource "aws_ssm_parameter" "blockchain_url" {
  name        = "/${var.project}/${var.environment}/blockchain_url"
  description = "URL of the blockchain validation service"
  type        = "SecureString"
  value       = var.blockchain_url
  key_id      = var.kms_key_id != "" ? var.kms_key_id : null

  tags = merge(var.tags, { Name = "${var.project}-${var.environment}-ssm-blockchain-url" })
}

resource "aws_ssm_parameter" "api_secret_key" {
  name        = "/${var.project}/${var.environment}/api_secret_key"
  description = "Secret key for API request signing"
  type        = "SecureString"
  value       = var.api_secret_key
  key_id      = var.kms_key_id != "" ? var.kms_key_id : null

  tags = merge(var.tags, { Name = "${var.project}-${var.environment}-ssm-api-secret-key" })
}
