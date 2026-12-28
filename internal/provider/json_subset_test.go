package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestJsonKeepPriorIfSubset_SubsetEqualKeepsPrior(t *testing.T) {
	prior := types.StringValue(`{"purpose":"TIME_LOCKED_SHARE","grace_period":900}`)
	server := map[string]interface{}{
		"purpose":            "TIME_LOCKED_SHARE",
		"grace_period":       float64(900),
		"aapl_name_mangling": false,
		"hostsdeny":          []interface{}{},
	}
	got := jsonKeepPriorIfSubset(prior, server)
	if !got.Equal(prior) {
		t.Fatalf("expected prior to be kept, got %q", got.ValueString())
	}
}

func TestJsonKeepPriorIfSubset_ChangedValueReturnsServerJSON(t *testing.T) {
	prior := types.StringValue(`{"purpose":"TIME_LOCKED_SHARE","grace_period":900}`)
	server := map[string]interface{}{
		"purpose":            "TIME_LOCKED_SHARE",
		"grace_period":       float64(600),
		"aapl_name_mangling": false,
	}
	got := jsonKeepPriorIfSubset(prior, server)
	expected, err := json.Marshal(server)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if got.ValueString() != string(expected) {
		t.Fatalf("expected server JSON %q, got %q", string(expected), got.ValueString())
	}
}

func TestJsonKeepPriorIfSubset_ExtraServerKeysAllowed(t *testing.T) {
	prior := types.StringValue(`{"enabled":true}`)
	server := map[string]interface{}{
		"enabled": true,
		"comment": "example",
	}
	got := jsonKeepPriorIfSubset(prior, server)
	if !got.Equal(prior) {
		t.Fatalf("expected prior to be kept, got %q", got.ValueString())
	}
}

func TestJsonKeepPriorIfSubset_NestedObjectSubset(t *testing.T) {
	prior := types.StringValue(`{"audit":{"enable":true,"watch_list":["admins"]}}`)
	server := map[string]interface{}{
		"audit": map[string]interface{}{
			"enable":      true,
			"watch_list":  []interface{}{"admins"},
			"ignore_list": []interface{}{},
		},
	}
	got := jsonKeepPriorIfSubset(prior, server)
	if !got.Equal(prior) {
		t.Fatalf("expected prior nested subset to be kept, got %q", got.ValueString())
	}
}

func TestJsonKeepPriorIfSubset_ArrayDifferenceReturnsServerJSON(t *testing.T) {
	prior := types.StringValue(`{"hostsallow":["192.0.2.10"]}`)
	server := map[string]interface{}{
		"hostsallow": []interface{}{"192.0.2.10", "198.51.100.20"},
	}
	got := jsonKeepPriorIfSubset(prior, server)
	expected, err := json.Marshal(server)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if got.ValueString() != string(expected) {
		t.Fatalf("expected server JSON %q, got %q", string(expected), got.ValueString())
	}
}

func TestJsonKeepPriorIfSubset_NullServerReturnsNull(t *testing.T) {
	prior := types.StringValue(`{"purpose":"DEFAULT_SHARE"}`)
	got := jsonKeepPriorIfSubset(prior, nil)
	if !got.IsNull() {
		t.Fatalf("expected null result, got %q", got.ValueString())
	}
}

func TestJsonKeepPriorIfSubset_NumericEquality(t *testing.T) {
	prior := types.StringValue(`{"grace_period":900}`)
	server := map[string]interface{}{
		"grace_period": json.Number("900.0"),
	}
	got := jsonKeepPriorIfSubset(prior, server)
	if !got.Equal(prior) {
		t.Fatalf("expected numeric prior to be kept, got %q", got.ValueString())
	}
}

func TestJSONKeepPriorIfSubsetIgnoresMissingDiscriminator(t *testing.T) {
	prior := types.StringValue(`{"purpose":"TIME_LOCKED_SHARE","grace_period":900}`)
	server := map[string]interface{}{"grace_period": float64(900), "hostsdeny": []interface{}{}}
	if got := jsonKeepPriorIfSubset(prior, server, "purpose"); got != prior {
		t.Fatalf("expected prior kept, got %s", got.ValueString())
	}
	if got := jsonKeepPriorIfSubset(prior, server); got == prior {
		t.Fatalf("without ignore keys the missing purpose must break the subset")
	}
	changed := map[string]interface{}{"grace_period": float64(60)}
	if got := jsonKeepPriorIfSubset(prior, changed, "purpose"); got == prior {
		t.Fatalf("changed value must return the server JSON")
	}
}
