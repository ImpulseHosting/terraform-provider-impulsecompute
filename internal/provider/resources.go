package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ImpulseHosting/terraform-provider-impulsecompute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func getClient(req resource.ConfigureRequest, resp *resource.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	cl, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return nil
	}
	return cl
}

// ============================================================================
// 1. impulsecompute_service
// ============================================================================

type serviceResource struct{ cl *client.Client }

func NewServiceResource() resource.Resource { return &serviceResource{} }

type serviceModel struct {
	ID             types.String  `tfsdk:"id"`
	Name           types.String  `tfsdk:"name"`
	Kind           types.String  `tfsdk:"kind"`
	VCPU           types.Float64 `tfsdk:"vcpu"`
	MemoryMB       types.Int64   `tfsdk:"memory_mb"`
	Port           types.Int64   `tfsdk:"port"`
	MinInstances   types.Int64   `tfsdk:"min_instances"`
	MaxInstances   types.Int64   `tfsdk:"max_instances"`
	FirewallPolicy types.String  `tfsdk:"firewall_policy"`
	URL            types.String  `tfsdk:"url"`
	StagingURL     types.String  `tfsdk:"staging_url"`
	State          types.String  `tfsdk:"state"`
}

func (r *serviceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service"
}

func (r *serviceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage a Firecracker HTTP worker, background worker, or function service.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":            schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"kind":            schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("http"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"vcpu":            schema.Float64Attribute{Optional: true, Computed: true, Default: float64default.StaticFloat64(1)},
			"memory_mb":       schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(512)},
			"port":            schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(8080)},
			"min_instances":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
			"max_instances":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
			"firewall_policy": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("open")},
			"url":             schema.StringAttribute{Computed: true},
			"staging_url":     schema.StringAttribute{Computed: true},
			"state":           schema.StringAttribute{Computed: true},
		},
	}
}

func (r *serviceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.cl = getClient(req, resp)
}

func (r *serviceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serviceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"name":            plan.Name.ValueString(),
		"kind":            plan.Kind.ValueString(),
		"firewall_policy": plan.FirewallPolicy.ValueString(),
		"runtime": map[string]any{
			"vcpu":      plan.VCPU.ValueFloat64(),
			"memory_mb": plan.MemoryMB.ValueInt64(),
			"port":      plan.Port.ValueInt64(),
		},
		"scaling": map[string]any{
			"min_instances": plan.MinInstances.ValueInt64(),
			"max_instances": plan.MaxInstances.ValueInt64(),
		},
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "POST", "/services", nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Create service failed", err.Error())
		return
	}
	applyServiceState(&plan, out)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state serviceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	err := r.cl.Do(ctx, "GET", "/services/"+url.PathEscape(state.ID.ValueString()), nil, nil, &out)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read service failed", err.Error())
		return
	}
	applyServiceState(&state, out)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *serviceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state serviceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"firewall_policy": plan.FirewallPolicy.ValueString(),
		"runtime": map[string]any{
			"vcpu":      plan.VCPU.ValueFloat64(),
			"memory_mb": plan.MemoryMB.ValueInt64(),
			"port":      plan.Port.ValueInt64(),
		},
		"scaling": map[string]any{
			"min_instances": plan.MinInstances.ValueInt64(),
			"max_instances": plan.MaxInstances.ValueInt64(),
		},
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "PATCH", "/services/"+url.PathEscape(state.ID.ValueString()), nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Update service failed", err.Error())
		return
	}
	plan.ID = state.ID
	applyServiceState(&plan, out)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serviceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state serviceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.cl.Do(ctx, "DELETE", "/services/"+url.PathEscape(state.ID.ValueString()), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete service failed", err.Error())
	}
}

func applyServiceState(m *serviceModel, raw map[string]any) {
	if id := strVal(raw["id"]); id != "" {
		m.ID = types.StringValue(id)
	}
	m.URL = types.StringValue(strVal(raw["url"]))
	m.StagingURL = types.StringValue(strVal(raw["staging_url"]))
	m.State = types.StringValue(strVal(raw["state"]))
}

// ============================================================================
// 2. impulsecompute_domain
// ============================================================================

type domainResource struct{ cl *client.Client }

func NewDomainResource() resource.Resource { return &domainResource{} }

type domainModel struct {
	ID       types.String `tfsdk:"id"`
	Hostname types.String `tfsdk:"hostname"`
	Service  types.String `tfsdk:"service"`
	State    types.String `tfsdk:"state"`
}

func (r *domainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *domainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Attach a custom domain with automated ACME TLS to an ImpulseCompute HTTP service.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"hostname": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"service":  schema.StringAttribute{Required: true},
			"state":    schema.StringAttribute{Computed: true},
		},
	}
}

func (r *domainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.cl = getClient(req, resp)
}

func (r *domainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan domainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "POST", "/domains", nil, map[string]any{"hostname": plan.Hostname.ValueString(), "service": plan.Service.ValueString()}, &out); err != nil {
		resp.Diagnostics.AddError("Create domain failed", err.Error())
		return
	}
	plan.ID = types.StringValue(strVal(out["id"]))
	plan.State = types.StringValue(strVal(out["state"]))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *domainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state domainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	err := r.cl.Do(ctx, "GET", "/domains/"+url.PathEscape(state.ID.ValueString()), nil, nil, &out)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read domain failed", err.Error())
		return
	}
	state.State = types.StringValue(strVal(out["state"]))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *domainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state domainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "PATCH", "/domains/"+url.PathEscape(state.ID.ValueString()), nil, map[string]any{"service": plan.Service.ValueString()}, &out); err != nil {
		resp.Diagnostics.AddError("Update domain failed", err.Error())
		return
	}
	plan.ID = state.ID
	plan.State = types.StringValue(strVal(out["state"]))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *domainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state domainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.cl.Do(ctx, "DELETE", "/domains/"+url.PathEscape(state.ID.ValueString()), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete domain failed", err.Error())
	}
}

// ============================================================================
// 3. impulsecompute_volume
// ============================================================================

type volumeResource struct{ cl *client.Client }

func NewVolumeResource() resource.Resource { return &volumeResource{} }

type volumeModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Region    types.String `tfsdk:"region"`
	SizeGB    types.Int64  `tfsdk:"size_gb"`
	MountPath types.String `tfsdk:"mount_path"`
	State     types.String `tfsdk:"state"`
}

func (r *volumeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_volume"
}

func (r *volumeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provision a persistent local NVMe ext4 block volume (1-100 GiB) in a Firecracker region.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":       schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"region":     schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("dfw"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"size_gb":    schema.Int64Attribute{Required: true},
			"mount_path": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("/data")},
			"state":      schema.StringAttribute{Computed: true},
		},
	}
}

func (r *volumeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.cl = getClient(req, resp)
}

func (r *volumeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan volumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	payload := map[string]any{
		"name":       plan.Name.ValueString(),
		"region":     plan.Region.ValueString(),
		"size_gb":    plan.SizeGB.ValueInt64(),
		"mount_path": plan.MountPath.ValueString(),
	}
	if err := r.cl.Do(ctx, "POST", "/volumes", nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Create volume failed", err.Error())
		return
	}
	plan.ID = types.StringValue(strVal(out["id"]))
	plan.State = types.StringValue(strVal(out["state"]))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *volumeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state volumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	err := r.cl.Do(ctx, "GET", "/volumes/"+url.PathEscape(state.ID.ValueString()), nil, nil, &out)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read volume failed", err.Error())
		return
	}
	state.State = types.StringValue(strVal(out["state"]))
	if sz := intVal(out["size_gb"]); sz > 0 {
		state.SizeGB = types.Int64Value(sz)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *volumeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state volumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "PATCH", "/volumes/"+url.PathEscape(state.ID.ValueString()), nil, map[string]any{"size_gb": plan.SizeGB.ValueInt64()}, &out); err != nil {
		resp.Diagnostics.AddError("Resize volume failed", err.Error())
		return
	}
	plan.ID = state.ID
	plan.State = types.StringValue(strVal(out["state"]))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *volumeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state volumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.cl.Do(ctx, "DELETE", "/volumes/"+url.PathEscape(state.ID.ValueString()), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete volume failed", err.Error())
	}
}

// ============================================================================
// 4. impulsecompute_env_var (plain, sealed secret, or Cloaked Secret)
// ============================================================================

type envVarResource struct{ cl *client.Client }

func NewEnvVarResource() resource.Resource { return &envVarResource{} }

type envVarModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Value        types.String `tfsdk:"value"`
	Secret       types.Bool   `tfsdk:"secret"`
	Scope        types.String `tfsdk:"scope"`
	AllowedHosts types.List   `tfsdk:"allowed_hosts"`
}

func (r *envVarResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_env_var"
}

func (r *envVarResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage an environment variable, sealed secret, or host-brokered Cloaked Secret (when allowed_hosts is set).",
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":          schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"value":         schema.StringAttribute{Required: true, Sensitive: true},
			"secret":        schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"scope":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"allowed_hosts": schema.ListAttribute{Optional: true, ElementType: types.StringType},
		},
	}
}

func (r *envVarResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.cl = getClient(req, resp)
}

func (r *envVarResource) putEnv(ctx context.Context, m *envVarModel) error {
	payload := map[string]any{
		"value":  m.Value.ValueString(),
		"secret": m.Secret.ValueBool(),
	}
	if s := m.Scope.ValueString(); s != "" {
		payload["scope"] = s
	}
	if !m.AllowedHosts.IsNull() && !m.AllowedHosts.IsUnknown() {
		var hosts []string
		_ = m.AllowedHosts.ElementsAs(ctx, &hosts, false)
		if len(hosts) > 0 {
			payload["cloak"] = map[string]any{"hosts": hosts}
		}
	}
	return r.cl.Do(ctx, "PUT", "/env/"+url.PathEscape(m.Name.ValueString()), nil, payload, nil)
}

func (r *envVarResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan envVarModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.putEnv(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Set env var failed", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.Scope.ValueString() + ":" + plan.Name.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *envVarResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state envVarModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q := url.Values{}
	if s := state.Scope.ValueString(); s != "" {
		q.Set("scope", s)
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "GET", "/env", q, nil, &out); err != nil {
		resp.Diagnostics.AddError("Read env vars failed", err.Error())
		return
	}
	items, _ := out["items"].([]any)
	found := false
	for _, it := range items {
		if m, ok := it.(map[string]any); ok && strVal(m["name"]) == state.Name.ValueString() {
			found = true
			break
		}
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *envVarResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state envVarModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.putEnv(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Update env var failed", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *envVarResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state envVarModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q := url.Values{}
	if s := state.Scope.ValueString(); s != "" {
		q.Set("scope", s)
	}
	if err := r.cl.Do(ctx, "DELETE", "/env/"+url.PathEscape(state.Name.ValueString()), q, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete env var failed", err.Error())
	}
}

// ============================================================================
// 5. impulsecompute_firewall_policy
// ============================================================================

type firewallPolicyResource struct{ cl *client.Client }

func NewFirewallPolicyResource() resource.Resource { return &firewallPolicyResource{} }

type firewallPolicyModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Mode       types.String `tfsdk:"mode"`
	AllowHosts types.List   `tfsdk:"allow_hosts"`
	Revision   types.String `tfsdk:"revision"`
}

func (r *firewallPolicyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_policy"
}

func (r *firewallPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Define a custom outbound egress firewall policy enforced host-side per microVM.",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":        schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"mode":        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("allowlist"), Description: "Policy mode: open, allowlist, or none."},
			"allow_hosts": schema.ListAttribute{Optional: true, ElementType: types.StringType, Description: "Allowed egress hostnames or IPv4:port entries when mode is allowlist."},
			"revision":    schema.StringAttribute{Computed: true, Description: "Server revision token used for optimistic concurrency on updates."},
		},
	}
}

func (r *firewallPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.cl = getClient(req, resp)
}

func (r *firewallPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan firewallPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var allow []string
	if !plan.AllowHosts.IsNull() && !plan.AllowHosts.IsUnknown() {
		_ = plan.AllowHosts.ElementsAs(ctx, &allow, false)
	}
	payload := map[string]any{
		"name": plan.Name.ValueString(),
		"mode": plan.Mode.ValueString(),
	}
	if len(allow) > 0 {
		payload["allow"] = allow
	}
	var out struct {
		Name     string `json:"name"`
		Mode     string `json:"mode"`
		Revision string `json:"revision"`
	}
	if err := r.cl.Do(ctx, "POST", "/firewall-policies", nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Create firewall policy failed", err.Error())
		return
	}
	plan.ID = plan.Name
	if out.Mode != "" {
		plan.Mode = types.StringValue(out.Mode)
	}
	plan.Revision = types.StringValue(out.Revision)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *firewallPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state firewallPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Name     string `json:"name"`
		Mode     string `json:"mode"`
		Revision string `json:"revision"`
	}
	err := r.cl.Do(ctx, "GET", "/firewall-policies/"+url.PathEscape(state.Name.ValueString()), nil, nil, &out)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read firewall policy failed", err.Error())
		return
	}
	if out.Mode != "" {
		state.Mode = types.StringValue(out.Mode)
	}
	state.Revision = types.StringValue(out.Revision)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *firewallPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state firewallPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var allow []string
	if !plan.AllowHosts.IsNull() && !plan.AllowHosts.IsUnknown() {
		_ = plan.AllowHosts.ElementsAs(ctx, &allow, false)
	}
	payload := map[string]any{
		"name": plan.Name.ValueString(),
		"mode": plan.Mode.ValueString(),
	}
	if len(allow) > 0 {
		payload["allow"] = allow
	}
	var out struct {
		Name     string `json:"name"`
		Mode     string `json:"mode"`
		Revision string `json:"revision"`
	}
	if err := r.cl.Do(ctx, "PUT", "/firewall-policies/"+url.PathEscape(plan.Name.ValueString()), nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Update firewall policy failed", err.Error())
		return
	}
	plan.ID = state.ID
	if out.Mode != "" {
		plan.Mode = types.StringValue(out.Mode)
	}
	plan.Revision = types.StringValue(out.Revision)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *firewallPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state firewallPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.cl.Do(ctx, "DELETE", "/firewall-policies/"+url.PathEscape(state.Name.ValueString()), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete firewall policy failed", err.Error())
	}
}

// ============================================================================
// 6. impulsecompute_runner_pool
// ============================================================================

type runnerPoolResource struct{ cl *client.Client }

func NewRunnerPoolResource() resource.Resource { return &runnerPoolResource{} }

type runnerPoolModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Scope            types.String `tfsdk:"scope"`
	Target           types.String `tfsdk:"target"`
	Region           types.String `tfsdk:"region"`
	DefaultSize      types.String `tfsdk:"default_size"`
	MaxConcurrent    types.Int64  `tfsdk:"max_concurrent"`
	TimeoutMinutes   types.Int64  `tfsdk:"timeout_minutes"`
	ScratchGB        types.Int64  `tfsdk:"scratch_gb"`
	CacheVolumeID    types.String `tfsdk:"cache_volume_id"`
	FirewallPolicy   types.String `tfsdk:"firewall_policy"`
	AllowPublicForks types.Bool   `tfsdk:"allow_public_forks"`
	AlertOnFailure   types.Bool   `tfsdk:"alert_on_failure"`
	Enabled          types.Bool   `tfsdk:"enabled"`
	GitHubToken      types.String `tfsdk:"github_token"`
	WebhookURL       types.String `tfsdk:"webhook_url"`
	WebhookSecret    types.String `tfsdk:"webhook_secret"`
}

func (r *runnerPoolResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_runner_pool"
}

func (r *runnerPoolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage an ephemeral Firecracker GitHub Actions CI runner pool.",
		Attributes: map[string]schema.Attribute{
			"id":                 schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":               schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"scope":              schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("repo"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"target":             schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"region":             schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("dfw")},
			"default_size":       schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("4cpu")},
			"max_concurrent":     schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(2)},
			"timeout_minutes":    schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(60)},
			"scratch_gb":         schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(20)},
			"cache_volume_id":    schema.StringAttribute{Optional: true},
			"firewall_policy":    schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("open")},
			"allow_public_forks": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"alert_on_failure":   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"enabled":            schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"github_token":       schema.StringAttribute{Optional: true, Sensitive: true},
			"webhook_url":        schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"webhook_secret":     schema.StringAttribute{Computed: true, Sensitive: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func (r *runnerPoolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.cl = getClient(req, resp)
}

func (r *runnerPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan runnerPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"name":               plan.Name.ValueString(),
		"provider":           "github",
		"scope":              plan.Scope.ValueString(),
		"target":             plan.Target.ValueString(),
		"region":             plan.Region.ValueString(),
		"default_size":       plan.DefaultSize.ValueString(),
		"max_concurrent":     plan.MaxConcurrent.ValueInt64(),
		"timeout_minutes":    plan.TimeoutMinutes.ValueInt64(),
		"scratch_gb":         plan.ScratchGB.ValueInt64(),
		"firewall_policy":    plan.FirewallPolicy.ValueString(),
		"allow_public_forks": plan.AllowPublicForks.ValueBool(),
		"alert_on_failure":   plan.AlertOnFailure.ValueBool(),
		"enabled":            plan.Enabled.ValueBool(),
	}
	if !plan.CacheVolumeID.IsNull() && !plan.CacheVolumeID.IsUnknown() {
		payload["cache_volume_id"] = plan.CacheVolumeID.ValueString()
	}
	if !plan.GitHubToken.IsNull() && !plan.GitHubToken.IsUnknown() {
		payload["github_token"] = plan.GitHubToken.ValueString()
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "POST", "/runners/pools", nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Create CI runner pool failed", err.Error())
		return
	}
	plan.ID = types.StringValue(strVal(out["id"]))
	plan.WebhookURL = types.StringValue(strVal(out["webhook_url"]))
	plan.WebhookSecret = types.StringValue(strVal(out["webhook_secret"]))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *runnerPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state runnerPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out map[string]any
	err := r.cl.Do(ctx, "GET", "/runners/pools/"+url.PathEscape(state.ID.ValueString()), nil, nil, &out)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read CI runner pool failed", err.Error())
		return
	}
	if u := strVal(out["webhook_url"]); u != "" {
		state.WebhookURL = types.StringValue(u)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *runnerPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state runnerPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"region":             plan.Region.ValueString(),
		"default_size":       plan.DefaultSize.ValueString(),
		"max_concurrent":     plan.MaxConcurrent.ValueInt64(),
		"timeout_minutes":    plan.TimeoutMinutes.ValueInt64(),
		"scratch_gb":         plan.ScratchGB.ValueInt64(),
		"firewall_policy":    plan.FirewallPolicy.ValueString(),
		"allow_public_forks": plan.AllowPublicForks.ValueBool(),
		"alert_on_failure":   plan.AlertOnFailure.ValueBool(),
		"enabled":            plan.Enabled.ValueBool(),
	}
	if !plan.CacheVolumeID.IsNull() && !plan.CacheVolumeID.IsUnknown() {
		payload["cache_volume_id"] = plan.CacheVolumeID.ValueString()
	}
	if !plan.GitHubToken.IsNull() && !plan.GitHubToken.IsUnknown() {
		payload["github_token"] = plan.GitHubToken.ValueString()
	}
	var out map[string]any
	if err := r.cl.Do(ctx, "PATCH", "/runners/pools/"+url.PathEscape(state.ID.ValueString()), nil, payload, &out); err != nil {
		resp.Diagnostics.AddError("Update CI runner pool failed", err.Error())
		return
	}
	plan.ID = state.ID
	plan.WebhookURL = state.WebhookURL
	plan.WebhookSecret = state.WebhookSecret
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *runnerPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state runnerPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.cl.Do(ctx, "DELETE", "/runners/pools/"+url.PathEscape(state.ID.ValueString()), nil, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Delete CI runner pool failed", err.Error())
	}
}
