package provider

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
	"strconv"
	"strings"
)

type NvmetSubsysResource struct {
	client *client.Client
}

type NvmetSubsysResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Subnqn       types.String `tfsdk:"subnqn"`
	AllowAnyHost types.Bool   `tfsdk:"allow_any_host"`
	PiEnable     types.Bool   `tfsdk:"pi_enable"`
	QidMax       types.Int64  `tfsdk:"qid_max"`
	IeeeOui      types.String `tfsdk:"ieee_oui"`
	Ana          types.Bool   `tfsdk:"ana"`
}

func buildNvmetSubsysCreateParams(ctx context.Context, data *NvmetSubsysResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Name.IsNull() && !data.Name.IsUnknown() {
		params["name"] = data.Name.ValueString()
	}
	if !data.Subnqn.IsNull() && !data.Subnqn.IsUnknown() {
		params["subnqn"] = data.Subnqn.ValueString()
	}
	if !data.AllowAnyHost.IsNull() && !data.AllowAnyHost.IsUnknown() {
		params["allow_any_host"] = data.AllowAnyHost.ValueBool()
	}
	if !data.PiEnable.IsNull() && !data.PiEnable.IsUnknown() {
		params["pi_enable"] = data.PiEnable.ValueBool()
	}
	if !data.QidMax.IsNull() && !data.QidMax.IsUnknown() {
		params["qid_max"] = data.QidMax.ValueInt64()
	}
	if !data.IeeeOui.IsNull() && !data.IeeeOui.IsUnknown() {
		params["ieee_oui"] = data.IeeeOui.ValueString()
	}
	if !data.Ana.IsNull() && !data.Ana.IsUnknown() {
		params["ana"] = data.Ana.ValueBool()
	}
	return params, nil
}

func buildNvmetSubsysUpdateParams(ctx context.Context, data *NvmetSubsysResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Name.IsNull() && !data.Name.IsUnknown() {
		params["name"] = data.Name.ValueString()
	}
	if !data.Subnqn.IsNull() && !data.Subnqn.IsUnknown() {
		params["subnqn"] = data.Subnqn.ValueString()
	}
	if !data.AllowAnyHost.IsNull() && !data.AllowAnyHost.IsUnknown() {
		params["allow_any_host"] = data.AllowAnyHost.ValueBool()
	}
	if !data.PiEnable.IsNull() && !data.PiEnable.IsUnknown() {
		params["pi_enable"] = data.PiEnable.ValueBool()
	}
	if !data.QidMax.IsNull() && !data.QidMax.IsUnknown() {
		params["qid_max"] = data.QidMax.ValueInt64()
	}
	if !data.IeeeOui.IsNull() && !data.IeeeOui.IsUnknown() {
		params["ieee_oui"] = data.IeeeOui.ValueString()
	}
	if !data.Ana.IsNull() && !data.Ana.IsUnknown() {
		params["ana"] = data.Ana.ValueBool()
	}
	return params, nil
}

func NewNvmetSubsysResource() resource.Resource {
	return &NvmetSubsysResource{}
}

func (r *NvmetSubsysResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_nvmet_subsys"
}

func (r *NvmetSubsysResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *NvmetSubsysResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a NVMe target subsystem (`subsys`).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Human readable name for the subsystem.  If `subnqn` is not provided on creation, then this name will",
			},
			"subnqn": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "NVMe Qualified Name (NQN) for the subsystem.  Must be a valid NQN format if provided.",
			},
			"allow_any_host": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Any host can access the storage associated with this subsystem (i.e. no access control).",
			},
			"pi_enable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enable Protection Information (PI) for data integrity checking.",
			},
			"qid_max": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum number of queue IDs allowed for this subsystem.",
			},
			"ieee_oui": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "IEEE Organizationally Unique Identifier for the subsystem.",
			},
			"ana": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "If set to either `True` or `False`, then *override* the global `ana` setting from `nvmet.global.conf",
			},
		},
	}
}

func (r *NvmetSubsysResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "Expected *client.Client")
		return
	}
	r.client = client
}

func (r *NvmetSubsysResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NvmetSubsysResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildNvmetSubsysCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("nvmet.subsys.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create nvmet_subsys: %s", err))
		return
	}

	// Extract ID from result
	if resultMap, ok := result.(map[string]interface{}); ok {
		if id, exists := resultMap["id"]; exists && id != nil {
			data.ID = types.StringValue(fmt.Sprintf("%v", id))
		}
	}

	// Validate ID was set
	if data.ID.IsNull() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError("Create Error", "API did not return a valid ID")
		return
	}

	// Read back to populate computed fields
	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}
	result, err = r.client.Call("nvmet.subsys.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back nvmet_subsys: %s", err))
		return
	}
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		resp.Diagnostics.AddError("Parse Error", "Failed to parse API response")
		return
	}

	if v, ok := resultMap["id"]; ok && v != nil {
		data.ID = types.StringValue(fmt.Sprintf("%v", v))
	}
	if v, ok := resultMap["name"]; ok {
		switch val := v.(type) {
		case string:
			data.Name = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Name = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Name = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["subnqn"]; ok {
		if v == nil {
			data.Subnqn = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Subnqn = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Subnqn = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Subnqn = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["pi_enable"]; ok {
		if v == nil {
			data.PiEnable = types.BoolNull()
		} else {
			if bv, ok := v.(bool); ok {
				data.PiEnable = types.BoolValue(bv)
			}
		}
	}
	if v, ok := resultMap["qid_max"]; ok {
		if v == nil {
			data.QidMax = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.QidMax = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.QidMax = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["ieee_oui"]; ok {
		if v == nil {
			data.IeeeOui = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.IeeeOui = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.IeeeOui = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.IeeeOui = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["ana"]; ok {
		if v == nil {
			data.Ana = types.BoolNull()
		} else {
			if bv, ok := v.(bool); ok {
				data.Ana = types.BoolValue(bv)
			}
		}
	}
	if !data.AllowAnyHost.IsNull() && !data.AllowAnyHost.IsUnknown() {
		if v, ok := resultMap["allow_any_host"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowAnyHost = types.BoolValue(bv)
			}
		}
	}
	if data.Subnqn.IsUnknown() {
		data.Subnqn = types.StringNull()
	}
	if data.AllowAnyHost.IsUnknown() {
		data.AllowAnyHost = types.BoolNull()
	}
	if data.PiEnable.IsUnknown() {
		data.PiEnable = types.BoolNull()
	}
	if data.QidMax.IsUnknown() {
		data.QidMax = types.Int64Null()
	}
	if data.IeeeOui.IsUnknown() {
		data.IeeeOui = types.StringNull()
	}
	if data.Ana.IsUnknown() {
		data.Ana = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvmetSubsysResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NvmetSubsysResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var id interface{}
	var err error
	id, err = strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	result, err := r.client.Call("nvmet.subsys.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read nvmet_subsys: %s", err))
		return
	}

	// Map result back to state
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		resp.Diagnostics.AddError("Parse Error", "Failed to parse API response")
		return
	}

	if v, ok := resultMap["id"]; ok && v != nil {
		data.ID = types.StringValue(fmt.Sprintf("%v", v))
	}
	isImportRead := data.Name.IsNull() && data.Subnqn.IsNull() && data.AllowAnyHost.IsNull() && data.PiEnable.IsNull() && data.QidMax.IsNull() && data.IeeeOui.IsNull() && data.Ana.IsNull()
	if v, ok := resultMap["name"]; ok {
		switch val := v.(type) {
		case string:
			data.Name = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Name = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Name = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["subnqn"]; ok {
		if v == nil {
			data.Subnqn = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Subnqn = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Subnqn = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Subnqn = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["pi_enable"]; ok {
		if v == nil {
			data.PiEnable = types.BoolNull()
		} else {
			if bv, ok := v.(bool); ok {
				data.PiEnable = types.BoolValue(bv)
			}
		}
	}
	if v, ok := resultMap["qid_max"]; ok {
		if v == nil {
			data.QidMax = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.QidMax = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.QidMax = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["ieee_oui"]; ok {
		if v == nil {
			data.IeeeOui = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.IeeeOui = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.IeeeOui = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.IeeeOui = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["ana"]; ok {
		if v == nil {
			data.Ana = types.BoolNull()
		} else {
			if bv, ok := v.(bool); ok {
				data.Ana = types.BoolValue(bv)
			}
		}
	}
	if (!data.AllowAnyHost.IsNull() && !data.AllowAnyHost.IsUnknown()) || isImportRead {
		if v, ok := resultMap["allow_any_host"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowAnyHost = types.BoolValue(bv)
			}
		}
	}
	if data.Subnqn.IsUnknown() {
		data.Subnqn = types.StringNull()
	}
	if data.AllowAnyHost.IsUnknown() {
		data.AllowAnyHost = types.BoolNull()
	}
	if data.PiEnable.IsUnknown() {
		data.PiEnable = types.BoolNull()
	}
	if data.QidMax.IsUnknown() {
		data.QidMax = types.Int64Null()
	}
	if data.IeeeOui.IsUnknown() {
		data.IeeeOui = types.StringNull()
	}
	if data.Ana.IsUnknown() {
		data.Ana = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvmetSubsysResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data NvmetSubsysResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state NvmetSubsysResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var id interface{}
	var err error
	id, err = strconv.Atoi(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	params, err := buildNvmetSubsysUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("nvmet.subsys.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update nvmet_subsys: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("nvmet.subsys.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back nvmet_subsys: %s", readErr))
		return
	}
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		resp.Diagnostics.AddError("Parse Error", "Failed to parse API response")
		return
	}

	if v, ok := resultMap["id"]; ok && v != nil {
		data.ID = types.StringValue(fmt.Sprintf("%v", v))
	}
	if v, ok := resultMap["name"]; ok {
		switch val := v.(type) {
		case string:
			data.Name = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Name = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Name = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["subnqn"]; ok {
		if v == nil {
			data.Subnqn = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Subnqn = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Subnqn = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Subnqn = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["pi_enable"]; ok {
		if v == nil {
			data.PiEnable = types.BoolNull()
		} else {
			if bv, ok := v.(bool); ok {
				data.PiEnable = types.BoolValue(bv)
			}
		}
	}
	if v, ok := resultMap["qid_max"]; ok {
		if v == nil {
			data.QidMax = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.QidMax = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.QidMax = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["ieee_oui"]; ok {
		if v == nil {
			data.IeeeOui = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.IeeeOui = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.IeeeOui = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.IeeeOui = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["ana"]; ok {
		if v == nil {
			data.Ana = types.BoolNull()
		} else {
			if bv, ok := v.(bool); ok {
				data.Ana = types.BoolValue(bv)
			}
		}
	}
	if !data.AllowAnyHost.IsNull() && !data.AllowAnyHost.IsUnknown() {
		if v, ok := resultMap["allow_any_host"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowAnyHost = types.BoolValue(bv)
			}
		}
	}
	if data.Subnqn.IsUnknown() {
		data.Subnqn = types.StringNull()
	}
	if data.AllowAnyHost.IsUnknown() {
		data.AllowAnyHost = types.BoolNull()
	}
	if data.PiEnable.IsUnknown() {
		data.PiEnable = types.BoolNull()
	}
	if data.QidMax.IsUnknown() {
		data.QidMax = types.Int64Null()
	}
	if data.IeeeOui.IsUnknown() {
		data.IeeeOui = types.StringNull()
	}
	if data.Ana.IsUnknown() {
		data.Ana = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvmetSubsysResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data NvmetSubsysResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var id interface{}
	var err error
	id, err = strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}
	id = []interface{}{id, map[string]interface{}{}}

	_, err = r.client.Call("nvmet.subsys.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete nvmet_subsys: %s", err))
		return
	}
}
