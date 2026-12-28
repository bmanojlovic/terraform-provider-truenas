"""Code generation - Go code for resources, actions, datasources."""

from .schema import get_tf_type, to_field_name, is_complex_object, discriminator_keys, has_complex_objects, get_array_item_schema, merge_anyof_schema


def gen_schema_attrs(properties, required, has_start=False, create_only=None, response_fields=None):
    """Generate schema attributes."""
    create_only = create_only or set()
    response_fields = response_fields or set()
    lines = []

    if not has_start and not required:  # datasource
        lines.append('\t\t\t"id": schema.StringAttribute{Required: true, Description: "Resource ID"},')
    elif "id" not in properties:
        # A resource's own id never changes on update — without
        # UseStateForUnknown, id goes "known -> unknown" on ANY unrelated
        # attribute update (Computed with no plan modifier), which then
        # cascades into any OTHER resource referencing this one's id as a
        # Required+RequiresReplace input (e.g. an action resource like
        # vm.start taking the target VM's id), force-replacing THAT
        # resource even though nothing about the id actually changed.
        lines.append('\t\t\t"id": schema.StringAttribute{Computed: true, Description: "Resource ID", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},')

    if has_start:
        lines.append('\t\t\t"start_on_create": schema.BoolAttribute{Optional: true, Description: "Start the resource immediately after creation (default: false)"},')

    for name, prop in properties.items():
        if name == "id":
            if not has_start and not required:
                continue
            tf_type = get_tf_type(prop)
            id_mod_map = {"String": "stringplanmodifier", "Int64": "int64planmodifier", "Bool": "boolplanmodifier"}
            id_mods = f"PlanModifiers: []planmodifier.{tf_type}{{{id_mod_map[tf_type]}.UseStateForUnknown()}}, " if tf_type in id_mod_map else ""
            lines.append(f'\t\t\t"id": schema.{tf_type}Attribute{{Computed: true, {id_mods}Description: "Resource ID"}},')
            continue
        if name == "provider":
            continue

        prop = prop[0] if isinstance(prop, list) else prop
        tf_type = get_tf_type(prop)
        is_req = name in required
        desc = prop.get("description", "")[:100].replace('"', '\\"').replace("\n", " ") if isinstance(prop, dict) else ""
        attr_name = name.lower() if name != "CSR" else "csr"

        lines.append(f'\t\t\t"{attr_name}": schema.{tf_type}Attribute{{')

        is_computed = False
        if not has_start and not required:  # datasource
            lines.append("\t\t\t\tComputed: true,")
            is_computed = True
        else:
            is_auto = not is_req and isinstance(prop, dict) and "generate" in prop.get("description", "").lower()
            # Mark as Computed if:
            # - description says "generate" (auto-generated field), OR
            # - in response_fields AND NOT required (server may provide default)
            has_server_default = not is_req and name in response_fields
            if is_auto or has_server_default:
                lines.append("\t\t\t\tOptional: true,")
                lines.append("\t\t\t\tComputed: true,")
                is_computed = True
            else:
                lines.append(f"\t\t\t\tRequired: {str(is_req).lower()},")
                lines.append(f"\t\t\t\tOptional: {str(not is_req).lower()},")

        if tf_type == "List":
            lines.append("\t\t\t\tElementType: types.StringType,")
        lines.append(f'\t\t\t\tDescription: "{desc}",')

        if name in create_only and name != "name":
            mod_map = {"String": "stringplanmodifier", "Int64": "int64planmodifier", "Bool": "boolplanmodifier"}
            use_state_map = {
                "String": "stringplanmodifier.UseStateForUnknown()",
                "Int64": "int64planmodifier.UseStateForUnknown()",
                "Bool": "boolplanmodifier.UseStateForUnknown()",
            }
            if tf_type in mod_map:
                modifiers = []
                # UseStateForUnknown MUST come before RequiresReplace: for a
                # Computed attribute left unset in config, the framework's
                # default plan value is unknown on ANY update to the
                # resource (not just when this field's own value changes).
                # RequiresReplace treats "known -> unknown" as a change and
                # force-replaces the whole resource — so every unrelated
                # attribute edit (e.g. bumping VM memory) was silently
                # forcing a destroy+recreate of Computed create_only fields
                # like bootloader_ovmf/enable_secure_boot. UseStateForUnknown
                # resolves the unknown back to the prior state value first
                # when config doesn't set it, so RequiresReplace only fires
                # on a genuine config-vs-state difference.
                if is_computed and tf_type in use_state_map:
                    modifiers.append(use_state_map[tf_type])
                modifiers.append(f"{mod_map[tf_type]}.RequiresReplace()")
                lines.append(f"\t\t\t\tPlanModifiers: []planmodifier.{tf_type}{{{', '.join(modifiers)}}},")

        lines.append("\t\t\t},")

    return "\n".join(lines)


def gen_fields(properties, has_start=False):
    """Generate struct fields."""
    lines = []
    is_ds = not has_start and "id" in properties

    if is_ds or "id" not in properties:
        lines.append('\tID types.String `tfsdk:"id"`')
    if has_start:
        lines.append('\tStartOnCreate types.Bool `tfsdk:"start_on_create"`')

    for name, prop in properties.items():
        if name == "provider" or (name == "id" and is_ds):
            continue
        field = to_field_name(name)
        tf_type = get_tf_type(prop)
        lines.append(f'\t{field} types.{tf_type} `tfsdk:"{name.lower()}"`')

    return "\n".join(lines)


def _gen_create_params_lines(properties, in_builder=False):
    """Generate parameter building statements."""
    lines = []
    for name, prop in properties.items():
        if name in ("provider", "id"):
            continue
        field = to_field_name(name)
        tf_type = get_tf_type(prop)

        lines.append(f"\tif !data.{field}.IsNull() && !data.{field}.IsUnknown() {{")

        if tf_type == "Bool":
            lines.append(f'\t\tparams["{name}"] = data.{field}.ValueBool()')
        elif tf_type == "Int64":
            lines.append(f'\t\tparams["{name}"] = data.{field}.ValueInt64()')
        elif tf_type == "Float64":
            lines.append(f'\t\tparams["{name}"] = data.{field}.ValueFloat64()')
        elif tf_type == "List":
            item = get_array_item_schema(prop) if isinstance(prop, dict) else {}
            if isinstance(item, dict) and item.get("type") == "object":
                lines.extend([
                    f"\t\tvar {name}List []string",
                    f"\t\tdata.{field}.ElementsAs(ctx, &{name}List, false)",
                    f"\t\tvar {name}Objs []map[string]interface{{}}",
                    f"\t\tfor _, jsonStr := range {name}List {{",
                    f"\t\t\tvar obj map[string]interface{{}}",
                    f"\t\t\tif err := json.Unmarshal([]byte(jsonStr), &obj); err != nil {{",
                ])
                if in_builder:
                    lines.append(f'\t\t\t\treturn nil, fmt.Errorf("failed to parse {name} item: %s", err)')
                else:
                    lines.append(f'\t\t\t\tresp.Diagnostics.AddError("JSON Parse Error", fmt.Sprintf("Failed to parse {name} item: %s", err))')
                    lines.append("\t\t\t\treturn")
                lines.extend([
                    "\t\t\t}",
                    f"\t\t\t{name}Objs = append({name}Objs, obj)",
                    "\t\t}",
                    f'\t\tparams["{name}"] = {name}Objs',
                ])
            else:
                lines.extend([
                    f"\t\tvar {name}List []string",
                    f"\t\tdata.{field}.ElementsAs(ctx, &{name}List, false)",
                    f'\t\tparams["{name}"] = {name}List',
                ])
        elif is_complex_object(prop):
            lines.extend([
                f"\t\tvar {name}Obj map[string]interface{{}}",
                f"\t\tif err := json.Unmarshal([]byte(data.{field}.ValueString()), &{name}Obj); err != nil {{",
            ])
            if in_builder:
                lines.append(f'\t\t\treturn nil, fmt.Errorf("failed to parse {name}: %s", err)')
            else:
                lines.append(f'\t\t\tresp.Diagnostics.AddError("JSON Parse Error", fmt.Sprintf("Failed to parse {name}: %s", err))')
                lines.append("\t\t\treturn")
            lines.extend([
                "\t\t}",
                f'\t\tparams["{name}"] = {name}Obj',
            ])
        else:
            lines.append(f'\t\tparams["{name}"] = data.{field}.ValueString()')

        lines.append("\t}")
    return "\n".join(lines)


def gen_create_params(properties):
    """Generate parameter building code (inline in resource methods)."""
    return _gen_create_params_lines(properties, in_builder=False)


def gen_create_params_builder(func_name, resource_name, properties):
    """Generate a testable helper function that builds create/update params."""
    body = _gen_create_params_lines(properties, in_builder=True)
    return "\n".join([
        f"func {func_name}(ctx context.Context, data *{resource_name}ResourceModel) (map[string]interface{{}}, error) {{",
        "\tparams := map[string]interface{}{}",
        body,
        "\treturn params, nil",
        "}",
    ])


def gen_create_params_call(func_name):
    """Generate code calling a generated params builder function."""
    return "\n".join([
        f"\tparams, err := {func_name}(ctx, &data)",
        "\tif err != nil {",
        '\t\tresp.Diagnostics.AddError("Params Error", err.Error())',
        "\t\treturn",
        "\t}",
    ])


def will_read_field(name, properties, create_only, required, response_fields):
    """Determine if a field will be read from API response (shared logic)."""
    if name in ("provider", "id"):
        return False
    if name in create_only and name not in ("type",):
        if name in response_fields:
            return True
        return False
    if required is not None:
        prop = properties.get(name, {})
        has_null_default = prop.get("default") is None and "default" in prop
        if name not in required and name not in ("type",) and not has_null_default:
            return False
    return True


def gen_read_mapping(properties, skip_id=False, create_only=None, required=None, response_fields=None, field_mapping=None, detect_import=False):
    """Generate code to map API response to state."""
    create_only = create_only or set()
    response_fields = response_fields or set()
    field_mapping = field_mapping or {}
    lines = []

    def should_read_field(name):
        return will_read_field(name, properties, create_only, required, response_fields)

    fields_to_read = [n for n in properties if should_read_field(n)]
    conditional_fields = []
    if required is not None:
        for n in properties:
            if n in ("provider", "id") or n in fields_to_read or n in create_only:
                continue
            if n not in required and n != "type":
                conditional_fields.append(n)

    has_fields = not skip_id or bool(fields_to_read) or bool(conditional_fields)

    if has_fields:
        lines.extend([
            "\tresultMap, ok := result.(map[string]interface{})",
            "\tif !ok {",
            '\t\tresp.Diagnostics.AddError("Parse Error", "Failed to parse API response")',
            "\t\treturn",
            "\t}",
            "",
        ])
    else:
        lines.extend(["\t_ = result // No fields to read", ""])
        return "\n".join(lines)

    if not skip_id:
        lines.extend([
            '\t\tif v, ok := resultMap["id"]; ok && v != nil {',
            '\t\t\tdata.ID = types.StringValue(fmt.Sprintf("%v", v))',
            "\t\t}",
        ])

    if conditional_fields and detect_import:
        checks = [
            f"data.{to_field_name(n)}.IsNull()"
            for n in properties
            if n not in ("provider", "id")
        ]
        if checks:
            lines.append("\tisImportRead := " + " && ".join(checks))
        else:
            lines.append("\tisImportRead := false")

    def mapping_lines(name, base):
        prop = properties[name]
        prop_obj = prop[0] if isinstance(prop, list) else prop
        field = to_field_name(name)
        tf_type = get_tf_type(prop)

        is_nullable = False
        if isinstance(prop_obj, dict):
            any_of = prop_obj.get("anyOf", [])
            is_nullable = any(t.get("type") == "null" for t in any_of if isinstance(t, dict))

        api_field = field_mapping.get(name, name)
        out = [f'{base}if v, ok := resultMap["{api_field}"]; ok {{']

        if is_complex_object(prop_obj) and tf_type == "String":
            extra = "".join(f', "{k}"' for k in discriminator_keys(prop_obj))
            out.append(f"{base}\tdata.{field} = jsonKeepPriorIfSubset(data.{field}, v{extra})")
            out.append(f"{base}}}")
            return out

        if is_nullable:
            out.append(f"{base}\tif v == nil {{")
            if tf_type == "String":
                out.append(f"{base}\t\tdata.{field} = types.StringNull()")
            elif tf_type == "Int64":
                out.append(f"{base}\t\tdata.{field} = types.Int64Null()")
            elif tf_type == "Bool":
                out.append(f"{base}\t\tdata.{field} = types.BoolNull()")
            elif tf_type == "Float64":
                out.append(f"{base}\t\tdata.{field} = types.Float64Null()")
            out.append(f"{base}\t}} else {{")

        inner = base + ("\t\t" if is_nullable else "\t")

        if tf_type == "Bool":
            out.append(f"{inner}if bv, ok := v.(bool); ok {{ data.{field} = types.BoolValue(bv) }}")
        elif tf_type == "Int64":
            out.extend([
                f"{inner}switch val := v.(type) {{",
                f"{inner}case float64:",
                f"{inner}\tdata.{field} = types.Int64Value(int64(val))",
                f"{inner}case map[string]interface{{}}:",
                f'{inner}\tif parsed, ok := val["parsed"]; ok && parsed != nil {{',
                f"{inner}\t\tif fv, ok := parsed.(float64); ok {{ data.{field} = types.Int64Value(int64(fv)) }}",
                f"{inner}\t}}",
                f"{inner}}}",
            ])
        elif tf_type == "Float64":
            out.append(f"{inner}if fv, ok := v.(float64); ok {{ data.{field} = types.Float64Value(fv) }}")
        elif tf_type == "List":
            out.extend([
                f"{inner}if arr, ok := v.([]interface{{}}); ok {{",
                f"{inner}\tstrVals := make([]attr.Value, len(arr))",
                f'{inner}\tfor i, item := range arr {{ strVals[i] = types.StringValue(fmt.Sprintf("%v", item)) }}',
                f"{inner}\tdata.{field}, _ = types.ListValue(types.StringType, strVals)",
                f"{inner}}}",
            ])
        else:
            out.extend([
                f"{inner}switch val := v.(type) {{",
                f"{inner}case string:",
                f"{inner}\tdata.{field} = types.StringValue(val)",
                f"{inner}case map[string]interface{{}}:",
                f'{inner}\tif strVal, ok := val["value"]; ok && strVal != nil {{',
                f'{inner}\t\tdata.{field} = types.StringValue(fmt.Sprintf("%v", strVal))',
                f"{inner}\t}}",
                f"{inner}default:",
                f'{inner}\tdata.{field} = types.StringValue(fmt.Sprintf("%v", v))',
                f"{inner}}}",
            ])

        if is_nullable:
            out.append(f"{base}\t}}")
        out.append(f"{base}}}")
        return out

    for name in fields_to_read:
        lines.extend(mapping_lines(name, "\t\t"))

    for name in conditional_fields:
        field = to_field_name(name)
        if detect_import:
            lines.append(f"\t\tif (!data.{field}.IsNull() && !data.{field}.IsUnknown()) || isImportRead {{")
        else:
            lines.append(f"\t\tif !data.{field}.IsNull() && !data.{field}.IsUnknown() {{")
        lines.extend(mapping_lines(name, "\t\t\t"))
        lines.append("\t\t}")

    # Null any Optional field still Unknown after readback.
    # Handles: create-only params not in response, AND response fields missing for
    # polymorphic types (e.g., casesensitivity not returned for VOLUME datasets).
    all_optional = [
        n for n in properties
        if n != "id" and n != "provider" and n not in (required or set())
    ]
    for name in all_optional:
        field = to_field_name(name)
        tf_type = get_tf_type(properties[name])
        null_fn = {"String": "StringNull", "Int64": "Int64Null", "Bool": "BoolNull", "Float64": "Float64Null"}.get(tf_type)
        if null_fn:
            lines.append(f'\tif data.{field}.IsUnknown() {{ data.{field} = types.{null_fn}() }}')
        elif tf_type == "List":
            lines.append(f'\tif data.{field}.IsUnknown() {{ data.{field}, _ = types.ListValue(types.StringType, []attr.Value{{}}) }}')

    return "\n".join(lines)
