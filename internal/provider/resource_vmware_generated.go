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

type VmwareResource struct {
	client *client.Client
}

type VmwareResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Datastore  types.String `tfsdk:"datastore"`
	Filesystem types.String `tfsdk:"filesystem"`
	Hostname   types.String `tfsdk:"hostname"`
	Username   types.String `tfsdk:"username"`
	Password   types.String `tfsdk:"password"`
}

func buildVmwareCreateParams(ctx context.Context, data *VmwareResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Datastore.IsNull() && !data.Datastore.IsUnknown() {
		params["datastore"] = data.Datastore.ValueString()
	}
	if !data.Filesystem.IsNull() && !data.Filesystem.IsUnknown() {
		params["filesystem"] = data.Filesystem.ValueString()
	}
	if !data.Hostname.IsNull() && !data.Hostname.IsUnknown() {
		params["hostname"] = data.Hostname.ValueString()
	}
	if !data.Username.IsNull() && !data.Username.IsUnknown() {
		params["username"] = data.Username.ValueString()
	}
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		params["password"] = data.Password.ValueString()
	}
	return params, nil
}

func buildVmwareUpdateParams(ctx context.Context, data *VmwareResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Datastore.IsNull() && !data.Datastore.IsUnknown() {
		params["datastore"] = data.Datastore.ValueString()
	}
	if !data.Filesystem.IsNull() && !data.Filesystem.IsUnknown() {
		params["filesystem"] = data.Filesystem.ValueString()
	}
	if !data.Hostname.IsNull() && !data.Hostname.IsUnknown() {
		params["hostname"] = data.Hostname.ValueString()
	}
	if !data.Username.IsNull() && !data.Username.IsUnknown() {
		params["username"] = data.Username.ValueString()
	}
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		params["password"] = data.Password.ValueString()
	}
	return params, nil
}

func NewVmwareResource() resource.Resource {
	return &VmwareResource{}
}

func (r *VmwareResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vmware"
}

func (r *VmwareResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *VmwareResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create VMWare snapshot.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"datastore": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Valid datastore name which exists on the VMWare host.",
			},
			"filesystem": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "ZFS filesystem or dataset to use for VMware storage.",
			},
			"hostname": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Valid IP address / hostname of a VMWare host. When clustering, this is the vCenter server for the cl",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Credentials used to authorize access to the VMWare host.",
			},
			"password": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Password for VMware host authentication.",
			},
		},
	}
}

func (r *VmwareResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VmwareResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VmwareResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildVmwareCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("vmware.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create vmware: %s", err))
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
	result, err = r.client.Call("vmware.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back vmware: %s", err))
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
	if v, ok := resultMap["datastore"]; ok {
		switch val := v.(type) {
		case string:
			data.Datastore = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Datastore = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Datastore = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["filesystem"]; ok {
		switch val := v.(type) {
		case string:
			data.Filesystem = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Filesystem = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Filesystem = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["hostname"]; ok {
		switch val := v.(type) {
		case string:
			data.Hostname = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Hostname = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Hostname = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["username"]; ok {
		switch val := v.(type) {
		case string:
			data.Username = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Username = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Username = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["password"]; ok {
		switch val := v.(type) {
		case string:
			data.Password = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Password = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Password = types.StringValue(fmt.Sprintf("%v", v))
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VmwareResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VmwareResourceModel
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

	result, err := r.client.Call("vmware.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read vmware: %s", err))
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
	if v, ok := resultMap["datastore"]; ok {
		switch val := v.(type) {
		case string:
			data.Datastore = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Datastore = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Datastore = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["filesystem"]; ok {
		switch val := v.(type) {
		case string:
			data.Filesystem = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Filesystem = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Filesystem = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["hostname"]; ok {
		switch val := v.(type) {
		case string:
			data.Hostname = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Hostname = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Hostname = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["username"]; ok {
		switch val := v.(type) {
		case string:
			data.Username = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Username = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Username = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["password"]; ok {
		switch val := v.(type) {
		case string:
			data.Password = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Password = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Password = types.StringValue(fmt.Sprintf("%v", v))
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VmwareResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data VmwareResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state VmwareResourceModel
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

	params, err := buildVmwareUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("vmware.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update vmware: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("vmware.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back vmware: %s", readErr))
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
	if v, ok := resultMap["datastore"]; ok {
		switch val := v.(type) {
		case string:
			data.Datastore = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Datastore = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Datastore = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["filesystem"]; ok {
		switch val := v.(type) {
		case string:
			data.Filesystem = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Filesystem = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Filesystem = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["hostname"]; ok {
		switch val := v.(type) {
		case string:
			data.Hostname = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Hostname = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Hostname = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["username"]; ok {
		switch val := v.(type) {
		case string:
			data.Username = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Username = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Username = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["password"]; ok {
		switch val := v.(type) {
		case string:
			data.Password = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Password = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Password = types.StringValue(fmt.Sprintf("%v", v))
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VmwareResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VmwareResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("vmware.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete vmware: %s", err))
		return
	}
}
