package provider

import (
	"context"
	"fmt"
	"github.com/bmanojlovic/terraform-provider-truenas/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"strings"
)

type IscsiInitiatorResource struct {
	client *client.Client
}

type IscsiInitiatorResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Initiators types.List   `tfsdk:"initiators"`
	Comment    types.String `tfsdk:"comment"`
}

func buildIscsiInitiatorCreateParams(ctx context.Context, data *IscsiInitiatorResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Initiators.IsNull() && !data.Initiators.IsUnknown() {
		var initiatorsList []string
		data.Initiators.ElementsAs(ctx, &initiatorsList, false)
		params["initiators"] = initiatorsList
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		params["comment"] = data.Comment.ValueString()
	}
	return params, nil
}

func buildIscsiInitiatorUpdateParams(ctx context.Context, data *IscsiInitiatorResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Initiators.IsNull() && !data.Initiators.IsUnknown() {
		var initiatorsList []string
		data.Initiators.ElementsAs(ctx, &initiatorsList, false)
		params["initiators"] = initiatorsList
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		params["comment"] = data.Comment.ValueString()
	}
	return params, nil
}

func NewIscsiInitiatorResource() resource.Resource {
	return &IscsiInitiatorResource{}
}

func (r *IscsiInitiatorResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_iscsi_initiator"
}

func (r *IscsiInitiatorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *IscsiInitiatorResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create an iSCSI Initiator.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Required: true, Description: "Resource ID"},
			"initiators": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Array of iSCSI Qualified Names (IQNs) or IP addresses of authorized initiators.",
			},
			"comment": schema.StringAttribute{
				Computed:    true,
				Description: "Optional comment describing the authorized initiator group.",
			},
		},
	}
}

func (r *IscsiInitiatorResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *IscsiInitiatorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data IscsiInitiatorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildIscsiInitiatorCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("iscsi.initiator.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create iscsi_initiator: %s", err))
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
	result, err = r.client.Call("iscsi.initiator.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back iscsi_initiator: %s", err))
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
	if !data.Initiators.IsNull() && !data.Initiators.IsUnknown() {
		if v, ok := resultMap["initiators"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Initiators, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		if v, ok := resultMap["comment"]; ok {
			switch val := v.(type) {
			case string:
				data.Comment = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Comment = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Comment = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Initiators.IsUnknown() {
		data.Initiators, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Comment.IsUnknown() {
		data.Comment = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IscsiInitiatorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data IscsiInitiatorResourceModel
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

	result, err := r.client.Call("iscsi.initiator.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read iscsi_initiator: %s", err))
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
	isImportRead := data.Initiators.IsNull() && data.Comment.IsNull()
	if (!data.Initiators.IsNull() && !data.Initiators.IsUnknown()) || isImportRead {
		if v, ok := resultMap["initiators"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Initiators, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if (!data.Comment.IsNull() && !data.Comment.IsUnknown()) || isImportRead {
		if v, ok := resultMap["comment"]; ok {
			switch val := v.(type) {
			case string:
				data.Comment = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Comment = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Comment = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Initiators.IsUnknown() {
		data.Initiators, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Comment.IsUnknown() {
		data.Comment = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IscsiInitiatorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data IscsiInitiatorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state IscsiInitiatorResourceModel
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

	params, err := buildIscsiInitiatorUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("iscsi.initiator.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update iscsi_initiator: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("iscsi.initiator.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back iscsi_initiator: %s", readErr))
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
	if !data.Initiators.IsNull() && !data.Initiators.IsUnknown() {
		if v, ok := resultMap["initiators"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Initiators, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		if v, ok := resultMap["comment"]; ok {
			switch val := v.(type) {
			case string:
				data.Comment = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Comment = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Comment = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Initiators.IsUnknown() {
		data.Initiators, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Comment.IsUnknown() {
		data.Comment = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *IscsiInitiatorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data IscsiInitiatorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("iscsi.initiator.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete iscsi_initiator: %s", err))
		return
	}
}
