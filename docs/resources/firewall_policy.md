---
page_title: "impulsecompute_firewall_policy Resource - impulsecompute"
description: |-
  Define a custom outbound egress firewall policy enforced host-side per Firecracker microVM.
---

# impulsecompute_firewall_policy (Resource)

Creates and manages custom outbound egress firewall policies enforced at the host tap interface for every microVM.

## Example Usage

```hcl
resource "impulsecompute_firewall_policy" "restricted" {
  name        = "payment-egress"
  mode        = "allowlist"
  allow_hosts = ["api.stripe.com", "hooks.slack.com"]
}
```

## Schema

### Required

- `name` (String) — Unique policy name (cannot be built-in `open`, `none`, or `allowlist`).

### Optional

- `mode` (String) — Egress mode: `allowlist` (default), `open`, or `none`.
- `allow_hosts` (List of String) — Allowed hostnames (e.g. `api.github.com`, `*.example.com`) or public `IPv4:port` entries when `mode = "allowlist"`.

### Read-Only

- `id` (String) — Policy name identifier.
- `revision` (String) — Current policy revision token.
