---
page_title: "ImpulseCompute Provider"
description: |-
  Manage ImpulseCompute Firecracker KVM services, custom domains, persistent NVMe volumes, environment variables & secrets, egress firewall policies, and ephemeral GitHub Actions CI runner pools as code.
---

# ImpulseCompute Provider

The official **ImpulseCompute** Terraform Provider lets platform and DevOps teams manage hardware-isolated Firecracker KVM services, custom TLS domains, bare-metal NVMe volumes, sealed environment secrets, outbound egress firewall policies, and ephemeral GitHub Actions CI runner pools declaratively as code.

## Example Usage

```hcl
terraform {
  required_providers {
    impulsecompute = {
      source  = "ImpulseHosting/impulsecompute"
      version = "~> 0.3"
    }
  }
}

provider "impulsecompute" {
  # Reads IMPULSE_API_KEY from environment by default
}

data "impulsecompute_environment" "current" {}
data "impulsecompute_regions" "all" {}

resource "impulsecompute_firewall_policy" "api_egress" {
  name        = "api-egress"
  mode        = "allowlist"
  allow_hosts = ["api.stripe.com", "api.github.com"]
}

resource "impulsecompute_service" "api" {
  name            = "billing-api"
  kind            = "http"
  vcpu            = 1
  memory_mb       = 512
  port            = 8080
  min_instances   = 0
  max_instances   = 4
  firewall_policy = impulsecompute_firewall_policy.api_egress.name
}

resource "impulsecompute_domain" "api" {
  service  = impulsecompute_service.api.name
  hostname = "api.example.com"
}

resource "impulsecompute_volume" "data" {
  name    = "billing-data"
  size_gb = 20
}

resource "impulsecompute_env_var" "stripe_key" {
  name   = "STRIPE_API_KEY"
  value  = var.stripe_api_key
  secret = true
}

resource "impulsecompute_runner_pool" "ci" {
  name           = "prod-ci"
  scope          = "org"
  github_owner   = "acme-inc"
  default_size   = "4cpu"
  max_concurrent = 4
  region         = "dfw"
}
```

## Schema

### Optional

- `api_key` (String, Sensitive) — Scoped ImpulseCompute API key (`icompk_v1_...`). Defaults to `IMPULSE_API_KEY`.
- `api_base_url` (String) — Control Plane API base URL (default `https://api.impulsecompute.io/v1`). Defaults to `IMPULSE_API_URL`.

## Resources & Data Sources

- `impulsecompute_service` — HTTP workers, background workers, and function services
- `impulsecompute_domain` — Custom hostnames with automated ACME TLS verification
- `impulsecompute_volume` — Persistent bare-metal local NVMe volumes
- `impulsecompute_env_var` — Environment variables and write-only sealed secrets
- `impulsecompute_firewall_policy` — Host-enforced microVM egress firewall policies (`open`, `allowlist`, `none`)
- `impulsecompute_runner_pool` — Ephemeral Firecracker GitHub Actions CI runner pools
- `data.impulsecompute_environment` — Active workspace metadata, region, plan, and egress IPs
- `data.impulsecompute_regions` — Available compute datacenter regions
