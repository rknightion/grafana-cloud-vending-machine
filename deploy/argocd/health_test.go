package argocd

import (
	"context"
	"os"
	"testing"
	"time"

	lua "github.com/yuin/gopher-lua"
	"go.yaml.in/yaml/v3"
)

func TestCrossplaneHealth(t *testing.T) {
	script := crossplaneHealthScript(t)
	type condition struct{ kind, status, detailKey, detail string }
	installed := condition{kind: "Installed", status: "True"}
	unhealthy := condition{"Healthy", "False", "message", "Active revision is unhealthy"}
	for _, tc := range []struct {
		name, apiVersion, kind string
		conditions             [2]condition
		want, wantDetail       string
	}{
		{"UnhealthyProvider", "pkg.crossplane.io/v1", "Provider", [2]condition{installed, unhealthy}, "Degraded", unhealthy.detail},
		{"UnhealthyRevision", "pkg.crossplane.io/v1beta1", "FunctionRevision", [2]condition{installed, {"RevisionHealthy", "False", "reason", "UnhealthyPackageRevision"}}, "Degraded", "UnhealthyPackageRevision"},
		{"HealthyFunction", "pkg.crossplane.io/v1", "Function", [2]condition{installed, {kind: "Healthy", status: "True"}}, "Healthy", ""},
		{"NonPackageReady", "oss.grafana.m.crossplane.io/v1alpha1", "Folder", [2]condition{{kind: "Ready", status: "True"}, unhealthy}, "Healthy", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, order := range []struct {
				name    string
				indices [2]int
			}{
				{"PositiveFirst", [2]int{0, 1}},
				{"PositiveLast", [2]int{1, 0}},
			} {
				t.Run(order.name, func(t *testing.T) {
					ctx, cancel := context.WithTimeout(t.Context(), time.Second)
					defer cancel()
					state := lua.NewState(lua.Options{SkipOpenLibs: true})
					defer state.Close()
					state.SetContext(ctx)
					if err := state.CallByParam(lua.P{Fn: state.NewFunction(lua.OpenBase), Protect: true}, lua.LString(lua.BaseLibName)); err != nil {
						t.Fatalf("open Lua base library: %v", err)
					}

					conditions := state.NewTable()
					for _, i := range order.indices {
						c := tc.conditions[i]
						entry := state.NewTable()
						entry.RawSetString("type", lua.LString(c.kind))
						entry.RawSetString("status", lua.LString(c.status))
						if c.detailKey != "" {
							entry.RawSetString(c.detailKey, lua.LString(c.detail))
						}
						conditions.Append(entry)
					}
					status := state.NewTable()
					status.RawSetString("conditions", conditions)
					object := state.NewTable()
					object.RawSetString("apiVersion", lua.LString(tc.apiVersion))
					object.RawSetString("kind", lua.LString(tc.kind))
					object.RawSetString("status", status)
					state.SetGlobal("obj", object)

					if err := state.DoString(script); err != nil {
						t.Fatalf("run health.lua: %v", err)
					}
					result, ok := state.Get(-1).(*lua.LTable)
					if !ok {
						t.Fatalf("health.lua did not return a table: %v", state.Get(-1))
					}
					if got := result.RawGetString("status"); got != lua.LString(tc.want) {
						t.Fatalf("got health status %q, want %q", got, tc.want)
					}
					if got := result.RawGetString("message"); tc.wantDetail != "" && got != lua.LString(tc.wantDetail) {
						t.Errorf("got health message %q, want %q", got, tc.wantDetail)
					}
				})
			}
		})
	}
}

func crossplaneHealthScript(t *testing.T) string {
	t.Helper()
	document, err := os.ReadFile("argocd-values.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var values struct {
		Configs struct {
			CM struct {
				Customizations string `yaml:"resource.customizations"`
			} `yaml:"cm"`
		} `yaml:"configs"`
	}
	if err := yaml.Unmarshal(document, &values); err != nil {
		t.Fatalf("read Argo CD values: %v", err)
	}
	var customizations map[string]struct {
		Health string `yaml:"health.lua"`
	}
	if err := yaml.Unmarshal([]byte(values.Configs.CM.Customizations), &customizations); err != nil {
		t.Fatalf("read resource.customizations: %v", err)
	}
	script := customizations["*.crossplane.io/*"].Health
	if script == "" {
		t.Fatal("missing Crossplane health.lua in resource.customizations")
	}
	return script
}
