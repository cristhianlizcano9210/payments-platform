output "alb_dns_name" {
  description = "Public DNS name of the ALB"
  value       = module.alb.alb_dns_name
}

output "ecs_cluster_id" {
  description = "ECS cluster ID"
  value       = module.ecs.cluster_id
}

output "log_group_name" {
  description = "CloudWatch log group for the API"
  value       = module.ecs.log_group_name
}
