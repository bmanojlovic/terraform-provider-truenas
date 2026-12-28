package provider

import (
	"context"
	"encoding/json"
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

type CronjobResource struct {
	client *client.Client
}

type CronjobResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	Stderr      types.Bool   `tfsdk:"stderr"`
	Stdout      types.Bool   `tfsdk:"stdout"`
	Schedule    types.String `tfsdk:"schedule"`
	Command     types.String `tfsdk:"command"`
	Description types.String `tfsdk:"description"`
	User        types.String `tfsdk:"user"`
}

func buildCronjobCreateParams(ctx context.Context, data *CronjobResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Stderr.IsNull() && !data.Stderr.IsUnknown() {
		params["stderr"] = data.Stderr.ValueBool()
	}
	if !data.Stdout.IsNull() && !data.Stdout.IsUnknown() {
		params["stdout"] = data.Stdout.ValueBool()
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		var scheduleObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Schedule.ValueString()), &scheduleObj); err != nil {
			return nil, fmt.Errorf("failed to parse schedule: %s", err)
		}
		params["schedule"] = scheduleObj
	}
	if !data.Command.IsNull() && !data.Command.IsUnknown() {
		params["command"] = data.Command.ValueString()
	}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		params["description"] = data.Description.ValueString()
	}
	if !data.User.IsNull() && !data.User.IsUnknown() {
		params["user"] = data.User.ValueString()
	}
	return params, nil
}

func buildCronjobUpdateParams(ctx context.Context, data *CronjobResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Stderr.IsNull() && !data.Stderr.IsUnknown() {
		params["stderr"] = data.Stderr.ValueBool()
	}
	if !data.Stdout.IsNull() && !data.Stdout.IsUnknown() {
		params["stdout"] = data.Stdout.ValueBool()
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		var scheduleObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Schedule.ValueString()), &scheduleObj); err != nil {
			return nil, fmt.Errorf("failed to parse schedule: %s", err)
		}
		params["schedule"] = scheduleObj
	}
	if !data.Command.IsNull() && !data.Command.IsUnknown() {
		params["command"] = data.Command.ValueString()
	}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		params["description"] = data.Description.ValueString()
	}
	if !data.User.IsNull() && !data.User.IsUnknown() {
		params["user"] = data.User.ValueString()
	}
	return params, nil
}

func NewCronjobResource() resource.Resource {
	return &CronjobResource{}
}

func (r *CronjobResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cronjob"
}

func (r *CronjobResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *CronjobResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a new cron job.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the cron job is active and will be executed.",
			},
			"stderr": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to IGNORE standard error (if `false`, it will be added to email).",
			},
			"stdout": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to IGNORE standard output (if `false`, it will be added to email).",
			},
			"schedule": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Cron schedule configuration for when the job runs.",
			},
			"command": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Shell command or script to execute.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Human-readable description of what this cron job does.",
			},
			"user": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "System user account to run the command as.",
			},
		},
	}
}

func (r *CronjobResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CronjobResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data CronjobResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildCronjobCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("cronjob.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create cronjob: %s", err))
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
	result, err = r.client.Call("cronjob.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back cronjob: %s", err))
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
	if v, ok := resultMap["command"]; ok {
		switch val := v.(type) {
		case string:
			data.Command = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Command = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Command = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["user"]; ok {
		switch val := v.(type) {
		case string:
			data.User = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.User = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.User = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		if v, ok := resultMap["enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.Enabled = types.BoolValue(bv)
			}
		}
	}
	if !data.Stderr.IsNull() && !data.Stderr.IsUnknown() {
		if v, ok := resultMap["stderr"]; ok {
			if bv, ok := v.(bool); ok {
				data.Stderr = types.BoolValue(bv)
			}
		}
	}
	if !data.Stdout.IsNull() && !data.Stdout.IsUnknown() {
		if v, ok := resultMap["stdout"]; ok {
			if bv, ok := v.(bool); ok {
				data.Stdout = types.BoolValue(bv)
			}
		}
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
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
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Stderr.IsUnknown() {
		data.Stderr = types.BoolNull()
	}
	if data.Stdout.IsUnknown() {
		data.Stdout = types.BoolNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CronjobResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data CronjobResourceModel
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

	result, err := r.client.Call("cronjob.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read cronjob: %s", err))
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
	isImportRead := data.Enabled.IsNull() && data.Stderr.IsNull() && data.Stdout.IsNull() && data.Schedule.IsNull() && data.Command.IsNull() && data.Description.IsNull() && data.User.IsNull()
	if v, ok := resultMap["command"]; ok {
		switch val := v.(type) {
		case string:
			data.Command = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Command = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Command = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["user"]; ok {
		switch val := v.(type) {
		case string:
			data.User = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.User = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.User = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if (!data.Enabled.IsNull() && !data.Enabled.IsUnknown()) || isImportRead {
		if v, ok := resultMap["enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.Enabled = types.BoolValue(bv)
			}
		}
	}
	if (!data.Stderr.IsNull() && !data.Stderr.IsUnknown()) || isImportRead {
		if v, ok := resultMap["stderr"]; ok {
			if bv, ok := v.(bool); ok {
				data.Stderr = types.BoolValue(bv)
			}
		}
	}
	if (!data.Stdout.IsNull() && !data.Stdout.IsUnknown()) || isImportRead {
		if v, ok := resultMap["stdout"]; ok {
			if bv, ok := v.(bool); ok {
				data.Stdout = types.BoolValue(bv)
			}
		}
	}
	if (!data.Schedule.IsNull() && !data.Schedule.IsUnknown()) || isImportRead {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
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
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Stderr.IsUnknown() {
		data.Stderr = types.BoolNull()
	}
	if data.Stdout.IsUnknown() {
		data.Stdout = types.BoolNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CronjobResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data CronjobResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CronjobResourceModel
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

	params, err := buildCronjobUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("cronjob.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update cronjob: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("cronjob.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back cronjob: %s", readErr))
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
	if v, ok := resultMap["command"]; ok {
		switch val := v.(type) {
		case string:
			data.Command = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Command = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Command = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["user"]; ok {
		switch val := v.(type) {
		case string:
			data.User = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.User = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.User = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		if v, ok := resultMap["enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.Enabled = types.BoolValue(bv)
			}
		}
	}
	if !data.Stderr.IsNull() && !data.Stderr.IsUnknown() {
		if v, ok := resultMap["stderr"]; ok {
			if bv, ok := v.(bool); ok {
				data.Stderr = types.BoolValue(bv)
			}
		}
	}
	if !data.Stdout.IsNull() && !data.Stdout.IsUnknown() {
		if v, ok := resultMap["stdout"]; ok {
			if bv, ok := v.(bool); ok {
				data.Stdout = types.BoolValue(bv)
			}
		}
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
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
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Stderr.IsUnknown() {
		data.Stderr = types.BoolNull()
	}
	if data.Stdout.IsUnknown() {
		data.Stdout = types.BoolNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CronjobResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data CronjobResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("cronjob.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete cronjob: %s", err))
		return
	}
}
