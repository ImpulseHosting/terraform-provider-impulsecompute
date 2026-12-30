package provider

import (
	"context"
	"os"
	"strings"

	"github.com/ImpulseHosting/terraform-provider-impulsecompute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &ImpulseComputeProvider{}

type ImpulseComputeProvider struct {
	version string
}

type providerModel struct {
	APIKey     types.String `tfsdk:"api_key"`
	APIBaseURL types.String `tfsdk:"api_base_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ImpulseComputeProvider{version: version}
	}
}

func (p *ImpulseComputeProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "impulsecompute"
	resp.Version = p.version
}

func (p *ImpulseComputeProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage ImpulseCompute Firecracker services, custom domains, NVMe volumes, secrets, egress firewall policies, and GitHub Actions CI runner pools as code.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "ImpulseCompute environment API key (icompk_v1_...). May also be set via IMPULSE_COMPUTE_KEY or COMPUTE_API_KEY.",
				Optional:    true,
				Sensitive:   true,
			},
			"api_base_url": schema.StringAttribute{
				Description: "Optional ImpulseCompute API base URL (default: https://api.impulsecompute.io/v1). May also be set via IMPULSE_COMPUTE_API_URL.",
				Optional:    true,
			},
		},
	}
}

func (p *ImpulseComputeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiKey := strings.TrimSpace(os.Getenv("IMPULSE_COMPUTE_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("COMPUTE_API_KEY"))
	}
	if !cfg.APIKey.IsNull() && !cfg.APIKey.IsUnknown() {
		apiKey = strings.TrimSpace(cfg.APIKey.ValueString())
	}
	baseURL := strings.TrimSpace(os.Getenv("IMPULSE_COMPUTE_API_URL"))
	if !cfg.APIBaseURL.IsNull() && !cfg.APIBaseURL.IsUnknown() {
		baseURL = strings.TrimSpace(cfg.APIBaseURL.ValueString())
	}
	cl := client.New(apiKey, baseURL, p.version)
	resp.DataSourceData = cl
	resp.ResourceData = cl
}

func (p *ImpulseComputeProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewServiceResource,
		NewDomainResource,
		NewVolumeResource,
		NewEnvVarResource,
		NewFirewallPolicyResource,
		NewRunnerPoolResource,
	}
}

func (p *ImpulseComputeProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewEnvironmentDataSource,
		NewRegionsDataSource,
	}
}
