# SOC 2 Alignment — Payments Platform

This document describes how the infrastructure and application design support SOC 2 Trust Service Criteria.

---

## 1. Access Control (CC6.1, CC6.3)

### IAM — Least Privilege

- The ECS Task Execution Role has **only** the permissions needed:
  - Pull container images from ECR
  - Write logs to CloudWatch
  - Read specific SSM parameters under `/{project}/{environment}/*`
- No wildcard (`*`) resources in IAM policies — all scoped to the project prefix
- No static AWS credentials in the application — identity provided via **IAM roles for tasks**

### RBAC

- Terraform state bucket access restricted by IAM policy — only CI/CD role can write
- DynamoDB lock table restricted to the same CI/CD role
- Grafana: admin password managed via environment variable (not hardcoded), sign-up disabled

### Network Access Control

- ECS tasks run in **private subnets** with no public IP
- Security group on ECS tasks allows inbound **only from the ALB security group**
- ALB accepts HTTPS/443 and HTTP/80 (redirects to HTTPS) only
- No `0.0.0.0/0` ingress to compute resources

---

## 2. Data Security (CC6.7, CC9.2)

### Encryption in Transit

- ALB enforces **HTTPS with TLS 1.3** (`ELBSecurityPolicy-TLS13-1-2-2021-06`)
- HTTP requests are redirected to HTTPS at the ALB level
- Internal service-to-service communication happens within the private VPC subnet

### Encryption at Rest

- SSM Parameter Store secrets use **SecureString** type (AES-256 / KMS)
- CloudWatch Logs encrypted by default (AWS managed key)
- Terraform state stored in S3 with `encrypt = true`

### Secrets Management

- No secrets in environment variables in plain text
- No secrets hardcoded in source code or Dockerfiles
- Secrets retrieved from **SSM Parameter Store** at runtime via ECS task execution role
- Locally: secrets passed via Docker Compose environment (mocked values only — never real credentials)

---

## 3. Audit Logging (CC7.2, CC7.3)

### Application-Level Audit Logs

Every txhash validation is logged with:

```json
{"event":"txhash_validated","txhash":"0xabc123","status":"confirmed"}
```

Every transfer processed is logged with:

```json
{"event":"transfer_processed","vendor":"vendorA","txhash":"0xabc123","amount":100}
```

All logs include:
- Timestamp (UTC, RFC3339)
- HTTP method, path, status code, duration
- Event type for traceability

### Infrastructure-Level Audit

- CloudWatch Logs stream all ECS container logs with 30-day retention
- AWS CloudTrail (recommended to enable) captures all API calls to AWS services
- Terraform state changes tracked in S3 with versioning enabled

---

## 4. Incident Response Readiness (A1.2, CC7.5)

### Alerting

- Prometheus alerting rules can be added to detect:
  - High error rate: `rate(payments_requests_total{status="false"}[5m]) > 0.1`
  - High latency: `histogram_quantile(0.99, ...) > 2`
  - Blockchain service down: target health check fails
- Alerts route to Alertmanager (next step) → PagerDuty / Slack

### Recovery Procedures

| Scenario | Response |
|---|---|
| API service crash | ECS restarts task automatically (health check + desired_count) |
| Blockchain mock unavailable | API returns 503 — request does not process, no funds moved |
| Invalid txhash | Request rejected at validation layer — no vendor call made |
| Secrets rotation | Update SSM parameter → rolling ECS deployment picks up new value |

### MTTR Demonstration

1. Introduce a failure (e.g., blockchain service stopped)
2. Prometheus detects health check failure within 30s
3. Alert fires → on-call notified
4. Engineer restarts service: `docker compose restart blockchain`
5. Health check recovers → alert resolves
6. MTTR = time between alert fire and resolution (logged in Prometheus)

---

## 5. Change Management (CC8.1)

- All infrastructure changes go through **Pull Requests** with CI pipeline validation
- Terraform plan output is visible in the PR before apply
- Deployments only happen from `main` branch (enforced in GitHub Actions)
- Post-deploy integration tests must pass before deployment is considered successful
- Failed deployments are surfaced in DORA Change Failure Rate metric

---

## Summary

| SOC 2 Area | Status | Implementation |
|---|---|---|
| Access Control | Implemented | IAM least privilege, private subnets, SG rules |
| Encryption in Transit | Implemented | TLS 1.3 at ALB, HTTPS-only |
| Encryption at Rest | Implemented | SSM SecureString, S3 encrypt, CW Logs |
| Secrets Management | Implemented | SSM Parameter Store, no hardcoded secrets |
| Audit Logging | Implemented | Structured JSON logs, CloudWatch retention |
| Incident Response | Documented + partial | ECS auto-restart, Prometheus alerting setup |
| Change Management | Implemented | PR-gated CI/CD, post-deploy tests |
