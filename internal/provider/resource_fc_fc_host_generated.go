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

type FcFcHostResource struct {
	client *client.Client
}

type FcFcHostResourceModel struct {
	ID    types.String `tfsdk:"id"`
	Alias types.String `tfsdk:"alias"`
	Wwpn  types.String `tfsdk:"wwpn"`
	WwpnB types.String `tfsdk:"wwpn_b"`
	Npiv  types.Int64  `tfsdk:"npiv"`
}

func buildFcFcHostCreateParams(ctx context.Context, data *FcFcHostResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Alias.IsNull() && !data.Alias.IsUnknown() {
		params["alias"] = data.Alias.ValueString()
	}
	if !data.Wwpn.IsNull() && !data.Wwpn.IsUnknown() {
		params["wwpn"] = data.Wwpn.ValueString()
	}
	if !data.WwpnB.IsNull() && !data.WwpnB.IsUnknown() {
		params["wwpn_b"] = data.WwpnB.ValueString()
	}
	if !data.Npiv.IsNull() && !data.Npiv.IsUnknown() {
		params["npiv"] = data.Npiv.ValueInt64()
	}
	return params, nil
}

func buildFcFcHostUpdateParams(ctx context.Context, data *FcFcHostResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Alias.IsNull() && !data.Alias.IsUnknown() {
		params["alias"] = data.Alias.ValueString()
	}
	if !data.Wwpn.IsNull() && !data.Wwpn.IsUnknown() {
		params["wwpn"] = data.Wwpn.ValueString()
	}
	if !data.WwpnB.IsNull() && !data.WwpnB.IsUnknown() {
		params["wwpn_b"] = data.WwpnB.ValueString()
	}
	if !data.Npiv.IsNull() && !data.Npiv.IsUnknown() {
		params["npiv"] = data.Npiv.ValueInt64()
	}
	return params, nil
}

func NewFcFcHostResource() resource.Resource {
	return &FcFcHostResource{}
}

func (r *FcFcHostResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fc_fc_host"
}

func (r *FcFcHostResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *FcFcHostResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates FC host (pairing).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"alias": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Human-readable alias for the Fibre Channel host.",
			},
			"wwpn": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "World Wide Port Name for port A or `null` if not configured.",
			},
			"wwpn_b": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "World Wide Port Name for port B or `null` if not configured.",
			},
			"npiv": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Number of N_Port ID Virtualization (NPIV) virtual ports to create.",
			},
		},
	}
}

func (r *FcFcHostResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *FcFcHostResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data FcFcHostResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildFcFcHostCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("fc.fc_host.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create fc_fc_host: %s", err))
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
	result, err = r.client.Call("fc.fc_host.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back fc_fc_host: %s", err))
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
	if v, ok := resultMap["alias"]; ok {
		switch val := v.(type) {
		case string:
			data.Alias = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Alias = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Alias = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["wwpn"]; ok {
		if v == nil {
			data.Wwpn = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Wwpn = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Wwpn = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Wwpn = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["wwpn_b"]; ok {
		if v == nil {
			data.WwpnB = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.WwpnB = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.WwpnB = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.WwpnB = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Npiv.IsNull() && !data.Npiv.IsUnknown() {
		if v, ok := resultMap["npiv"]; ok {
			switch val := v.(type) {
			case float64:
				data.Npiv = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Npiv = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if data.Wwpn.IsUnknown() {
		data.Wwpn = types.StringNull()
	}
	if data.WwpnB.IsUnknown() {
		data.WwpnB = types.StringNull()
	}
	if data.Npiv.IsUnknown() {
		data.Npiv = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FcFcHostResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data FcFcHostResourceModel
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

	result, err := r.client.Call("fc.fc_host.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read fc_fc_host: %s", err))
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
	isImportRead := data.Alias.IsNull() && data.Wwpn.IsNull() && data.WwpnB.IsNull() && data.Npiv.IsNull()
	if v, ok := resultMap["alias"]; ok {
		switch val := v.(type) {
		case string:
			data.Alias = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Alias = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Alias = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["wwpn"]; ok {
		if v == nil {
			data.Wwpn = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Wwpn = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Wwpn = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Wwpn = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["wwpn_b"]; ok {
		if v == nil {
			data.WwpnB = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.WwpnB = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.WwpnB = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.WwpnB = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.Npiv.IsNull() && !data.Npiv.IsUnknown()) || isImportRead {
		if v, ok := resultMap["npiv"]; ok {
			switch val := v.(type) {
			case float64:
				data.Npiv = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Npiv = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if data.Wwpn.IsUnknown() {
		data.Wwpn = types.StringNull()
	}
	if data.WwpnB.IsUnknown() {
		data.WwpnB = types.StringNull()
	}
	if data.Npiv.IsUnknown() {
		data.Npiv = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FcFcHostResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data FcFcHostResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state FcFcHostResourceModel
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

	params, err := buildFcFcHostUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("fc.fc_host.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update fc_fc_host: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("fc.fc_host.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back fc_fc_host: %s", readErr))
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
	if v, ok := resultMap["alias"]; ok {
		switch val := v.(type) {
		case string:
			data.Alias = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Alias = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Alias = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["wwpn"]; ok {
		if v == nil {
			data.Wwpn = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Wwpn = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Wwpn = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Wwpn = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["wwpn_b"]; ok {
		if v == nil {
			data.WwpnB = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.WwpnB = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.WwpnB = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.WwpnB = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Npiv.IsNull() && !data.Npiv.IsUnknown() {
		if v, ok := resultMap["npiv"]; ok {
			switch val := v.(type) {
			case float64:
				data.Npiv = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Npiv = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if data.Wwpn.IsUnknown() {
		data.Wwpn = types.StringNull()
	}
	if data.WwpnB.IsUnknown() {
		data.WwpnB = types.StringNull()
	}
	if data.Npiv.IsUnknown() {
		data.Npiv = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FcFcHostResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data FcFcHostResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("fc.fc_host.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete fc_fc_host: %s", err))
		return
	}
}
