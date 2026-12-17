package provider

// Hand-written (not generated): TrueNAS services have no create/delete; a
// service is identified by name, "enable" is service.update and "running" is
// service.control START/STOP (a job). Registered via generator config
// manual_resources so provider.go regeneration keeps it.

import (
	"context"
	"fmt"

	"github.com/bmanojlovic/terraform-provider-truenas/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ServiceResource struct {
	client *client.Client
}

type ServiceResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Service      types.String `tfsdk:"service"`
	Enable       types.Bool   `tfsdk:"enable"`
	Running      types.Bool   `tfsdk:"running"`
	StopOnDelete types.Bool   `tfsdk:"stop_on_delete"`
	State        types.String `tfsdk:"state"`
}

func NewServiceResource() resource.Resource {
	return &ServiceResource{}
}

func (r *ServiceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service"
}

func (r *ServiceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Start-on-boot and running state of a TrueNAS service (nfs, cifs, ssh, nvmet, iscsitarget, ...). The service always exists; destroying this resource only stops and disables it when `stop_on_delete` is true.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "Service name.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"service": schema.StringAttribute{Required: true, MarkdownDescription: "Service name as in `service.query` (e.g. `nvmet`).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"enable":         schema.BoolAttribute{Required: true, MarkdownDescription: "Start the service on boot."},
			"running":        schema.BoolAttribute{Required: true, MarkdownDescription: "Keep the service running (START/STOP)."},
			"stop_on_delete": schema.BoolAttribute{Optional: true, MarkdownDescription: "On destroy, stop the service and disable it on boot. Default false: destroy only forgets it."},
			"state":          schema.StringAttribute{Computed: true, MarkdownDescription: "State reported by TrueNAS (RUNNING, STOPPED, ...)."},
		},
	}
}

func (r *ServiceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "Expected *client.Client")
		return
	}
	r.client = c
}

// query returns (enable, state, found).
func (r *ServiceResource) query(name string) (bool, string, bool, error) {
	res, err := r.client.Call("service.query", []interface{}{
		[]interface{}{[]interface{}{"service", "=", name}},
		map[string]interface{}{},
	})
	if err != nil {
		return false, "", false, err
	}
	list, ok := res.([]interface{})
	if !ok || len(list) == 0 {
		return false, "", false, nil
	}
	m, ok := list[0].(map[string]interface{})
	if !ok {
		return false, "", false, fmt.Errorf("unexpected service.query result %T", list[0])
	}
	enable, _ := m["enable"].(bool)
	state, _ := m["state"].(string)
	return enable, state, true, nil
}

func (r *ServiceResource) apply(data *ServiceResourceModel) error {
	name := data.Service.ValueString()
	if _, err := r.client.Call("service.update", []interface{}{name, map[string]interface{}{"enable": data.Enable.ValueBool()}}); err != nil {
		return err
	}
	_, state, found, err := r.query(name)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("service %q not found", name)
	}
	want := data.Running.ValueBool()
	if want != (state == "RUNNING") {
		verb := "STOP"
		if want {
			verb = "START"
		}
		if _, err := r.client.CallWithJob("service.control", []interface{}{verb, name, map[string]interface{}{"silent": false}}); err != nil {
			return err
		}
	}
	return r.refresh(data)
}

func (r *ServiceResource) refresh(data *ServiceResourceModel) error {
	name := data.Service.ValueString()
	enable, state, found, err := r.query(name)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("service %q not found", name)
	}
	data.ID = types.StringValue(name)
	data.Enable = types.BoolValue(enable)
	data.Running = types.BoolValue(state == "RUNNING")
	data.State = types.StringValue(state)
	return nil
}

func (r *ServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(&data); err != nil {
		resp.Diagnostics.AddError("Service Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.Service.IsNull() || data.Service.ValueString() == "" {
		data.Service = data.ID
	}
	if err := r.refresh(&data); err != nil {
		resp.Diagnostics.AddError("Service Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(&data); err != nil {
		resp.Diagnostics.AddError("Service Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !data.StopOnDelete.ValueBool() {
		return
	}
	data.Enable = types.BoolValue(false)
	data.Running = types.BoolValue(false)
	if err := r.apply(&data); err != nil {
		resp.Diagnostics.AddError("Service Error", err.Error())
	}
}

func (r *ServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}
