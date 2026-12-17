package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bmanojlovic/terraform-provider-truenas/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type Nvmet_GlobalConfigResource struct {
	client *client.Client
}

type Nvmet_GlobalConfigResourceModel struct {
	Basenqn       types.String `tfsdk:"basenqn"`
	Kernel        types.Bool   `tfsdk:"kernel"`
	Ana           types.Bool   `tfsdk:"ana"`
	Rdma          types.Bool   `tfsdk:"rdma"`
	XportReferral types.Bool   `tfsdk:"xport_referral"`
}

func NewNvmet_GlobalConfigResource() resource.Resource {
	return &Nvmet_GlobalConfigResource{}
}

func (r *Nvmet_GlobalConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_nvmet_global_config"
}

func (r *Nvmet_GlobalConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "NVMe-oF global configuration",
		Attributes: map[string]schema.Attribute{
			"basenqn":        schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "NQN to be used as the prefix on the creation of a subsystem, if a subnqn is not supplied to `nvmet.subsys.create`.  Modifying this value will *not* change the subnqn of any existing subsystems."},
			"kernel":         schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Select the NVMe-oF backend."},
			"ana":            schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Asymmetric Namespace Access (ANA) enabled."},
			"rdma":           schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "RDMA is enabled for NVMe-oF.  Enabling is limited to TrueNAS Enterprise-licensed systems and requires the system and network environment have     Remote Direct Memory Access (RDMA)-capable hardware.  "},
			"xport_referral": schema.BoolAttribute{Optional: true, Computed: true, MarkdownDescription: "Controls whether cross-port referrals will be generated for ports on this TrueNAS.  If ANA is active then referrals will always be generated between the peer ports on each TrueNAS controller node."},
		},
	}
}

func (r *Nvmet_GlobalConfigResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *Nvmet_GlobalConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data Nvmet_GlobalConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build update parameters
	params := map[string]interface{}{}
	if !data.Basenqn.IsNull() && !data.Basenqn.IsUnknown() {
		params["basenqn"] = data.Basenqn.ValueString()
	}
	if !data.Kernel.IsNull() && !data.Kernel.IsUnknown() {
		params["kernel"] = data.Kernel.ValueBool()
	}
	if !data.Ana.IsNull() && !data.Ana.IsUnknown() {
		params["ana"] = data.Ana.ValueBool()
	}
	if !data.Rdma.IsNull() && !data.Rdma.IsUnknown() {
		params["rdma"] = data.Rdma.ValueBool()
	}
	if !data.XportReferral.IsNull() && !data.XportReferral.IsUnknown() {
		params["xport_referral"] = data.XportReferral.ValueBool()
	}
	paramsArr := []interface{}{params}

	// Apply configuration
	_, err := r.client.Call("nvmet.global.update", paramsArr)
	if err != nil {
		resp.Diagnostics.AddError("Configuration Failed", fmt.Sprintf("Failed to apply nvmet_global config: %s", err.Error()))
		return
	}

	// Read back to populate computed fields
	result, err := r.client.Call("nvmet.global.config", []interface{}{})
	if err != nil {
		resp.Diagnostics.AddError("Read Failed", fmt.Sprintf("Failed to read nvmet_global config: %s", err.Error()))
		return
	}
	if m, ok := result.(map[string]interface{}); ok {
		if v, ok := m["basenqn"]; ok {
			if v == nil {
				data.Basenqn = types.StringNull()
			} else if s, ok := v.(string); ok {
				data.Basenqn = types.StringValue(s)
			} else {
				if j, e := json.Marshal(v); e == nil {
					data.Basenqn = types.StringValue(string(j))
				}
			}
		}
		if v, ok := m["kernel"]; ok {
			if v == nil {
				data.Kernel = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Kernel = types.BoolValue(b)
			}
		}
		if v, ok := m["ana"]; ok {
			if v == nil {
				data.Ana = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Ana = types.BoolValue(b)
			}
		}
		if v, ok := m["rdma"]; ok {
			if v == nil {
				data.Rdma = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Rdma = types.BoolValue(b)
			}
		}
		if v, ok := m["xport_referral"]; ok {
			if v == nil {
				data.XportReferral = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.XportReferral = types.BoolValue(b)
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Nvmet_GlobalConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data Nvmet_GlobalConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read current configuration
	result, err := r.client.Call("nvmet.global.config", []interface{}{})
	if err != nil {
		resp.Diagnostics.AddError("Read Failed", fmt.Sprintf("Failed to read nvmet_global config: %s", err.Error()))
		return
	}

	// Map result to state
	if m, ok := result.(map[string]interface{}); ok {
		if v, ok := m["basenqn"]; ok {
			if v == nil {
				data.Basenqn = types.StringNull()
			} else if s, ok := v.(string); ok {
				data.Basenqn = types.StringValue(s)
			} else {
				if j, e := json.Marshal(v); e == nil {
					data.Basenqn = types.StringValue(string(j))
				}
			}
		}
		if v, ok := m["kernel"]; ok {
			if v == nil {
				data.Kernel = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Kernel = types.BoolValue(b)
			}
		}
		if v, ok := m["ana"]; ok {
			if v == nil {
				data.Ana = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Ana = types.BoolValue(b)
			}
		}
		if v, ok := m["rdma"]; ok {
			if v == nil {
				data.Rdma = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Rdma = types.BoolValue(b)
			}
		}
		if v, ok := m["xport_referral"]; ok {
			if v == nil {
				data.XportReferral = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.XportReferral = types.BoolValue(b)
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Nvmet_GlobalConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data Nvmet_GlobalConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build update parameters
	params := map[string]interface{}{}
	if !data.Basenqn.IsNull() && !data.Basenqn.IsUnknown() {
		params["basenqn"] = data.Basenqn.ValueString()
	}
	if !data.Kernel.IsNull() && !data.Kernel.IsUnknown() {
		params["kernel"] = data.Kernel.ValueBool()
	}
	if !data.Ana.IsNull() && !data.Ana.IsUnknown() {
		params["ana"] = data.Ana.ValueBool()
	}
	if !data.Rdma.IsNull() && !data.Rdma.IsUnknown() {
		params["rdma"] = data.Rdma.ValueBool()
	}
	if !data.XportReferral.IsNull() && !data.XportReferral.IsUnknown() {
		params["xport_referral"] = data.XportReferral.ValueBool()
	}
	paramsArr := []interface{}{params}

	// Apply configuration
	_, err := r.client.Call("nvmet.global.update", paramsArr)
	if err != nil {
		resp.Diagnostics.AddError("Update Failed", fmt.Sprintf("Failed to update nvmet_global config: %s", err.Error()))
		return
	}

	// Read back to populate computed fields
	result, err := r.client.Call("nvmet.global.config", []interface{}{})
	if err != nil {
		resp.Diagnostics.AddError("Read Failed", fmt.Sprintf("Failed to read nvmet_global config: %s", err.Error()))
		return
	}
	if m, ok := result.(map[string]interface{}); ok {
		if v, ok := m["basenqn"]; ok {
			if v == nil {
				data.Basenqn = types.StringNull()
			} else if s, ok := v.(string); ok {
				data.Basenqn = types.StringValue(s)
			} else {
				if j, e := json.Marshal(v); e == nil {
					data.Basenqn = types.StringValue(string(j))
				}
			}
		}
		if v, ok := m["kernel"]; ok {
			if v == nil {
				data.Kernel = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Kernel = types.BoolValue(b)
			}
		}
		if v, ok := m["ana"]; ok {
			if v == nil {
				data.Ana = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Ana = types.BoolValue(b)
			}
		}
		if v, ok := m["rdma"]; ok {
			if v == nil {
				data.Rdma = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.Rdma = types.BoolValue(b)
			}
		}
		if v, ok := m["xport_referral"]; ok {
			if v == nil {
				data.XportReferral = types.BoolNull()
			} else if b, ok := v.(bool); ok {
				data.XportReferral = types.BoolValue(b)
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *Nvmet_GlobalConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Singleton configs cannot be deleted - just remove from state
}
