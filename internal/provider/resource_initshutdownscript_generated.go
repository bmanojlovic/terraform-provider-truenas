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

type InitshutdownscriptResource struct {
	client *client.Client
}

type InitshutdownscriptResourceModel struct {
	ID      types.String `tfsdk:"id"`
	Type    types.String `tfsdk:"type"`
	Command types.String `tfsdk:"command"`
	Script  types.String `tfsdk:"script"`
	When    types.String `tfsdk:"when"`
	Enabled types.Bool   `tfsdk:"enabled"`
	Timeout types.Int64  `tfsdk:"timeout"`
	Comment types.String `tfsdk:"comment"`
}

func buildInitshutdownscriptCreateParams(ctx context.Context, data *InitshutdownscriptResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Type.IsNull() && !data.Type.IsUnknown() {
		params["type"] = data.Type.ValueString()
	}
	if !data.Command.IsNull() && !data.Command.IsUnknown() {
		params["command"] = data.Command.ValueString()
	}
	if !data.Script.IsNull() && !data.Script.IsUnknown() {
		params["script"] = data.Script.ValueString()
	}
	if !data.When.IsNull() && !data.When.IsUnknown() {
		params["when"] = data.When.ValueString()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Timeout.IsNull() && !data.Timeout.IsUnknown() {
		params["timeout"] = data.Timeout.ValueInt64()
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		params["comment"] = data.Comment.ValueString()
	}
	return params, nil
}

func buildInitshutdownscriptUpdateParams(ctx context.Context, data *InitshutdownscriptResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Type.IsNull() && !data.Type.IsUnknown() {
		params["type"] = data.Type.ValueString()
	}
	if !data.Command.IsNull() && !data.Command.IsUnknown() {
		params["command"] = data.Command.ValueString()
	}
	if !data.Script.IsNull() && !data.Script.IsUnknown() {
		params["script"] = data.Script.ValueString()
	}
	if !data.When.IsNull() && !data.When.IsUnknown() {
		params["when"] = data.When.ValueString()
	}
	if !data.Enabled.IsNull() && !data.Enabled.IsUnknown() {
		params["enabled"] = data.Enabled.ValueBool()
	}
	if !data.Timeout.IsNull() && !data.Timeout.IsUnknown() {
		params["timeout"] = data.Timeout.ValueInt64()
	}
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() {
		params["comment"] = data.Comment.ValueString()
	}
	return params, nil
}

func NewInitshutdownscriptResource() resource.Resource {
	return &InitshutdownscriptResource{}
}

func (r *InitshutdownscriptResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_initshutdownscript"
}

func (r *InitshutdownscriptResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *InitshutdownscriptResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create an initshutdown script task.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"type": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Type of init/shutdown script to execute.  * `COMMAND`: Execute a single command * `SCRIPT`: Execute ",
			},
			"command": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Must be given if `type=\"COMMAND\"`.",
			},
			"script": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Must be given if `type=\"SCRIPT\"`.",
			},
			"when": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "* \"PREINIT\": Early in the boot process before all services have started. * \"POSTINIT\": Late in the b",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the init/shutdown script is enabled to execute.",
			},
			"timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "An integer time in seconds that the system should wait for the execution of the script/command.  A h",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional comment describing the purpose of this script.",
			},
		},
	}
}

func (r *InitshutdownscriptResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *InitshutdownscriptResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data InitshutdownscriptResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildInitshutdownscriptCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("initshutdownscript.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create initshutdownscript: %s", err))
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
	result, err = r.client.Call("initshutdownscript.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back initshutdownscript: %s", err))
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
	if v, ok := resultMap["type"]; ok {
		switch val := v.(type) {
		case string:
			data.Type = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Type = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Type = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["when"]; ok {
		switch val := v.(type) {
		case string:
			data.When = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.When = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.When = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Command.IsNull() && !data.Command.IsUnknown() {
		if v, ok := resultMap["command"]; ok {
			if v == nil {
				data.Command = types.StringNull()
			} else {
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
		}
	}
	if !data.Script.IsNull() && !data.Script.IsUnknown() {
		if v, ok := resultMap["script"]; ok {
			if v == nil {
				data.Script = types.StringNull()
			} else {
				switch val := v.(type) {
				case string:
					data.Script = types.StringValue(val)
				case map[string]interface{}:
					if strVal, ok := val["value"]; ok && strVal != nil {
						data.Script = types.StringValue(fmt.Sprintf("%v", strVal))
					}
				default:
					data.Script = types.StringValue(fmt.Sprintf("%v", v))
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
	if !data.Timeout.IsNull() && !data.Timeout.IsUnknown() {
		if v, ok := resultMap["timeout"]; ok {
			switch val := v.(type) {
			case float64:
				data.Timeout = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Timeout = types.Int64Value(int64(fv))
					}
				}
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
	if data.Command.IsUnknown() {
		data.Command = types.StringNull()
	}
	if data.Script.IsUnknown() {
		data.Script = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Timeout.IsUnknown() {
		data.Timeout = types.Int64Null()
	}
	if data.Comment.IsUnknown() {
		data.Comment = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *InitshutdownscriptResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data InitshutdownscriptResourceModel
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

	result, err := r.client.Call("initshutdownscript.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read initshutdownscript: %s", err))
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
	isImportRead := data.Type.IsNull() && data.Command.IsNull() && data.Script.IsNull() && data.When.IsNull() && data.Enabled.IsNull() && data.Timeout.IsNull() && data.Comment.IsNull()
	if v, ok := resultMap["type"]; ok {
		switch val := v.(type) {
		case string:
			data.Type = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Type = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Type = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["when"]; ok {
		switch val := v.(type) {
		case string:
			data.When = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.When = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.When = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if (!data.Command.IsNull() && !data.Command.IsUnknown()) || isImportRead {
		if v, ok := resultMap["command"]; ok {
			if v == nil {
				data.Command = types.StringNull()
			} else {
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
		}
	}
	if (!data.Script.IsNull() && !data.Script.IsUnknown()) || isImportRead {
		if v, ok := resultMap["script"]; ok {
			if v == nil {
				data.Script = types.StringNull()
			} else {
				switch val := v.(type) {
				case string:
					data.Script = types.StringValue(val)
				case map[string]interface{}:
					if strVal, ok := val["value"]; ok && strVal != nil {
						data.Script = types.StringValue(fmt.Sprintf("%v", strVal))
					}
				default:
					data.Script = types.StringValue(fmt.Sprintf("%v", v))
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
	if (!data.Timeout.IsNull() && !data.Timeout.IsUnknown()) || isImportRead {
		if v, ok := resultMap["timeout"]; ok {
			switch val := v.(type) {
			case float64:
				data.Timeout = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Timeout = types.Int64Value(int64(fv))
					}
				}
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
	if data.Command.IsUnknown() {
		data.Command = types.StringNull()
	}
	if data.Script.IsUnknown() {
		data.Script = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Timeout.IsUnknown() {
		data.Timeout = types.Int64Null()
	}
	if data.Comment.IsUnknown() {
		data.Comment = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *InitshutdownscriptResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data InitshutdownscriptResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state InitshutdownscriptResourceModel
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

	params, err := buildInitshutdownscriptUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("initshutdownscript.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update initshutdownscript: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("initshutdownscript.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back initshutdownscript: %s", readErr))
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
	if v, ok := resultMap["type"]; ok {
		switch val := v.(type) {
		case string:
			data.Type = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Type = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Type = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["when"]; ok {
		switch val := v.(type) {
		case string:
			data.When = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.When = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.When = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if !data.Command.IsNull() && !data.Command.IsUnknown() {
		if v, ok := resultMap["command"]; ok {
			if v == nil {
				data.Command = types.StringNull()
			} else {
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
		}
	}
	if !data.Script.IsNull() && !data.Script.IsUnknown() {
		if v, ok := resultMap["script"]; ok {
			if v == nil {
				data.Script = types.StringNull()
			} else {
				switch val := v.(type) {
				case string:
					data.Script = types.StringValue(val)
				case map[string]interface{}:
					if strVal, ok := val["value"]; ok && strVal != nil {
						data.Script = types.StringValue(fmt.Sprintf("%v", strVal))
					}
				default:
					data.Script = types.StringValue(fmt.Sprintf("%v", v))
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
	if !data.Timeout.IsNull() && !data.Timeout.IsUnknown() {
		if v, ok := resultMap["timeout"]; ok {
			switch val := v.(type) {
			case float64:
				data.Timeout = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Timeout = types.Int64Value(int64(fv))
					}
				}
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
	if data.Command.IsUnknown() {
		data.Command = types.StringNull()
	}
	if data.Script.IsUnknown() {
		data.Script = types.StringNull()
	}
	if data.Enabled.IsUnknown() {
		data.Enabled = types.BoolNull()
	}
	if data.Timeout.IsUnknown() {
		data.Timeout = types.Int64Null()
	}
	if data.Comment.IsUnknown() {
		data.Comment = types.StringNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *InitshutdownscriptResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data InitshutdownscriptResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.Atoi(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid ID", fmt.Sprintf("Cannot parse ID: %s", err))
		return
	}

	_, err = r.client.Call("initshutdownscript.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete initshutdownscript: %s", err))
		return
	}
}
