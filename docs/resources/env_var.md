---
page_title: "impulsecompute_env_var Resource - impulsecompute"
description: |-
  Manage environment variables and write-only sealed secrets in ImpulseCompute.
---

# impulsecompute_env_var (Resource)

Manages workspace or service-scoped environment variables and sealed secrets. Secret values are write-only and never echoed back by the API.

## Example Usage

```hcl
resource "impulsecompute_env_var" "db_url" {
  name   = "DATABASE_URL"
  value  = var.database_url
  secret = true
}
```

## Schema

### Required

- `name` (String) — Variable key name (forces replacement).
- `value` (String, Sensitive) — Variable or secret value.

### Optional

- `secret` (Boolean) — Store as a sealed write-only secret (default `false`).
- `scope` (String) — Optional service or slot scope.

### Read-Only

- `id` (String) — Composite identifier.
