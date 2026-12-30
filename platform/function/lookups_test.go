package main

import (
	"testing"

	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
	"google.golang.org/protobuf/proto"
)

// Crossplane stops fetching resources on Fatal. Replay each pending round with
// an empty answer too: that must stop apply and garbage collection instead.
func checkLookupRound(t *testing.T, req *fnv1.RunFunctionRequest, pending ...string) {
	t.Helper()
	fn := &Function{}
	rsp, err := fn.RunFunction(t.Context(), req)
	if err != nil || fatalResult(rsp) != "" {
		t.Fatalf("pending %v: %v %s", pending, err, fatalResult(rsp))
	}
	answered := proto.Clone(req).(*fnv1.RunFunctionRequest)
	if answered.RequiredResources == nil {
		answered.RequiredResources = map[string]*fnv1.Resources{}
	}
	for _, key := range pending {
		answered.RequiredResources[key] = &fnv1.Resources{}
	}
	for key := range answered.RequiredResources {
		if rsp.GetRequirements().GetResources()[key] == nil {
			t.Fatalf("missing selector %s while waiting for %v", key, pending)
		}
	}
	rsp, err = fn.RunFunction(t.Context(), answered)
	if err != nil || fatalResult(rsp) == "" || len(rsp.GetDesired().GetResources()) != 0 {
		t.Fatalf("empty %v did not stop composition: %v %s", pending, err, fatalResult(rsp))
	}
}

func TestExistingSurfaceLookupRounds(t *testing.T) {
	for _, kind := range []string{"GrafanaAsserts", "GrafanaFrontendObservability", "GrafanaML", "GrafanaCloudIntegrations", "GrafanaPDC", "GrafanaServiceAccounts", "GrafanaProvisioningConnection"} {
		t.Run(kind, func(t *testing.T) {
			xr, input := pdcClaim(), pdcConfig("720h")
			child, observation := "existing", `{}`
			var next string
			pending := []string{referencedStackRequirement}
			switch kind {
			case "GrafanaPDC":
				child, next = string(pdcNetworkResourceName("primary")), string(pdcTokenResourceName("primary", 0))
				observation = `{"status":{"atProvider":{"pdcNetworkId":"provider-network-id"}}}`
			case "GrafanaServiceAccounts":
				xr, input = serviceAccountsClaim(), serviceAccountsConfig("336h", "336h")
				child, next = "service-account-ci-runner", "service-account-ci-runner-token"
				observation = `{"status":{"atProvider":{"id":"101"}}}`
			case "GrafanaProvisioningConnection":
				xr, input = provisioningConnectionClaim("dashboards-github"), provisioningConnectionConfigWithoutCredential()
				child, next = provisioningConnectionSecureValue, provisioningConnectionConnection
				observation = `{"metadata":{"name":"dashboards-github-secure-value"}}`
				pending = append(pending, provisioningConnectionCredentialRequirement)
			}
			xr["kind"], xr["apiVersion"] = kind, "platform.example.org/v1beta1"
			req := &fnv1.RunFunctionRequest{
				Meta: &fnv1.RequestMeta{Capabilities: requiredResourceCapabilities()},
				Observed: &fnv1.State{Composite: &fnv1.Resource{Resource: resource.MustStructJSON(mustJSON(xr))},
					Resources: map[string]*fnv1.Resource{child: {Resource: resource.MustStructJSON(observation)}}},
				Input: resource.MustStructJSON(mustJSON(input)),
			}
			checkLookupRound(t, req, pending...)
			if kind == "GrafanaAsserts" {
				req.RequiredResources = map[string]*fnv1.Resources{referencedStackRequirement: requiredStackResource("teamdemo01", "grafana-vending", "False")}
				rsp, err := (&Function{}).RunFunction(t.Context(), req)
				if err != nil || fatalResult(rsp) == "" || len(rsp.GetDesired().GetResources()) != 0 {
					t.Fatalf("unready stack did not stop composition: %v %s", err, fatalResult(rsp))
				}
			}
			stack := requiredStackResource("teamdemo01", "grafana-vending", "True")
			obj := stack.Items[0].Resource.AsMap()
			obj["spec"] = map[string]any{"organization": "example-primary", "region": "prod-us-central-0", "usage": "development"}
			status := nestedMap(t, obj, "status")
			status["stack"], status["outputSecretPath"] = map[string]any{"id": "provider-stack-id"}, "/platform/example/service-accounts"
			stack.Items[0].Resource = resource.MustStructJSON(mustJSON(obj))
			req.RequiredResources = map[string]*fnv1.Resources{referencedStackRequirement: stack}
			if kind == "GrafanaCloudIntegrations" {
				checkLookupRound(t, req, "surface-organization-provider")
				provider := resource.MustStructJSON(`{"apiVersion":"grafana.m.crossplane.io/v1beta1","kind":"ProviderConfig","metadata":{"name":"grafana-cloud-org-example-primary","namespace":"grafana-vending"},"spec":{"credentials":{"source":"Secret","secretRef":{"name":"example","namespace":"grafana-vending","key":"json"}}}}`)
				req.RequiredResources["surface-organization-provider"] = &fnv1.Resources{Items: []*fnv1.Resource{{Resource: provider}}}
				checkLookupRound(t, req, "surface-managed-stack")
			}
			if next == "" {
				return
			}
			if kind == "GrafanaProvisioningConnection" {
				req.Observed.Resources[provisioningConnectionConnection] = &fnv1.Resource{Resource: resource.MustStructJSON(`{"metadata":{"name":"existing-connection"}}`)}
				checkLookupRound(t, req, provisioningConnectionCredentialRequirement)
				delete(req.Observed.Resources, provisioningConnectionConnection)
				secret := resource.MustStructJSON(mustJSON(map[string]any{"apiVersion": "v1", "kind": "Secret", "metadata": map[string]any{"name": "dashboards-github-credential", "namespace": "grafana-vending"}, "data": map[string]any{provisioningConnectionCredentialKey: provisioningConnectionMaterialisedKey}}))
				req.RequiredResources[provisioningConnectionCredentialRequirement] = &fnv1.Resources{Items: []*fnv1.Resource{{Resource: secret}}}
			}
			rsp, err := (&Function{}).RunFunction(t.Context(), req)
			if err != nil || fatalResult(rsp) != "" || rsp.GetDesired().GetResources()[next] == nil {
				t.Fatalf("missing second stage %s: %v %s", next, err, fatalResult(rsp))
			}
		})
	}
}
