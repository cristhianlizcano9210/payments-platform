variable "project" {
  description = "Project name"
  type        = string
}

variable "environment" {
  description = "Deployment environment"
  type        = string
}

variable "aws_region" {
  description = "AWS region"
  type        = string
}

variable "vpc_id" {
  description = "VPC ID where the ECS service runs"
  type        = string
}

variable "private_subnet_ids" {
  description = "Private subnet IDs for ECS tasks"
  type        = list(string)
}

variable "alb_security_group_id" {
  description = "Security group ID of the ALB"
  type        = string
}

variable "alb_target_group_arn" {
  description = "ALB target group ARN"
  type        = string
}

variable "container_image" {
  description = "Docker image for the payments API"
  type        = string
}

variable "container_port" {
  description = "Port exposed by the container"
  type        = number
  default     = 8080
}

variable "blockchain_url" {
  description = "URL of the blockchain validation service"
  type        = string
}

variable "task_cpu" {
  description = "CPU units for the Fargate task (256, 512, 1024...)"
  type        = number
  default     = 256
}

variable "task_memory" {
  description = "Memory (MB) for the Fargate task"
  type        = number
  default     = 512
}

variable "desired_count" {
  description = "Number of running task instances"
  type        = number
  default     = 2
}

variable "tags" {
  description = "Common tags"
  type        = map(string)
  default     = {}
}
