---
page_title: "truenas_service Resource - terraform-provider-truenas"
subcategory: ""
description: |-
  Start-on-boot and running state of a TrueNAS service.
---

# truenas_service (Resource)

Start-on-boot and running state of a TrueNAS service (`nfs`, `cifs`, `ssh`, `nvmet`, `iscsitarget`, ...).
A service always exists on TrueNAS, so creating this resource only sets its state, and destroying it only
stops and disables the service when `stop_on_delete` is true.

Hand-written (not generated): `enable` maps to `service.update`, `running` to `service.control` START/STOP.

## Example Usage

```terraform
resource "truenas_service" "nvmet" {
  service = "nvmet"
  enable  = true
  running = true
}
```

## Schema

### Required

- `service` (String) - Service name as in `service.query` (e.g. `nvmet`). Changing it replaces the resource.
- `enable` (Bool) - Start the service on boot.
- `running` (Bool) - Keep the service running.

### Optional

- `stop_on_delete` (Bool) - On destroy, stop the service and disable it on boot. Default `false`: destroy only forgets it.

### Read-Only

- `id` (String) - Service name.
- `state` (String) - State reported by TrueNAS (`RUNNING`, `STOPPED`, ...).

## Import

```shell
terraform import truenas_service.nvmet nvmet
```
