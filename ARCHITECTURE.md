# Architecture — Payments Platform

## Overview

Cross-border payments API (USDC → COP) designed for extensibility, observability, and cloud-readiness.
The local environment is fully functional via Docker Compose; cloud deployment uses AWS ECS Fargate via Terraform.

---

## Infrastructure Design

### Local (Docker Compose)

```
┌─────────────────────────────────────────────────────┐
│                  payments-net (bridge)               │
│                                                      │
│  ┌──────────────┐     ┌─────────────────────────┐   │
│  │  blockchain  │     │       payments-api       │   │
│  │  mock :8081  │◄────│  Go + Prometheus :8080   │   │
│  └──────────────┘     └────────────┬────────────┘   │
│                                    │ /metrics        │
│  ┌──────────────┐     ┌────────────▼────────────┐   │
│  │   Grafana    │◄────│       Prometheus         │   │
│  │   :3000      │     │         :9090            │   │
│  └──────────────┘     └─────────────────────────┘   │
└─────────────────────────────────────────────────────┘
```

### Cloud (AWS — Terraform, not deployed)

```mermaid
graph TD
    Internet(["🌐 Internet"])
    R53["Route 53\nDNS"]
    WAF["WAF\nWeb Application Firewall"]

    subgraph VPC ["VPC (us-east-1)"]
        subgraph PUB ["Public Subnets — AZ-1a / AZ-1b"]
            ALB["Application Load Balancer\nHTTPS :443 / HTTP :80 → redirect"]
            NAT["NAT Gateway\n(outbound only)"]
        end

        subgraph PRIV ["Private Subnets — AZ-1a / AZ-1b"]
            TASK1["ECS Fargate Task 1\npayments-api :8080"]
            TASK2["ECS Fargate Task 2\npayments-api :8080"]
            ASG["Auto Scaling Policy\nCPU > 70% → scale out"]
        end
    end

    subgraph SUPPORT ["AWS Support Services"]
        ECR["ECR\nContainer Registry"]
        SSM["SSM Parameter Store\nSecureString / KMS"]
        CW["CloudWatch Logs\n30-day retention"]
        CT["CloudTrail\nAudit all API calls"]
    end

    subgraph TFSTATE ["Terraform State"]
        S3["S3 Bucket\nencrypt=true + versioning"]
        DDB["DynamoDB\nState Lock"]
    end

    Internet --> R53
    R53 --> WAF
    WAF --> ALB
    ALB --> TASK1
    ALB --> TASK2
    TASK1 & TASK2 --> NAT
    TASK1 & TASK2 --> ECR
    TASK1 & TASK2 --> SSM
    TASK1 & TASK2 --> CW
    ASG -.->|scales| TASK1
    ASG -.->|scales| TASK2
    CW --> CT
    S3 --- DDB
```

**Key cloud decisions:**
- ECS tasks run in **private subnets** — no direct internet access
- ALB in **public subnets** with HTTPS only (TLS 1.3), HTTP → HTTPS redirect
- WAF frente al ALB — rate limiting y protección para API de pagos
- Route 53 para DNS — nunca exponer el DNS del ALB directamente
- NAT Gateways permiten tráfico saliente desde subnets privadas
- Auto Scaling — sube/baja tasks según CPU, sin intervención manual
- ECR — registry de imágenes dentro de la misma cuenta AWS
- Secrets en **SSM Parameter Store** (SecureString / KMS)
- CloudTrail — audit log de todas las llamadas a AWS APIs (SOC 2)
- Estado Terraform en **S3 + DynamoDB** por ambiente

---

## Vendor Extensibility Pattern

The vendor system uses the **strategy pattern** with a central registry.

### Interface

```go
type Vendor interface {
    ProcessTransfer(amount float64, txhash string) (map[string]interface{}, error)
}
```

### Registry

```go
var registry = map[string]Vendor{}

func Register(name string, v Vendor) { registry[name] = v }
func Get(name string) (Vendor, error) { ... }
```

### Adding vendorC

1. Create `api/vendors/vendor_c.go`
2. Implement the `Vendor` interface
3. Register in `init()`:

```go
package vendors

func init() { Register("vendorC", &VendorC{}) }

type VendorC struct{}

func (v *VendorC) ProcessTransfer(amount float64, txhash string) (map[string]interface{}, error) {
    return map[string]interface{}{"status": "processing"}, nil
}
```

**No other files need to change.** The handler, router, and registry pick it up automatically.

---

## TxHash Verification Flow

```
POST /transfer
    │
    ▼
Decode & validate request body
    │
    ▼
GET blockchain-mock:8081/validate/{txhash}
    │
    ├── "confirmed" ──► route to vendor module ──► return vendor response
    │
    └── "not found" ──► return 422 {"error": "not found"}
```

The blockchain mock service maintains a predefined list of valid txhashes. Anything outside that list returns `"not found"`.

Every txhash validation is:
1. **Logged** as a structured JSON entry (`event: txhash_validated`)
2. **Measured** via the `payments_txhash_confirmations_total` Prometheus counter

---

## Observability

| Signal | Tool | Metrics |
|---|---|---|
| Metrics | Prometheus + Grafana | `payments_requests_total`, `payments_request_duration_seconds`, `payments_txhash_confirmations_total` |
| Logs | Structured JSON → stdout | Every request, every txhash validation |
| Cloud logs | CloudWatch Logs | 30-day retention, streamed from ECS |

### DORA Metrics

| Metric | Implementation |
|---|---|
| Deployment Frequency | Each successful CI/CD run = 1 deployment |
| Lead Time | `commit.timestamp` → `deploy_time` computed in pipeline |
| Change Failure Rate | Post-deploy test pass/fail ratio per run |
| MTTR | Alerting via Prometheus → recovery tracked in incident runbook |
