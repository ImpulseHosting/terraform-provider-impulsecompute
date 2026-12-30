package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ImpulseHosting/terraform-provider-impulsecompute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ---- data.impulsecompute_environment ----

type environmentDataSource struct{ cl *client.Client }

func NewEnvironmentDataSource() datasource.DataSource { return &environmentDataSource{} }

type environmentDataModel struct {
	ID                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Plan                 types.String `tfsdk:"plan"`
	Region               types.String `tfsdk:"region"`
	State                types.String `tfsdk:"state"`
	CIRunnerConcurrency  types.Int64  `tfsdk:"ci_runner_concurrency"`
	CIRunnerMinutesMonth types.Int64  `tfsdk:"ci_runner_minutes_month"`
	CIRunnerMaxVCPU      types.Int64  `tfsdk:"ci_runner_max_vcpu"`
}

func (d *environmentDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_environment"
}

func (d *environmentDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Inspect the authenticated ImpulseCompute workspace environment, active plan, and dedicated CI runner quotas.",
		Attributes: map[string]schema.Attribute{
			"id":                      schema.StringAttribute{Computed: true},
			"name":                    schema.StringAttribute{Computed: true},
			"plan":                    schema.StringAttribute{Computed: true},
			"region":                  schema.StringAttribute{Computed: true},
			"state":                   schema.StringAttribute{Computed: true},
			"ci_runner_concurrency":   schema.Int64Attribute{Computed: true},
			"ci_runner_minutes_month": schema.Int64Attribute{Computed: true},
			"ci_runner_max_vcpu":      schema.Int64Attribute{Computed: true},
		},
	}
}

func (d *environmentDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cl, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.cl = cl
}

func (d *environmentDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var raw map[string]any
	if err := d.cl.Do(ctx, "GET", "/environment", nil, nil, &raw); err != nil {
		resp.Diagnostics.AddError("Failed to read ImpulseCompute environment", err.Error())
		return
	}
	lims, _ := raw["limits"].(map[string]any)
	state := environmentDataModel{
		ID:                   types.StringValue(strVal(raw["id"])),
		Name:                 types.StringValue(strVal(raw["name"])),
		Plan:                 types.StringValue(strVal(raw["plan"])),
		Region:               types.StringValue(strVal(raw["region"])),
		State:                types.StringValue(strVal(raw["state"])),
		CIRunnerConcurrency:  types.Int64Value(intVal(lims["ci_runner_concurrency"])),
		CIRunnerMinutesMonth: types.Int64Value(intVal(lims["ci_runner_minutes_month"])),
		CIRunnerMaxVCPU:      types.Int64Value(intVal(lims["ci_runner_max_vcpu"])),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// ---- data.impulsecompute_regions ----

type regionsDataSource struct{ cl *client.Client }

func NewRegionsDataSource() datasource.DataSource { return &regionsDataSource{} }

type regionsDataModel struct {
	ID      types.String `tfsdk:"id"`
	Regions types.List   `tfsdk:"regions"`
}

func (d *regionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_regions"
}

func (d *regionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "List active Firecracker bare-metal regions available to the workspace.",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true},
			"regions": schema.ListAttribute{Computed: true, ElementType: types.StringType},
		},
	}
}

func (d *regionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cl, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.cl = cl
}

func (d *regionsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var raw map[string]any
	if err := d.cl.Do(ctx, "GET", "/regions", url.Values{}, nil, &raw); err != nil {
		resp.Diagnostics.AddError("Failed to read ImpulseCompute regions", err.Error())
		return
	}
	items, _ := raw["items"].([]any)
	codes := make([]string, 0, len(items))
	for _, it := range items {
		if m, ok := it.(map[string]any); ok {
			if code := strVal(m["code"]); code != "" {
				codes = append(codes, code)
			}
		}
	}
	listVal, diags := types.ListValueFrom(ctx, types.StringType, codes)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state := regionsDataModel{ID: types.StringValue("regions"), Regions: listVal}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func strVal(v any) string {
	s, _ := v.(string)
	return s
}

func intVal(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}
