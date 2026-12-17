---
page_title: "truenas_nvmet_port Resource - terraform-provider-truenas"
subcategory: "Other"
description: |-
  Create a NVMe target `port`.
---

# truenas_nvmet_port (Resource)

Create a NVMe target `port`.


## Schema

### Required

- `addr_traddr` (String) - 
- `addr_trtype` (String) -  Valid values: `TCP`, `RDMA`

### Optional

- `addr_trsvcid` (Int64) -  Default: `4420`
- `enabled` (Bool) - Port enabled.  When NVMe target is running, cannot make changes to an enabled port.  Default: `True`
- `inline_data_size` (Int64) - Maximum size for inline data transfers or `null` for default. Default: `None`
- `max_queue_size` (Int64) - Maximum number of queue entries or `null` for default. Default: `None`
- `pi_enable` (Bool) - Whether Protection Information (PI) is enabled or `null` for default. Default: `None`

### Read-Only

- `id` (String) The ID of this resource.

## Import

Import is supported using the following syntax:

```shell
terraform import truenas_nvmet_port.example <id>
```
