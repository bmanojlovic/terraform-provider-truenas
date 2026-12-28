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
	"strings"
	"time"
)

type VirtInstanceResource struct {
	client *client.Client
}

type VirtInstanceResourceModel struct {
	ID             types.String `tfsdk:"id"`
	StartOnCreate  types.Bool   `tfsdk:"start_on_create"`
	Name           types.String `tfsdk:"name"`
	SourceType     types.String `tfsdk:"source_type"`
	StoragePool    types.String `tfsdk:"storage_pool"`
	Image          types.String `tfsdk:"image"`
	RootDiskSize   types.Int64  `tfsdk:"root_disk_size"`
	RootDiskIoBus  types.String `tfsdk:"root_disk_io_bus"`
	Remote         types.String `tfsdk:"remote"`
	InstanceType   types.String `tfsdk:"instance_type"`
	Environment    types.String `tfsdk:"environment"`
	Autostart      types.Bool   `tfsdk:"autostart"`
	Cpu            types.String `tfsdk:"cpu"`
	Devices        types.List   `tfsdk:"devices"`
	Memory         types.Int64  `tfsdk:"memory"`
	PrivilegedMode types.Bool   `tfsdk:"privileged_mode"`
	VncPort        types.Int64  `tfsdk:"vnc_port"`
	EnableVnc      types.Bool   `tfsdk:"enable_vnc"`
	VncPassword    types.String `tfsdk:"vnc_password"`
	SecureBoot     types.Bool   `tfsdk:"secure_boot"`
	ImageOs        types.String `tfsdk:"image_os"`
}

func buildVirtInstanceCreateParams(ctx context.Context, data *VirtInstanceResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Name.IsNull() && !data.Name.IsUnknown() {
		params["name"] = data.Name.ValueString()
	}
	if !data.SourceType.IsNull() && !data.SourceType.IsUnknown() {
		params["source_type"] = data.SourceType.ValueString()
	}
	if !data.StoragePool.IsNull() && !data.StoragePool.IsUnknown() {
		params["storage_pool"] = data.StoragePool.ValueString()
	}
	if !data.Image.IsNull() && !data.Image.IsUnknown() {
		params["image"] = data.Image.ValueString()
	}
	if !data.RootDiskSize.IsNull() && !data.RootDiskSize.IsUnknown() {
		params["root_disk_size"] = data.RootDiskSize.ValueInt64()
	}
	if !data.RootDiskIoBus.IsNull() && !data.RootDiskIoBus.IsUnknown() {
		params["root_disk_io_bus"] = data.RootDiskIoBus.ValueString()
	}
	if !data.Remote.IsNull() && !data.Remote.IsUnknown() {
		params["remote"] = data.Remote.ValueString()
	}
	if !data.InstanceType.IsNull() && !data.InstanceType.IsUnknown() {
		params["instance_type"] = data.InstanceType.ValueString()
	}
	if !data.Environment.IsNull() && !data.Environment.IsUnknown() {
		var environmentObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Environment.ValueString()), &environmentObj); err != nil {
			return nil, fmt.Errorf("failed to parse environment: %s", err)
		}
		params["environment"] = environmentObj
	}
	if !data.Autostart.IsNull() && !data.Autostart.IsUnknown() {
		params["autostart"] = data.Autostart.ValueBool()
	}
	if !data.Cpu.IsNull() && !data.Cpu.IsUnknown() {
		params["cpu"] = data.Cpu.ValueString()
	}
	if !data.Devices.IsNull() && !data.Devices.IsUnknown() {
		var devicesList []string
		data.Devices.ElementsAs(ctx, &devicesList, false)
		params["devices"] = devicesList
	}
	if !data.Memory.IsNull() && !data.Memory.IsUnknown() {
		params["memory"] = data.Memory.ValueInt64()
	}
	if !data.PrivilegedMode.IsNull() && !data.PrivilegedMode.IsUnknown() {
		params["privileged_mode"] = data.PrivilegedMode.ValueBool()
	}
	if !data.VncPort.IsNull() && !data.VncPort.IsUnknown() {
		params["vnc_port"] = data.VncPort.ValueInt64()
	}
	if !data.EnableVnc.IsNull() && !data.EnableVnc.IsUnknown() {
		params["enable_vnc"] = data.EnableVnc.ValueBool()
	}
	if !data.VncPassword.IsNull() && !data.VncPassword.IsUnknown() {
		params["vnc_password"] = data.VncPassword.ValueString()
	}
	if !data.SecureBoot.IsNull() && !data.SecureBoot.IsUnknown() {
		params["secure_boot"] = data.SecureBoot.ValueBool()
	}
	if !data.ImageOs.IsNull() && !data.ImageOs.IsUnknown() {
		params["image_os"] = data.ImageOs.ValueString()
	}
	return params, nil
}

func buildVirtInstanceUpdateParams(ctx context.Context, data *VirtInstanceResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Environment.IsNull() && !data.Environment.IsUnknown() {
		var environmentObj map[string]interface{}
		if err := json.Unmarshal([]byte(data.Environment.ValueString()), &environmentObj); err != nil {
			return nil, fmt.Errorf("failed to parse environment: %s", err)
		}
		params["environment"] = environmentObj
	}
	if !data.Autostart.IsNull() && !data.Autostart.IsUnknown() {
		params["autostart"] = data.Autostart.ValueBool()
	}
	if !data.Cpu.IsNull() && !data.Cpu.IsUnknown() {
		params["cpu"] = data.Cpu.ValueString()
	}
	if !data.Memory.IsNull() && !data.Memory.IsUnknown() {
		params["memory"] = data.Memory.ValueInt64()
	}
	if !data.VncPort.IsNull() && !data.VncPort.IsUnknown() {
		params["vnc_port"] = data.VncPort.ValueInt64()
	}
	if !data.EnableVnc.IsNull() && !data.EnableVnc.IsUnknown() {
		params["enable_vnc"] = data.EnableVnc.ValueBool()
	}
	if !data.VncPassword.IsNull() && !data.VncPassword.IsUnknown() {
		params["vnc_password"] = data.VncPassword.ValueString()
	}
	if !data.SecureBoot.IsNull() && !data.SecureBoot.IsUnknown() {
		params["secure_boot"] = data.SecureBoot.ValueBool()
	}
	if !data.RootDiskSize.IsNull() && !data.RootDiskSize.IsUnknown() {
		params["root_disk_size"] = data.RootDiskSize.ValueInt64()
	}
	if !data.RootDiskIoBus.IsNull() && !data.RootDiskIoBus.IsUnknown() {
		params["root_disk_io_bus"] = data.RootDiskIoBus.ValueString()
	}
	if !data.ImageOs.IsNull() && !data.ImageOs.IsUnknown() {
		params["image_os"] = data.ImageOs.ValueString()
	}
	if !data.PrivilegedMode.IsNull() && !data.PrivilegedMode.IsUnknown() {
		params["privileged_mode"] = data.PrivilegedMode.ValueBool()
	}
	return params, nil
}

func NewVirtInstanceResource() resource.Resource {
	return &VirtInstanceResource{}
}

func (r *VirtInstanceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virt_instance"
}

func (r *VirtInstanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *VirtInstanceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a new virtualized instance.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"start_on_create": schema.BoolAttribute{Optional: true, Description: "Start the resource immediately after creation (default: false)"},
			"name": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Name for the new virtual instance.",
			},
			"source_type": schema.StringAttribute{
				Required:      false,
				Optional:      true,
				Description:   "Source type for instance creation.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"storage_pool": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Storage pool under which to allocate root filesystem. Must be one of the pools     listed in virt.gl",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"image": schema.StringAttribute{
				Required:      true,
				Optional:      false,
				Description:   "Image identifier to use for creating the instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"root_disk_size": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Size of the root disk in GB (minimum 5GB) or `null` to keep current size.",
			},
			"root_disk_io_bus": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "I/O bus type for the root disk or `null` to keep current setting.",
			},
			"remote": schema.StringAttribute{
				Required:      false,
				Optional:      true,
				Description:   "Remote image source to use.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"instance_type": schema.StringAttribute{
				Required:      false,
				Optional:      true,
				Description:   "Type of instance to create.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"environment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Environment variables to set inside the instance.",
			},
			"autostart": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the instance should automatically start when the host boots.",
			},
			"cpu": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "CPU allocation specification or `null` for automatic allocation.",
			},
			"devices": schema.ListAttribute{
				Required:    false,
				Optional:    true,
				ElementType: types.StringType,
				Description: "Array of devices to attach to the instance.",
			},
			"memory": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Memory allocation in bytes or `null` for automatic allocation.",
			},
			"privileged_mode": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "This is only valid for containers and should only be set when container instance which is to be depl",
			},
			"vnc_port": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "TCP port number for VNC access (5900-65535) or `null` to disable VNC.",
			},
			"enable_vnc": schema.BoolAttribute{
				Required:    false,
				Optional:    true,
				Description: "Whether to enable VNC remote access for the instance.",
			},
			"vnc_password": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Setting vnc_password to null will unset VNC password.",
			},
			"secure_boot": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to enable UEFI Secure Boot (VMs only).",
			},
			"image_os": schema.StringAttribute{
				Required:    false,
				Optional:    true,
				Description: "Operating system type for the instance or `null` for auto-detection.",
			},
		},
	}
}

func (r *VirtInstanceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VirtInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VirtInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildVirtInstanceCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.CallWithJob("virt.instance.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create virt_instance: %s", err))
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

	startOnCreate := false
	if !data.StartOnCreate.IsNull() {
		startOnCreate = data.StartOnCreate.ValueBool()
	}
	if startOnCreate {
		_, err = r.client.Call("virt.instance.start", data.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddWarning("Start Failed", fmt.Sprintf("Resource created but failed to start: %s", err.Error()))
		}
	}

	// Read back to populate computed fields
	id := data.ID.ValueString()
	result, err = r.client.Call("virt.instance.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back virt_instance: %s", err))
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
	if v, ok := resultMap["storage_pool"]; ok {
		if v == nil {
			data.StoragePool = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.StoragePool = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.StoragePool = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.StoragePool = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["image"]; ok {
		switch val := v.(type) {
		case string:
			data.Image = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Image = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Image = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["environment"]; ok {
		data.Environment = jsonKeepPriorIfSubset(data.Environment, v)
	}
	if v, ok := resultMap["cpu"]; ok {
		if v == nil {
			data.Cpu = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Cpu = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Cpu = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Cpu = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["memory"]; ok {
		if v == nil {
			data.Memory = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Memory = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Memory = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.RootDiskSize.IsNull() && !data.RootDiskSize.IsUnknown() {
		if v, ok := resultMap["root_disk_size"]; ok {
			switch val := v.(type) {
			case float64:
				data.RootDiskSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.RootDiskSize = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.RootDiskIoBus.IsNull() && !data.RootDiskIoBus.IsUnknown() {
		if v, ok := resultMap["root_disk_io_bus"]; ok {
			switch val := v.(type) {
			case string:
				data.RootDiskIoBus = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.RootDiskIoBus = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.RootDiskIoBus = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Autostart.IsNull() && !data.Autostart.IsUnknown() {
		if v, ok := resultMap["autostart"]; ok {
			if v == nil {
				data.Autostart = types.BoolNull()
			} else {
				if bv, ok := v.(bool); ok {
					data.Autostart = types.BoolValue(bv)
				}
			}
		}
	}
	if !data.PrivilegedMode.IsNull() && !data.PrivilegedMode.IsUnknown() {
		if v, ok := resultMap["privileged_mode"]; ok {
			if bv, ok := v.(bool); ok {
				data.PrivilegedMode = types.BoolValue(bv)
			}
		}
	}
	if data.SourceType.IsUnknown() {
		data.SourceType = types.StringNull()
	}
	if data.StoragePool.IsUnknown() {
		data.StoragePool = types.StringNull()
	}
	if data.RootDiskSize.IsUnknown() {
		data.RootDiskSize = types.Int64Null()
	}
	if data.RootDiskIoBus.IsUnknown() {
		data.RootDiskIoBus = types.StringNull()
	}
	if data.Remote.IsUnknown() {
		data.Remote = types.StringNull()
	}
	if data.InstanceType.IsUnknown() {
		data.InstanceType = types.StringNull()
	}
	if data.Environment.IsUnknown() {
		data.Environment = types.StringNull()
	}
	if data.Autostart.IsUnknown() {
		data.Autostart = types.BoolNull()
	}
	if data.Cpu.IsUnknown() {
		data.Cpu = types.StringNull()
	}
	if data.Devices.IsUnknown() {
		data.Devices, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Memory.IsUnknown() {
		data.Memory = types.Int64Null()
	}
	if data.PrivilegedMode.IsUnknown() {
		data.PrivilegedMode = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VirtInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VirtInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var id interface{}
	var err error
	id = data.ID.ValueString()

	result, err := r.client.Call("virt.instance.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read virt_instance: %s", err))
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
	isImportRead := data.Name.IsNull() && data.SourceType.IsNull() && data.StoragePool.IsNull() && data.Image.IsNull() && data.RootDiskSize.IsNull() && data.RootDiskIoBus.IsNull() && data.Remote.IsNull() && data.InstanceType.IsNull() && data.Environment.IsNull() && data.Autostart.IsNull() && data.Cpu.IsNull() && data.Devices.IsNull() && data.Memory.IsNull() && data.PrivilegedMode.IsNull()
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
	if v, ok := resultMap["storage_pool"]; ok {
		if v == nil {
			data.StoragePool = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.StoragePool = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.StoragePool = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.StoragePool = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["image"]; ok {
		switch val := v.(type) {
		case string:
			data.Image = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Image = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Image = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["environment"]; ok {
		data.Environment = jsonKeepPriorIfSubset(data.Environment, v)
	}
	if v, ok := resultMap["cpu"]; ok {
		if v == nil {
			data.Cpu = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Cpu = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Cpu = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Cpu = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["memory"]; ok {
		if v == nil {
			data.Memory = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Memory = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Memory = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if (!data.RootDiskSize.IsNull() && !data.RootDiskSize.IsUnknown()) || isImportRead {
		if v, ok := resultMap["root_disk_size"]; ok {
			switch val := v.(type) {
			case float64:
				data.RootDiskSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.RootDiskSize = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if (!data.RootDiskIoBus.IsNull() && !data.RootDiskIoBus.IsUnknown()) || isImportRead {
		if v, ok := resultMap["root_disk_io_bus"]; ok {
			switch val := v.(type) {
			case string:
				data.RootDiskIoBus = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.RootDiskIoBus = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.RootDiskIoBus = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.Autostart.IsNull() && !data.Autostart.IsUnknown()) || isImportRead {
		if v, ok := resultMap["autostart"]; ok {
			if v == nil {
				data.Autostart = types.BoolNull()
			} else {
				if bv, ok := v.(bool); ok {
					data.Autostart = types.BoolValue(bv)
				}
			}
		}
	}
	if (!data.PrivilegedMode.IsNull() && !data.PrivilegedMode.IsUnknown()) || isImportRead {
		if v, ok := resultMap["privileged_mode"]; ok {
			if bv, ok := v.(bool); ok {
				data.PrivilegedMode = types.BoolValue(bv)
			}
		}
	}
	if data.SourceType.IsUnknown() {
		data.SourceType = types.StringNull()
	}
	if data.StoragePool.IsUnknown() {
		data.StoragePool = types.StringNull()
	}
	if data.RootDiskSize.IsUnknown() {
		data.RootDiskSize = types.Int64Null()
	}
	if data.RootDiskIoBus.IsUnknown() {
		data.RootDiskIoBus = types.StringNull()
	}
	if data.Remote.IsUnknown() {
		data.Remote = types.StringNull()
	}
	if data.InstanceType.IsUnknown() {
		data.InstanceType = types.StringNull()
	}
	if data.Environment.IsUnknown() {
		data.Environment = types.StringNull()
	}
	if data.Autostart.IsUnknown() {
		data.Autostart = types.BoolNull()
	}
	if data.Cpu.IsUnknown() {
		data.Cpu = types.StringNull()
	}
	if data.Devices.IsUnknown() {
		data.Devices, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Memory.IsUnknown() {
		data.Memory = types.Int64Null()
	}
	if data.PrivilegedMode.IsUnknown() {
		data.PrivilegedMode = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VirtInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data VirtInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state VirtInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var id interface{}
	var err error
	id = state.ID.ValueString()

	params, err := buildVirtInstanceUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.CallWithJob("virt.instance.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update virt_instance: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("virt.instance.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back virt_instance: %s", readErr))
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
	if v, ok := resultMap["storage_pool"]; ok {
		if v == nil {
			data.StoragePool = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.StoragePool = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.StoragePool = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.StoragePool = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["image"]; ok {
		switch val := v.(type) {
		case string:
			data.Image = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.Image = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.Image = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["environment"]; ok {
		data.Environment = jsonKeepPriorIfSubset(data.Environment, v)
	}
	if v, ok := resultMap["cpu"]; ok {
		if v == nil {
			data.Cpu = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Cpu = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Cpu = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Cpu = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["memory"]; ok {
		if v == nil {
			data.Memory = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Memory = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Memory = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.RootDiskSize.IsNull() && !data.RootDiskSize.IsUnknown() {
		if v, ok := resultMap["root_disk_size"]; ok {
			switch val := v.(type) {
			case float64:
				data.RootDiskSize = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.RootDiskSize = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if !data.RootDiskIoBus.IsNull() && !data.RootDiskIoBus.IsUnknown() {
		if v, ok := resultMap["root_disk_io_bus"]; ok {
			switch val := v.(type) {
			case string:
				data.RootDiskIoBus = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.RootDiskIoBus = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.RootDiskIoBus = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Autostart.IsNull() && !data.Autostart.IsUnknown() {
		if v, ok := resultMap["autostart"]; ok {
			if v == nil {
				data.Autostart = types.BoolNull()
			} else {
				if bv, ok := v.(bool); ok {
					data.Autostart = types.BoolValue(bv)
				}
			}
		}
	}
	if !data.PrivilegedMode.IsNull() && !data.PrivilegedMode.IsUnknown() {
		if v, ok := resultMap["privileged_mode"]; ok {
			if bv, ok := v.(bool); ok {
				data.PrivilegedMode = types.BoolValue(bv)
			}
		}
	}
	if data.SourceType.IsUnknown() {
		data.SourceType = types.StringNull()
	}
	if data.StoragePool.IsUnknown() {
		data.StoragePool = types.StringNull()
	}
	if data.RootDiskSize.IsUnknown() {
		data.RootDiskSize = types.Int64Null()
	}
	if data.RootDiskIoBus.IsUnknown() {
		data.RootDiskIoBus = types.StringNull()
	}
	if data.Remote.IsUnknown() {
		data.Remote = types.StringNull()
	}
	if data.InstanceType.IsUnknown() {
		data.InstanceType = types.StringNull()
	}
	if data.Environment.IsUnknown() {
		data.Environment = types.StringNull()
	}
	if data.Autostart.IsUnknown() {
		data.Autostart = types.BoolNull()
	}
	if data.Cpu.IsUnknown() {
		data.Cpu = types.StringNull()
	}
	if data.Devices.IsUnknown() {
		data.Devices, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Memory.IsUnknown() {
		data.Memory = types.Int64Null()
	}
	if data.PrivilegedMode.IsUnknown() {
		data.PrivilegedMode = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VirtInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VirtInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := data.ID.ValueString()

	_, _ = r.client.Call("virt.instance.stop", data.ID.ValueString())
	time.Sleep(2 * time.Second)

	_, err := r.client.CallWithJob("virt.instance.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete virt_instance: %s", err))
		return
	}
}
