---
page_title: "impulsecompute_environment Data Source - impulsecompute"
description: |-
  Read active ImpulseCompute workspace metadata, region, plan, and outbound egress IPs.
---

# impulsecompute_environment (Data Source)

Reads metadata for the authenticated ImpulseCompute environment.

## Example Usage

```hcl
data "impulsecompute_environment" "current" {}

output "egress_ips" {
  value = data.impulsecompute_environment.current.egress_ips
}
```

## Schema

### Read-Only

- `id` (String) — Environment ID (`env_...`).
- `name` (String) — Environment name.
- `region` (String) — Primary datacenter region code.
- `plan` (String) — Active subscription plan slug.
- `state` (String) — Environment status.
- `egress_ips` (List of String) — Static outbound IPv4 egress addresses for third-party allowlisting.
