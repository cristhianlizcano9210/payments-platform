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

```
Internet
    │
    ▼
┌───────────────────────────────────────────────────┐
│                     VPC                           │
│                                                   │
│  Public Subnets (2 AZs)                           │
│  ┌──────────────────────────────────────────┐     │
│  │  Application Load Balancer (HTTPS/443)   │     │
│  │  → HTTP/80 redirects to HTTPS            │     │
│  └──────────────────┬───────────────────────┘     │
│                     │                             │
│  Private Subnets (2 AZs)                          │
│  ┌──────────────────▼───────────────────────┐     │
│  │       ECS Fargate Service (2 tasks)      │     │
│  │       payments-api container :8080       │     │
│  └──────────────────┬───────────────────────┘     │
│                     │                             │
│  ┌──────────────────▼───────────────────────┐     │
│  │  SSM Parameter Store (secrets)           │     │
│  │  CloudWatch Logs (30-day retention)      │     │
│  └──────────────────────────────────────────┘     │
└───────────────────────────────────────────────────┘
```

**Key cloud decisions:**
- ECS tasks run in **private subnets** — no direct internet access
- ALB in **public subnets** with HTTPS only (TLS 1.3)
- HTTP → HTTPS redirect enforced at ALB level
- NAT Gateways allow outbound-only traffic from private subnets
- Secrets stored in **SSM Parameter Store** (SecureString / KMS encrypted)
- State stored in **S3 + DynamoDB locking** per environment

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
