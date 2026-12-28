package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bmanojlovic/terraform-provider-truenas/internal/client"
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

type PoolResource struct {
	client *client.Client
}

type PoolResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	Encryption            types.Bool   `tfsdk:"encryption"`
	DedupTableQuota       types.String `tfsdk:"dedup_table_quota"`
	DedupTableQuotaValue  types.Int64  `tfsdk:"dedup_table_quota_value"`
	Deduplication         types.String `tfsdk:"deduplication"`
	Checksum              types.String `tfsdk:"checksum"`
	EncryptionOptions     types.String `tfsdk:"encryption_options"`
	Topology              types.String `tfsdk:"topology"`
	AllowDuplicateSerials types.Bool   `tfsdk:"allow_duplicate_serials"`
	Autotrim              types.String `tfsdk:"autotrim"`
}

func buildPoolCreateParams(ctx context.Context, data *PoolResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Name.IsNull() && !data.Name.IsUnknown() {
		params["name"] = data.Name.ValueString()
	}
	if !data.Encryption.IsNull() && !data.Encryption.IsUnknown() {
		params["encryption"] = data.Encryption.ValueBool()
	}
	if !data.DedupTableQuota.IsNull() && !data.DedupTableQuota.IsUnknown() {
		params["dedup_table_quota"] = data.DedupTableQuota.ValueString()
	}
	if !data.DedupTableQuotaValue.IsNull() && !data.DedupTableQuotaValue.IsUnknown() {
		params["dedup_table_quota_value"] = data.DedupTableQuotaValue.ValueInt64()
	}
	if !data.Deduplication.IsNull() && !data.Deduplication.IsUnknown() {
		params["deduplication"] = data.Deduplication.ValueString()
	}
	if !data.Checksum.IsNull() && !data.Checksum.IsUnknown() {
		params["checksum"] = data.Checksum.ValueString()
	}
	if !data.EncryptionOptions.IsNull() && !data.EncryptionOptions.IsUnknown() {
		var encryption_optionsObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.EncryptionOptions.ValueString()), &encryption_optionsObj); err != nil {
			return nil, fmt.Errorf("failed to parse encryption_options: %s", err)
		}
		params["encryption_options"] = encryption_optionsObj
	}
	if !data.Topology.IsNull() && !data.Topology.IsUnknown() {
		var topologyObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Topology.ValueString()), &topologyObj); err != nil {
			return nil, fmt.Errorf("failed to parse topology: %s", err)
		}
		params["topology"] = topologyObj
	}
	if !data.AllowDuplicateSerials.IsNull() && !data.AllowDuplicateSerials.IsUnknown() {
		params["allow_duplicate_serials"] = data.AllowDuplicateSerials.ValueBool()
	}
	if !data.Autotrim.IsNull() && !data.Autotrim.IsUnknown() {
		params["autotrim"] = data.Autotrim.ValueString()
	}
	return params, nil
}

func buildPoolUpdateParams(ctx context.Context, data *PoolResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.DedupTableQuota.IsNull() && !data.DedupTableQuota.IsUnknown() {
		params["dedup_table_quota"] = data.DedupTableQuota.ValueString()
	}
	if !data.DedupTableQuotaValue.IsNull() && !data.DedupTableQuotaValue.IsUnknown() {
		params["dedup_table_quota_value"] = data.DedupTableQuotaValue.ValueInt64()
	}
	if !data.Topology.IsNull() && !data.Topology.IsUnknown() {
		var topologyObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Topology.ValueString()), &topologyObj); err != nil {
			return nil, fmt.Errorf("failed to parse topology: %s", err)
		}
		params["topology"] = topologyObj
	}
	if !data.AllowDuplicateSerials.IsNull() && !data.AllowDuplicateSerials.IsUnknown() {
		params["allow_duplicate_serials"] = data.AllowDuplicateSerials.ValueBool()
	}
	if !data.Autotrim.IsNull() && !data.Autotrim.IsUnknown() {
		params["autotrim"] = data.Autotrim.ValueString()
	}
	return params, nil
}

func NewPoolResource() resource.Resource {
	return &PoolResource{}
}

func (r *PoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pool"
}

func (r *PoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *PoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a new ZFS Pool.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Name for the new storage pool.",
			},
			"encryption": schema.BoolAttribute{
				Required:      false,
				Optional:      true,
				Description:   "If set, create a ZFS encrypted root dataset for this pool.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"dedup_table_quota": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "How to manage the deduplication table quota allocation.",
			},
			"dedup_table_quota_value": schema.Int64Attribute{
				Required:    false,
				Optional:    true,
				Description: "Custom quota value in bytes when `dedup_table_quota` is set to CUSTOM.",
			},
			"deduplication": schema.StringAttribute{
				Required:      false,
				Optional:      true,
				Description:   "Make sure no block of data is duplicated in the pool. If set to `VERIFY` and two blocks have similar",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"checksum": schema.StringAttribute{
				Required:      false,
				Optional:      true,
				Description:   "Checksum algorithm to use for data integrity verification.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"encryption_options": schema.StringAttribute{
				Required:      false,
				Optional:      true,
				Description:   "Specify configuration for encryption of root dataset.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"topology": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Updated topology configuration for adding new vdevs to the pool.",
			},
			"allow_duplicate_serials": schema.BoolAttribute{
				Required:    false,
				Optional:    true,
				Description: "Whether to allow disks with duplicate serial numbers in the pool.",
			},
			"autotrim": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable automatic TRIM operations on the pool.",
			},
		},
	}
}

func (r *PoolResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *PoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildPoolCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.CallWithJob("pool.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create pool: %s", err))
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
	result, err = r.client.Call("pool.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back pool: %s", err))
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
	if v, ok := resultMap["dedup_table_quota_value"]; ok {
		if v == nil {
			data.DedupTableQuotaValue = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.DedupTableQuotaValue = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.DedupTableQuotaValue = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["topology"]; ok {
		data.Topology = jsonKeepPriorIfSubset(data.Topology, v)
	}
	if !data.DedupTableQuota.IsNull() && !data.DedupTableQuota.IsUnknown() {
		if v, ok := resultMap["dedup_table_quota"]; ok {
			switch val := v.(type) {
			case string:
				data.DedupTableQuota = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.DedupTableQuota = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.DedupTableQuota = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.AllowDuplicateSerials.IsNull() && !data.AllowDuplicateSerials.IsUnknown() {
		if v, ok := resultMap["allow_duplicate_serials"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowDuplicateSerials = types.BoolValue(bv)
			}
		}
	}
	if data.Encryption.IsUnknown() {
		data.Encryption = types.BoolNull()
	}
	if data.DedupTableQuota.IsUnknown() {
		data.DedupTableQuota = types.StringNull()
	}
	if data.DedupTableQuotaValue.IsUnknown() {
		data.DedupTableQuotaValue = types.Int64Null()
	}
	if data.Deduplication.IsUnknown() {
		data.Deduplication = types.StringNull()
	}
	if data.Checksum.IsUnknown() {
		data.Checksum = types.StringNull()
	}
	if data.EncryptionOptions.IsUnknown() {
		data.EncryptionOptions = types.StringNull()
	}
	if data.AllowDuplicateSerials.IsUnknown() {
		data.AllowDuplicateSerials = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data PoolResourceModel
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

	result, err := r.client.Call("pool.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read pool: %s", err))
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
	isImportRead := data.Name.IsNull() && data.Encryption.IsNull() && data.DedupTableQuota.IsNull() && data.DedupTableQuotaValue.IsNull() && data.Deduplication.IsNull() && data.Checksum.IsNull() && data.EncryptionOptions.IsNull() && data.Topology.IsNull() && data.AllowDuplicateSerials.IsNull()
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
	if v, ok := resultMap["dedup_table_quota_value"]; ok {
		if v == nil {
			data.DedupTableQuotaValue = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.DedupTableQuotaValue = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.DedupTableQuotaValue = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["topology"]; ok {
		data.Topology = jsonKeepPriorIfSubset(data.Topology, v)
	}
	if (!data.DedupTableQuota.IsNull() && !data.DedupTableQuota.IsUnknown()) || isImportRead {
		if v, ok := resultMap["dedup_table_quota"]; ok {
			switch val := v.(type) {
			case string:
				data.DedupTableQuota = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.DedupTableQuota = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.DedupTableQuota = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.AllowDuplicateSerials.IsNull() && !data.AllowDuplicateSerials.IsUnknown()) || isImportRead {
		if v, ok := resultMap["allow_duplicate_serials"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowDuplicateSerials = types.BoolValue(bv)
			}
		}
	}
	if data.Encryption.IsUnknown() {
		data.Encryption = types.BoolNull()
	}
	if data.DedupTableQuota.IsUnknown() {
		data.DedupTableQuota = types.StringNull()
	}
	if data.DedupTableQuotaValue.IsUnknown() {
		data.DedupTableQuotaValue = types.Int64Null()
	}
	if data.Deduplication.IsUnknown() {
		data.Deduplication = types.StringNull()
	}
	if data.Checksum.IsUnknown() {
		data.Checksum = types.StringNull()
	}
	if data.EncryptionOptions.IsUnknown() {
		data.EncryptionOptions = types.StringNull()
	}
	if data.AllowDuplicateSerials.IsUnknown() {
		data.AllowDuplicateSerials = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state PoolResourceModel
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

	params, err := buildPoolUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.CallWithJob("pool.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update pool: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("pool.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back pool: %s", readErr))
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
	if v, ok := resultMap["dedup_table_quota_value"]; ok {
		if v == nil {
			data.DedupTableQuotaValue = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.DedupTableQuotaValue = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.DedupTableQuotaValue = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["topology"]; ok {
		data.Topology = jsonKeepPriorIfSubset(data.Topology, v)
	}
	if !data.DedupTableQuota.IsNull() && !data.DedupTableQuota.IsUnknown() {
		if v, ok := resultMap["dedup_table_quota"]; ok {
			switch val := v.(type) {
			case string:
				data.DedupTableQuota = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.DedupTableQuota = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.DedupTableQuota = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.AllowDuplicateSerials.IsNull() && !data.AllowDuplicateSerials.IsUnknown() {
		if v, ok := resultMap["allow_duplicate_serials"]; ok {
			if bv, ok := v.(bool); ok {
				data.AllowDuplicateSerials = types.BoolValue(bv)
			}
		}
	}
	if data.Encryption.IsUnknown() {
		data.Encryption = types.BoolNull()
	}
	if data.DedupTableQuota.IsUnknown() {
		data.DedupTableQuota = types.StringNull()
	}
	if data.DedupTableQuotaValue.IsUnknown() {
		data.DedupTableQuotaValue = types.Int64Null()
	}
	if data.Deduplication.IsUnknown() {
		data.Deduplication = types.StringNull()
	}
	if data.Checksum.IsUnknown() {
		data.Checksum = types.StringNull()
	}
	if data.EncryptionOptions.IsUnknown() {
		data.EncryptionOptions = types.StringNull()
	}
	if data.AllowDuplicateSerials.IsUnknown() {
		data.AllowDuplicateSerials = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data PoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("pool.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete pool: %s", err))
		return
	}
}
