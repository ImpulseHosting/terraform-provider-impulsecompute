---
page_title: "impulsecompute_volume Resource - impulsecompute"
description: |-
  Provision a persistent bare-metal NVMe volume in ImpulseCompute.
---

# impulsecompute_volume (Resource)

Creates and resizes persistent bare-metal local NVMe volumes attachable to services and sandboxes.

## Example Usage

```hcl
resource "impulsecompute_volume" "uploads" {
  name    = "app-uploads"
  size_gb = 25
}
```

## Schema

### Required

- `name` (String) — Unique volume name (forces replacement).
- `size_gb` (Number) — Volume size in GiB (supports online growth).

### Optional

- `region` (String) — Target region code (defaults to workspace region, e.g. `dfw`).

### Read-Only

- `id` (String) — Volume ID (`vol_...`).
- `state` (String) — Provisioning state.
