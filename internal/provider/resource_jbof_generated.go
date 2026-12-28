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

type JbofResource struct {
	client *client.Client
}

type JbofResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Description  types.String `tfsdk:"description"`
	MgmtIp1      types.String `tfsdk:"mgmt_ip1"`
	MgmtIp2      types.String `tfsdk:"mgmt_ip2"`
	MgmtUsername types.String `tfsdk:"mgmt_username"`
	MgmtPassword types.String `tfsdk:"mgmt_password"`
}

func buildJbofCreateParams(ctx context.Context, data *JbofResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		params["description"] = data.Description.ValueString()
	}
	if !data.MgmtIp1.IsNull() && !data.MgmtIp1.IsUnknown() {
		params["mgmt_ip1"] = data.MgmtIp1.ValueString()
	}
	if !data.MgmtIp2.IsNull() && !data.MgmtIp2.IsUnknown() {
		params["mgmt_ip2"] = data.MgmtIp2.ValueString()
	}
	if !data.MgmtUsername.IsNull() && !data.MgmtUsername.IsUnknown() {
		params["mgmt_username"] = data.MgmtUsername.ValueString()
	}
	if !data.MgmtPassword.IsNull() && !data.MgmtPassword.IsUnknown() {
		params["mgmt_password"] = data.MgmtPassword.ValueString()
	}
	return params, nil
}

func buildJbofUpdateParams(ctx context.Context, data *JbofResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		params["description"] = data.Description.ValueString()
	}
	if !data.MgmtIp1.IsNull() && !data.MgmtIp1.IsUnknown() {
		params["mgmt_ip1"] = data.MgmtIp1.ValueString()
	}
	if !data.MgmtIp2.IsNull() && !data.MgmtIp2.IsUnknown() {
		params["mgmt_ip2"] = data.MgmtIp2.ValueString()
	}
	if !data.MgmtUsername.IsNull() && !data.MgmtUsername.IsUnknown() {
		params["mgmt_username"] = data.MgmtUsername.ValueString()
	}
	if !data.MgmtPassword.IsNull() && !data.MgmtPassword.IsUnknown() {
		params["mgmt_password"] = data.MgmtPassword.ValueString()
	}
	return params, nil
}

func NewJbofResource() resource.Resource {
	return &JbofResource{}
}

func (r *JbofResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jbof"
}

func (r *JbofResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *JbofResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a new JBOF.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional description of the JBOF.",
			},
			"mgmt_ip1": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "IP of first Redfish management interface.",
			},
			"mgmt_ip2": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional IP of second Redfish management interface.",
			},
			"mgmt_username": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Redfish administrative username.",
			},
			"mgmt_password": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Redfish administrative password.",
			},
		},
	}
}

func (r *JbofResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *JbofResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data JbofResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildJbofCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("jbof.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create jbof: %s", err))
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
	result, err = r.client.Call("jbof.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back jbof: %s", err))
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
	if v, ok := resultMap["mgmt_ip1"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtIp1 = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtIp1 = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtIp1 = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["mgmt_username"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtUsername = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtUsername = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtUsername = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["mgmt_password"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtPassword = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtPassword = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtPassword = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		if v, ok := resultMap["description"]; ok {
			switch val := v.(type) {
			case string:
				data.Description = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Description = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Description = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.MgmtIp2.IsNull() && !data.MgmtIp2.IsUnknown() {
		if v, ok := resultMap["mgmt_ip2"]; ok {
			switch val := v.(type) {
			case string:
				data.MgmtIp2 = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.MgmtIp2 = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.MgmtIp2 = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.MgmtIp2.IsUnknown() {
		data.MgmtIp2 = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JbofResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data JbofResourceModel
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

	result, err := r.client.Call("jbof.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read jbof: %s", err))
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
	isImportRead := data.Description.IsNull() && data.MgmtIp1.IsNull() && data.MgmtIp2.IsNull() && data.MgmtUsername.IsNull() && data.MgmtPassword.IsNull()
	if v, ok := resultMap["mgmt_ip1"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtIp1 = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtIp1 = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtIp1 = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["mgmt_username"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtUsername = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtUsername = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtUsername = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["mgmt_password"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtPassword = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtPassword = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtPassword = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if (!data.Description.IsNull() && !data.Description.IsUnknown()) || isImportRead {
		if v, ok := resultMap["description"]; ok {
			switch val := v.(type) {
			case string:
				data.Description = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Description = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Description = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.MgmtIp2.IsNull() && !data.MgmtIp2.IsUnknown()) || isImportRead {
		if v, ok := resultMap["mgmt_ip2"]; ok {
			switch val := v.(type) {
			case string:
				data.MgmtIp2 = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.MgmtIp2 = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.MgmtIp2 = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.MgmtIp2.IsUnknown() {
		data.MgmtIp2 = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JbofResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data JbofResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state JbofResourceModel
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

	params, err := buildJbofUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("jbof.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update jbof: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("jbof.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back jbof: %s", readErr))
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
	if v, ok := resultMap["mgmt_ip1"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtIp1 = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtIp1 = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtIp1 = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["mgmt_username"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtUsername = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtUsername = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtUsername = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["mgmt_password"]; ok {
		switch val := v.(type) {
		case string:
			data.MgmtPassword = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.MgmtPassword = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.MgmtPassword = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		if v, ok := resultMap["description"]; ok {
			switch val := v.(type) {
			case string:
				data.Description = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Description = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Description = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.MgmtIp2.IsNull() && !data.MgmtIp2.IsUnknown() {
		if v, ok := resultMap["mgmt_ip2"]; ok {
			switch val := v.(type) {
			case string:
				data.MgmtIp2 = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.MgmtIp2 = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.MgmtIp2 = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.MgmtIp2.IsUnknown() {
		data.MgmtIp2 = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JbofResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data JbofResourceModel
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

	_, err = r.client.Call("jbof.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete jbof: %s", err))
		return
	}
}
