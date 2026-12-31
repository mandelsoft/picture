package spec

import "go.yaml.in/yaml/v3"

// MapKeys returns the keys of the mapping key of the mapping n (for tests).
func MapKeys(n *yaml.Node, key string) []string {
	var res []string
	if m := mapGet(n, key); m != nil {
		for i := 0; i+1 < len(m.Content); i += 2 {
			res = append(res, m.Content[i].Value)
		}
	}
	return res
}
