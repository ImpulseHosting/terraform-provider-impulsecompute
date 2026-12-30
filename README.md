# Terraform Provider for ImpulseCompute

Official HashiCorp Terraform Provider (Protocol `6.0`) for **[ImpulseCompute](https://impulsecompute.io)** — manage Firecracker services, custom domains (ACME TLS), local NVMe volumes, sealed/Cloaked Secrets, egress firewall policies, and ephemeral GitHub Actions CI runner pools as code.

## Provider Configuration

```hcl
terraform {
  required_providers {
    impulsecompute = {
      source  = "ImpulseHosting/impulsecompute"
      version = "~> 0.3.0"
    }
  }
}

provider "impulsecompute" {
  # Or set IMPULSE_COMPUTE_KEY / COMPUTE_API_KEY in the environment
  api_key = var.impulse_compute_key
}
```

## Example Usage

```hcl
data "impulsecompute_environment" "current" {}

resource "impulsecompute_volume" "ci_cache" {
  name       = "build-cache"
  region     = "dfw"
  size_gb    = 20
  mount_path = "/cache"
}

resource "impulsecompute_service" "api" {
  name            = "billing-api"
  kind            = "http"
  vcpu            = 1
  memory_mb       = 512
  port            = 8080
  min_instances   = 1
  max_instances   = 3
  firewall_policy = "open"
}

resource "impulsecompute_domain" "api" {
  hostname = "api.example.com"
  service  = impulsecompute_service.api.name
}

resource "impulsecompute_runner_pool" "ci" {
  name            = "main-repo-ci"
  scope           = "repo"
  target          = "acme/platform"
  region          = "dfw"
  default_size    = "4cpu"
  max_concurrent  = 4
  cache_volume_id = impulsecompute_volume.ci_cache.id
  github_token    = var.github_runner_pat
}
```

## Resources & Data Sources

- **Resources (6):** `impulsecompute_service`, `impulsecompute_domain`, `impulsecompute_volume`, `impulsecompute_env_var`, `impulsecompute_firewall_policy`, `impulsecompute_runner_pool`
- **Data Sources (2):** `data.impulsecompute_environment`, `data.impulsecompute_regions`
