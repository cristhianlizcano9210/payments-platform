# Payments Platform

Cross-border payments API (USDC → COP) — Take-Home Test submission.

## Quick Start

### Prerequisites

- Docker Desktop
- Go 1.22+
- Terraform 1.5+ (for IaC review only)

### Run locally

```bash
docker compose up --build
```

Services:

| Service | URL |
|---|---|
| Payments API | http://localhost:8080 |
| Blockchain mock | http://localhost:8081 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 (admin/admin) |

### Test the API

```bash
# Valid txhash + vendorA → success
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount":100,"vendor":"vendorA","txhash":"0xabc123"}'

# Valid txhash + vendorB → pending
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount":50,"vendor":"vendorB","txhash":"0xdef456"}'

# Invalid txhash → not found
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount":100,"vendor":"vendorA","txhash":"0xinvalid"}'
```

### Valid txhashes (mock blockchain)

`0xabc123`, `0xdef456`, `0x111111`, `0x222222`, `0x333333`

### Run unit tests

```bash
cd api && go test ./... -v
```

### Run post-deploy integration tests

```bash
# (requires the stack to be running)
API_URL=http://localhost:8080 bash tests/post_deploy_test.sh
```

---

## Adding a new vendor

1. Create `api/vendors/vendor_c.go`
2. Implement the `Vendor` interface and register:

```go
package vendors

func init() { Register("vendorC", &VendorC{}) }

type VendorC struct{}

func (v *VendorC) ProcessTransfer(amount float64, txhash string) (map[string]interface{}, error) {
    return map[string]interface{}{"status": "processing"}, nil
}
```

No other changes needed.

---

## Project structure

```
payments-platform/
├── api/                    # Go API (vendor registry pattern)
├── blockchain-mock/        # Mock blockchain validator service
├── terraform/              # AWS IaC (ECS Fargate, VPC, ALB, SSM)
├── prometheus/             # Prometheus config
├── grafana/                # Grafana dashboards + provisioning
├── tests/                  # Post-deploy integration tests
├── .github/workflows/      # CI/CD pipeline
├── ARCHITECTURE.md
├── SOC2.md
└── README.md
```

---

## Documentation

- [ARCHITECTURE.md](./ARCHITECTURE.md) — infra design, vendor pattern, txhash flow
- [SOC2.md](./SOC2.md) — SOC 2 alignment (access control, encryption, audit logging)
