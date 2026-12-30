---
page_title: "impulsecompute_regions Data Source - impulsecompute"
description: |-
  List available ImpulseCompute datacenter regions.
---

# impulsecompute_regions (Data Source)

Lists available ImpulseCompute bare-metal KVM regions.

## Example Usage

```hcl
data "impulsecompute_regions" "all" {}
```

## Schema

### Read-Only

- `regions` (List of Object) — Region entries containing `code`, `city`, and `status`.
