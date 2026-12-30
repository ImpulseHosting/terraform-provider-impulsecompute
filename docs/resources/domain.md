---
page_title: "impulsecompute_domain Resource - impulsecompute"
description: |-
  Attach a custom hostname with automated ACME TLS to an ImpulseCompute service.
---

# impulsecompute_domain (Resource)

Attaches a custom domain to an ImpulseCompute service and returns DNS verification details.

## Example Usage

```hcl
resource "impulsecompute_domain" "api" {
  service  = impulsecompute_service.web.name
  hostname = "api.example.com"
}
```

## Schema

### Required

- `service` (String) — Target service name or ID.
- `hostname` (String) — Custom FQDN to attach (forces replacement).

### Read-Only

- `id` (String) — Domain resource ID (`dom_...`).
- `state` (String) — Current DNS/TLS verification state.
