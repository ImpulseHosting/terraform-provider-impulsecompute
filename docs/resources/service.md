---
page_title: "impulsecompute_service Resource - impulsecompute"
description: |-
  Manage an ImpulseCompute Firecracker microVM service (HTTP worker, background worker, or function).
---

# impulsecompute_service (Resource)

Manages an ImpulseCompute service running inside hardware-isolated Firecracker KVM microVMs.

## Example Usage

```hcl
resource "impulsecompute_service" "web" {
  name          = "web-api"
  kind          = "http"
  vcpu          = 1
  memory_mb     = 512
  port          = 8080
  min_instances = 0
  max_instances = 5
}
```

## Schema

### Required

- `name` (String) — Unique service name within the workspace (forces replacement on change).

### Optional

- `kind` (String) — Service kind: `http` (default), `worker`, or `function`.
- `vcpu` (Number) — vCPU allocation per microVM instance (default `0.5`).
- `memory_mb` (Number) — Memory allocation in MiB (default `256`).
- `port` (Number) — HTTP listening port for `http` services (default `8080`).
- `min_instances` (Number) — Minimum awake instances (`0` enables scale-to-zero).
- `max_instances` (Number) — Maximum concurrent instances.
- `idle_suspend` (String) — Idle duration before snapshot suspend (e.g. `5m`).
- `firewall_policy` (String) — Attached egress firewall policy name (`open`, `none`, or custom policy).

### Read-Only

- `id` (String) — Service ID (`srv_...`).
- `url` (String) — Managed HTTPS endpoint URL.
