package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bmanojlovic/terraform-provider-truenas/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"strings"
)

type CloudBackupResource struct {
	client *client.Client
}

type CloudBackupResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Description     types.String `tfsdk:"description"`
	Path            types.String `tfsdk:"path"`
	Credentials     types.Int64  `tfsdk:"credentials"`
	Attributes      types.String `tfsdk:"attributes"`
	Schedule        types.String `tfsdk:"schedule"`
	PreScript       types.String `tfsdk:"pre_script"`
	PostScript      types.String `tfsdk:"post_script"`
	Snapshot        types.Bool   `tfsdk:"snapshot"`
	Include         types.List   `tfsdk:"include"`
	Exclude         types.List   `tfsdk:"exclude"`
	Args            types.String `tfsdk:"args"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	Password        types.String `tfsdk:"password"`
	KeepLast        types.Int64  `tfsdk:"keep_last"`
	TransferSetting types.String `tfsdk:"transfer_setting"`
	AbsolutePaths   types.Bool   `tfsdk:"absolute_paths"`
	CachePath       types.String `tfsdk:"cache_path"`
	RateLimit       types.Int64  `tfsdk:"rate_limit"`
}

func buildCloudBackupCreateParams(ctx context.Context, data *CloudBackupResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		params["description"] = data.Description.ValueString()
	}
	if !data.Path.IsNull() && !data.Path.IsUnknown() {
		params["path"] = data.Path.ValueString()
	}
	if !data.Credentials.IsNull() && !data.Credentials.IsUnknown() {
		params["credentials"] = data.Credentials.ValueInt64()
	}
	if !data.Attributes.IsNull() && !data.Attributes.IsUnknown() {
		var attributesObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Attributes.ValueString()), &attributesObj); err != nil {
			return nil, fmt.Errorf("failed to parse attributes: %s", err)
		}
		params["attributes"] = attributesObj
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		var scheduleObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Schedule.ValueString()), &scheduleObj); err != nil {
			return nil, fmt.Errorf("failed to parse schedule: %s", err)
		}
		params["schedule"] = scheduleObj
	}
	if !data.PreScript.IsNull() && !data.PreScript.IsUnknown() {
		params["pre_script"] = data.PreScript.ValueString()
	}
	if !data.PostScript.IsNull() && !data.PostScript.IsUnknown() {
		params["post_script"] = data.PostScript.ValueString()
	}
	if !data.Snapshot.IsNull() && !data.Snapshot.IsUnknown() {
		params["snapshot"] = data.Snapshot.ValueBool()
	}
	if !data.Include.IsNull() && !data.Include.IsUnknown() {
		var includeList []string
		data.Include.ElementsAs(ctx, &includeList, false)
		params["include"] = includeList
	}
	if !data.Exclude.IsNull() && !data.Exclude.IsUnknown() {
		var excludeList []string
		data.Exclude.ElementsAs(ctx, &excludeList, false)
		params["exclude"] = excludeList
	}
	if !data.Args.IsNull() && !data.Args.IsUnknown() {
		params["args"] = data.Args.ValueString()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		params["password"] = data.Password.ValueString()
	}
	if !data.KeepLast.IsNull() && !data.KeepLast.IsUnknown() {
		params["keep_last"] = data.KeepLast.ValueInt64()
	}
	if !data.TransferSetting.IsNull() && !data.TransferSetting.IsUnknown() {
		params["transfer_setting"] = data.TransferSetting.ValueString()
	}
	if !data.AbsolutePaths.IsNull() && !data.AbsolutePaths.IsUnknown() {
		params["absolute_paths"] = data.AbsolutePaths.ValueBool()
	}
	if !data.CachePath.IsNull() && !data.CachePath.IsUnknown() {
		params["cache_path"] = data.CachePath.ValueString()
	}
	if !data.RateLimit.IsNull() && !data.RateLimit.IsUnknown() {
		params["rate_limit"] = data.RateLimit.ValueInt64()
	}
	return params, nil
}

func buildCloudBackupUpdateParams(ctx context.Context, data *CloudBackupResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		params["description"] = data.Description.ValueString()
	}
	if !data.Path.IsNull() && !data.Path.IsUnknown() {
		params["path"] = data.Path.ValueString()
	}
	if !data.Credentials.IsNull() && !data.Credentials.IsUnknown() {
		params["credentials"] = data.Credentials.ValueInt64()
	}
	if !data.Attributes.IsNull() && !data.Attributes.IsUnknown() {
		var attributesObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Attributes.ValueString()), &attributesObj); err != nil {
			return nil, fmt.Errorf("failed to parse attributes: %s", err)
		}
		params["attributes"] = attributesObj
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		var scheduleObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Schedule.ValueString()), &scheduleObj); err != nil {
			return nil, fmt.Errorf("failed to parse schedule: %s", err)
		}
		params["schedule"] = scheduleObj
	}
	if !data.PreScript.IsNull() && !data.PreScript.IsUnknown() {
		params["pre_script"] = data.PreScript.ValueString()
	}
	if !data.PostScript.IsNull() && !data.PostScript.IsUnknown() {
		params["post_script"] = data.PostScript.ValueString()
	}
	if !data.Snapshot.IsNull() && !data.Snapshot.IsUnknown() {
		params["snapshot"] = data.Snapshot.ValueBool()
	}
	if !data.Include.IsNull() && !data.Include.IsUnknown() {
		var includeList []string
		data.Include.ElementsAs(ctx, &includeList, false)
		params["include"] = includeList
	}
	if !data.Exclude.IsNull() && !data.Exclude.IsUnknown() {
		var excludeList []string
		data.Exclude.ElementsAs(ctx, &excludeList, false)
		params["exclude"] = excludeList
	}
	if !data.Args.IsNull() && !data.Args.IsUnknown() {
		params["args"] = data.Args.ValueString()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		params["password"] = data.Password.ValueString()
	}
	if !data.KeepLast.IsNull() && !data.KeepLast.IsUnknown() {
		params["keep_last"] = data.KeepLast.ValueInt64()
	}
	if !data.TransferSetting.IsNull() && !data.TransferSetting.IsUnknown() {
		params["transfer_setting"] = data.TransferSetting.ValueString()
	}
	if !data.CachePath.IsNull() && !data.CachePath.IsUnknown() {
		params["cache_path"] = data.CachePath.ValueString()
	}
	if !data.RateLimit.IsNull() && !data.RateLimit.IsUnknown() {
		params["rate_limit"] = data.RateLimit.ValueInt64()
	}
	return params, nil
}

func NewCloudBackupResource() resource.Resource {
	return &CloudBackupResource{}
}

func (r *CloudBackupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloud_backup"
}

func (r *CloudBackupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *CloudBackupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a new cloud backup task",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the task to display in the UI.",
			},
			"path": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "The local path to back up beginning with `/mnt` or `/dev/zvol`.",
			},
			"credentials": schema.Int64Attribute{
				Required:    true,
				Optional:    false,
				Description: "ID of the cloud credential to use for each backup.",
			},
			"attributes": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Additional information for each backup, e.g. bucket name.",
			},
			"schedule": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Cron schedule dictating when the task should run.",
			},
			"pre_script": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "A Bash script to run immediately before every backup.",
			},
			"post_script": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "A Bash script to run immediately after every backup if it succeeds.",
			},
			"snapshot": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to create a temporary snapshot of the dataset before every backup.",
			},
			"include": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Paths to pass to `restic backup --include`.",
			},
			"exclude": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Paths to pass to `restic backup --exclude`.",
			},
			"args": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "(Slated for removal).",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Can enable/disable the task.",
			},
			"password": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Password for the remote repository.",
			},
			"keep_last": schema.Int64Attribute{
				Required:    true,
				Optional:    false,
				Description: "How many of the most recent backup snapshots to keep after each backup.",
			},
			"transfer_setting": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "* DEFAULT:     * pack size given by `$RESTIC_PACK_SIZE` (default 16 MiB)     * read concurrency give",
			},
			"absolute_paths": schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Preserve absolute paths in each backup (cannot be set when `snapshot=True`).",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown(), boolplanmodifier.RequiresReplace()},
			},
			"cache_path": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Cache path. If not set, performance may degrade.",
			},
			"rate_limit": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum upload/download rate in KiB/s. Passed to `restic --limit-upload` on `cloud_backup.sync` and ",
			},
		},
	}
}

func (r *CloudBackupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CloudBackupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data CloudBackupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildCloudBackupCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("cloud_backup.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create cloud_backup: %s", err))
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
	result, err = r.client.Call("cloud_backup.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back cloud_backup: %s", err))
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
	if v, ok := resultMap["path"]; ok {
		switch val := v.(type) {
		case string:
			data.Path = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Path = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Path = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["credentials"]; ok {
		switch val := v.(type) {
		case float64:
			data.Credentials = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.Credentials = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["attributes"]; ok {
		data.Attributes = jsonKeepPriorIfSubset(data.Attributes, v)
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
	if v, ok := resultMap["keep_last"]; ok {
		switch val := v.(type) {
		case float64:
			data.KeepLast = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.KeepLast = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["absolute_paths"]; ok {
		if bv, ok := v.(bool); ok {
			data.AbsolutePaths = types.BoolValue(bv)
		}
	}
	if v, ok := resultMap["cache_path"]; ok {
		if v == nil {
			data.CachePath = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.CachePath = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.CachePath = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.CachePath = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["rate_limit"]; ok {
		if v == nil {
			data.RateLimit = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.RateLimit = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.RateLimit = types.Int64Value(int64(fv))
					}
				}
			}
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
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
		}
	}
	if !data.PreScript.IsNull() && !data.PreScript.IsUnknown() {
		if v, ok := resultMap["pre_script"]; ok {
			switch val := v.(type) {
			case string:
				data.PreScript = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.PreScript = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.PreScript = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.PostScript.IsNull() && !data.PostScript.IsUnknown() {
		if v, ok := resultMap["post_script"]; ok {
			switch val := v.(type) {
			case string:
				data.PostScript = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.PostScript = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.PostScript = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Snapshot.IsNull() && !data.Snapshot.IsUnknown() {
		if v, ok := resultMap["snapshot"]; ok {
			if bv, ok := v.(bool); ok {
				data.Snapshot = types.BoolValue(bv)
			}
		}
	}
	if !data.Include.IsNull() && !data.Include.IsUnknown() {
		if v, ok := resultMap["include"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Include, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.Exclude.IsNull() && !data.Exclude.IsUnknown() {
		if v, ok := resultMap["exclude"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Exclude, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.Args.IsNull() && !data.Args.IsUnknown() {
		if v, ok := resultMap["args"]; ok {
			switch val := v.(type) {
			case string:
				data.Args = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Args = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Args = types.StringValue(fmt.Sprintf("%v", v))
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
	if !data.TransferSetting.IsNull() && !data.TransferSetting.IsUnknown() {
		if v, ok := resultMap["transfer_setting"]; ok {
			switch val := v.(type) {
			case string:
				data.TransferSetting = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.TransferSetting = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.TransferSetting = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}
	if data.PreScript.IsUnknown() {
		data.PreScript = types.StringNull()
	}
	if data.PostScript.IsUnknown() {
		data.PostScript = types.StringNull()
	}
	if data.Snapshot.IsUnknown() {
		data.Snapshot = types.BoolNull()
	}
	if data.Include.IsUnknown() {
		data.Include, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Exclude.IsUnknown() {
		data.Exclude, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Args.IsUnknown() {
		data.Args = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.TransferSetting.IsUnknown() {
		data.TransferSetting = types.StringNull()
	}
	if data.AbsolutePaths.IsUnknown() {
		data.AbsolutePaths = types.BoolNull()
	}
	if data.CachePath.IsUnknown() {
		data.CachePath = types.StringNull()
	}
	if data.RateLimit.IsUnknown() {
		data.RateLimit = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudBackupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data CloudBackupResourceModel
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

	result, err := r.client.Call("cloud_backup.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read cloud_backup: %s", err))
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
	isImportRead := data.Description.IsNull() && data.Path.IsNull() && data.Credentials.IsNull() && data.Attributes.IsNull() && data.Schedule.IsNull() && data.PreScript.IsNull() && data.PostScript.IsNull() && data.Snapshot.IsNull() && data.Include.IsNull() && data.Exclude.IsNull() && data.Args.IsNull() && data.Enabled.IsNull() && data.Password.IsNull() && data.KeepLast.IsNull() && data.TransferSetting.IsNull() && data.AbsolutePaths.IsNull() && data.CachePath.IsNull() && data.RateLimit.IsNull()
	if v, ok := resultMap["path"]; ok {
		switch val := v.(type) {
		case string:
			data.Path = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Path = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Path = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["credentials"]; ok {
		switch val := v.(type) {
		case float64:
			data.Credentials = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.Credentials = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["attributes"]; ok {
		data.Attributes = jsonKeepPriorIfSubset(data.Attributes, v)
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
	if v, ok := resultMap["keep_last"]; ok {
		switch val := v.(type) {
		case float64:
			data.KeepLast = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.KeepLast = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["absolute_paths"]; ok {
		if bv, ok := v.(bool); ok {
			data.AbsolutePaths = types.BoolValue(bv)
		}
	}
	if v, ok := resultMap["cache_path"]; ok {
		if v == nil {
			data.CachePath = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.CachePath = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.CachePath = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.CachePath = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["rate_limit"]; ok {
		if v == nil {
			data.RateLimit = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.RateLimit = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.RateLimit = types.Int64Value(int64(fv))
					}
				}
			}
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
	if (!data.Schedule.IsNull() && !data.Schedule.IsUnknown()) || isImportRead {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
		}
	}
	if (!data.PreScript.IsNull() && !data.PreScript.IsUnknown()) || isImportRead {
		if v, ok := resultMap["pre_script"]; ok {
			switch val := v.(type) {
			case string:
				data.PreScript = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.PreScript = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.PreScript = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.PostScript.IsNull() && !data.PostScript.IsUnknown()) || isImportRead {
		if v, ok := resultMap["post_script"]; ok {
			switch val := v.(type) {
			case string:
				data.PostScript = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.PostScript = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.PostScript = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.Snapshot.IsNull() && !data.Snapshot.IsUnknown()) || isImportRead {
		if v, ok := resultMap["snapshot"]; ok {
			if bv, ok := v.(bool); ok {
				data.Snapshot = types.BoolValue(bv)
			}
		}
	}
	if (!data.Include.IsNull() && !data.Include.IsUnknown()) || isImportRead {
		if v, ok := resultMap["include"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Include, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if (!data.Exclude.IsNull() && !data.Exclude.IsUnknown()) || isImportRead {
		if v, ok := resultMap["exclude"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Exclude, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if (!data.Args.IsNull() && !data.Args.IsUnknown()) || isImportRead {
		if v, ok := resultMap["args"]; ok {
			switch val := v.(type) {
			case string:
				data.Args = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Args = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Args = types.StringValue(fmt.Sprintf("%v", v))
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
	if (!data.TransferSetting.IsNull() && !data.TransferSetting.IsUnknown()) || isImportRead {
		if v, ok := resultMap["transfer_setting"]; ok {
			switch val := v.(type) {
			case string:
				data.TransferSetting = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.TransferSetting = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.TransferSetting = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}
	if data.PreScript.IsUnknown() {
		data.PreScript = types.StringNull()
	}
	if data.PostScript.IsUnknown() {
		data.PostScript = types.StringNull()
	}
	if data.Snapshot.IsUnknown() {
		data.Snapshot = types.BoolNull()
	}
	if data.Include.IsUnknown() {
		data.Include, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Exclude.IsUnknown() {
		data.Exclude, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Args.IsUnknown() {
		data.Args = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.TransferSetting.IsUnknown() {
		data.TransferSetting = types.StringNull()
	}
	if data.AbsolutePaths.IsUnknown() {
		data.AbsolutePaths = types.BoolNull()
	}
	if data.CachePath.IsUnknown() {
		data.CachePath = types.StringNull()
	}
	if data.RateLimit.IsUnknown() {
		data.RateLimit = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudBackupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data CloudBackupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state CloudBackupResourceModel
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

	params, err := buildCloudBackupUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("cloud_backup.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update cloud_backup: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("cloud_backup.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back cloud_backup: %s", readErr))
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
	if v, ok := resultMap["path"]; ok {
		switch val := v.(type) {
		case string:
			data.Path = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Path = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Path = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["credentials"]; ok {
		switch val := v.(type) {
		case float64:
			data.Credentials = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.Credentials = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["attributes"]; ok {
		data.Attributes = jsonKeepPriorIfSubset(data.Attributes, v)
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
	if v, ok := resultMap["keep_last"]; ok {
		switch val := v.(type) {
		case float64:
			data.KeepLast = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.KeepLast = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["absolute_paths"]; ok {
		if bv, ok := v.(bool); ok {
			data.AbsolutePaths = types.BoolValue(bv)
		}
	}
	if v, ok := resultMap["cache_path"]; ok {
		if v == nil {
			data.CachePath = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.CachePath = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.CachePath = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.CachePath = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["rate_limit"]; ok {
		if v == nil {
			data.RateLimit = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.RateLimit = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.RateLimit = types.Int64Value(int64(fv))
					}
				}
			}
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
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
		}
	}
	if !data.PreScript.IsNull() && !data.PreScript.IsUnknown() {
		if v, ok := resultMap["pre_script"]; ok {
			switch val := v.(type) {
			case string:
				data.PreScript = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.PreScript = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.PreScript = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.PostScript.IsNull() && !data.PostScript.IsUnknown() {
		if v, ok := resultMap["post_script"]; ok {
			switch val := v.(type) {
			case string:
				data.PostScript = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.PostScript = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.PostScript = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Snapshot.IsNull() && !data.Snapshot.IsUnknown() {
		if v, ok := resultMap["snapshot"]; ok {
			if bv, ok := v.(bool); ok {
				data.Snapshot = types.BoolValue(bv)
			}
		}
	}
	if !data.Include.IsNull() && !data.Include.IsUnknown() {
		if v, ok := resultMap["include"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Include, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.Exclude.IsNull() && !data.Exclude.IsUnknown() {
		if v, ok := resultMap["exclude"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Exclude, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.Args.IsNull() && !data.Args.IsUnknown() {
		if v, ok := resultMap["args"]; ok {
			switch val := v.(type) {
			case string:
				data.Args = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Args = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Args = types.StringValue(fmt.Sprintf("%v", v))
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
	if !data.TransferSetting.IsNull() && !data.TransferSetting.IsUnknown() {
		if v, ok := resultMap["transfer_setting"]; ok {
			switch val := v.(type) {
			case string:
				data.TransferSetting = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.TransferSetting = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.TransferSetting = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}
	if data.PreScript.IsUnknown() {
		data.PreScript = types.StringNull()
	}
	if data.PostScript.IsUnknown() {
		data.PostScript = types.StringNull()
	}
	if data.Snapshot.IsUnknown() {
		data.Snapshot = types.BoolNull()
	}
	if data.Include.IsUnknown() {
		data.Include, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Exclude.IsUnknown() {
		data.Exclude, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Args.IsUnknown() {
		data.Args = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.TransferSetting.IsUnknown() {
		data.TransferSetting = types.StringNull()
	}
	if data.AbsolutePaths.IsUnknown() {
		data.AbsolutePaths = types.BoolNull()
	}
	if data.CachePath.IsUnknown() {
		data.CachePath = types.StringNull()
	}
	if data.RateLimit.IsUnknown() {
		data.RateLimit = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *CloudBackupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data CloudBackupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("cloud_backup.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete cloud_backup: %s", err))
		return
	}
}
