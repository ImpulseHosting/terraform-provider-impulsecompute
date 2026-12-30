---
page_title: "impulsecompute_runner_pool Resource - impulsecompute"
description: |-
  Configure an ephemeral Firecracker GitHub Actions CI runner pool.
---

# impulsecompute_runner_pool (Resource)

Provisions a repository- or organization-scoped GitHub Actions self-hosted runner pool backed by ephemeral single-job Firecracker KVM microVMs with native Docker + BuildKit.

## Example Usage

```hcl
resource "impulsecompute_runner_pool" "org_ci" {
  name           = "acme-ci"
  scope          = "org"
  github_owner   = "acme-inc"
  default_size   = "4cpu"
  max_concurrent = 4
  region         = "dfw"
}
```

## Schema

### Required

- `name` (String) — Pool display name.
- `scope` (String) — GitHub scope: `repo` or `org`.
- `github_owner` (String) — GitHub organization or user login.

### Optional

- `github_repo` (String) — Repository name (required when `scope = "repo"`).
- `default_size` (String) — Default microVM runner size (`2cpu`, `4cpu`, `8cpu`, `16cpu`).
- `max_concurrent` (Number) — Pool concurrency ceiling (bounded by workspace quota).
- `region` (String) — Target region code (e.g. `dfw`).

### Read-Only

- `id` (String) — Runner pool ID (`rnp_...`).
- `state` (String) — Pool state.
