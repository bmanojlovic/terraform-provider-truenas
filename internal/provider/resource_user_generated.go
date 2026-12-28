package provider

import (
	"context"
	"fmt"
	"github.com/bmanojlovic/terraform-provider-truenas/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strconv"
	"strings"
)

type UserResource struct {
	client *client.Client
}

type UserResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	Uid                  types.Int64  `tfsdk:"uid"`
	Username             types.String `tfsdk:"username"`
	Home                 types.String `tfsdk:"home"`
	Shell                types.String `tfsdk:"shell"`
	FullName             types.String `tfsdk:"full_name"`
	Smb                  types.Bool   `tfsdk:"smb"`
	UsernsIdmap          types.Int64  `tfsdk:"userns_idmap"`
	Group                types.Int64  `tfsdk:"group"`
	Groups               types.List   `tfsdk:"groups"`
	PasswordDisabled     types.Bool   `tfsdk:"password_disabled"`
	SshPasswordEnabled   types.Bool   `tfsdk:"ssh_password_enabled"`
	Sshpubkey            types.String `tfsdk:"sshpubkey"`
	Locked               types.Bool   `tfsdk:"locked"`
	SudoCommands         types.List   `tfsdk:"sudo_commands"`
	SudoCommandsNopasswd types.List   `tfsdk:"sudo_commands_nopasswd"`
	Email                types.String `tfsdk:"email"`
	GroupCreate          types.Bool   `tfsdk:"group_create"`
	HomeCreate           types.Bool   `tfsdk:"home_create"`
	HomeMode             types.String `tfsdk:"home_mode"`
	Password             types.String `tfsdk:"password"`
	RandomPassword       types.Bool   `tfsdk:"random_password"`
}

func buildUserCreateParams(ctx context.Context, data *UserResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Uid.IsNull() && !data.Uid.IsUnknown() {
		params["uid"] = data.Uid.ValueInt64()
	}
	if !data.Username.IsNull() && !data.Username.IsUnknown() {
		params["username"] = data.Username.ValueString()
	}
	if !data.Home.IsNull() && !data.Home.IsUnknown() {
		params["home"] = data.Home.ValueString()
	}
	if !data.Shell.IsNull() && !data.Shell.IsUnknown() {
		params["shell"] = data.Shell.ValueString()
	}
	if !data.FullName.IsNull() && !data.FullName.IsUnknown() {
		params["full_name"] = data.FullName.ValueString()
	}
	if !data.Smb.IsNull() && !data.Smb.IsUnknown() {
		params["smb"] = data.Smb.ValueBool()
	}
	if !data.UsernsIdmap.IsNull() && !data.UsernsIdmap.IsUnknown() {
		params["userns_idmap"] = data.UsernsIdmap.ValueInt64()
	}
	if !data.Group.IsNull() && !data.Group.IsUnknown() {
		params["group"] = data.Group.ValueInt64()
	}
	if !data.Groups.IsNull() && !data.Groups.IsUnknown() {
		var groupsList []string
		data.Groups.ElementsAs(ctx, &groupsList, false)
		params["groups"] = groupsList
	}
	if !data.PasswordDisabled.IsNull() && !data.PasswordDisabled.IsUnknown() {
		params["password_disabled"] = data.PasswordDisabled.ValueBool()
	}
	if !data.SshPasswordEnabled.IsNull() && !data.SshPasswordEnabled.IsUnknown() {
		params["ssh_password_enabled"] = data.SshPasswordEnabled.ValueBool()
	}
	if !data.Sshpubkey.IsNull() && !data.Sshpubkey.IsUnknown() {
		params["sshpubkey"] = data.Sshpubkey.ValueString()
	}
	if !data.Locked.IsNull() && !data.Locked.IsUnknown() {
		params["locked"] = data.Locked.ValueBool()
	}
	if !data.SudoCommands.IsNull() && !data.SudoCommands.IsUnknown() {
		var sudo_commandsList []string
		data.SudoCommands.ElementsAs(ctx, &sudo_commandsList, false)
		params["sudo_commands"] = sudo_commandsList
	}
	if !data.SudoCommandsNopasswd.IsNull() && !data.SudoCommandsNopasswd.IsUnknown() {
		var sudo_commands_nopasswdList []string
		data.SudoCommandsNopasswd.ElementsAs(ctx, &sudo_commands_nopasswdList, false)
		params["sudo_commands_nopasswd"] = sudo_commands_nopasswdList
	}
	if !data.Email.IsNull() && !data.Email.IsUnknown() {
		params["email"] = data.Email.ValueString()
	}
	if !data.GroupCreate.IsNull() && !data.GroupCreate.IsUnknown() {
		params["group_create"] = data.GroupCreate.ValueBool()
	}
	if !data.HomeCreate.IsNull() && !data.HomeCreate.IsUnknown() {
		params["home_create"] = data.HomeCreate.ValueBool()
	}
	if !data.HomeMode.IsNull() && !data.HomeMode.IsUnknown() {
		params["home_mode"] = data.HomeMode.ValueString()
	}
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		params["password"] = data.Password.ValueString()
	}
	if !data.RandomPassword.IsNull() && !data.RandomPassword.IsUnknown() {
		params["random_password"] = data.RandomPassword.ValueBool()
	}
	return params, nil
}

func buildUserUpdateParams(ctx context.Context, data *UserResourceModel) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if !data.Username.IsNull() && !data.Username.IsUnknown() {
		params["username"] = data.Username.ValueString()
	}
	if !data.Home.IsNull() && !data.Home.IsUnknown() {
		params["home"] = data.Home.ValueString()
	}
	if !data.Shell.IsNull() && !data.Shell.IsUnknown() {
		params["shell"] = data.Shell.ValueString()
	}
	if !data.FullName.IsNull() && !data.FullName.IsUnknown() {
		params["full_name"] = data.FullName.ValueString()
	}
	if !data.Smb.IsNull() && !data.Smb.IsUnknown() {
		params["smb"] = data.Smb.ValueBool()
	}
	if !data.UsernsIdmap.IsNull() && !data.UsernsIdmap.IsUnknown() {
		params["userns_idmap"] = data.UsernsIdmap.ValueInt64()
	}
	if !data.Group.IsNull() && !data.Group.IsUnknown() {
		params["group"] = data.Group.ValueInt64()
	}
	if !data.Groups.IsNull() && !data.Groups.IsUnknown() {
		var groupsList []string
		data.Groups.ElementsAs(ctx, &groupsList, false)
		params["groups"] = groupsList
	}
	if !data.PasswordDisabled.IsNull() && !data.PasswordDisabled.IsUnknown() {
		params["password_disabled"] = data.PasswordDisabled.ValueBool()
	}
	if !data.SshPasswordEnabled.IsNull() && !data.SshPasswordEnabled.IsUnknown() {
		params["ssh_password_enabled"] = data.SshPasswordEnabled.ValueBool()
	}
	if !data.Sshpubkey.IsNull() && !data.Sshpubkey.IsUnknown() {
		params["sshpubkey"] = data.Sshpubkey.ValueString()
	}
	if !data.Locked.IsNull() && !data.Locked.IsUnknown() {
		params["locked"] = data.Locked.ValueBool()
	}
	if !data.SudoCommands.IsNull() && !data.SudoCommands.IsUnknown() {
		var sudo_commandsList []string
		data.SudoCommands.ElementsAs(ctx, &sudo_commandsList, false)
		params["sudo_commands"] = sudo_commandsList
	}
	if !data.SudoCommandsNopasswd.IsNull() && !data.SudoCommandsNopasswd.IsUnknown() {
		var sudo_commands_nopasswdList []string
		data.SudoCommandsNopasswd.ElementsAs(ctx, &sudo_commands_nopasswdList, false)
		params["sudo_commands_nopasswd"] = sudo_commands_nopasswdList
	}
	if !data.Email.IsNull() && !data.Email.IsUnknown() {
		params["email"] = data.Email.ValueString()
	}
	if !data.HomeCreate.IsNull() && !data.HomeCreate.IsUnknown() {
		params["home_create"] = data.HomeCreate.ValueBool()
	}
	if !data.HomeMode.IsNull() && !data.HomeMode.IsUnknown() {
		params["home_mode"] = data.HomeMode.ValueString()
	}
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		params["password"] = data.Password.ValueString()
	}
	if !data.RandomPassword.IsNull() && !data.RandomPassword.IsUnknown() {
		params["random_password"] = data.RandomPassword.ValueBool()
	}
	return params, nil
}

func NewUserResource() resource.Resource {
	return &UserResource{}
}

func (r *UserResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *UserResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a new user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"uid": schema.Int64Attribute{
				Optional:      true,
				Computed:      true,
				Description:   "UNIX UID. If not provided, it is automatically filled with the next one available.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown(), int64planmodifier.RequiresReplace()},
			},
			"username": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "String used to uniquely identify the user on the server. In order to be portable across     systems,",
			},
			"home": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The local file system path for the user account's home directory. Typically, this is required only i",
			},
			"shell": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Available choices can be retrieved with `user.shell_choices`.",
			},
			"full_name": schema.StringAttribute{
				Required:    true,
				Optional:    false,
				Description: "Comment field to provide additional information about the user account. Typically, this is     the f",
			},
			"smb": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The user account may be used to access SMB shares. If set to `true` then TrueNAS stores an NT hash o",
			},
			"userns_idmap": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Specifies the subuid mapping for this user. If DIRECT then the UID will be     directly mapped to al",
			},
			"group": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The group entry `id` for the user's primary group. This is not the same as the Unix group `gid` valu",
			},
			"groups": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "Array of additional groups to which the user belongs. NOTE: Groups are identified by their group ent",
			},
			"password_disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "If set to `true` password authentication for the user account is disabled.  NOTE: Users with passwor",
			},
			"ssh_password_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Allow the user to authenticate to the TrueNAS SSH server using a password.  WARNING: The established",
			},
			"sshpubkey": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "SSH public keys corresponding to private keys that authenticate this user to the TrueNAS SSH server.",
			},
			"locked": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "If set to `true` the account is locked. The account cannot be used to authenticate to the TrueNAS se",
			},
			"sudo_commands": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "An array of commands the user may execute with elevated privileges. User is prompted for password   ",
			},
			"sudo_commands_nopasswd": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "An array of commands the user may execute with elevated privileges. User is *not* prompted for passw",
			},
			"email": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Email address of the user. If the user has the `FULL_ADMIN` role, they will receive email alerts and",
			},
			"group_create": schema.BoolAttribute{
				Required:      false,
				Optional:      true,
				Description:   "If set to `true`, the TrueNAS server automatically creates a new local group as the user's primary g",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"home_create": schema.BoolAttribute{
				Required:    false,
				Optional:    true,
				Description: "Create a new home directory for the user in the specified `home` path. ",
			},
			"home_mode": schema.StringAttribute{
				Required:    false,
				Optional:    true,
				Description: "Filesystem permission to set on the user's home directory. ",
			},
			"password": schema.StringAttribute{
				Required:    false,
				Optional:    true,
				Description: "The password for the user account. This is required if `random_password` is not set. ",
			},
			"random_password": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Generate a random 20 character password for the user.",
			},
		},
	}
}

func (r *UserResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, err := buildUserCreateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	result, err := r.client.Call("user.create", params)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", fmt.Sprintf("Unable to create user: %s", err))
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
	result, err = r.client.Call("user.get_instance", id)
	if err != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Created but failed to read back user: %s", err))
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
	if v, ok := resultMap["uid"]; ok {
		if v == nil {
			data.Uid = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Uid = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Uid = types.Int64Value(int64(fv))
					}
				}
			}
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
	if v, ok := resultMap["full_name"]; ok {
		switch val := v.(type) {
		case string:
			data.FullName = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.FullName = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.FullName = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["userns_idmap"]; ok {
		switch val := v.(type) {
		case float64:
			data.UsernsIdmap = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.UsernsIdmap = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["group"]; ok {
		if v == nil {
			data.Group = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Group = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Group = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["sshpubkey"]; ok {
		if v == nil {
			data.Sshpubkey = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Sshpubkey = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Sshpubkey = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Sshpubkey = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["email"]; ok {
		if v == nil {
			data.Email = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Email = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Email = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Email = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["password"]; ok {
		if v == nil {
			data.Password = types.StringNull()
		} else {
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
	}
	if !data.Home.IsNull() && !data.Home.IsUnknown() {
		if v, ok := resultMap["home"]; ok {
			switch val := v.(type) {
			case string:
				data.Home = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Home = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Home = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Shell.IsNull() && !data.Shell.IsUnknown() {
		if v, ok := resultMap["shell"]; ok {
			switch val := v.(type) {
			case string:
				data.Shell = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Shell = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Shell = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Smb.IsNull() && !data.Smb.IsUnknown() {
		if v, ok := resultMap["smb"]; ok {
			if bv, ok := v.(bool); ok {
				data.Smb = types.BoolValue(bv)
			}
		}
	}
	if !data.Groups.IsNull() && !data.Groups.IsUnknown() {
		if v, ok := resultMap["groups"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Groups, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.PasswordDisabled.IsNull() && !data.PasswordDisabled.IsUnknown() {
		if v, ok := resultMap["password_disabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.PasswordDisabled = types.BoolValue(bv)
			}
		}
	}
	if !data.SshPasswordEnabled.IsNull() && !data.SshPasswordEnabled.IsUnknown() {
		if v, ok := resultMap["ssh_password_enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.SshPasswordEnabled = types.BoolValue(bv)
			}
		}
	}
	if !data.Locked.IsNull() && !data.Locked.IsUnknown() {
		if v, ok := resultMap["locked"]; ok {
			if bv, ok := v.(bool); ok {
				data.Locked = types.BoolValue(bv)
			}
		}
	}
	if !data.SudoCommands.IsNull() && !data.SudoCommands.IsUnknown() {
		if v, ok := resultMap["sudo_commands"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.SudoCommands, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.SudoCommandsNopasswd.IsNull() && !data.SudoCommandsNopasswd.IsUnknown() {
		if v, ok := resultMap["sudo_commands_nopasswd"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.SudoCommandsNopasswd, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.HomeCreate.IsNull() && !data.HomeCreate.IsUnknown() {
		if v, ok := resultMap["home_create"]; ok {
			if bv, ok := v.(bool); ok {
				data.HomeCreate = types.BoolValue(bv)
			}
		}
	}
	if !data.HomeMode.IsNull() && !data.HomeMode.IsUnknown() {
		if v, ok := resultMap["home_mode"]; ok {
			switch val := v.(type) {
			case string:
				data.HomeMode = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.HomeMode = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.HomeMode = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.RandomPassword.IsNull() && !data.RandomPassword.IsUnknown() {
		if v, ok := resultMap["random_password"]; ok {
			if bv, ok := v.(bool); ok {
				data.RandomPassword = types.BoolValue(bv)
			}
		}
	}
	if data.Uid.IsUnknown() {
		data.Uid = types.Int64Null()
	}
	if data.Home.IsUnknown() {
		data.Home = types.StringNull()
	}
	if data.Shell.IsUnknown() {
		data.Shell = types.StringNull()
	}
	if data.Smb.IsUnknown() {
		data.Smb = types.BoolNull()
	}
	if data.UsernsIdmap.IsUnknown() {
		data.UsernsIdmap = types.Int64Null()
	}
	if data.Group.IsUnknown() {
		data.Group = types.Int64Null()
	}
	if data.Groups.IsUnknown() {
		data.Groups, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.PasswordDisabled.IsUnknown() {
		data.PasswordDisabled = types.BoolNull()
	}
	if data.SshPasswordEnabled.IsUnknown() {
		data.SshPasswordEnabled = types.BoolNull()
	}
	if data.Sshpubkey.IsUnknown() {
		data.Sshpubkey = types.StringNull()
	}
	if data.Locked.IsUnknown() {
		data.Locked = types.BoolNull()
	}
	if data.SudoCommands.IsUnknown() {
		data.SudoCommands, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.SudoCommandsNopasswd.IsUnknown() {
		data.SudoCommandsNopasswd, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Email.IsUnknown() {
		data.Email = types.StringNull()
	}
	if data.GroupCreate.IsUnknown() {
		data.GroupCreate = types.BoolNull()
	}
	if data.HomeCreate.IsUnknown() {
		data.HomeCreate = types.BoolNull()
	}
	if data.HomeMode.IsUnknown() {
		data.HomeMode = types.StringNull()
	}
	if data.Password.IsUnknown() {
		data.Password = types.StringNull()
	}
	if data.RandomPassword.IsUnknown() {
		data.RandomPassword = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data UserResourceModel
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

	result, err := r.client.Call("user.get_instance", id)
	if err != nil {
		// Check if resource was deleted outside Terraform (ENOENT = entity not found)
		if strings.Contains(err.Error(), "[ENOENT]") {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Unable to read user: %s", err))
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
	isImportRead := data.Uid.IsNull() && data.Username.IsNull() && data.Home.IsNull() && data.Shell.IsNull() && data.FullName.IsNull() && data.Smb.IsNull() && data.UsernsIdmap.IsNull() && data.Group.IsNull() && data.Groups.IsNull() && data.PasswordDisabled.IsNull() && data.SshPasswordEnabled.IsNull() && data.Sshpubkey.IsNull() && data.Locked.IsNull() && data.SudoCommands.IsNull() && data.SudoCommandsNopasswd.IsNull() && data.Email.IsNull() && data.GroupCreate.IsNull() && data.HomeCreate.IsNull() && data.HomeMode.IsNull() && data.Password.IsNull() && data.RandomPassword.IsNull()
	if v, ok := resultMap["uid"]; ok {
		if v == nil {
			data.Uid = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Uid = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Uid = types.Int64Value(int64(fv))
					}
				}
			}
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
	if v, ok := resultMap["full_name"]; ok {
		switch val := v.(type) {
		case string:
			data.FullName = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.FullName = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.FullName = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["userns_idmap"]; ok {
		switch val := v.(type) {
		case float64:
			data.UsernsIdmap = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.UsernsIdmap = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["group"]; ok {
		if v == nil {
			data.Group = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Group = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Group = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["sshpubkey"]; ok {
		if v == nil {
			data.Sshpubkey = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Sshpubkey = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Sshpubkey = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Sshpubkey = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["email"]; ok {
		if v == nil {
			data.Email = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Email = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Email = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Email = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["password"]; ok {
		if v == nil {
			data.Password = types.StringNull()
		} else {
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
	}
	if (!data.Home.IsNull() && !data.Home.IsUnknown()) || isImportRead {
		if v, ok := resultMap["home"]; ok {
			switch val := v.(type) {
			case string:
				data.Home = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Home = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Home = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.Shell.IsNull() && !data.Shell.IsUnknown()) || isImportRead {
		if v, ok := resultMap["shell"]; ok {
			switch val := v.(type) {
			case string:
				data.Shell = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Shell = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Shell = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.Smb.IsNull() && !data.Smb.IsUnknown()) || isImportRead {
		if v, ok := resultMap["smb"]; ok {
			if bv, ok := v.(bool); ok {
				data.Smb = types.BoolValue(bv)
			}
		}
	}
	if (!data.Groups.IsNull() && !data.Groups.IsUnknown()) || isImportRead {
		if v, ok := resultMap["groups"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Groups, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if (!data.PasswordDisabled.IsNull() && !data.PasswordDisabled.IsUnknown()) || isImportRead {
		if v, ok := resultMap["password_disabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.PasswordDisabled = types.BoolValue(bv)
			}
		}
	}
	if (!data.SshPasswordEnabled.IsNull() && !data.SshPasswordEnabled.IsUnknown()) || isImportRead {
		if v, ok := resultMap["ssh_password_enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.SshPasswordEnabled = types.BoolValue(bv)
			}
		}
	}
	if (!data.Locked.IsNull() && !data.Locked.IsUnknown()) || isImportRead {
		if v, ok := resultMap["locked"]; ok {
			if bv, ok := v.(bool); ok {
				data.Locked = types.BoolValue(bv)
			}
		}
	}
	if (!data.SudoCommands.IsNull() && !data.SudoCommands.IsUnknown()) || isImportRead {
		if v, ok := resultMap["sudo_commands"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.SudoCommands, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if (!data.SudoCommandsNopasswd.IsNull() && !data.SudoCommandsNopasswd.IsUnknown()) || isImportRead {
		if v, ok := resultMap["sudo_commands_nopasswd"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.SudoCommandsNopasswd, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if (!data.HomeCreate.IsNull() && !data.HomeCreate.IsUnknown()) || isImportRead {
		if v, ok := resultMap["home_create"]; ok {
			if bv, ok := v.(bool); ok {
				data.HomeCreate = types.BoolValue(bv)
			}
		}
	}
	if (!data.HomeMode.IsNull() && !data.HomeMode.IsUnknown()) || isImportRead {
		if v, ok := resultMap["home_mode"]; ok {
			switch val := v.(type) {
			case string:
				data.HomeMode = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.HomeMode = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.HomeMode = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if (!data.RandomPassword.IsNull() && !data.RandomPassword.IsUnknown()) || isImportRead {
		if v, ok := resultMap["random_password"]; ok {
			if bv, ok := v.(bool); ok {
				data.RandomPassword = types.BoolValue(bv)
			}
		}
	}
	if data.Uid.IsUnknown() {
		data.Uid = types.Int64Null()
	}
	if data.Home.IsUnknown() {
		data.Home = types.StringNull()
	}
	if data.Shell.IsUnknown() {
		data.Shell = types.StringNull()
	}
	if data.Smb.IsUnknown() {
		data.Smb = types.BoolNull()
	}
	if data.UsernsIdmap.IsUnknown() {
		data.UsernsIdmap = types.Int64Null()
	}
	if data.Group.IsUnknown() {
		data.Group = types.Int64Null()
	}
	if data.Groups.IsUnknown() {
		data.Groups, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.PasswordDisabled.IsUnknown() {
		data.PasswordDisabled = types.BoolNull()
	}
	if data.SshPasswordEnabled.IsUnknown() {
		data.SshPasswordEnabled = types.BoolNull()
	}
	if data.Sshpubkey.IsUnknown() {
		data.Sshpubkey = types.StringNull()
	}
	if data.Locked.IsUnknown() {
		data.Locked = types.BoolNull()
	}
	if data.SudoCommands.IsUnknown() {
		data.SudoCommands, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.SudoCommandsNopasswd.IsUnknown() {
		data.SudoCommandsNopasswd, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Email.IsUnknown() {
		data.Email = types.StringNull()
	}
	if data.GroupCreate.IsUnknown() {
		data.GroupCreate = types.BoolNull()
	}
	if data.HomeCreate.IsUnknown() {
		data.HomeCreate = types.BoolNull()
	}
	if data.HomeMode.IsUnknown() {
		data.HomeMode = types.StringNull()
	}
	if data.Password.IsUnknown() {
		data.Password = types.StringNull()
	}
	if data.RandomPassword.IsUnknown() {
		data.RandomPassword = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state UserResourceModel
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

	params, err := buildUserUpdateParams(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Params Error", err.Error())
		return
	}

	_, err = r.client.Call("user.update", []interface{}{id, params})
	if err != nil {
		resp.Diagnostics.AddError("Update Error", fmt.Sprintf("Unable to update user: %s", err))
		return
	}

	data.ID = state.ID

	// Read back to populate computed fields
	result, readErr := r.client.Call("user.get_instance", id)
	if readErr != nil {
		resp.Diagnostics.AddError("Read Error", fmt.Sprintf("Updated but failed to read back user: %s", readErr))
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
	if v, ok := resultMap["uid"]; ok {
		if v == nil {
			data.Uid = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Uid = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Uid = types.Int64Value(int64(fv))
					}
				}
			}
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
	if v, ok := resultMap["full_name"]; ok {
		switch val := v.(type) {
		case string:
			data.FullName = types.StringValue(val)
		case map[string]interface{}:
			if strVal, ok := val["value"]; ok && strVal != nil {
				data.FullName = types.StringValue(fmt.Sprintf("%v", strVal))
			}
		default:
			data.FullName = types.StringValue(fmt.Sprintf("%v", v))
		}
	}
	if v, ok := resultMap["userns_idmap"]; ok {
		switch val := v.(type) {
		case float64:
			data.UsernsIdmap = types.Int64Value(int64(val))
		case map[string]interface{}:
			if parsed, ok := val["parsed"]; ok && parsed != nil {
				if fv, ok := parsed.(float64); ok {
					data.UsernsIdmap = types.Int64Value(int64(fv))
				}
			}
		}
	}
	if v, ok := resultMap["group"]; ok {
		if v == nil {
			data.Group = types.Int64Null()
		} else {
			switch val := v.(type) {
			case float64:
				data.Group = types.Int64Value(int64(val))
			case map[string]interface{}:
				if parsed, ok := val["parsed"]; ok && parsed != nil {
					if fv, ok := parsed.(float64); ok {
						data.Group = types.Int64Value(int64(fv))
					}
				}
			}
		}
	}
	if v, ok := resultMap["sshpubkey"]; ok {
		if v == nil {
			data.Sshpubkey = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Sshpubkey = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Sshpubkey = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Sshpubkey = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["email"]; ok {
		if v == nil {
			data.Email = types.StringNull()
		} else {
			switch val := v.(type) {
			case string:
				data.Email = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Email = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Email = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if v, ok := resultMap["password"]; ok {
		if v == nil {
			data.Password = types.StringNull()
		} else {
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
	}
	if !data.Home.IsNull() && !data.Home.IsUnknown() {
		if v, ok := resultMap["home"]; ok {
			switch val := v.(type) {
			case string:
				data.Home = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Home = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Home = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Shell.IsNull() && !data.Shell.IsUnknown() {
		if v, ok := resultMap["shell"]; ok {
			switch val := v.(type) {
			case string:
				data.Shell = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.Shell = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.Shell = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.Smb.IsNull() && !data.Smb.IsUnknown() {
		if v, ok := resultMap["smb"]; ok {
			if bv, ok := v.(bool); ok {
				data.Smb = types.BoolValue(bv)
			}
		}
	}
	if !data.Groups.IsNull() && !data.Groups.IsUnknown() {
		if v, ok := resultMap["groups"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.Groups, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.PasswordDisabled.IsNull() && !data.PasswordDisabled.IsUnknown() {
		if v, ok := resultMap["password_disabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.PasswordDisabled = types.BoolValue(bv)
			}
		}
	}
	if !data.SshPasswordEnabled.IsNull() && !data.SshPasswordEnabled.IsUnknown() {
		if v, ok := resultMap["ssh_password_enabled"]; ok {
			if bv, ok := v.(bool); ok {
				data.SshPasswordEnabled = types.BoolValue(bv)
			}
		}
	}
	if !data.Locked.IsNull() && !data.Locked.IsUnknown() {
		if v, ok := resultMap["locked"]; ok {
			if bv, ok := v.(bool); ok {
				data.Locked = types.BoolValue(bv)
			}
		}
	}
	if !data.SudoCommands.IsNull() && !data.SudoCommands.IsUnknown() {
		if v, ok := resultMap["sudo_commands"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.SudoCommands, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.SudoCommandsNopasswd.IsNull() && !data.SudoCommandsNopasswd.IsUnknown() {
		if v, ok := resultMap["sudo_commands_nopasswd"]; ok {
			if arr, ok := v.([]interface{}); ok {
				strVals := make([]attr.Value, len(arr))
				for i, item := range arr {
					strVals[i] = types.StringValue(fmt.Sprintf("%v", item))
				}
				data.SudoCommandsNopasswd, _ = types.ListValue(types.StringType, strVals)
			}
		}
	}
	if !data.HomeCreate.IsNull() && !data.HomeCreate.IsUnknown() {
		if v, ok := resultMap["home_create"]; ok {
			if bv, ok := v.(bool); ok {
				data.HomeCreate = types.BoolValue(bv)
			}
		}
	}
	if !data.HomeMode.IsNull() && !data.HomeMode.IsUnknown() {
		if v, ok := resultMap["home_mode"]; ok {
			switch val := v.(type) {
			case string:
				data.HomeMode = types.StringValue(val)
			case map[string]interface{}:
				if strVal, ok := val["value"]; ok && strVal != nil {
					data.HomeMode = types.StringValue(fmt.Sprintf("%v", strVal))
				}
			default:
				data.HomeMode = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
	}
	if !data.RandomPassword.IsNull() && !data.RandomPassword.IsUnknown() {
		if v, ok := resultMap["random_password"]; ok {
			if bv, ok := v.(bool); ok {
				data.RandomPassword = types.BoolValue(bv)
			}
		}
	}
	if data.Uid.IsUnknown() {
		data.Uid = types.Int64Null()
	}
	if data.Home.IsUnknown() {
		data.Home = types.StringNull()
	}
	if data.Shell.IsUnknown() {
		data.Shell = types.StringNull()
	}
	if data.Smb.IsUnknown() {
		data.Smb = types.BoolNull()
	}
	if data.UsernsIdmap.IsUnknown() {
		data.UsernsIdmap = types.Int64Null()
	}
	if data.Group.IsUnknown() {
		data.Group = types.Int64Null()
	}
	if data.Groups.IsUnknown() {
		data.Groups, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.PasswordDisabled.IsUnknown() {
		data.PasswordDisabled = types.BoolNull()
	}
	if data.SshPasswordEnabled.IsUnknown() {
		data.SshPasswordEnabled = types.BoolNull()
	}
	if data.Sshpubkey.IsUnknown() {
		data.Sshpubkey = types.StringNull()
	}
	if data.Locked.IsUnknown() {
		data.Locked = types.BoolNull()
	}
	if data.SudoCommands.IsUnknown() {
		data.SudoCommands, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.SudoCommandsNopasswd.IsUnknown() {
		data.SudoCommandsNopasswd, _ = types.ListValue(types.StringType, []attr.Value{})
	}
	if data.Email.IsUnknown() {
		data.Email = types.StringNull()
	}
	if data.GroupCreate.IsUnknown() {
		data.GroupCreate = types.BoolNull()
	}
	if data.HomeCreate.IsUnknown() {
		data.HomeCreate = types.BoolNull()
	}
	if data.HomeMode.IsUnknown() {
		data.HomeMode = types.StringNull()
	}
	if data.Password.IsUnknown() {
		data.Password = types.StringNull()
	}
	if data.RandomPassword.IsUnknown() {
		data.RandomPassword = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UserResourceModel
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

	_, err = r.client.Call("user.delete", id)
	if err != nil {
		// Ignore ENOENT - resource already deleted
		if strings.Contains(err.Error(), "[ENOENT]") {
			return
		}
		resp.Diagnostics.AddError("Delete Error", fmt.Sprintf("Unable to delete user: %s", err))
		return
	}
}
