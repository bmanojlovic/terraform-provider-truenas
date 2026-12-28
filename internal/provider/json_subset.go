package provider

import (
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// jsonKeepPriorIfSubset keeps the configured JSON value when it is a subset of
// the server response. This prevents server-populated defaults from producing a
// perpetual diff. Otherwise it returns the server value as stable JSON.
// ignoreTopKeys are top-level keys the server never echoes back (the
// discriminator of a union such as sharing.smb options.purpose): a prior key
// in this list that is missing from the response does not break the subset.
func jsonKeepPriorIfSubset(prior types.String, server interface{}, ignoreTopKeys ...string) types.String {
	if server == nil {
		return types.StringNull()
	}

	serverJSON, err := json.Marshal(server)
	if err != nil {
		return types.StringNull()
	}

	if !prior.IsNull() && !prior.IsUnknown() {
		var priorValue interface{}
		if err := json.Unmarshal([]byte(prior.ValueString()), &priorValue); err == nil {
			var serverValue interface{}
			if err := json.Unmarshal(serverJSON, &serverValue); err == nil {
				if pm, ok := priorValue.(map[string]interface{}); ok && len(ignoreTopKeys) > 0 {
					if sm, ok := serverValue.(map[string]interface{}); ok {
						trimmed := make(map[string]interface{}, len(pm))
						for k, v := range pm {
							trimmed[k] = v
						}
						for _, k := range ignoreTopKeys {
							if _, inServer := sm[k]; !inServer {
								delete(trimmed, k)
							}
						}
						priorValue = trimmed
					}
				}
				if jsonValueSubset(priorValue, serverValue) {
					return prior
				}
			}
		}
	}

	return types.StringValue(string(serverJSON))
}

func jsonValueSubset(prior, server interface{}) bool {
	priorMap, ok := prior.(map[string]interface{})
	if !ok {
		return jsonValuesEqual(prior, server)
	}
	serverMap, ok := server.(map[string]interface{})
	if !ok {
		return false
	}
	for key, priorItem := range priorMap {
		serverItem, exists := serverMap[key]
		if !exists || !jsonValueSubset(priorItem, serverItem) {
			return false
		}
	}
	return true
}

func jsonValuesEqual(a, b interface{}) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if aNum, ok := jsonNumberValue(a); ok {
		bNum, ok := jsonNumberValue(b)
		return ok && aNum == bNum
	}
	switch av := a.(type) {
	case map[string]interface{}:
		bv, ok := b.(map[string]interface{})
		if !ok || len(av) != len(bv) {
			return false
		}
		for key, item := range av {
			other, exists := bv[key]
			if !exists || !jsonValuesEqual(item, other) {
				return false
			}
		}
		return true
	case []interface{}:
		bv, ok := b.([]interface{})
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !jsonValuesEqual(av[i], bv[i]) {
				return false
			}
		}
		return true
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	}
	return false
}

func jsonNumberValue(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case int:
		return float64(n), true
	case int8:
		return float64(n), true
	case int16:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint8:
		return float64(n), true
	case uint16:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}
