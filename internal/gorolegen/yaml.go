package gorolegen

import (
	"strings"

	"gopkg.in/yaml.v3"
)

func parseYAMLFile(filePath string) (*yaml.Node, error) {
	source, err := readTextFile(filePath)
	if err != nil {
		return nil, err
	}

	var document yaml.Node

	if err := yaml.Unmarshal([]byte(source), &document); err != nil {
		return nil, newError(err.Error(), ErrorDetails{FilePath: filePath})
	}

	if len(document.Content) == 0 {
		return nil, newError("expected mapping object", ErrorDetails{
			FilePath: filePath,
			Pointer:  "root",
		})
	}

	if err := validateUniqueKeys(document.Content[0], filePath); err != nil {
		return nil, err
	}

	return document.Content[0], nil
}

func validateUniqueKeys(node *yaml.Node, filePath string) error {
	switch node.Kind {
	case yaml.MappingNode:
		seen := make(map[string]struct{}, len(node.Content)/2)

		for index := 0; index < len(node.Content); index += 2 {
			keyNode := node.Content[index]
			valueNode := node.Content[index+1]
			key := keyNode.Value

			if _, exists := seen[key]; exists {
				return newError("duplicate mapping key "+quoteString(key), ErrorDetails{
					FilePath: filePath,
				})
			}

			seen[key] = struct{}{}

			if err := validateUniqueKeys(valueNode, filePath); err != nil {
				return err
			}
		}
	case yaml.SequenceNode, yaml.DocumentNode:
		for _, child := range node.Content {
			if err := validateUniqueKeys(child, filePath); err != nil {
				return err
			}
		}
	}

	return nil
}

func indentText(value string, level int) string {
	prefix := strings.Repeat("  ", level)
	lines := strings.Split(value, "\n")

	for index, line := range lines {
		lines[index] = prefix + line
	}

	return strings.Join(lines, "\n")
}
