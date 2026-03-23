output "blockchain_url_arn" {
  description = "ARN of the blockchain_url SSM parameter"
  value       = aws_ssm_parameter.blockchain_url.arn
}

output "api_secret_key_arn" {
  description = "ARN of the api_secret_key SSM parameter"
  value       = aws_ssm_parameter.api_secret_key.arn
}
