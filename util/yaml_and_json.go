package util

import (
	"encoding/json"
	"fmt"

	yaml "go.yaml.in/yaml/v4"
)

// dumpOptions writes YAML the way gopkg.in/yaml.v2 v2.3.0 did:
// 2-space indentation, "- " counted as indentation, double quotes and no line wrapping.
var dumpOptions = yaml.Options(
	yaml.WithV2Defaults(),
	yaml.WithCompactSeqIndent(true),
	yaml.WithLineWidth(-1),
)

// JSON2YAML converts JSON to YAML, keeping the order of object keys.
func JSON2YAML(d []byte) ([]byte, error) {
	var n yaml.Node
	err := yaml.Unmarshal(d, &n)
	if err != nil {
		return nil, err
	}
	blockStyle(&n)
	return yaml.Dump(&n, dumpOptions)
}

// YAML2JSON converts YAML to JSON.
func YAML2JSON(d []byte) ([]byte, error) {
	var n yaml.Node
	err := yaml.Unmarshal(d, &n)
	if err != nil {
		return nil, err
	}
	timestampsAsStrings(&n)

	var v interface{}
	err = n.Decode(&v)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(yaml2json(v), "", "  ")
}

// blockStyle clears the flow style and quoting of JSON input, so the YAML output uses block style.
func blockStyle(n *yaml.Node) {
	n.Style = 0
	for _, c := range n.Content {
		blockStyle(c)
	}
}

// timestampsAsStrings keeps timestamps as they are written, such as a date in an example,
// instead of decoding them to time.Time.
func timestampsAsStrings(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!timestamp" {
		n.Tag = "!!str"
	}
	for _, c := range n.Content {
		timestampsAsStrings(c)
	}
}

func yaml2json(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		for key, val := range t {
			t[key] = yaml2json(val)
		}
		return t
	case map[interface{}]interface{}:
		m := make(map[string]interface{}, len(t))
		for key, val := range t {
			m[fmt.Sprint(key)] = yaml2json(val)
		}
		return m
	case []interface{}:
		for i, v := range t {
			t[i] = yaml2json(v)
		}
		return t
	default:
		return v
	}
}
