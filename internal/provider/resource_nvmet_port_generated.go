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

type NvmetPortResource struct {
	client *client.Client
}

type NvmetPortResourceModel struct {
	ID             types.String `tfsdk:"id"`
	AddrTrtype     types.String `tfsdk:"addr_trtype"`
	AddrTrsvcid    types.Int64  `tfsdk:"addr_trsvcid"`
	AddrTraddr     types.String `tfsdk:"addr_traddr"`
	InlineDataSize types.Int64  `tfsdk:"inline_data_size"`
	MaxQueueSize   types.Int64  `tfsdk:"max_queue_size"`
	PiEnable       types.Bool   `tfsdk:"pi_enable"`
	Enabled        types.Bool   `tfsdk:"enabled"`
}

func buildNvmetPortCreateParams(ctx context.Context, data *NvmetPortResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.AddrTrtype.IsNull() && !data.AddrTrtype.IsUnknown() {
		params["addr_trtype"] = data.AddrTrtype.ValueString()
	}
	if !data.AddrTrsvcid.IsNull() && !data.AddrTrsvcid.IsUnknown() {
		params["addr_trsvcid"] = data.AddrTrsvcid.ValueInt64()
	}
	if !data.AddrTraddr.IsNull() && !data.AddrTraddr.IsUnknown() {
		params["addr_traddr"] = data.AddrTraddr.ValueString()
	}
	if !data.InlineDataSize.IsNull() && !data.InlineDataSize.IsUnknown() {
		params["inline_data_size"] = data.InlineDataSize.ValueInt64()
	}
	if !data.MaxQueueSize.IsNull() && !data.MaxQueueSize.IsUnknown() {
		params["max_queue_size"] = data.MaxQueueSize.ValueInt64()
	}
	if !data.PiEnable.IsNull() && !data.PiEnable.IsUnknown() {
		params["pi_enable"] = data.PiEnable.ValueBool()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	return params, nil
}

func buildNvmetPortUpdateParams(ctx context.Context, data *NvmetPortResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.AddrTrtype.IsNull() && !data.AddrTrtype.IsUnknown() {
		params["addr_trtype"] = data.AddrTrtype.ValueString()
	}
	if !data.AddrTrsvcid.IsNull() && !data.AddrTrsvcid.IsUnknown() {
		params["addr_trsvcid"] = data.AddrTrsvcid.ValueInt64()
	}
	if !data.AddrTraddr.IsNull() && !data.AddrTraddr.IsUnknown() {
		params["addr_traddr"] = data.AddrTraddr.ValueString()
	}
	if !data.InlineDataSize.IsNull() && !data.InlineDataSize.IsUnknown() {
		params["inline_data_size"] = data.InlineDataSize.ValueInt64()
	}
	if !data.MaxQueueSize.IsNull() && !data.MaxQueueSize.IsUnknown() {
		params["max_queue_size"] = data.MaxQueueSize.ValueInt64()
	}
	if !data.PiEnable.IsNull() && !data.PiEnable.IsUnknown() {
		params["pi_enable"] = data.PiEnable.ValueBool()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	return params, nil
}

func NewNvmetPortResource() resource.Resource {
	return &NvmetPortResource{}
}

func (r *NvmetPortResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_nvmet_port"
}

func (r *NvmetPortResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *NvmetPortResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a NVMe target `port`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"addr_trtype": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Fabric transport technology name.",
			},
			"addr_trsvcid": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Transport-specific TRSVCID field.  When configured for TCP/IP or RDMA this will be the port number. ",
			},
			"addr_traddr": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "A transport-specific field identifying the NVMe host port to use for the connection to the controlle",
			},
			"inline_data_size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum size for inline data transfers or `null` for default.",
			},
			"max_queue_size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum number of queue entries or `null` for default.",
			},
			"pi_enable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether Protection Information (PI) is enabled or `null` for default.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Port enabled.  When NVMe target is running, cannot make changes to an enabled port. ",
			},
		},
	}
}

func (r *NvmetPortResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *NvmetPortResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NvmetPortResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildNvmetPortCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("nvmet.port.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create nvmet_port: %s", err))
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
	result, err = r.client.Call("nvmet.port.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back nvmet_port: %s", err))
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
	if v, ok := resultMap["addr_trtype"]; ok {
		switch val := v.(type) {
		case string:
			data.AddrTrtype = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.AddrTrtype = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.AddrTrtype = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["addr_traddr"]; ok {
		switch val := v.(type) {
		case string:
			data.AddrTraddr = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.AddrTraddr = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.AddrTraddr = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["inline_data_size"]; ok {
		if v == nil {
			data.InlineDataSize = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.InlineDataSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.InlineDataSize = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["max_queue_size"]; ok {
		if v == nil {
			data.MaxQueueSize = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.MaxQueueSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.MaxQueueSize = types.Int64Value(int64(fv))
					}
				}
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
	if !data.AddrTrsvcid.IsNull() && !data.AddrTrsvcid.IsUnknown() {
		if v, ok := resultMap["addr_trsvcid"]; ok {
			switch val := v.(type) {
			case float64:
				data.AddrTrsvcid = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.AddrTrsvcid = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		if v, ok := resultMap["enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.Enabled = types.BoolValue(bv)
			}
		}
	}
	if data.AddrTrsvcid.IsUnknown() {
		data.AddrTrsvcid = types.Int64Null()
	}
	if data.InlineDataSize.IsUnknown() {
		data.InlineDataSize = types.Int64Null()
	}
	if data.MaxQueueSize.IsUnknown() {
		data.MaxQueueSize = types.Int64Null()
	}
	if data.PiEnable.IsUnknown() {
		data.PiEnable = types.BoolNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvmetPortResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NvmetPortResourceModel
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

	result, err := r.client.Call("nvmet.port.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read nvmet_port: %s", err))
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
	isImportRead := data.AddrTrtype.IsNull() && data.AddrTrsvcid.IsNull() && data.AddrTraddr.IsNull() && data.InlineDataSize.IsNull() && data.MaxQueueSize.IsNull() && data.PiEnable.IsNull() && data.Enabled.IsNull()
	if v, ok := resultMap["addr_trtype"]; ok {
		switch val := v.(type) {
		case string:
			data.AddrTrtype = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.AddrTrtype = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.AddrTrtype = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["addr_traddr"]; ok {
		switch val := v.(type) {
		case string:
			data.AddrTraddr = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.AddrTraddr = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.AddrTraddr = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["inline_data_size"]; ok {
		if v == nil {
			data.InlineDataSize = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.InlineDataSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.InlineDataSize = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["max_queue_size"]; ok {
		if v == nil {
			data.MaxQueueSize = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.MaxQueueSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.MaxQueueSize = types.Int64Value(int64(fv))
					}
				}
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
	if (!data.AddrTrsvcid.IsNull() && !data.AddrTrsvcid.IsUnknown()) || isImportRead {
		if v, ok := resultMap["addr_trsvcid"]; ok {
			switch val := v.(type) {
			case float64:
				data.AddrTrsvcid = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.AddrTrsvcid = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if (!data.Enabled.IsNull() && !data.Enabled.IsUnknown()) || isImportRead {
		if v, ok := resultMap["enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.Enabled = types.BoolValue(bv)
			}
		}
	}
	if data.AddrTrsvcid.IsUnknown() {
		data.AddrTrsvcid = types.Int64Null()
	}
	if data.InlineDataSize.IsUnknown() {
		data.InlineDataSize = types.Int64Null()
	}
	if data.MaxQueueSize.IsUnknown() {
		data.MaxQueueSize = types.Int64Null()
	}
	if data.PiEnable.IsUnknown() {
		data.PiEnable = types.BoolNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvmetPortResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data NvmetPortResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state NvmetPortResourceModel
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

	params, err := buildNvmetPortUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("nvmet.port.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update nvmet_port: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("nvmet.port.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back nvmet_port: %s", readErr))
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
	if v, ok := resultMap["addr_trtype"]; ok {
		switch val := v.(type) {
		case string:
			data.AddrTrtype = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.AddrTrtype = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.AddrTrtype = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["addr_traddr"]; ok {
		switch val := v.(type) {
		case string:
			data.AddrTraddr = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.AddrTraddr = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.AddrTraddr = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["inline_data_size"]; ok {
		if v == nil {
			data.InlineDataSize = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.InlineDataSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.InlineDataSize = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["max_queue_size"]; ok {
		if v == nil {
			data.MaxQueueSize = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.MaxQueueSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.MaxQueueSize = types.Int64Value(int64(fv))
					}
				}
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
	if !data.AddrTrsvcid.IsNull() && !data.AddrTrsvcid.IsUnknown() {
		if v, ok := resultMap["addr_trsvcid"]; ok {
			switch val := v.(type) {
			case float64:
				data.AddrTrsvcid = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.AddrTrsvcid = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		if v, ok := resultMap["enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.Enabled = types.BoolValue(bv)
			}
		}
	}
	if data.AddrTrsvcid.IsUnknown() {
		data.AddrTrsvcid = types.Int64Null()
	}
	if data.InlineDataSize.IsUnknown() {
		data.InlineDataSize = types.Int64Null()
	}
	if data.MaxQueueSize.IsUnknown() {
		data.MaxQueueSize = types.Int64Null()
	}
	if data.PiEnable.IsUnknown() {
		data.PiEnable = types.BoolNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvmetPortResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data NvmetPortResourceModel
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

	_, err = r.client.Call("nvmet.port.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete nvmet_port: %s", err))
		return
	}
}
