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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"strings"
)

type PoolSnapshottaskResource struct {
	client *client.Client
}

type PoolSnapshottaskResourceModel struct {
	ID                types.String `tfsdk:"id"`
	Dataset           types.String `tfsdk:"dataset"`
	Recursive         types.Bool   `tfsdk:"recursive"`
	LifetimeValue     types.Int64  `tfsdk:"lifetime_value"`
	LifetimeUnit      types.String `tfsdk:"lifetime_unit"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	Exclude           types.List   `tfsdk:"exclude"`
	NamingSchema      types.String `tfsdk:"naming_schema"`
	AllowEmpty        types.Bool   `tfsdk:"allow_empty"`
	Schedule          types.String `tfsdk:"schedule"`
	FixateRemovalDate types.Bool   `tfsdk:"fixate_removal_date"`
}

func buildPoolSnapshottaskCreateParams(ctx context.Context, data *PoolSnapshottaskResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Dataset.IsNull() && !data.Dataset.IsUnknown() {
		params["dataset"] = data.Dataset.ValueString()
	}
	if !data.Recursive.IsNull() && !data.Recursive.IsUnknown() {
		params["recursive"] = data.Recursive.ValueBool()
	}
	if !data.LifetimeValue.IsNull() && !data.LifetimeValue.IsUnknown() {
		params["lifetime_value"] = data.LifetimeValue.ValueInt64()
	}
	if !data.LifetimeUnit.IsNull() && !data.LifetimeUnit.IsUnknown() {
		params["lifetime_unit"] = data.LifetimeUnit.ValueString()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Exclude.IsNull() && !data.Exclude.IsUnknown() {
		var excludeList []string
		data.Exclude.ElementsAs(ctx, &excludeList, false)
		params["exclude"] = excludeList
	}
	if !data.NamingSchema.IsNull() && !data.NamingSchema.IsUnknown() {
		params["naming_schema"] = data.NamingSchema.ValueString()
	}
	if !data.AllowEmpty.IsNull() && !data.AllowEmpty.IsUnknown() {
		params["allow_empty"] = data.AllowEmpty.ValueBool()
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		var scheduleObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Schedule.ValueString()), &scheduleObj); err != nil {
			return nil, fmt.Errorf("failed to parse schedule: %s", err)
		}
		params["schedule"] = scheduleObj
	}
	if !data.FixateRemovalDate.IsNull() && !data.FixateRemovalDate.IsUnknown() {
		params["fixate_removal_date"] = data.FixateRemovalDate.ValueBool()
	}
	return params, nil
}

func buildPoolSnapshottaskUpdateParams(ctx context.Context, data *PoolSnapshottaskResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Dataset.IsNull() && !data.Dataset.IsUnknown() {
		params["dataset"] = data.Dataset.ValueString()
	}
	if !data.Recursive.IsNull() && !data.Recursive.IsUnknown() {
		params["recursive"] = data.Recursive.ValueBool()
	}
	if !data.LifetimeValue.IsNull() && !data.LifetimeValue.IsUnknown() {
		params["lifetime_value"] = data.LifetimeValue.ValueInt64()
	}
	if !data.LifetimeUnit.IsNull() && !data.LifetimeUnit.IsUnknown() {
		params["lifetime_unit"] = data.LifetimeUnit.ValueString()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Exclude.IsNull() && !data.Exclude.IsUnknown() {
		var excludeList []string
		data.Exclude.ElementsAs(ctx, &excludeList, false)
		params["exclude"] = excludeList
	}
	if !data.NamingSchema.IsNull() && !data.NamingSchema.IsUnknown() {
		params["naming_schema"] = data.NamingSchema.ValueString()
	}
	if !data.AllowEmpty.IsNull() && !data.AllowEmpty.IsUnknown() {
		params["allow_empty"] = data.AllowEmpty.ValueBool()
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		var scheduleObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Schedule.ValueString()), &scheduleObj); err != nil {
			return nil, fmt.Errorf("failed to parse schedule: %s", err)
		}
		params["schedule"] = scheduleObj
	}
	if !data.FixateRemovalDate.IsNull() && !data.FixateRemovalDate.IsUnknown() {
		params["fixate_removal_date"] = data.FixateRemovalDate.ValueBool()
	}
	return params, nil
}

func NewPoolSnapshottaskResource() resource.Resource {
	return &PoolSnapshottaskResource{}
}

func (r *PoolSnapshottaskResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pool_snapshottask"
}

func (r *PoolSnapshottaskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *PoolSnapshottaskResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a Periodic Snapshot Task",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"dataset": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "The dataset to take snapshots of.",
			},
			"recursive": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to recursively snapshot child datasets.",
			},
			"lifetime_value": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Number of time units to retain snapshots. `lifetime_unit` gives the time unit.",
			},
			"lifetime_unit": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Unit of time for snapshot retention.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether this periodic snapshot task is enabled.",
			},
			"exclude": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Array of dataset patterns to exclude from recursive snapshots.",
			},
			"naming_schema": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Naming pattern for generated snapshots using strftime format.",
			},
			"allow_empty": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to take snapshots even if no data has changed.",
			},
			"schedule": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Cron schedule for when snapshots should be taken.",
			},
			"fixate_removal_date": schema.BoolAttribute{
				Required:    false,
				Optional:    true,
				Description: "Whether to fix the removal date of existing snapshots when retention settings change.",
			},
		},
	}
}

func (r *PoolSnapshottaskResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *PoolSnapshottaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data PoolSnapshottaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildPoolSnapshottaskCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("pool.snapshottask.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create pool_snapshottask: %s", err))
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
	result, err = r.client.Call("pool.snapshottask.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back pool_snapshottask: %s", err))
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
	if v, ok := resultMap["dataset"]; ok {
		switch val := v.(type) {
		case string:
			data.Dataset = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Dataset = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Dataset = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Recursive.IsNull() && !data.Recursive.IsUnknown() {
		if v, ok := resultMap["recursive"]; ok {
			if bv, ok := v.(bool); ok {
				data.Recursive = types.BoolValue(bv)
			}
		}
	}
	if !data.LifetimeValue.IsNull() && !data.LifetimeValue.IsUnknown() {
		if v, ok := resultMap["lifetime_value"]; ok {
			switch val := v.(type) {
			case float64:
				data.LifetimeValue = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.LifetimeValue = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.LifetimeUnit.IsNull() && !data.LifetimeUnit.IsUnknown() {
		if v, ok := resultMap["lifetime_unit"]; ok {
			switch val := v.(type) {
			case string:
				data.LifetimeUnit = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.LifetimeUnit = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.LifetimeUnit = types.StringValue(fmt.Sprintf("%v", v))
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
	if !data.NamingSchema.IsNull() && !data.NamingSchema.IsUnknown() {
		if v, ok := resultMap["naming_schema"]; ok {
			switch val := v.(type) {
			case string:
				data.NamingSchema = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.NamingSchema = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.NamingSchema = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.AllowEmpty.IsNull() && !data.AllowEmpty.IsUnknown() {
		if v, ok := resultMap["allow_empty"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowEmpty = types.BoolValue(bv)
			}
		}
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
		}
	}
	if data.Recursive.IsUnknown() {
		data.Recursive = types.BoolNull()
	}
	if data.LifetimeValue.IsUnknown() {
		data.LifetimeValue = types.Int64Null()
	}
	if data.LifetimeUnit.IsUnknown() {
		data.LifetimeUnit = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Exclude.IsUnknown() {
		data.Exclude, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.NamingSchema.IsUnknown() {
		data.NamingSchema = types.StringNull()
	}
	if data.AllowEmpty.IsUnknown() {
		data.AllowEmpty = types.BoolNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PoolSnapshottaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data PoolSnapshottaskResourceModel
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

	result, err := r.client.Call("pool.snapshottask.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read pool_snapshottask: %s", err))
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
	isImportRead := data.Dataset.IsNull() && data.Recursive.IsNull() && data.LifetimeValue.IsNull() && data.LifetimeUnit.IsNull() && data.Enabled.IsNull() && data.Exclude.IsNull() && data.NamingSchema.IsNull() && data.AllowEmpty.IsNull() && data.Schedule.IsNull()
	if v, ok := resultMap["dataset"]; ok {
		switch val := v.(type) {
		case string:
			data.Dataset = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Dataset = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Dataset = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if (!data.Recursive.IsNull() && !data.Recursive.IsUnknown()) || isImportRead {
		if v, ok := resultMap["recursive"]; ok {
			if bv, ok := v.(bool); ok {
				data.Recursive = types.BoolValue(bv)
			}
		}
	}
	if (!data.LifetimeValue.IsNull() && !data.LifetimeValue.IsUnknown()) || isImportRead {
		if v, ok := resultMap["lifetime_value"]; ok {
			switch val := v.(type) {
			case float64:
				data.LifetimeValue = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.LifetimeValue = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if (!data.LifetimeUnit.IsNull() && !data.LifetimeUnit.IsUnknown()) || isImportRead {
		if v, ok := resultMap["lifetime_unit"]; ok {
			switch val := v.(type) {
			case string:
				data.LifetimeUnit = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.LifetimeUnit = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.LifetimeUnit = types.StringValue(fmt.Sprintf("%v", v))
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
	if (!data.NamingSchema.IsNull() && !data.NamingSchema.IsUnknown()) || isImportRead {
		if v, ok := resultMap["naming_schema"]; ok {
			switch val := v.(type) {
			case string:
				data.NamingSchema = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.NamingSchema = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.NamingSchema = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.AllowEmpty.IsNull() && !data.AllowEmpty.IsUnknown()) || isImportRead {
		if v, ok := resultMap["allow_empty"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowEmpty = types.BoolValue(bv)
			}
		}
	}
	if (!data.Schedule.IsNull() && !data.Schedule.IsUnknown()) || isImportRead {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
		}
	}
	if data.Recursive.IsUnknown() {
		data.Recursive = types.BoolNull()
	}
	if data.LifetimeValue.IsUnknown() {
		data.LifetimeValue = types.Int64Null()
	}
	if data.LifetimeUnit.IsUnknown() {
		data.LifetimeUnit = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Exclude.IsUnknown() {
		data.Exclude, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.NamingSchema.IsUnknown() {
		data.NamingSchema = types.StringNull()
	}
	if data.AllowEmpty.IsUnknown() {
		data.AllowEmpty = types.BoolNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PoolSnapshottaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data PoolSnapshottaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state PoolSnapshottaskResourceModel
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

	params, err := buildPoolSnapshottaskUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("pool.snapshottask.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update pool_snapshottask: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("pool.snapshottask.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back pool_snapshottask: %s", readErr))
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
	if v, ok := resultMap["dataset"]; ok {
		switch val := v.(type) {
		case string:
			data.Dataset = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Dataset = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Dataset = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Recursive.IsNull() && !data.Recursive.IsUnknown() {
		if v, ok := resultMap["recursive"]; ok {
			if bv, ok := v.(bool); ok {
				data.Recursive = types.BoolValue(bv)
			}
		}
	}
	if !data.LifetimeValue.IsNull() && !data.LifetimeValue.IsUnknown() {
		if v, ok := resultMap["lifetime_value"]; ok {
			switch val := v.(type) {
			case float64:
				data.LifetimeValue = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.LifetimeValue = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.LifetimeUnit.IsNull() && !data.LifetimeUnit.IsUnknown() {
		if v, ok := resultMap["lifetime_unit"]; ok {
			switch val := v.(type) {
			case string:
				data.LifetimeUnit = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.LifetimeUnit = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.LifetimeUnit = types.StringValue(fmt.Sprintf("%v", v))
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
	if !data.NamingSchema.IsNull() && !data.NamingSchema.IsUnknown() {
		if v, ok := resultMap["naming_schema"]; ok {
			switch val := v.(type) {
			case string:
				data.NamingSchema = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.NamingSchema = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.NamingSchema = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.AllowEmpty.IsNull() && !data.AllowEmpty.IsUnknown() {
		if v, ok := resultMap["allow_empty"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowEmpty = types.BoolValue(bv)
			}
		}
	}
	if !data.Schedule.IsNull() && !data.Schedule.IsUnknown() {
		if v, ok := resultMap["schedule"]; ok {
			data.Schedule = jsonKeepPriorIfSubset(data.Schedule, v)
		}
	}
	if data.Recursive.IsUnknown() {
		data.Recursive = types.BoolNull()
	}
	if data.LifetimeValue.IsUnknown() {
		data.LifetimeValue = types.Int64Null()
	}
	if data.LifetimeUnit.IsUnknown() {
		data.LifetimeUnit = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Exclude.IsUnknown() {
		data.Exclude, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.NamingSchema.IsUnknown() {
		data.NamingSchema = types.StringNull()
	}
	if data.AllowEmpty.IsUnknown() {
		data.AllowEmpty = types.BoolNull()
	}
	if data.Schedule.IsUnknown() {
		data.Schedule = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PoolSnapshottaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data PoolSnapshottaskResourceModel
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

	_, err = r.client.Call("pool.snapshottask.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete pool_snapshottask: %s", err))
		return
	}
}
