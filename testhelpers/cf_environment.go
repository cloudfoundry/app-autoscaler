package testhelpers

import (
	"encoding/json"
	"strconv"

	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/models"
	"go.yaml.in/yaml/v4"
)

// CFEnvironment explicitly selects CF mode for a local command test, using its
// existing configuration, database connections and client identity.
func CFEnvironment(serviceName string, config any, port int, identity models.TLSCerts, org, space string) (map[string]string, error) {
	data, err := yaml.Marshal(config)
	if err != nil {
		return nil, err
	}
	var credentials map[string]any
	if err := yaml.Unmarshal(data, &credentials); err != nil {
		return nil, err
	}
	services := []map[string]any{{
		"name": serviceName, "tags": []string{serviceName},
		"credentials": map[string]any{serviceName: credentials},
	}}
	if databases, ok := credentials["db"].(map[string]any); ok {
		for name, value := range databases {
			database := value.(map[string]any)
			services = append(services, map[string]any{
				"name": name, "tags": []string{name},
				"credentials": map[string]any{"uri": database["url"]},
			})
		}
	}
	vcapServices, err := json.Marshal(map[string]any{"user-provided": services})
	if err != nil {
		return nil, err
	}
	vcapApplication, err := json.Marshal(map[string]string{"organization_id": org, "space_id": space})
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"VCAP_APPLICATION": string(vcapApplication), "VCAP_SERVICES": string(vcapServices),
		"PORT": strconv.Itoa(port), "CF_INSTANCE_CERT": identity.CertFile,
		"CF_INSTANCE_KEY": identity.KeyFile, "CF_INSTANCE_CA_CERT": identity.CACertFile,
	}, nil
}
