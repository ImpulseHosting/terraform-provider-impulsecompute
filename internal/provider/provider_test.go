package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ImpulseHosting/terraform-provider-impulsecompute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	tfprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestProviderRegistersAllResourcesAndDataSources(t *testing.T) {
	p := New("0.3.0")()
	var meta tfprovider.MetadataResponse
	p.Metadata(context.Background(), tfprovider.MetadataRequest{}, &meta)
	if meta.TypeName != "impulsecompute" || meta.Version != "0.3.0" {
		t.Fatalf("unexpected provider metadata: %+v", meta)
	}
	var pSchema tfprovider.SchemaResponse
	p.Schema(context.Background(), tfprovider.SchemaRequest{}, &pSchema)
	if pSchema.Diagnostics.HasError() {
		t.Fatalf("provider schema errors: %v", pSchema.Diagnostics)
	}

	resources := p.Resources(context.Background())
	if len(resources) != 6 {
		t.Fatalf("expected 6 resources, got %d", len(resources))
	}
	for _, fn := range resources {
		r := fn()
		var sr resource.SchemaResponse
		r.Schema(context.Background(), resource.SchemaRequest{}, &sr)
		if sr.Diagnostics.HasError() {
			t.Fatalf("resource schema error: %v", sr.Diagnostics)
		}
	}

	ds := p.DataSources(context.Background())
	if len(ds) != 2 {
		t.Fatalf("expected 2 data sources, got %d", len(ds))
	}
	for _, fn := range ds {
		d := fn()
		var sr datasource.SchemaResponse
		d.Schema(context.Background(), datasource.SchemaRequest{}, &sr)
		if sr.Diagnostics.HasError() {
			t.Fatalf("data source schema error: %v", sr.Diagnostics)
		}
	}
}

func TestClientIdempotencyAndNotFoundDrift(t *testing.T) {
	var seenPostIdem string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer icompk_v1_tf" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			seenPostIdem = r.Header.Get("Idempotency-Key")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "vol_01tf", "state": "ready"})
			return
		}
		if r.URL.Path == "/volumes/missing" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"status":404,"code":"resource_not_found","detail":"missing"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "env_01tf", "plan": "compute-pro"})
	}))
	defer srv.Close()

	cl := client.New("icompk_v1_tf", srv.URL, "0.3.0")
	var out map[string]any
	if err := cl.Do(context.Background(), "POST", "/volumes", nil, map[string]any{"name": "cache", "size_gb": 20}, &out); err != nil {
		t.Fatalf("POST /volumes: %v", err)
	}
	if seenPostIdem == "" || out["id"] != "vol_01tf" {
		t.Fatalf("unexpected POST result: idem=%q out=%+v", seenPostIdem, out)
	}
	err := cl.Do(context.Background(), "GET", "/volumes/missing", nil, nil, &out)
	if !client.IsNotFound(err) {
		t.Fatalf("expected IsNotFound(err)=true, got %v", err)
	}
}
