package main

import (
	"net/url"
	"strings"

	"github.com/crossplane/function-sdk-go/errors"
)

// approvedCredentialHosts returns the endpoint hosts that the platform's
// approvedCredentials entries allow for one Secret in the request namespace. A
// request may name a Secret, but only the Composition input can approve its use.
func approvedCredentialHosts(config map[string]any, namespace, secretName string) ([]string, error) {
	spec, _ := config["spec"].(map[string]any)
	entries, _ := spec["approvedCredentials"].([]any)
	hosts, approved := []string{}, false
	for _, entry := range entries {
		value, _ := entry.(map[string]any)
		if secretName == "" || value["namespace"] != namespace || value["secretName"] != secretName {
			continue
		}
		approved = true
		hosts = append(hosts, stringListValue(value, "endpointHosts", nil)...)
	}
	if !approved {
		return nil, errors.Errorf("Secret %q is not in the platform's approvedCredentials for namespace %q", secretName, namespace)
	}
	return hosts, nil
}

// requireApprovedCredential checks that the platform approved sending a Secret
// to this endpoint. The host must match exactly, including any port.
func requireApprovedCredential(config map[string]any, namespace, secretName, endpoint string) error {
	hosts, err := approvedCredentialHosts(config, namespace, secretName)
	if err != nil {
		return err
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
		return errors.Errorf("Secret %q can only be used with an HTTPS URL without userinfo", secretName)
	}
	for _, host := range hosts {
		if strings.EqualFold(parsed.Host, host) {
			return nil
		}
	}
	return errors.Errorf("endpoint host %q is not in the platform's approvedCredentials for Secret %q", parsed.Host, secretName)
}
