package main

import (
	"context"
	"testing"

	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
	"github.com/google/go-cmp/cmp"
)

func TestBootstrapContextRequiresIdentityAndSecret(t *testing.T) {
	xr := map[string]any{"apiVersion": "platform.example.org/v1beta1", "kind": "GrafanaK6Project", "metadata": map[string]any{"name": "load", "namespace": "grafana-vending"}, "spec": map[string]any{"stackRef": map[string]any{"name": "teamdemo01"}}}
	config := map[string]any{"spec": map[string]any{"organizations": []any{map[string]any{"name": "example-primary", "providerConfigName": "example-provider", "allowedRegions": []any{"prod-us-central-0"}, "allowedUsages": []any{"development"}}}}}
	req := &fnv1.RunFunctionRequest{RequiredResources: map[string]*fnv1.Resources{}}
	rsp := &fnv1.RunFunctionResponse{}
	bootstrap := func() map[string]any {
		t.Helper()
		got, err := serviceBootstrapConfig(req, rsp, xr, config)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := bootstrap(); got["_resolvedK6Stack"] != nil {
		t.Fatal("admitted absent stack")
	}
	stack := `{"apiVersion":"platform.example.org/v1beta1","kind":"GrafanaCloudStackRequest","metadata":{"name":"teamdemo01","namespace":"grafana-vending","uid":"stack-uid"},"spec":{"usage":"development","organization":"example-primary","region":"prod-us-central-0"},"status":{"stack":{"id":"123"},"outputSecretPath":"/example/stack","conditions":[{"type":"Ready","status":"True"}]}}`
	req.RequiredResources[referencedStackRequirement] = &fnv1.Resources{Items: []*fnv1.Resource{{Resource: resource.MustStructJSON(stack)}}}
	got := bootstrap()
	if got["_resolvedK6Stack"] != nil {
		t.Fatal("admitted absent bootstrap secret")
	}
	if rsp.GetRequirements().GetResources()["service-bootstrap-token"].GetMatchName() != "teamdemo01-token" {
		t.Fatal("wrong bootstrap selector")
	}
	req.RequiredResources["service-bootstrap-token"] = &fnv1.Resources{Items: []*fnv1.Resource{{Resource: resource.MustStructJSON(`{"apiVersion":"v1","kind":"Secret","metadata":{"name":"other","namespace":"grafana-vending"},"data":{"attribute.key":"cGxhY2Vob2xkZXI="}}`)}}}
	if got := bootstrap(); got["_resolvedK6Stack"] != nil {
		t.Fatal("admitted wrong secret")
	}
	req.RequiredResources["service-bootstrap-token"].Items[0].Resource = resource.MustStructJSON(`{"apiVersion":"v1","kind":"Secret","metadata":{"name":"teamdemo01-token","namespace":"grafana-vending"},"data":{"attribute.key":"cGxhY2Vob2xkZXI="}}`)
	got = bootstrap()
	ctx, ok := got["_resolvedK6Stack"].(map[string]any)
	if !ok || ctx["usage"] != "development" || ctx["stackId"] != "123" {
		t.Fatalf("context=%v", got)
	}
	ref := ctx["serviceAccountTokenSecret"].(map[string]any)
	if len(ref) != 3 || ref["key"] != "attribute.key" || ref["ready"] != true {
		t.Fatalf("secret ref=%v", ref)
	}
}

func TestBootstrapInterruptionDoesNotWithdrawExistingChildren(t *testing.T) {
	claim := `{"apiVersion":"platform.example.org/v1beta1","kind":"GrafanaK6Project","metadata":{"name":"load","namespace":"grafana-vending"},"spec":{"stackRef":{"name":"teamdemo01"},"grafanaUser":"example-user"}}`
	prior := compositeRenderers["GrafanaK6Project"]
	defer func() { compositeRenderers["GrafanaK6Project"] = prior }()
	current := prior
	current.implemented = true
	compositeRenderers["GrafanaK6Project"] = current
	rsp := callFunctionWithRequiredResources(t, claim, map[string]*fnv1.Resource{"installation": observedResource(`{"apiVersion":"k6.grafana.m.crossplane.io/v1alpha1","kind":"Installation","metadata":{"name":"load-installation","namespace":"grafana-vending"},"spec":{"forProvider":{"stackId":"123"}}}`)}, requiredStackResource("teamdemo01", "grafana-vending", "True"), requiredResourceCapabilities())
	if fatalResult(rsp) == "" {
		t.Fatal("missing trusted bootstrap context must abort reconciliation before withdrawing observed children")
	}
	rsp = callFunctionWithRequiredResources(t, claim, nil, requiredStackResource("teamdemo01", "grafana-vending", "True"), requiredResourceCapabilities())
	if rsp.GetDesired().GetComposite().GetReady() != fnv1.Ready_READY_FALSE {
		t.Fatal("missing bootstrap marked new product ready")
	}
}

func TestK6ProjectRendersWithShippedComposition(t *testing.T) {
	for _, tc := range []struct{ organization, region, provider string }{
		{"example-primary", "prod-us-central-0", "grafana-cloud-org-example-primary"},
		{"example-secondary", "prod-eu-west-0", "grafana-cloud-org-example-secondary"},
	} {
		t.Run(tc.organization, func(t *testing.T) {
			req := k6BootstrapRequest(t, tc.organization, tc.region)
			rsp, err := (&Function{}).RunFunction(context.Background(), req)
			if err != nil || fatalResult(rsp) != "" {
				t.Fatalf("RunFunction error = %v, fatal result = %q", err, fatalResult(rsp))
			}
			installation := desiredResource(t, rsp, "installation")
			if installation["kind"] != "Installation" {
				t.Fatalf("installation kind = %v, want Installation", installation["kind"])
			}
			if got := nestedMap(t, installation, "spec", "providerConfigRef")["name"]; got != tc.provider {
				t.Errorf("installation provider = %v, want %s", got, tc.provider)
			}
		})
	}
}

func TestK6ProjectReportsUnregisteredOrganization(t *testing.T) {
	for _, state := range []string{"new", "existing"} {
		t.Run(state, func(t *testing.T) {
			req := k6BootstrapRequest(t, "example-unregistered", "prod-us-central-0")
			if state == "existing" {
				req.Observed.Resources = k6BootstrapObservedChildren()
			}
			rsp, err := (&Function{}).RunFunction(context.Background(), req)
			if err != nil {
				t.Fatalf("RunFunction error = %v", err)
			}
			// Crossplane stops on a fatal result before applying or deleting children.
			if got := fatalResult(rsp); got != `unknown organization "example-unregistered"` {
				t.Fatalf("fatal result = %q, want unknown organization diagnostic", got)
			}
			if got := len(rsp.GetDesired().GetResources()); got != 0 {
				t.Fatalf("refused reconciliation rendered %d children", got)
			}
		})
	}
}

func TestExistingK6ProjectWaitsForBootstrapLookups(t *testing.T) {
	req := k6BootstrapRequest(t, "example-primary", "prod-us-central-0")
	stack := req.GetRequiredResources()[referencedStackRequirement]
	req.RequiredResources = nil
	req.Observed.Resources = k6BootstrapObservedChildren()
	for _, tc := range []struct{ selector, name string }{
		{referencedStackRequirement, "teamdemo01"},
		{"service-bootstrap-token", "teamdemo01-token"},
	} {
		rsp, err := (&Function{}).RunFunction(context.Background(), req)
		if err != nil || fatalResult(rsp) != "" {
			t.Fatalf("bootstrap stopped before requesting %s: error = %v, fatal result = %q", tc.selector, err, fatalResult(rsp))
		}
		selectors := rsp.GetRequirements().GetResources()
		if got := selectors[tc.selector].GetMatchName(); got != tc.name {
			t.Fatalf("%s selector name = %q, want %q", tc.selector, got, tc.name)
		}
		if selectors[referencedStackRequirement].GetMatchName() != "teamdemo01" {
			t.Fatal("bootstrap dropped the stack selector during lookup")
		}
		req.RequiredResources = map[string]*fnv1.Resources{referencedStackRequirement: stack}
	}
	// An answered lookup with no Secret is not another pending request.
	req.RequiredResources["service-bootstrap-token"] = &fnv1.Resources{}
	rsp, err := (&Function{}).RunFunction(context.Background(), req)
	if err != nil || fatalResult(rsp) == "" {
		t.Fatalf("missing bootstrap Secret did not stop reconciliation: error = %v, fatal result = %q", err, fatalResult(rsp))
	}
}

func k6BootstrapRequest(t *testing.T, organization, region string) *fnv1.RunFunctionRequest {
	t.Helper()
	return &fnv1.RunFunctionRequest{
		Input: resource.MustStructJSON(mustJSON(shippedCompositionInput(t, "../apis/k6-v1beta1.yaml"))),
		Meta:  &fnv1.RequestMeta{Capabilities: requiredResourceCapabilities()},
		Observed: &fnv1.State{Composite: observedResource(`{
			"apiVersion":"platform.example.org/v1beta1","kind":"GrafanaK6Project",
			"metadata":{"name":"load","namespace":"grafana-vending"},
			"spec":{"stackRef":{"name":"teamdemo01"},"grafanaUser":"example-user","allowedLoadZones":[]}
		}`)},
		RequiredResources: map[string]*fnv1.Resources{
			referencedStackRequirement: readyProductStack(organization, region),
			"service-bootstrap-token": {Items: []*fnv1.Resource{observedResource(`{
				"apiVersion":"v1","kind":"Secret","metadata":{"name":"teamdemo01-token","namespace":"grafana-vending"},
				"data":{"attribute.key":"cGxhY2Vob2xkZXI="}
			}`)}},
		},
	}
}

func readyProductStack(organization, region string) *fnv1.Resources {
	stack := requiredStackResource("teamdemo01", "grafana-vending", "True")
	object := stack.GetItems()[0].GetResource().AsMap()
	object["spec"] = map[string]any{"organization": organization, "region": region, "usage": "development"}
	status := object["status"].(map[string]any)
	status["stack"] = map[string]any{"id": "12345"}
	status["outputSecretPath"] = "/example/stack"
	stack.Items[0] = observedResource(mustJSON(object))
	return stack
}

func k6BootstrapObservedChildren() map[string]*fnv1.Resource {
	return map[string]*fnv1.Resource{"installation": observedResource(`{
		"apiVersion":"k6.grafana.m.crossplane.io/v1alpha1","kind":"Installation",
		"metadata":{"name":"load-installation","namespace":"grafana-vending"},"spec":{"forProvider":{"stackId":"12345"}}
	}`)}
}

func TestProductDependencyInterruptionPreservesChildren(t *testing.T) {
	observed := map[resource.Name]resource.ObservedComposed{"project": {}}
	if err := productWithdrawalError("GrafanaK6Project", nil, nil, observed); err == nil {
		t.Fatal("withdrew existing project")
	}
	xr := map[string]any{"spec": map[string]any{"checks": []any{map[string]any{"name": "home"}}}}
	observed = map[resource.Name]resource.ObservedComposed{"check-home": {}}
	if err := productWithdrawalError("GrafanaSyntheticMonitoring", xr, nil, observed); err == nil {
		t.Fatal("withdrew configured check during verification outage")
	}
	xr["spec"] = map[string]any{"checks": []any{}}
	if err := productWithdrawalError("GrafanaSyntheticMonitoring", xr, nil, observed); err != nil {
		t.Fatal("blocked intentional check removal", err)
	}
}

func TestSMDesiredSetRemovesWithdrawnChecks(t *testing.T) {
	rsp := &fnv1.RunFunctionResponse{Desired: &fnv1.State{Resources: map[string]*fnv1.Resource{"check-old": {}, "synthetic-monitoring-verifier-old": {}, "unrelated": {}}}}
	desired := map[resource.Name]*resource.DesiredComposed{"check-new": {}}
	pruneSMDesired(rsp, desired)
	if _, exists := rsp.Desired.Resources["check-old"]; exists {
		t.Fatal("removed check survived merge")
	}
	if _, exists := rsp.Desired.Resources["synthetic-monitoring-verifier-old"]; exists {
		t.Fatal("obsolete verifier survived merge")
	}
	if _, exists := rsp.Desired.Resources["unrelated"]; !exists {
		t.Fatal("removed unrelated desired resource")
	}
}

func TestK6DynamicWithdrawalDistinguishesRemovalFromUnavailableDependency(t *testing.T) {
	xr := map[string]any{"spec": map[string]any{"loadTests": []any{map[string]any{"name": "kept"}}, "schedules": []any{map[string]any{"name": "nightly"}}}}
	for _, name := range []resource.Name{"load-test-kept", "schedule-nightly"} {
		if err := productWithdrawalError("GrafanaK6Project", xr, nil, map[resource.Name]resource.ObservedComposed{name: {}}); err == nil {
			t.Fatalf("withdrew configured %s on prerequisite loss", name)
		}
	}
	if err := productWithdrawalError("GrafanaK6Project", xr, nil, map[resource.Name]resource.ObservedComposed{"load-test-removed": {}, "schedule-removed": {}}); err != nil {
		t.Fatal("blocked deliberate removal", err)
	}
	rsp := &fnv1.RunFunctionResponse{Desired: &fnv1.State{Resources: map[string]*fnv1.Resource{"load-test-removed": {}, "schedule-removed": {}, "unrelated": {}}}}
	pruneK6Desired(rsp, nil)
	if len(rsp.Desired.Resources) != 1 || rsp.Desired.Resources["unrelated"] == nil {
		t.Fatal("pruning removed unrelated state or retained obsolete dynamic children")
	}
}

func TestK6CapTransitionPreservesChildrenAndAdvancesCap(t *testing.T) {
	xr := map[string]any{"spec": map[string]any{"loadTests": []any{map[string]any{"name": "kept"}}}}
	desired := map[resource.Name]*resource.DesiredComposed{
		"project":            newDesired(k6APIVersion, "Project", "default", "project", nil, map[string]any{"providerConfigRef": map[string]any{"kind": "ProviderConfig", "name": "project-provider"}}),
		"limits":             newDesired(k6APIVersion, "ProjectLimits", "default", "project-limits", nil, map[string]any{"forProvider": map[string]any{"vuMaxPerTest": float64(2)}}),
		"allowed-load-zones": newDesired(k6APIVersion, "ProjectAllowedLoadZones", "default", "project-zones", nil, map[string]any{"forProvider": map[string]any{"allowedLoadZones": []any{}}}),
	}
	observed := map[resource.Name]resource.ObservedComposed{"load-test-kept": observedComposed(`{"apiVersion":"k6.grafana.m.crossplane.io/v1alpha1","kind":"LoadTest","metadata":{"name":"project-kept","namespace":"default","annotations":{"crossplane.io/external-name":"observed-test-id"}},"spec":{"managementPolicies":["Observe"],"forProvider":{"name":"kept","projectId":"42","script":"previous-script","providerAdded":"must-not-survive"},"providerConfigRef":{"kind":"ProviderConfig","name":"stale-provider"},"providerAdded":"must-not-survive"}}`)}
	if err := productWithdrawalError("GrafanaK6Project", xr, desired, observed); err != nil {
		t.Fatalf("cap transition cannot progress: %v", err)
	}
	if desired["load-test-kept"] == nil {
		t.Fatal("existing test withdrawn")
	}
	if nestedMap(t, desired["load-test-kept"].Resource.UnstructuredContent(), "spec", "forProvider")["script"] != "previous-script" {
		t.Fatal("existing test changed before cap reconciled")
	}
	preservedSpec := nestedMap(t, desired["load-test-kept"].Resource.UnstructuredContent(), "spec")
	if diff := cmp.Diff(k6DynamicManagementPolicies, preservedSpec["managementPolicies"]); diff != "" {
		t.Fatalf("preserved test management policies differ (-want +got):\n%s", diff)
	}
	if _, found := preservedSpec["providerAdded"]; found {
		t.Fatal("preserved test retained a provider-added top-level spec field")
	}
	preservedParameters := nestedMap(t, desired["load-test-kept"].Resource.UnstructuredContent(), "spec", "forProvider")
	if _, found := preservedParameters["providerAdded"]; found {
		t.Fatal("preserved test retained a provider-added workload field")
	}
	if got := nestedMap(t, desired["load-test-kept"].Resource.UnstructuredContent(), "spec", "providerConfigRef")["name"]; got != "project-provider" {
		t.Fatalf("preserved test provider config = %v, want current platform provider", got)
	}
	if got := nestedMap(t, desired["load-test-kept"].Resource.UnstructuredContent(), "metadata", "annotations")["crossplane.io/external-name"]; got != "observed-test-id" {
		t.Fatalf("preserved test external name = %v, want observed provider identity", got)
	}
	if nestedMap(t, desired["limits"].Resource.UnstructuredContent(), "spec", "forProvider")["vuMaxPerTest"] != float64(2) {
		t.Fatal("new cap was not emitted")
	}
}
