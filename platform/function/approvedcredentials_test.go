package main

import (
	"strings"
	"testing"

	"github.com/crossplane/function-sdk-go/resource"
)

// Each case renders one request that references a local Secret and names the
// endpoint that receives it. Only a platform entry for the same namespace,
// Secret and host may let the reference through.
func TestRequestCredentialsNeedPlatformApproval(t *testing.T) {
	const approvedURL = "https://metrics.example.invalid/api"
	approval := func(namespace, secret string, hosts ...any) []any {
		return []any{map[string]any{"namespace": namespace, "secretName": secret, "endpointHosts": hosts}}
	}
	matching := approval("grafana-vending", "approved-credential", "metrics.example.invalid")
	cases := []struct {
		name      string
		approvals []any
		url       string
		approved  bool
	}{
		{name: "approved", approvals: matching, url: approvedURL, approved: true},
		{name: "approved among several hosts", approvals: approval("grafana-vending", "approved-credential", "other.example.invalid", "metrics.example.invalid"), url: approvedURL, approved: true},
		{name: "host case is ignored", approvals: matching, url: "https://METRICS.example.invalid/api", approved: true},
		{name: "no approvals", url: approvedURL},
		{name: "another Secret", approvals: approval("grafana-vending", "other-credential", "metrics.example.invalid"), url: approvedURL},
		{name: "another namespace", approvals: approval("other-namespace", "approved-credential", "metrics.example.invalid"), url: approvedURL},
		{name: "no hosts", approvals: approval("grafana-vending", "approved-credential"), url: approvedURL},
		{name: "another host", approvals: matching, url: "https://other.example.invalid/api"},
		{name: "host suffix", approvals: matching, url: "https://metrics.example.invalid.example.com/api"},
		{name: "another port", approvals: matching, url: "https://metrics.example.invalid:8443/api"},
		{name: "plain HTTP", approvals: matching, url: "http://metrics.example.invalid/api"},
		{name: "userinfo", approvals: matching, url: "https://metrics.example.invalid@other.example.invalid/api"},
	}
	for surface, render := range approvedCredentialSurfaces() {
		for _, tc := range cases {
			t.Run(surface+"/"+tc.name, func(t *testing.T) {
				desired, err := render(tc.approvals, tc.url)
				if tc.approved {
					if err != nil {
						t.Fatalf("approved credential was refused: %v", err)
					}
					if !strings.Contains(mustJSON(desired), "approved-credential") {
						t.Fatal("approved credential reference was not rendered")
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), "approved-credential") {
					t.Fatalf("render error = %v, want a refusal that names the Secret", err)
				}
				if len(desired) != 0 {
					t.Fatalf("refused render returned %d resources", len(desired))
				}
			})
		}
	}
}

func TestBuiltInMCPServerCredentialNeedsApprovalButNoHost(t *testing.T) {
	server := func(configuration map[string]any) map[string]any {
		return map[string]any{"name": "tools", "scope": "tenant", "configuration": configuration, "customHeadersSecretRef": map[string]any{"name": "approved-credential"}}
	}
	approvals := []any{map[string]any{"namespace": "grafana-vending", "secretName": "approved-credential"}}
	for name, tc := range map[string]struct {
		approvals     []any
		configuration map[string]any
		approved      bool
	}{
		"approved built-in":    {approvals, map[string]any{"builtinId": "example"}, true},
		"unapproved built-in":  {nil, map[string]any{"builtinId": "example"}, false},
		"URL is still checked": {approvals, map[string]any{"builtinId": "example", "url": "https://mcp.example.com/"}, false},
		"no endpoint":          {approvals, map[string]any{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := renderApprovedCredentialAssistant(tc.approvals, server(tc.configuration))
			if (err == nil) != tc.approved {
				t.Fatalf("render error = %v, want approved = %t", err, tc.approved)
			}
		})
	}
}

type approvedCredentialRender func(approvals []any, url string) (map[resource.Name]*resource.DesiredComposed, error)

func approvedCredentialSurfaces() map[string]approvedCredentialRender {
	datasource := func(field string, reference map[string]any) approvedCredentialRender {
		return func(approvals []any, url string) (map[resource.Name]*resource.DesiredComposed, error) {
			claim := datasourceAccessClaim()
			claim["spec"].(map[string]any)["datasource"].(map[string]any)["connection"] = map[string]any{"url": url, field: reference}
			return renderDatasourceAccess(claim, nil, map[string]any{"spec": map[string]any{"approvedCredentials": approvals}})
		}
	}
	scrape := func(method string) approvedCredentialRender {
		return func(approvals []any, url string) (map[resource.Name]*resource.DesiredComposed, error) {
			claim, config := cloudIntegrationClaim(), cloudIntegrationConfig()
			claim["spec"].(map[string]any)["scrapeJobs"] = []any{map[string]any{
				"name": "endpoint-metrics", "type": "metricsEndpoint", "scrapeIntervalSeconds": 120, "url": url,
				"authentication": map[string]any{"method": method, "username": "reader", "secretRef": map[string]any{"name": "approved-credential", "key": "token"}},
			}}
			config["spec"].(map[string]any)["approvedCredentials"] = approvals
			return renderCloudIntegrations(claim, nil, config)
		}
	}
	return map[string]approvedCredentialRender{
		"scrape job bearer":      scrape("bearer"),
		"scrape job basic":       scrape("basic"),
		"datasource secure JSON": datasource("secureJsonDataEncodedSecretRef", map[string]any{"name": "approved-credential", "key": "secureJsonData"}),
		"datasource headers":     datasource("httpHeadersSecretRef", map[string]any{"name": "approved-credential"}),
		"MCP server headers": func(approvals []any, url string) (map[resource.Name]*resource.DesiredComposed, error) {
			return renderApprovedCredentialAssistant(approvals, map[string]any{
				"name": "tools", "scope": "tenant", "configuration": map[string]any{"url": url}, "customHeadersSecretRef": map[string]any{"name": "approved-credential"},
			})
		},
	}
}

func renderApprovedCredentialAssistant(approvals []any, server map[string]any) (map[resource.Name]*resource.DesiredComposed, error) {
	claim := map[string]any{
		"kind":     "GrafanaAssistantGovernance",
		"metadata": map[string]any{"name": "assistant-governance", "namespace": "grafana-vending"},
		"spec": map[string]any{
			"stackRef": map[string]any{"name": "teamdemo01"}, "termsAcceptance": map[string]any{"accepted": true}, "mcpServers": []any{server},
		},
	}
	observed := map[resource.Name]resource.ObservedComposed{"terms": observedComposed(`{"status":{"atProvider":{"accepted":true}}}`)}
	return renderAssistantGovernance(claim, observed, map[string]any{"spec": map[string]any{"approvedCredentials": approvals}})
}
