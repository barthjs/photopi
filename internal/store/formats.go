package store

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

// The extensions of the formats of data files.
const (
	extensionYAML     = ".yaml"
	extensionYAMLLong = ".yml"
	extensionJSON     = ".json"
	extensionTOML     = ".toml"
)

// ErrUnsupportedFormat is returned for an extension that names no format the call supports.
var ErrUnsupportedFormat = errors.New("store: unsupported format")

// yamlIndent is the indentation of a nesting level in a written YAML file.
const yamlIndent = 2

// dataExtensions returns the extensions of every format DecodeFile reads, in the order a lookup tries them.
func dataExtensions() []string {
	return []string{
		extensionYAML,
		extensionYAMLLong,
		extensionJSON,
		extensionTOML,
	}
}

// DecodeFile reads data in the format of extension, compared without case, into v.
// Every format uses the field names and the rules of the JSON encoding of v.
func DecodeFile(extension string, data []byte, v any) error {
	switch strings.ToLower(extension) {
	case extensionJSON:
		return json.Unmarshal(data, v)
	case extensionYAML, extensionYAMLLong:
		var raw any
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return err
		}
		return fromRaw(raw, v)
	case extensionTOML:
		var raw map[string]any
		if err := toml.Unmarshal(data, &raw); err != nil {
			return err
		}
		return fromRaw(raw, v)
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedFormat, extension)
	}
}

// encodeFile writes v in the format of extension, which is YAML or JSON, with the field names of its JSON encoding.
// Fields keep the order of the type and map keys are sorted, so a file stays stable between writes.
func encodeFile(extension string, v any) ([]byte, error) {
	data, err := json.Marshal(v, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return nil, err
	}

	switch strings.ToLower(extension) {
	case extensionJSON:
		return data, nil
	case extensionYAML, extensionYAMLLong:
		return jsonToYAML(data)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedFormat, extension)
	}
}

// fromRaw decodes the maps and lists of a YAML or TOML file into v through their JSON encoding.
func fromRaw(raw any, v any) error {
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// jsonToYAML turns a JSON document into block style YAML.
// JSON is valid YAML, so its node tree keeps the order of the fields,
// and clearing the flow and quoting styles of JSON lets the encoder choose the plain YAML form.
func jsonToYAML(data []byte) ([]byte, error) {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return nil, err
	}
	clearStyle(&node)

	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(yamlIndent)
	if err := encoder.Encode(&node); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// clearStyle resets the style of a node and its children, so the encoder writes them in its default form.
func clearStyle(node *yaml.Node) {
	node.Style = 0
	for _, child := range node.Content {
		clearStyle(child)
	}
}
