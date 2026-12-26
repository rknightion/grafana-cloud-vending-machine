package main

import (
	"fmt"
	hashfnv "hash/fnv"
	"strings"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"
)

const (
	defaultStackProfile        = "standard"
	publicDashboardWriteAction = "dashboards.public:write"
)

// publicDashboardFixedRoles identifies the one Grafana fixed role that includes
// publicDashboardWriteAction, by UID and by name. Recheck it against
// https://grafana.com/docs/grafana/latest/administration/roles-and-permissions/access-control/rbac-fixed-basic-role-definitions/
var publicDashboardFixedRoles = []string{"fixed_f_GHHRBciaqESXfGz2oCcooqHxs", "fixed:dashboards.public:writer"}

func renderRoleBinding(xr map[string]any) (map[resource.Name]*resource.DesiredComposed, error) {
	return renderRoleBindingWithPlatformProfile(xr, defaultStackProfile, nil)
}

func renderRoleBindingWithPlatformProfile(xr map[string]any, stackProfile string, publicDashboardProfiles []string) (map[resource.Name]*resource.DesiredComposed, error) {
	metadata, _ := xr["metadata"].(map[string]any)
	spec, _ := xr["spec"].(map[string]any)
	name, _ := metadata["name"].(string)
	namespace, _ := metadata["namespace"].(string)
	stackRef, _ := spec["stackRef"].(map[string]any)
	stackName, _ := stackRef["name"].(string)
	team, _ := spec["team"].(map[string]any)
	teamName, _ := team["name"].(string)
	groups, _ := team["groups"].([]any)
	role, _ := spec["role"].(map[string]any)
	roleName, _ := role["name"].(string)
	roleUID, _ := role["uid"].(string)
	permissions, _ := role["permissions"].([]any)
	if name == "" || namespace == "" || stackName == "" || teamName == "" || len(groups) == 0 || roleName == "" || roleUID == "" || len(permissions) == 0 {
		return nil, errors.New("role binding must set metadata name and namespace, stackRef.name, team name/groups, and role name/uid/permissions")
	}
	teamResourceName := name + "-team"

	desired := map[resource.Name]*resource.DesiredComposed{}
	desired["team"] = newDesired("oss.grafana.m.crossplane.io/v1alpha1", "Team", namespace, teamResourceName, nil,
		map[string]any{
			"managementPolicies": managementPolicies,
			"forProvider":        map[string]any{"name": teamName, "teamSync": []any{map[string]any{"groups": groups}}},
			"providerConfigRef":  map[string]any{"kind": "ProviderConfig", "name": stackName},
		})
	if stackProfile == "" {
		return desired, nil
	}
	permissions = filterPublicDashboardPermissions(permissions, stackProfile, publicDashboardProfiles)
	if len(permissions) == 0 || publicDashboardFixedRoleRefused(roleUID, stackProfile, publicDashboardProfiles) {
		return nil, errors.Errorf("role %q has no permitted permissions", roleName)
	}

	roleResourceName := name + "-role"
	roleParams := map[string]any{
		"name": roleName, "uid": roleUID, "global": false, "autoIncrementVersion": false, "permissions": permissions,
	}
	if description, ok := role["description"].(string); ok && description != "" {
		roleParams["description"] = description
	}
	if displayName, ok := role["displayName"].(string); ok && displayName != "" {
		roleParams["displayName"] = displayName
	}
	desired["role"] = newDesired("enterprise.grafana.m.crossplane.io/v1alpha1", "Role", namespace, roleResourceName,
		map[string]any{"crossplane.io/external-name": roleUID},
		map[string]any{
			"managementPolicies": managementPolicies,
			"forProvider":        roleParams,
			"providerConfigRef":  map[string]any{"kind": "ProviderConfig", "name": stackName},
		})
	desired["role-assignment"] = newDesired("enterprise.grafana.m.crossplane.io/v1alpha1", "RoleAssignment", namespace, name+"-assignment",
		map[string]any{"crossplane.io/external-name": roleUID},
		map[string]any{
			"managementPolicies": managementPolicies,
			"forProvider": map[string]any{
				"roleRef":  map[string]any{"name": roleResourceName},
				"teamRefs": []any{map[string]any{"name": teamResourceName}},
			},
			"providerConfigRef": map[string]any{"kind": "ProviderConfig", "name": stackName},
		})
	return desired, nil
}

func renderTeamAccess(xr map[string]any, observed map[resource.Name]resource.ObservedComposed) (map[resource.Name]*resource.DesiredComposed, error) {
	return renderTeamAccessWithPlatformProfile(xr, observed, defaultStackProfile, nil)
}

func renderTeamAccessWithPlatformProfile(xr map[string]any, observed map[resource.Name]resource.ObservedComposed, stackProfile string, publicDashboardProfiles []string) (map[resource.Name]*resource.DesiredComposed, error) {
	metadata, _ := xr["metadata"].(map[string]any)
	spec, _ := xr["spec"].(map[string]any)
	name, _ := metadata["name"].(string)
	namespace, _ := metadata["namespace"].(string)
	stackRef, _ := spec["stackRef"].(map[string]any)
	stackName, _ := stackRef["name"].(string)
	team, _ := spec["team"].(map[string]any)
	teamName, _ := team["name"].(string)
	if name == "" || namespace == "" || stackName == "" || teamName == "" {
		return nil, errors.New("team access must set metadata name and namespace, stackRef.name, and team.name")
	}

	teamResourceName := name + "-team"
	teamParams := map[string]any{"name": teamName}
	copyOptionalFields(teamParams, team, "email", "members", "ignoreExternallySyncedMembers")
	// The provider models team administrators as a set separate from members, and
	// members carries ordinary membership only. Rendering admins claims ownership of
	// it: an empty set demotes every administrator the team has, including ones added
	// in the Grafana UI, while an absent one leaves them alone. So the key is emitted
	// only when the request declares the field, and an explicitly empty list is a
	// deliberate "this team has no administrators".
	if administrators, ok := team["administrators"]; ok {
		teamParams["admins"] = administrators
	}
	if preferences, ok := team["preferences"].(map[string]any); ok && len(preferences) > 0 {
		teamParams["preferences"] = []any{preferences}
	}
	if groups, ok := team["externalGroups"].([]any); ok && len(groups) > 0 {
		teamParams["teamSync"] = []any{map[string]any{"groups": groups}}
	}

	desired := map[resource.Name]*resource.DesiredComposed{
		"team": newDesired("oss.grafana.m.crossplane.io/v1alpha1", "Team", namespace, teamResourceName, nil,
			map[string]any{
				"managementPolicies": managementPolicies,
				"forProvider":        teamParams,
				"providerConfigRef":  map[string]any{"kind": "ProviderConfig", "name": stackName},
			}),
	}
	teamID := observedIntegerString(observed, "team", "status.atProvider.teamId")

	customRoles, _ := spec["customRoles"].([]any)
	for index, item := range customRoles {
		role, _ := item.(map[string]any)
		roleName, _ := role["name"].(string)
		roleUID, _ := role["uid"].(string)
		permissions, _ := role["permissions"].([]any)
		if roleName == "" || roleUID == "" || len(permissions) == 0 {
			return nil, errors.Errorf("customRoles[%d] must set name, uid, and permissions", index)
		}
		if stackProfile == "" {
			continue
		}
		permissions = filterPublicDashboardPermissions(permissions, stackProfile, publicDashboardProfiles)
		if len(permissions) == 0 || publicDashboardFixedRoleRefused(roleUID, stackProfile, publicDashboardProfiles) {
			return nil, errors.Errorf("customRoles[%d] %q has no permitted permissions", index, roleName)
		}

		suffix := stableResourceSuffix(roleUID)
		logicalName := "custom-role-" + suffix
		roleResourceName := name + "-role-" + suffix
		roleParams := map[string]any{
			"name": roleName, "uid": roleUID, "global": false, "autoIncrementVersion": false, "permissions": permissions,
		}
		copyOptionalFields(roleParams, role, "description", "displayName", "group", "hidden")
		desired[resource.Name(logicalName)] = newDesired("enterprise.grafana.m.crossplane.io/v1alpha1", "Role", namespace, roleResourceName,
			map[string]any{"crossplane.io/external-name": roleUID},
			map[string]any{
				"managementPolicies": managementPolicies,
				"forProvider":        roleParams,
				"providerConfigRef":  map[string]any{"kind": "ProviderConfig", "name": stackName},
			})
		if teamID == "" {
			continue
		}
		desired[resource.Name("custom-role-assignment-"+suffix)] = newDesired("enterprise.grafana.m.crossplane.io/v1alpha1", "RoleAssignmentItem", namespace, name+"-custom-"+suffix,
			map[string]any{"crossplane.io/external-name": roleUID + ":team:" + teamID},
			map[string]any{
				"managementPolicies": managementPolicies,
				"forProvider": map[string]any{
					"roleRef": map[string]any{"name": roleResourceName},
					"teamId":  teamID,
				},
				"providerConfigRef": map[string]any{"kind": "ProviderConfig", "name": stackName},
			})
	}

	fixedRoleUIDs, _ := spec["fixedRoleUids"].([]any)
	for index, item := range fixedRoleUIDs {
		roleUID, _ := item.(string)
		if roleUID == "" {
			return nil, errors.Errorf("fixedRoleUids[%d] must not be empty", index)
		}
		if publicDashboardFixedRoleRefused(roleUID, stackProfile, publicDashboardProfiles) {
			return nil, errors.Errorf("fixedRoleUids[%d] %q has no permitted permissions", index, roleUID)
		}
		if teamID == "" {
			continue
		}
		suffix := stableResourceSuffix(roleUID)
		desired[resource.Name("fixed-role-assignment-"+suffix)] = newDesired("enterprise.grafana.m.crossplane.io/v1alpha1", "RoleAssignmentItem", namespace, name+"-fixed-"+suffix,
			map[string]any{"crossplane.io/external-name": roleUID + ":team:" + teamID},
			map[string]any{
				"managementPolicies": managementPolicies,
				"forProvider": map[string]any{
					"roleUid": roleUID,
					"teamId":  teamID,
				},
				"providerConfigRef": map[string]any{"kind": "ProviderConfig", "name": stackName},
			})
	}
	return desired, nil
}

// filterPublicDashboardPermissions applies the platform-owned public-dashboard
// exception to custom-role permissions. The request only supplies permissions;
// stackProfile and publicDashboardProfiles come from platform-controlled context.
// Built-in Grafana basic roles never pass through this filter.
func filterPublicDashboardPermissions(permissions []any, stackProfile string, publicDashboardProfiles []string) []any {
	if stackProfile != "" && oneOf(stackProfile, publicDashboardProfiles...) {
		return permissions
	}

	filtered := make([]any, 0, len(permissions))
	for _, item := range permissions {
		permission, _ := item.(map[string]any)
		action, _ := permission["action"].(string)
		if action == publicDashboardWriteAction {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

// publicDashboardFixedRoleRefused applies the same exception to fixed roles.
// Grafana owns their permissions, so the whole role is refused, not filtered.
// An empty stackProfile means the referenced stack is not resolved yet. The stack
// gate admits no new child then, and a fatal result would stop Crossplane from
// fetching the stack, so the decision waits for the next pass.
func publicDashboardFixedRoleRefused(roleUID, stackProfile string, publicDashboardProfiles []string) bool {
	if stackProfile == "" || oneOf(stackProfile, publicDashboardProfiles...) {
		return false
	}
	for _, role := range publicDashboardFixedRoles {
		if strings.EqualFold(roleUID, role) {
			return true
		}
	}
	return false
}

func renderContentAccessPolicy(xr map[string]any, observed map[resource.Name]resource.ObservedComposed) (map[resource.Name]*resource.DesiredComposed, error) {
	metadata, _ := xr["metadata"].(map[string]any)
	spec, _ := xr["spec"].(map[string]any)
	name, _ := metadata["name"].(string)
	namespace, _ := metadata["namespace"].(string)
	stackRef, _ := spec["stackRef"].(map[string]any)
	stackName, _ := stackRef["name"].(string)
	target, _ := spec["target"].(map[string]any)
	targetKind, _ := target["kind"].(string)
	ref, _ := target["ref"].(map[string]any)
	refName, _ := ref["name"].(string)
	targetUID, _ := ref["uid"].(string)
	permissions, _ := spec["permissions"].([]any)
	if name == "" || namespace == "" || stackName == "" || !oneOf(targetKind, "Folder", "Dashboard") || (refName == "") == (targetUID == "") || len(permissions) == 0 {
		return nil, errors.New("content access policy must set metadata name and namespace, stackRef.name, a Folder or Dashboard target with exactly one ref name or uid, and permissions")
	}

	resourceKind := targetKind + "Permission"
	observedParameters := observedContentAccessParameters(observed, resourceKind)
	renderedPermissions := make([]any, 0, len(permissions))
	for index, item := range permissions {
		permission, _ := item.(map[string]any)
		level, _ := permission["permission"].(string)
		basicRole, _ := permission["basicRole"].(string)
		teamRef, _ := permission["teamRef"].(map[string]any)
		teamName, _ := teamRef["name"].(string)
		userID, _ := permission["userId"].(string)
		actors := 0
		if basicRole != "" {
			actors++
		}
		if teamName != "" {
			actors++
		}
		if userID != "" {
			actors++
		}
		if !oneOf(level, "View", "Edit", "Admin") || actors != 1 {
			return nil, errors.Errorf("permissions[%d] must set View, Edit, or Admin and exactly one basicRole, teamRef.name, or userId", index)
		}
		entry := map[string]any{"permission": level}
		if basicRole != "" {
			entry["role"] = basicRole
		}
		if teamName != "" {
			entry["teamRef"] = map[string]any{"name": teamName}
			if teamID := observedContentAccessTeamID(observedParameters, teamName, level); teamID != "" {
				entry["teamId"] = teamID
			}
		}
		if userID != "" {
			entry["userId"] = userID
		}
		renderedPermissions = append(renderedPermissions, entry)
	}

	targetKey := "folderRef"
	uidKey := "folderUid"
	if targetKind == "Dashboard" {
		targetKey = "dashboardRef"
		uidKey = "dashboardUid"
	}
	parameters := map[string]any{"permissions": renderedPermissions}
	annotations := map[string]any(nil)
	if refName != "" {
		parameters[targetKey] = map[string]any{"name": refName}
		if observedContentAccessRefName(observedParameters, targetKey) == refName {
			copyObservedContentAccessField(parameters, observedParameters, uidKey)
		}
	} else {
		parameters[uidKey] = targetUID
		annotations = map[string]any{"crossplane.io/external-name": targetUID}
	}
	copyObservedContentAccessField(parameters, observedParameters, "orgId")

	return map[resource.Name]*resource.DesiredComposed{
		"access-policy": newDesired("oss.grafana.m.crossplane.io/v1alpha1", resourceKind, namespace, name, annotations,
			map[string]any{
				"managementPolicies": managementPolicies,
				"forProvider":        parameters,
				"providerConfigRef":  map[string]any{"kind": "ProviderConfig", "name": stackName},
			}),
	}, nil
}

func observedContentAccessParameters(observed map[resource.Name]resource.ObservedComposed, kind string) map[string]any {
	current, ok := observed["access-policy"]
	if !ok || current.Resource == nil {
		return nil
	}
	content := current.Resource.UnstructuredContent()
	if content["apiVersion"] != "oss.grafana.m.crossplane.io/v1alpha1" || content["kind"] != kind {
		return nil
	}
	spec, _ := content["spec"].(map[string]any)
	parameters, _ := spec["forProvider"].(map[string]any)
	return parameters
}

func observedContentAccessRefName(parameters map[string]any, key string) string {
	ref, _ := parameters[key].(map[string]any)
	name, _ := ref["name"].(string)
	return name
}

func observedContentAccessTeamID(parameters map[string]any, teamName, permission string) string {
	permissions, _ := parameters["permissions"].([]any)
	for _, item := range permissions {
		entry, _ := item.(map[string]any)
		if stringValue(entry, "permission", "") != permission || observedContentAccessRefName(entry, "teamRef") != teamName {
			continue
		}
		teamID := stringValue(entry, "teamId", "")
		return teamID
	}
	return ""
}

func copyObservedContentAccessField(destination, source map[string]any, field string) {
	if value, ok := source[field]; ok {
		destination[field] = value
	}
}

func copyOptionalFields(destination, source map[string]any, fields ...string) {
	for _, field := range fields {
		if value, ok := source[field]; ok {
			destination[field] = value
		}
	}
}

func stableResourceSuffix(value string) string {
	h := hashfnv.New32a()
	_, _ = h.Write([]byte(value))
	return fmt.Sprintf("%08x", h.Sum32())
}
