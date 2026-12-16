// Copyright (c) MemoryStore 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/MemoryStore/terraform-provider-openaiagents/internal/client"
)

func TestAgentDataSourceReadToolsJSON(t *testing.T) {
	const fn = `{"type":"function","name":"lookup","description":"d","parameters":{"type":"object"},"strict":false}`
	cases := []struct {
		name  string
		tools string
		want  string
	}{
		{"null tools", `"tools": null,`, `[]`},
		{"omitted tools", ``, `[]`},
		{"empty tools", `"tools": [],`, `[]`},
		{"non-empty tools", `"tools": [` + fn + `],`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"id":"agent_1","object":"agent","created_at":1,"updated_at":2,"model":"gpt-5",%s "service_tier":"auto"}`, tc.tools)
			}))
			defer srv.Close()
			c, err := client.New(client.Options{APIKey: "sk-test", BaseURL: srv.URL})
			if err != nil {
				t.Fatal(err)
			}
			d := &AgentDataSource{client: c}

			ctx := context.Background()
			var sresp datasource.SchemaResponse
			d.Schema(ctx, datasource.SchemaRequest{}, &sresp)
			objType := sresp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			vals := map[string]tftypes.Value{}
			for name, typ := range objType.AttributeTypes {
				vals[name] = tftypes.NewValue(typ, nil)
			}
			vals["id"] = tftypes.NewValue(tftypes.String, "agent_1")
			cfg := tfsdk.Config{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, vals)}
			resp := datasource.ReadResponse{State: tfsdk.State{Schema: sresp.Schema, Raw: tftypes.NewValue(objType, nil)}}
			d.Read(ctx, datasource.ReadRequest{Config: cfg}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read diagnostics: %v", resp.Diagnostics)
			}
			var got agentDataSourceModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatalf("State.Get: %v", diags)
			}
			want := tc.want
			if want == "" {
				want = `[{"description":"d","name":"lookup","parameters":{"type":"object"},"strict":false,"type":"function"}]`
			}
			if got.ToolsJSON.ValueString() != want {
				t.Fatalf("tools_json = %q, want %q", got.ToolsJSON.ValueString(), want)
			}
		})
	}
}
