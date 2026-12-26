package main

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
	"github.com/crossplane/function-sdk-go/resource/composed"
)

func TestRenderStackInventoryUsesOnlyObserveOnlyProviderSets(t *testing.T) {
	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
	})

	desired, err := renderStackInventory(xr, nil, nil)
	if err != nil {
		t.Fatalf("renderStackInventory returned an error: %v", err)
	}

	want := map[string]string{
		"folders":        "FolderSet",
		"dashboards":     "DashboardSet",
		"teams":          "TeamSet",
		"users":          "UserSet",
		"library-panels": "LibraryPanelSet",
		"probes":         "ProbeSet",
		"collectors":     "CollectorSet",
	}
	got := map[string]string{}
	for name, child := range desired {
		content := child.Resource.UnstructuredContent()
		got[string(name)] = content["kind"].(string)
		spec := content["spec"].(map[string]any)
		if diff := reflect.DeepEqual(spec["managementPolicies"], []any{"Observe"}); !diff {
			t.Errorf("%s managementPolicies = %#v, want [Observe]", name, spec["managementPolicies"])
		}
		if _, ok := spec["initProvider"]; ok {
			t.Errorf("%s unexpectedly contains initProvider", name)
		}
		providerRef := spec["providerConfigRef"].(map[string]any)
		if providerRef["name"] != "example-stack" || providerRef["kind"] != "ProviderConfig" {
			t.Errorf("%s providerConfigRef = %#v, want namespaced example-stack ProviderConfig", name, providerRef)
		}
		if metadata := content["metadata"].(map[string]any); metadata["namespace"] != "example-namespace" {
			t.Errorf("%s namespace = %v, want example-namespace", name, metadata["namespace"])
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("desired provider set resources = %#v, want %#v", got, want)
	}
}

func TestRenderStackInventoryRendersDeclaredOrganizationUserQueriesReadOnly(t *testing.T) {
	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": []any{map[string]any{
			"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
			"kind":       "OrganizationUser",
			"email":      "operator@example.invalid",
		}},
	})

	desired, err := renderStackInventory(xr, nil, nil)
	if err != nil {
		t.Fatalf("renderStackInventory returned an error: %v", err)
	}

	var found map[string]any
	for name, child := range desired {
		content := child.Resource.UnstructuredContent()
		if content["kind"] == "OrganizationUser" {
			found = content
			if name == "" {
				t.Fatal("organization user child has an empty logical name")
			}
		}
	}
	if found == nil {
		t.Fatal("declared OrganizationUser query was not rendered")
	}
	spec := found["spec"].(map[string]any)
	if diff := reflect.DeepEqual(spec["managementPolicies"], []any{"Observe"}); !diff {
		t.Fatalf("OrganizationUser managementPolicies = %#v, want [Observe]", spec["managementPolicies"])
	}
	if got := spec["forProvider"].(map[string]any)["email"]; got != "operator@example.invalid" {
		t.Fatalf("OrganizationUser query email = %v, want operator@example.invalid", got)
	}
}

func TestRenderStackInventoryRejectsOrganizationUserWithoutQuery(t *testing.T) {
	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": []any{map[string]any{
			"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
			"kind":       "OrganizationUser",
		}},
	})

	if _, err := renderStackInventory(xr, nil, nil); err == nil {
		t.Fatal("renderStackInventory accepted an OrganizationUser without email or login")
	}
}

func TestRunFunctionGatesInventoryAndPublishesStatus(t *testing.T) {
	claim := mustInventoryJSON(inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "teamdemo01"},
		"declared": []any{map[string]any{
			"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
			"kind":         "Folder",
			"externalName": "declared-folder",
		}},
	}))

	unresolved := callFunctionWithRequiredResources(t, claim, nil, nil, nil)
	selector, ok := unresolved.GetRequirements().GetResources()[referencedStackRequirement]
	if !ok {
		t.Fatal("inventory did not request the referenced stack")
	}
	if got, want := selector.GetMatchName(), "teamdemo01"; got != want {
		t.Fatalf("referenced stack name = %q, want %q", got, want)
	}
	if got := len(unresolved.GetDesired().GetResources()); got != 0 {
		t.Fatalf("unresolved referenced stack rendered %d inventory children", got)
	}
	composite := unresolved.GetDesired().GetComposite()
	if composite.GetReady() != fnv1.Ready_READY_FALSE {
		t.Fatalf("unresolved inventory readiness = %s, want READY_FALSE", composite.GetReady())
	}
	status := nestedMap(t, composite.GetResource().AsMap(), "status")
	if got := len(status["declared"].([]any)); got != 1 {
		t.Fatalf("declared status count = %d, want 1", got)
	}

	ready := callFunctionWithRequiredResources(t, claim, nil,
		requiredStackResource("teamdemo01", "example-namespace", "True"), requiredResourceCapabilities())
	if fatal := fatalResult(ready); fatal != "" {
		t.Fatalf("ready inventory returned a fatal result: %s", fatal)
	}
	if got, want := len(ready.GetDesired().GetResources()), len(stackInventoryProviderSets); got != want {
		t.Fatalf("ready inventory rendered %d children, want %d", got, want)
	}
}

func TestStackInventoryStatusDistinguishesDeclaredManagedAndUnmanaged(t *testing.T) {
	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": []any{
			map[string]any{
				"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
				"kind":         "Folder",
				"externalName": "managed-folder",
			},
			map[string]any{
				"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
				"kind":         "Dashboard",
				"externalName": "managed-dashboard",
			},
		},
	})
	observed := map[resource.Name]resource.ObservedComposed{
		"folders": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"FolderSet",
			"status":{"atProvider":{"folders":[
				{"uid":"managed-folder","title":"Managed folder"},
				{"uid":"unmanaged-folder","title":"Unmanaged folder"}
			]}}
		}`),
		"dashboards": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"DashboardSet",
			"status":{"atProvider":{"dashboards":[
				{"uid":"managed-dashboard","title":"Managed dashboard"},
				{"uid":"unmanaged-dashboard","title":"Unmanaged dashboard"}
			]}}
		}`),
	}

	status := desiredStackInventoryStatus(xr, observed).Resource.UnstructuredContent()["status"].(map[string]any)
	if got, want := len(status["declared"].([]any)), 2; got != want {
		t.Fatalf("declared count = %d, want %d", got, want)
	}
	if got, want := inventoryStatusIdentities(status["observedAndManaged"]), []string{"Dashboard:managed-dashboard", "Folder:managed-folder"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("observedAndManaged = %#v, want %#v", got, want)
	}
	if got, want := inventoryStatusIdentities(status["observedButUnmanaged"]), []string{"Dashboard:unmanaged-dashboard", "Folder:unmanaged-folder"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("observedButUnmanaged = %#v, want %#v", got, want)
	}
}

func TestStackInventoryStatusSupportsMapAndScalarSetOutputs(t *testing.T) {
	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": []any{map[string]any{
			"apiVersion":   "sm.grafana.o.crossplane.io/v1alpha1",
			"kind":         "Probe",
			"externalName": "42",
		}},
	})
	observed := map[resource.Name]resource.ObservedComposed{
		"probes": inventoryObserved(`{
			"apiVersion":"sm.grafana.o.crossplane.io/v1alpha1",
			"kind":"ProbeSet",
			"status":{"atProvider":{"probes":{"synthetic-check":"42","other-check":"43"}}}
		}`),
		"collectors": inventoryObserved(`{
			"apiVersion":"fleetmanagement.grafana.o.crossplane.io/v1alpha1",
			"kind":"CollectorSet",
			"status":{"atProvider":{"collectors":["collector-a"]}}
		}`),
	}

	status := desiredStackInventoryStatus(xr, observed).Resource.UnstructuredContent()["status"].(map[string]any)
	if got, want := inventoryStatusIdentities(status["observedAndManaged"]), []string{"Probe:42"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("map output managed identities = %#v, want %#v", got, want)
	}
	if got, want := inventoryStatusIdentities(status["observedButUnmanaged"]), []string{"Collector:collector-a", "Probe:43"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("scalar output unmanaged identities = %#v, want %#v", got, want)
	}
}

func inventoryTestXR(spec map[string]any) map[string]any {
	return map[string]any{
		"apiVersion": "platform.example.org/v1beta1",
		"kind":       "GrafanaStackInventory",
		"metadata": map[string]any{
			"name":      "example-inventory",
			"namespace": "example-namespace",
		},
		"spec": spec,
	}
}

func inventoryObserved(document string) resource.ObservedComposed {
	return resource.ObservedComposed{Resource: func() *composed.Unstructured {
		r := composed.New()
		r.SetUnstructuredContent(resource.MustStructJSON(document).AsMap())
		return r
	}()}
}

func inventoryStatusIdentities(value any) []string {
	items, _ := value.([]any)
	identities := make([]string, 0, len(items))
	for _, item := range items {
		object := item.(map[string]any)
		identities = append(identities, object["kind"].(string)+":"+object["externalName"].(string))
	}
	sort.Strings(identities)
	return identities
}

func mustInventoryJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func TestStackInventoryStatusMatchingSemantics(t *testing.T) {
	declaredInput := []any{
		// externalName takes precedence: must not fall back to matching name.
		map[string]any{
			"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
			"kind":         "Folder",
			"externalName": "ext-folder-1",
			"name":         "Shared Folder",
		},
		// Separate name-only declaration still matches by name even when another
		// declaration with externalName shares the same name.
		map[string]any{
			"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1",
			"kind":       "Dashboard",
			"name":       "Name Matched Dashboard",
		},
		// Observe-only apiVersion matches observe-only observations directly.
		map[string]any{
			"apiVersion":   "sm.grafana.o.crossplane.io/v1alpha1",
			"kind":         "Probe",
			"externalName": "probe-1",
		},
		// OrganizationUser email and login fallbacks (no externalName).
		map[string]any{
			"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
			"kind":       "OrganizationUser",
			"email":      "member-a@example.invalid",
		},
		map[string]any{
			"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
			"kind":       "OrganizationUser",
			"login":      "member-b",
		},
		// Wrong group and wrong version must not match oss/v1alpha1 resources.
		map[string]any{
			"apiVersion":   "sm.grafana.m.crossplane.io/v1alpha1",
			"kind":         "Folder",
			"externalName": "wrong-group-folder",
		},
		map[string]any{
			"apiVersion":   "oss.grafana.m.crossplane.io/v1beta1",
			"kind":         "Folder",
			"externalName": "wrong-version-folder",
		},
	}
	originalOrder := make([]string, len(declaredInput))
	for i, item := range declaredInput {
		m := item.(map[string]any)
		originalOrder[i] = fmt.Sprintf("%s:%s:%v:%v:%v:%v", m["apiVersion"], m["kind"], m["externalName"], m["name"], m["email"], m["login"])
	}

	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": declaredInput,
	})
	observed := map[resource.Name]resource.ObservedComposed{
		"folders": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"FolderSet",
			"status":{"atProvider":{"folders":[
				{"uid":"ext-folder-1","title":"Renamed Folder"},
				{"uid":"ext-folder-2","title":"Shared Folder"},
				{"title":"Shared Folder"},
				{"uid":"wrong-group-folder","title":"Wrong Group"},
				{"uid":"wrong-version-folder","title":"Wrong Version"}
			]}}
		}`),
		"dashboards": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"DashboardSet",
			"status":{"atProvider":{"dashboards":[
				{"uid":"dash-ext-99","title":"Name Matched Dashboard"},
				{"uid":"dash-unmanaged","title":"Other Dashboard"}
			]}}
		}`),
		"probes": inventoryObserved(`{
			"apiVersion":"sm.grafana.o.crossplane.io/v1alpha1",
			"kind":"ProbeSet",
			"status":{"atProvider":{"probes":{"p1":"probe-1","p2":"probe-2"}}}
		}`),
		"organization-user-a": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"OrganizationUser",
			"status":{"atProvider":{"userID":"101","email":"member-a@example.invalid","login":"login-a"}}
		}`),
		"organization-user-b": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"OrganizationUser",
			"status":{"atProvider":{"userID":"102","email":"other@example.invalid","login":"member-b"}}
		}`),
		"organization-user-c": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"OrganizationUser",
			"status":{"atProvider":{"userID":"103","email":"unmanaged@example.invalid","login":"unmanaged-login"}}
		}`),
	}

	status := desiredStackInventoryStatus(xr, observed).Resource.UnstructuredContent()["status"].(map[string]any)

	// Verify spec.declared slice in xr was not mutated in place.
	for i, item := range declaredInput {
		m := item.(map[string]any)
		got := fmt.Sprintf("%s:%s:%v:%v:%v:%v", m["apiVersion"], m["kind"], m["externalName"], m["name"], m["email"], m["login"])
		if got != originalOrder[i] {
			t.Fatalf("spec.declared[%d] mutated: got %q, want %q", i, got, originalOrder[i])
		}
	}

	managed := inventoryStatusRecords(status["observedAndManaged"])
	wantManaged := []string{
		"Dashboard|dash-ext-99|Name Matched Dashboard",
		"Folder|ext-folder-1|Renamed Folder",
		"OrganizationUser|101|login-a",
		"OrganizationUser|102|member-b",
		"Probe|probe-1|p1",
	}
	if !reflect.DeepEqual(managed, wantManaged) {
		t.Fatalf("observedAndManaged = %#v, want %#v", managed, wantManaged)
	}

	unmanaged := inventoryStatusRecords(status["observedButUnmanaged"])
	wantUnmanaged := []string{
		"Dashboard|dash-unmanaged|Other Dashboard",
		"Folder|ext-folder-2|Shared Folder",
		"Folder|wrong-group-folder|Wrong Group",
		"Folder|wrong-version-folder|Wrong Version",
		"Folder||Shared Folder",
		"OrganizationUser|103|unmanaged-login",
		"Probe|probe-2|p2",
	}
	if !reflect.DeepEqual(unmanaged, wantUnmanaged) {
		t.Fatalf("observedButUnmanaged = %#v, want %#v", unmanaged, wantUnmanaged)
	}

	// Empty spec.declared produces empty non-nil slices and leaves all observed objects unmanaged.
	emptyXR := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
	})
	emptyStatus := desiredStackInventoryStatus(emptyXR, observed).Resource.UnstructuredContent()["status"].(map[string]any)
	if got := emptyStatus["declared"].([]any); got == nil || len(got) != 0 {
		t.Fatalf("empty declared = %#v, want non-nil empty slice", got)
	}
	if got := emptyStatus["observedAndManaged"].([]any); got == nil || len(got) != 0 {
		t.Fatalf("empty observedAndManaged = %#v, want non-nil empty slice", got)
	}
	if got, want := len(emptyStatus["observedButUnmanaged"].([]any)), len(managed)+len(unmanaged); got != want {
		t.Fatalf("empty observedButUnmanaged count = %d, want %d", got, want)
	}
}

func TestStackInventoryStatusPreservesExactSortOrdering(t *testing.T) {
	// Include delimiter-sensitive values ('-', '.', ' ', '/') and equal sort keys
	// so any comparator change that drifts from "%s/%s/%s/%s" order or stability fails.
	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": []any{
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "externalName": "dash", "name": "z"},
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "externalName": "dash-1", "name": "a"},
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "externalName": "dash.1", "name": "a"},
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "externalName": "dash 1", "name": "a"},
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "externalName": "a", "name": "c"},
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "externalName": "a/b", "name": "0"},
			map[string]any{"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1", "kind": "Dashboard", "name": "only-name"},
			map[string]any{"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1", "kind": "OrganizationUser", "email": "second@example.invalid"},
			map[string]any{"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1", "kind": "OrganizationUser", "email": "first@example.invalid"},
		},
	})
	observed := map[resource.Name]resource.ObservedComposed{
		"dashboards": inventoryObserved(`{
			"apiVersion":"oss.grafana.o.crossplane.io/v1alpha1",
			"kind":"DashboardSet",
			"status":{"atProvider":{"dashboards":[
				{"uid":"dash","title":"z"},
				{"uid":"dash-1","title":"a"},
				{"uid":"dash.1","title":"a"},
				{"uid":"dash 1","title":"a"},
				{"uid":"a","title":"c"},
				{"uid":"a/b","title":"0"},
				{"title":"only-name"},
				{"uid":"unmanaged","title":"z"},
				{"uid":"unmanaged-1","title":"a"},
				{"uid":"unmanaged.1","title":"a"}
			]}}
		}`),
	}

	status := desiredStackInventoryStatus(xr, observed).Resource.UnstructuredContent()["status"].(map[string]any)

	// In ASCII, ' ' (32) < '-' (45) < '.' (46) < '/' (47) < 'a' (97), so under
	// "%s/%s/%s/%s": "" < "a/b" < "a" < "dash 1" < "dash-1" < "dash.1" < "dash".
	declared := status["declared"].([]any)
	wantDeclaredOrder := []string{
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard//only-name",
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard/a/b/0",
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard/a/c",
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard/dash 1/a",
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard/dash-1/a",
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard/dash.1/a",
		"oss.grafana.m.crossplane.io/v1alpha1/Dashboard/dash/z",
		"oss.grafana.o.crossplane.io/v1alpha1/OrganizationUser//",
		"oss.grafana.o.crossplane.io/v1alpha1/OrganizationUser//",
	}
	gotDeclaredOrder := make([]string, len(declared))
	for i, item := range declared {
		m := item.(map[string]any)
		gotDeclaredOrder[i] = fmt.Sprintf("%s/%s/%s/%s", inventoryString(m["apiVersion"]), inventoryString(m["kind"]), inventoryString(m["externalName"]), inventoryString(m["name"]))
	}
	if !reflect.DeepEqual(gotDeclaredOrder, wantDeclaredOrder) {
		t.Fatalf("declared order = %#v, want %#v", gotDeclaredOrder, wantDeclaredOrder)
	}
	// Stability: equal sort keys preserve input order (second@ before first@).
	if got := declared[7].(map[string]any)["email"]; got != "second@example.invalid" {
		t.Fatalf("declared[7].email = %v, want second@example.invalid (stable sort)", got)
	}
	if got := declared[8].(map[string]any)["email"]; got != "first@example.invalid" {
		t.Fatalf("declared[8].email = %v, want first@example.invalid (stable sort)", got)
	}

	managed := status["observedAndManaged"].([]any)
	wantManagedOrder := []string{
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard//only-name",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/a/b/0",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/a/c",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/dash 1/a",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/dash-1/a",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/dash.1/a",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/dash/z",
	}
	gotManagedOrder := make([]string, len(managed))
	for i, item := range managed {
		m := item.(map[string]any)
		gotManagedOrder[i] = fmt.Sprintf("%s/%s/%s/%s", inventoryString(m["apiVersion"]), inventoryString(m["kind"]), inventoryString(m["externalName"]), inventoryString(m["name"]))
	}
	if !reflect.DeepEqual(gotManagedOrder, wantManagedOrder) {
		t.Fatalf("observedAndManaged order = %#v, want %#v", gotManagedOrder, wantManagedOrder)
	}

	unmanaged := status["observedButUnmanaged"].([]any)
	wantUnmanagedOrder := []string{
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/unmanaged-1/a",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/unmanaged.1/a",
		"oss.grafana.o.crossplane.io/v1alpha1/Dashboard/unmanaged/z",
	}
	gotUnmanagedOrder := make([]string, len(unmanaged))
	for i, item := range unmanaged {
		m := item.(map[string]any)
		gotUnmanagedOrder[i] = fmt.Sprintf("%s/%s/%s/%s", inventoryString(m["apiVersion"]), inventoryString(m["kind"]), inventoryString(m["externalName"]), inventoryString(m["name"]))
	}
	if !reflect.DeepEqual(gotUnmanagedOrder, wantUnmanagedOrder) {
		t.Fatalf("observedButUnmanaged order = %#v, want %#v", gotUnmanagedOrder, wantUnmanagedOrder)
	}
}

func TestRunFunctionInventoryIgnoresForgedInputAndMatchesDirectStatus(t *testing.T) {
	xr, observed := inventoryScaleFixture(20)
	xr["spec"].(map[string]any)["stackRef"] = map[string]any{"name": "teamdemo01"}
	observedProto := inventoryObservedProto(observed)
	forgedInput := `{"_inventoryDeclarations":[{"apiVersion":"oss.grafana.m.crossplane.io/v1alpha1","kind":"Folder","externalName":"forged"}]}`

	rsp := callFunctionWithRequiredResourcesAndInput(
		t,
		mustInventoryJSON(xr),
		observedProto,
		requiredStackResource("teamdemo01", "example-namespace", "True"),
		requiredResourceCapabilities(),
		forgedInput,
	)
	if fatal := fatalResult(rsp); fatal != "" {
		t.Fatalf("RunFunction returned fatal result: %s", fatal)
	}

	gotStatus := nestedMap(t, rsp.GetDesired().GetComposite().GetResource().AsMap(), "status")
	wantStatus := desiredStackInventoryStatus(xr, observed).Resource.UnstructuredContent()["status"].(map[string]any)
	if !reflect.DeepEqual(gotStatus, wantStatus) {
		t.Fatalf("RunFunction inventory status differs from desiredStackInventoryStatus")
	}
}

func TestStackInventoryStatusScalesLinearly(t *testing.T) {
	xr50, obs50 := inventoryScaleFixture(50)
	xr500, obs500 := inventoryScaleFixture(500)

	status50 := desiredStackInventoryStatus(xr50, obs50).Resource.UnstructuredContent()["status"].(map[string]any)
	if len(status50["declared"].([]any)) != 50 || len(status50["observedAndManaged"].([]any)) != 25 || len(status50["observedButUnmanaged"].([]any)) != 25 {
		t.Fatalf("unexpected 50-entry classification counts: declared=%d managed=%d unmanaged=%d",
			len(status50["declared"].([]any)), len(status50["observedAndManaged"].([]any)), len(status50["observedButUnmanaged"].([]any)))
	}
	status500 := desiredStackInventoryStatus(xr500, obs500).Resource.UnstructuredContent()["status"].(map[string]any)
	if len(status500["declared"].([]any)) != 500 || len(status500["observedAndManaged"].([]any)) != 250 || len(status500["observedButUnmanaged"].([]any)) != 250 {
		t.Fatalf("unexpected 500-entry classification counts: declared=%d managed=%d unmanaged=%d",
			len(status500["declared"].([]any)), len(status500["observedAndManaged"].([]any)), len(status500["observedButUnmanaged"].([]any)))
	}

	var sink *resource.Composite
	allocs50 := testing.AllocsPerRun(5, func() {
		sink = desiredStackInventoryStatus(xr50, obs50)
	})
	allocs500 := testing.AllocsPerRun(5, func() {
		sink = desiredStackInventoryStatus(xr500, obs500)
	})
	if sink == nil {
		t.Fatal("desiredStackInventoryStatus returned nil")
	}

	ratio := allocs500 / allocs50
	const maxLinearRatio = 15.0
	if ratio > maxLinearRatio {
		t.Fatalf("inventory status allocations grew %.1fx from 50 to 500 entries (%.0f -> %.0f allocs/run); expected roughly linear growth (<= %.1fx)",
			ratio, allocs50, allocs500, maxLinearRatio)
	}
}

func BenchmarkDesiredStackInventoryStatus(b *testing.B) {
	for _, size := range []int{50, 250, 500} {
		b.Run(fmt.Sprintf("n=%d", size), func(b *testing.B) {
			xr, observed := inventoryScaleFixture(size)
			b.ReportAllocs()
			b.ResetTimer()
			var sink *resource.Composite
			for b.Loop() {
				sink = desiredStackInventoryStatus(xr, observed)
			}
			if sink == nil {
				b.Fatal("desiredStackInventoryStatus returned nil")
			}
		})
	}
}

func BenchmarkRunFunctionStackInventory(b *testing.B) {
	for _, size := range []int{50, 500} {
		b.Run(fmt.Sprintf("n=%d", size), func(b *testing.B) {
			xr, observed := inventoryScaleFixture(size)
			xr["spec"].(map[string]any)["stackRef"] = map[string]any{"name": "teamdemo01"}
			req := &fnv1.RunFunctionRequest{
				Meta: &fnv1.RequestMeta{Capabilities: requiredResourceCapabilities()},
				Observed: &fnv1.State{
					Composite: &fnv1.Resource{Resource: resource.MustStructJSON(mustInventoryJSON(xr))},
					Resources: inventoryObservedProto(observed),
				},
				RequiredResources: map[string]*fnv1.Resources{
					"referenced-stack": requiredStackResource("teamdemo01", "example-namespace", "True"),
				},
			}
			fn := &Function{log: logging.NewNopLogger()}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				rsp, err := fn.RunFunction(context.Background(), req)
				if err != nil {
					b.Fatalf("RunFunction error: %v", err)
				}
				if fatal := fatalResult(rsp); fatal != "" {
					b.Fatalf("RunFunction fatal: %s", fatal)
				}
			}
		})
	}
}

func inventoryStatusRecords(value any) []string {
	items, _ := value.([]any)
	records := make([]string, 0, len(items))
	for _, item := range items {
		object := item.(map[string]any)
		records = append(records, fmt.Sprintf("%s|%s|%s",
			inventoryString(object["kind"]),
			inventoryString(object["externalName"]),
			inventoryString(object["name"]),
		))
	}
	sort.Strings(records)
	return records
}

// inventoryScaleFixture builds n declared entries and n observed objects (half
// matching declarations via .m.->.o. normalization, half unmanaged) spread across
// provider sets and OrganizationUser queries.
func inventoryScaleFixture(n int) (map[string]any, map[resource.Name]resource.ObservedComposed) {
	declared := make([]any, 0, n)
	dashboards := make([]any, 0, n/2)
	folders := make([]any, 0, n/4)
	teams := make([]any, 0, n/8)
	probes := make(map[string]any, n/8)
	collectors := make([]any, 0, n/10)
	observed := make(map[resource.Name]resource.ObservedComposed, len(stackInventoryProviderSets)+n/10)

	for i := range n {
		managed := i < n/2
		switch i % 10 {
		case 0, 1, 2, 3, 4: // 50% Dashboards (with some name-only declarations)
			uid := fmt.Sprintf("dash-%04d", i)
			if i%20 == 0 {
				declared = append(declared, map[string]any{
					"apiVersion": "oss.grafana.m.crossplane.io/v1alpha1",
					"kind":       "Dashboard",
					"name":       fmt.Sprintf("Dashboard %04d", i),
				})
			} else {
				declared = append(declared, map[string]any{
					"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
					"kind":         "Dashboard",
					"externalName": uid,
					"name":         fmt.Sprintf("Dashboard %04d", i),
				})
			}
			obsUID := uid
			obsTitle := fmt.Sprintf("Dashboard %04d", i)
			if !managed {
				obsUID = fmt.Sprintf("unmanaged-dash-%04d", i)
				obsTitle = fmt.Sprintf("Unmanaged Dashboard %04d", i)
			}
			dashboards = append(dashboards, map[string]any{"uid": obsUID, "title": obsTitle})
		case 5, 6: // 20% Folders
			uid := fmt.Sprintf("folder-%04d", i)
			declared = append(declared, map[string]any{
				"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
				"kind":         "Folder",
				"externalName": uid,
				"name":         fmt.Sprintf("Folder %04d", i),
			})
			obsUID := uid
			obsTitle := fmt.Sprintf("Folder %04d", i)
			if !managed {
				obsUID = fmt.Sprintf("unmanaged-folder-%04d", i)
				obsTitle = fmt.Sprintf("Unmanaged Folder %04d", i)
			}
			folders = append(folders, map[string]any{"uid": obsUID, "title": obsTitle})
		case 7: // 10% Teams
			uid := fmt.Sprintf("team-%04d", i)
			declared = append(declared, map[string]any{
				"apiVersion":   "oss.grafana.m.crossplane.io/v1alpha1",
				"kind":         "Team",
				"externalName": uid,
				"name":         fmt.Sprintf("Team %04d", i),
			})
			obsUID := uid
			obsName := fmt.Sprintf("Team %04d", i)
			if !managed {
				obsUID = fmt.Sprintf("unmanaged-team-%04d", i)
				obsName = fmt.Sprintf("Unmanaged Team %04d", i)
			}
			teams = append(teams, map[string]any{"teamId": obsUID, "name": obsName})
		case 8: // 10% Probes
			id := fmt.Sprintf("probe-%04d", i)
			declared = append(declared, map[string]any{
				"apiVersion":   "sm.grafana.m.crossplane.io/v1alpha1",
				"kind":         "Probe",
				"externalName": id,
			})
			obsID := id
			obsKey := fmt.Sprintf("probe-key-%04d", i)
			if !managed {
				obsID = fmt.Sprintf("unmanaged-probe-%04d", i)
			}
			probes[obsKey] = obsID
		case 9: // 10% split between Collectors and OrganizationUsers (email/login)
			if i%20 == 9 {
				email := fmt.Sprintf("user-%04d@example.invalid", i)
				declared = append(declared, map[string]any{
					"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
					"kind":       "OrganizationUser",
					"email":      email,
				})
				obsEmail := email
				if !managed {
					obsEmail = fmt.Sprintf("unmanaged-user-%04d@example.invalid", i)
				}
				observed[resource.Name(fmt.Sprintf("organization-user-%04d", i))] = inventoryObserved(mustInventoryJSON(map[string]any{
					"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
					"kind":       "OrganizationUser",
					"status": map[string]any{
						"atProvider": map[string]any{
							"userID": fmt.Sprintf("%d", 1000+i),
							"email":  obsEmail,
							"login":  fmt.Sprintf("login-%04d", i),
						},
					},
				}))
			} else {
				id := fmt.Sprintf("collector-%04d", i)
				declared = append(declared, map[string]any{
					"apiVersion":   "fleetmanagement.grafana.m.crossplane.io/v1alpha1",
					"kind":         "Collector",
					"externalName": id,
				})
				obsID := id
				if !managed {
					obsID = fmt.Sprintf("unmanaged-collector-%04d", i)
				}
				collectors = append(collectors, obsID)
			}
		}
	}

	observed["dashboards"] = inventoryObserved(mustInventoryJSON(map[string]any{
		"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
		"kind":       "DashboardSet",
		"status":     map[string]any{"atProvider": map[string]any{"dashboards": dashboards}},
	}))
	observed["folders"] = inventoryObserved(mustInventoryJSON(map[string]any{
		"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
		"kind":       "FolderSet",
		"status":     map[string]any{"atProvider": map[string]any{"folders": folders}},
	}))
	observed["teams"] = inventoryObserved(mustInventoryJSON(map[string]any{
		"apiVersion": "oss.grafana.o.crossplane.io/v1alpha1",
		"kind":       "TeamSet",
		"status":     map[string]any{"atProvider": map[string]any{"teams": teams}},
	}))
	observed["probes"] = inventoryObserved(mustInventoryJSON(map[string]any{
		"apiVersion": "sm.grafana.o.crossplane.io/v1alpha1",
		"kind":       "ProbeSet",
		"status":     map[string]any{"atProvider": map[string]any{"probes": probes}},
	}))
	observed["collectors"] = inventoryObserved(mustInventoryJSON(map[string]any{
		"apiVersion": "fleetmanagement.grafana.o.crossplane.io/v1alpha1",
		"kind":       "CollectorSet",
		"status":     map[string]any{"atProvider": map[string]any{"collectors": collectors}},
	}))

	xr := inventoryTestXR(map[string]any{
		"stackRef": map[string]any{"name": "example-stack"},
		"declared": declared,
	})
	return xr, observed
}

func inventoryObservedProto(observed map[resource.Name]resource.ObservedComposed) map[string]*fnv1.Resource {
	result := make(map[string]*fnv1.Resource, len(observed))
	for name, item := range observed {
		result[string(name)] = &fnv1.Resource{
			Resource: resource.MustStructJSON(mustInventoryJSON(item.Resource.UnstructuredContent())),
		}
	}
	return result
}
