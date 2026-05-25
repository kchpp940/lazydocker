package config

import "github.com/jesseduffield/yaml"

type configKeyAlias struct {
	LegacyKey string
	NewKey    string
	ParentKey string
}

var configKeyAliases = []configKeyAlias{
	{LegacyKey: "oS", NewKey: "os", ParentKey: ""},
	{LegacyKey: "viewAlLogs", NewKey: "viewAllLogs", ParentKey: "commandTemplates"},
	{LegacyKey: "mouseEvents", NewKey: "ignoreMouseEvents", ParentKey: "gui"},
}

// NormalizeYAMLContent takes raw YAML bytes and normalizes any legacy key names
// to their canonical equivalents. This is the only place where legacy key names
// (oS, viewAlLogs, mouseEvents) are handled. All other code paths only ever
// see the canonical key names (os, viewAllLogs, ignoreMouseEvents).
func NormalizeYAMLContent(content []byte) ([]byte, error) {
	if len(content) == 0 {
		return content, nil
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return nil, err
	}

	applyConfigKeyAliases(raw)

	return yaml.Marshal(raw)
}

func applyConfigKeyAliases(raw map[string]interface{}) {
	for _, alias := range configKeyAliases {
		if alias.ParentKey == "" {
			applyTopLevelAlias(raw, alias)
		} else {
			applyNestedAlias(raw, alias)
		}
	}
}

func applyTopLevelAlias(raw map[string]interface{}, alias configKeyAlias) {
	legacyVal, legacyOk := raw[alias.LegacyKey]
	newVal, newOk := raw[alias.NewKey]

	if !legacyOk {
		return
	}

	if !newOk {
		raw[alias.NewKey] = legacyVal
	} else {
		legacyMap, legacyMapOk := toStringMap(legacyVal)
		newMap, newMapOk := toStringMap(newVal)

		if legacyMapOk && newMapOk {
			for k, v := range legacyMap {
				if _, exists := newMap[k]; !exists {
					newMap[k] = v
				}
			}
			raw[alias.NewKey] = newMap
		}
	}
	delete(raw, alias.LegacyKey)
}

func applyNestedAlias(raw map[string]interface{}, alias configKeyAlias) {
	parentVal, parentOk := raw[alias.ParentKey]
	if !parentOk {
		return
	}

	parentMap, mapOk := toStringMap(parentVal)
	if !mapOk {
		return
	}

	legacyVal, legacyOk := parentMap[alias.LegacyKey]
	_, newOk := parentMap[alias.NewKey]

	if !legacyOk {
		return
	}

	if !newOk {
		parentMap[alias.NewKey] = legacyVal
	}

	delete(parentMap, alias.LegacyKey)
	raw[alias.ParentKey] = parentMap
}

func toStringMap(v interface{}) (map[string]interface{}, bool) {
	switch m := v.(type) {
	case map[string]interface{}:
		return m, true
	case map[interface{}]interface{}:
		result := make(map[string]interface{}, len(m))
		for k, val := range m {
			if strKey, ok := k.(string); ok {
				result[strKey] = val
			}
		}
		return result, true
	default:
		return nil, false
	}
}
