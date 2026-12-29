package main

import (
	"context"
	"testing"

	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

func TestObservedProviderConfigCompletesTelemetryOnlyStack(t *testing.T) {
	rsp := runStack(t, telemetryOnlyStackClaim(), telemetryOnlyStackObserved())

	resources := rsp.GetDesired().GetResources()
	wantNames := []string{
		"credentials",
		"fleet-management-access-policy",
		"fleet-management-credentials",
		"fleet-management-token",
		"instance-credentials",
		"provider-config",
		"stack",
		"stack-service-account",
		"stack-token",
		"telemetry-access-policy",
		"telemetry-credentials",
		"telemetry-token",
	}
	if len(resources) != len(wantNames) {
		t.Fatalf("desired resource count = %d, want %d", len(resources), len(wantNames))
	}
	for _, name := range wantNames {
		desired, ok := resources[name]
		if !ok {
			t.Fatalf("desired resource %q was not rendered", name)
		}
		if got := desired.GetReady(); got != fnv1.Ready_READY_TRUE {
			t.Errorf("desired resource %q readiness = %s, want READY_TRUE", name, got)
		}
	}
	for _, name := range []string{
		"billing-dashboard", "billing-folder", "endpoints-dashboard", "endpoints-folder",
		"homepage-dashboard", "homepage-folder", "organization-preferences",
	} {
		if _, ok := resources[name]; ok {
			t.Errorf("telemetry-only stack rendered in-stack resource %q", name)
		}
	}
}

func TestProviderConfigIsNotReadyBeforeObservation(t *testing.T) {
	rsp := runStack(t, telemetryOnlyStackClaim(), foundationReadyObserved())

	providerConfig := rsp.GetDesired().GetResources()["provider-config"]
	if got := providerConfig.GetReady(); got == fnv1.Ready_READY_TRUE {
		t.Fatal("unobserved ProviderConfig was marked READY_TRUE")
	}
	if got := providerConfig.GetReady(); got != fnv1.Ready_READY_UNSPECIFIED {
		t.Fatalf("unobserved ProviderConfig readiness = %s, want READY_UNSPECIFIED", got)
	}
}

func TestObservedProviderConfigDoesNotMaskUnreadyChild(t *testing.T) {
	observed := telemetryOnlyStackObserved()
	observed["stack"] = observedResource(`{
		"apiVersion":"cloud.grafana.m.crossplane.io/v1alpha1",
		"kind":"Stack",
		"metadata":{"name":"teamdemo01","namespace":"grafana-vending"},
		"status":{
			"atProvider":{"id":"12345"},
			"conditions":[{"type":"Ready","status":"False","reason":"Unavailable"}]
		}
	}`)

	rsp := runStack(t, telemetryOnlyStackClaim(), observed)
	resources := rsp.GetDesired().GetResources()
	if got := resources["provider-config"].GetReady(); got != fnv1.Ready_READY_TRUE {
		t.Fatalf("observed ProviderConfig readiness = %s, want READY_TRUE", got)
	}
	if got := resources["stack"].GetReady(); got == fnv1.Ready_READY_TRUE {
		t.Fatal("unready Stack was marked READY_TRUE")
	}
}

func TestServiceProviderConfigsAreReadyOnceObserved(t *testing.T) {
	cloudInput := cloudIntegrationConfig()
	nestedMap(t, cloudInput, "spec")["organizations"] = []any{map[string]any{
		"name": "example-primary", "providerConfigName": "grafana-cloud-org-example",
		"allowedRegions": []any{"prod-us-central-0"}, "allowedUsages": []any{"development"},
	}}
	for _, tc := range []struct {
		name, configName, kubernetesName, sibling string
		claim, input                              map[string]any
		required                                  map[string]*fnv1.Resources
		observation                               string
	}{
		{
			name: "cloud-integrations", configName: "cloud-integrations-provider-config",
			kubernetesName: "teamdemo01-cloud-integrations", sibling: "cloud-integration-linux-node",
			claim: cloudIntegrationClaim(), input: cloudInput,
			required: map[string]*fnv1.Resources{
				"surface-organization-provider": {Items: []*fnv1.Resource{observedResource(`{
					"apiVersion":"grafana.m.crossplane.io/v1beta1","kind":"ProviderConfig",
					"metadata":{"name":"grafana-cloud-org-example","namespace":"grafana-vending"},
					"spec":{"credentials":{"source":"Secret","secretRef":{"name":"example-credentials","namespace":"grafana-vending","key":"credentials"}}}
				}`)}},
				"surface-managed-stack": {Items: []*fnv1.Resource{observedResource(`{
					"apiVersion":"cloud.grafana.m.crossplane.io/v1alpha1","kind":"Stack",
					"metadata":{"name":"teamdemo01","namespace":"grafana-vending","annotations":{"crossplane.io/external-name":"teamdemo01"}},
					"status":{"conditions":[{"type":"Ready","status":"True"}],"atProvider":{"id":"12345","cloudProviderUrl":"https://cloud-provider.example.invalid"}}
				}`)}},
			},
			observation: `{"status":{"conditions":[{"type":"Ready","status":"False"}]}}`,
		},
		{
			name: "synthetic-monitoring", configName: "synthetic-monitoring-provider-config",
			kubernetesName: "teamdemo01-synthetic-monitoring", sibling: "synthetic-monitoring-installation",
			claim: syntheticMonitoringClaim(), input: syntheticMonitoringPlatformConfig(false),
			required: map[string]*fnv1.Resources{
				"service-bootstrap-token": {Items: []*fnv1.Resource{observedResource(`{
					"apiVersion":"v1","kind":"Secret","metadata":{"name":"teamdemo01-telemetry-token","namespace":"grafana-vending"},
					"data":{"attribute.token":"cGxhY2Vob2xkZXI="}
				}`)}},
			},
			observation: `{"status":{"conditions":[{"type":"Ready","status":"False"}],"atProvider":{"stackId":"12345","stackSmApiUrl":"https://sm.example.invalid","smAccessToken":"example-derived-token"}}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.required[referencedStackRequirement] = readyProductStack("example-primary", "prod-us-central-0")
			req := &fnv1.RunFunctionRequest{
				Input: resource.MustStructJSON(mustJSON(tc.input)),
				Observed: &fnv1.State{
					Composite: observedResource(mustJSON(tc.claim)),
					Resources: map[string]*fnv1.Resource{tc.sibling: observedResource(tc.observation)},
				},
				RequiredResources: tc.required,
			}
			check := func(want fnv1.Ready) {
				t.Helper()
				rsp, err := (&Function{}).RunFunction(context.Background(), req)
				if err != nil || fatalResult(rsp) != "" {
					t.Fatalf("RunFunction error = %v, fatal result = %q", err, fatalResult(rsp))
				}
				children := rsp.GetDesired().GetResources()
				if child := children[tc.configName]; child == nil || child.GetReady() != want {
					t.Errorf("%s readiness = %s, want %s", tc.configName, child.GetReady(), want)
				}
				if sibling := children[tc.sibling]; sibling == nil || sibling.GetReady() == fnv1.Ready_READY_TRUE {
					t.Errorf("expected %s to remain present and unready, got %v", tc.sibling, sibling)
				}
			}
			check(fnv1.Ready_READY_UNSPECIFIED)
			req.Observed.Resources[tc.configName] = observedResource(mustJSON(map[string]any{
				"apiVersion": "grafana.m.crossplane.io/v1beta1", "kind": "ProviderConfig",
				"metadata": map[string]any{"name": tc.kubernetesName, "namespace": "grafana-vending"},
				"status":   map[string]any{"users": 1},
			}))
			check(fnv1.Ready_READY_TRUE)
		})
	}
}

func TestProviderConfigReadinessRequiresGrafanaGroupAndKind(t *testing.T) {
	for _, tc := range []struct{ apiVersion, kind string }{
		{"other.example.org/v1beta1", "ProviderConfig"},
		{"grafana.m.crossplane.io/v1beta1", "OtherKind"},
	} {
		t.Run(tc.apiVersion+"/"+tc.kind, func(t *testing.T) {
			const name resource.Name = "provider-config"
			child := newDesired(tc.apiVersion, tc.kind, "grafana-vending", "example", nil, nil)
			observed := map[resource.Name]resource.ObservedComposed{name: {Resource: child.Resource}}
			markObservedResourcesReady(map[resource.Name]*resource.DesiredComposed{name: child}, observed)
			if child.Ready == resource.ReadyTrue {
				t.Fatal("observed existence marked a non-Grafana ProviderConfig ready")
			}
		})
	}
}

func telemetryOnlyStackClaim() string {
	return stackDocument(map[string]any{
		"baselineDashboards": map[string]any{"enabled": false},
	})
}

func telemetryOnlyStackObserved() map[string]*fnv1.Resource {
	observed := foundationReadyObserved()
	observed["provider-config"] = observedResource(`{
		"apiVersion":"grafana.m.crossplane.io/v1beta1",
		"kind":"ProviderConfig",
		"metadata":{"name":"teamdemo01","namespace":"grafana-vending"}
	}`)
	for _, name := range []string{"credentials", "fleet-management-credentials", "fleet-management-token", "stack-token", "telemetry-credentials", "telemetry-token"} {
		observed[name] = observedResource(`{"status":{"conditions":[{"type":"Ready","status":"True"}]}}`)
	}
	observed["fleet-management-access-policy"] = observedResource(`{
		"status":{
			"atProvider":{"policyId":"fleet-policy-12345"},
			"conditions":[{"type":"Ready","status":"True"}]
		}
	}`)
	observed["telemetry-access-policy"] = observedResource(`{
		"status":{
			"atProvider":{"policyId":"telemetry-policy-12345"},
			"conditions":[{"type":"Ready","status":"True"}]
		}
	}`)
	return observed
}
