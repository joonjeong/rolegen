package gorolegen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

func LoadRoleSpec(filePath string) (AwsRoleSpec, error) {
	rootNode, err := parseYAMLFile(filePath)
	if err != nil {
		return AwsRoleSpec{}, err
	}

	root, err := expectMapping(rootNode, filePath, "root")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	if _, err := expectExactString(root["apiVersion"], SpecAPIVersion, filePath, "apiVersion"); err != nil {
		return AwsRoleSpec{}, err
	}

	if _, err := expectExactString(root["kind"], "RoleSpec", filePath, "kind"); err != nil {
		return AwsRoleSpec{}, err
	}

	metadata, err := expectMapping(root["metadata"], filePath, "metadata")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	spec, err := expectMapping(root["spec"], filePath, "spec")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	role, err := expectMapping(spec["role"], filePath, "spec.role")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	assignments, err := expectMapping(spec["assignments"], filePath, "spec.assignments")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	aws, err := expectMapping(spec["aws"], filePath, "spec.aws")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	trust, err := expectMapping(aws["trust"], filePath, "spec.aws.trust")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	if _, err := expectExactString(spec["target"], string(TargetAWS), filePath, "spec.target"); err != nil {
		return AwsRoleSpec{}, err
	}

	roleName, err := expectNonEmptyString(metadata["name"], filePath, "metadata.name")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	roleFunction, err := expectNonEmptyString(role["function"], filePath, "spec.role.function")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	roleProject, err := optionalNonEmptyString(role["project"], filePath, "spec.role.project")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	users, err := optionalStringArray(assignments["users"], filePath, "spec.assignments.users")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	trustType, err := expectExactString(trust["type"], string(AwsTrustTypeSAML), filePath, "spec.aws.trust.type")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	audience, err := optionalNonEmptyString(trust["audience"], filePath, "spec.aws.trust.audience")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	if audience == nil {
		audience = stringPtr(DefaultSAMLAudience)
	}

	principalARN, err := optionalNonEmptyString(trust["principalArn"], filePath, "spec.aws.trust.principalArn")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	managedPolicies, err := optionalStringArray(aws["managedPolicies"], filePath, "spec.aws.managedPolicies")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	bundleRefs, err := optionalStringArray(aws["bundleRefs"], filePath, "spec.aws.bundleRefs")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	inlinePolicies, err := parseInlinePolicies(aws["inlinePolicies"], filePath, "spec.aws.inlinePolicies")
	if err != nil {
		return AwsRoleSpec{}, err
	}

	var roleSpec AwsRoleSpec
	roleSpec.SourcePath = filePath
	roleSpec.APIVersion = SpecAPIVersion
	roleSpec.Kind = "RoleSpec"
	roleSpec.Metadata.Name = roleName
	roleSpec.Spec.Target = TargetAWS
	roleSpec.Spec.Role.Function = roleFunction
	roleSpec.Spec.Role.Project = roleProject
	roleSpec.Spec.Assignments.Users = uniqueStrings(users)
	roleSpec.Spec.AWS.Trust.Type = AwsTrustType(trustType)
	roleSpec.Spec.AWS.Trust.Audience = *audience
	roleSpec.Spec.AWS.Trust.PrincipalARN = principalARN
	roleSpec.Spec.AWS.ManagedPolicies = uniqueStrings(managedPolicies)
	roleSpec.Spec.AWS.BundleRefs = uniqueStrings(bundleRefs)
	roleSpec.Spec.AWS.InlinePolicies = inlinePolicies

	return roleSpec, nil
}

func LoadPermissionBundle(filePath string) (AwsPermissionBundle, error) {
	rootNode, err := parseYAMLFile(filePath)
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	root, err := expectMapping(rootNode, filePath, "root")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	if _, err := expectExactString(root["apiVersion"], SpecAPIVersion, filePath, "apiVersion"); err != nil {
		return AwsPermissionBundle{}, err
	}

	if _, err := expectExactString(root["kind"], "PermissionBundle", filePath, "kind"); err != nil {
		return AwsPermissionBundle{}, err
	}

	metadata, err := expectMapping(root["metadata"], filePath, "metadata")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	spec, err := expectMapping(root["spec"], filePath, "spec")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	aws, err := expectMapping(spec["aws"], filePath, "spec.aws")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	if _, err := expectExactString(spec["target"], string(TargetAWS), filePath, "spec.target"); err != nil {
		return AwsPermissionBundle{}, err
	}

	name, err := expectNonEmptyString(metadata["name"], filePath, "metadata.name")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	includes, err := optionalStringArray(aws["includes"], filePath, "spec.aws.includes")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	permissions, err := parsePermissionStatements(aws["permissions"], filePath, "spec.aws.permissions")
	if err != nil {
		return AwsPermissionBundle{}, err
	}

	var bundle AwsPermissionBundle
	bundle.SourcePath = filePath
	bundle.APIVersion = SpecAPIVersion
	bundle.Kind = "PermissionBundle"
	bundle.Metadata.Name = name
	bundle.Spec.Target = TargetAWS
	bundle.Spec.AWS.Includes = uniqueStrings(includes)
	bundle.Spec.AWS.Permissions = permissions

	return bundle, nil
}

func LoadLegacyAwsManifest(filePath string) (LegacyAwsManifest, error) {
	rootNode, err := parseYAMLFile(filePath)
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	root, err := expectMapping(rootNode, filePath, "root")
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	name, err := expectNonEmptyString(root["name"], filePath, "name")
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	users, err := optionalStringArray(root["user"], filePath, "user")
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	managedPolicies, err := optionalStringArray(root["aws_managed_iam_policies"], filePath, "aws_managed_iam_policies")
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	predefinedPolicies, err := optionalStringArray(root["predefined_policies"], filePath, "predefined_policies")
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	inlinePolicies, err := parseLegacyInlinePolicies(root["inline_policies"], filePath, "inline_policies")
	if err != nil {
		return LegacyAwsManifest{}, err
	}

	return LegacyAwsManifest{
		SourcePath:            filePath,
		Name:                  name,
		User:                  uniqueStrings(users),
		AWSManagedIAMPolicies: uniqueStrings(managedPolicies),
		PredefinedPolicies:    uniqueStrings(predefinedPolicies),
		InlinePolicies:        inlinePolicies,
	}, nil
}

func RenderRoleSpecYAML(roleSpec AwsRoleSpec) string {
	var builder strings.Builder

	writeYAMLLine(&builder, 0, "apiVersion: "+roleSpec.APIVersion)
	writeYAMLLine(&builder, 0, "kind: "+roleSpec.Kind)
	writeYAMLLine(&builder, 0, "metadata:")
	writeYAMLLine(&builder, 1, "name: "+yamlScalar(roleSpec.Metadata.Name))
	writeYAMLLine(&builder, 0, "spec:")
	writeYAMLLine(&builder, 1, "target: "+string(roleSpec.Spec.Target))
	writeYAMLLine(&builder, 1, "role:")
	writeYAMLLine(&builder, 2, "function: "+yamlScalar(roleSpec.Spec.Role.Function))

	if roleSpec.Spec.Role.Project != nil {
		writeYAMLLine(&builder, 2, "project: "+yamlScalar(*roleSpec.Spec.Role.Project))
	}

	writeYAMLLine(&builder, 1, "assignments:")
	writeStringList(&builder, 2, "users", roleSpec.Spec.Assignments.Users)
	writeYAMLLine(&builder, 1, "aws:")
	writeYAMLLine(&builder, 2, "trust:")
	writeYAMLLine(&builder, 3, "type: "+string(roleSpec.Spec.AWS.Trust.Type))

	if roleSpec.Spec.AWS.Trust.Audience != DefaultSAMLAudience {
		writeYAMLLine(&builder, 3, "audience: "+yamlScalar(roleSpec.Spec.AWS.Trust.Audience))
	}

	if roleSpec.Spec.AWS.Trust.PrincipalARN != nil {
		writeYAMLLine(&builder, 3, "principalArn: "+yamlScalar(*roleSpec.Spec.AWS.Trust.PrincipalARN))
	}

	writeStringList(&builder, 2, "managedPolicies", roleSpec.Spec.AWS.ManagedPolicies)
	writeStringList(&builder, 2, "bundleRefs", roleSpec.Spec.AWS.BundleRefs)

	if len(roleSpec.Spec.AWS.InlinePolicies) == 0 {
		writeYAMLLine(&builder, 2, "inlinePolicies: []")
	} else {
		writeYAMLLine(&builder, 2, "inlinePolicies:")

		for _, policy := range roleSpec.Spec.AWS.InlinePolicies {
			writeYAMLLine(&builder, 3, "- name: "+yamlScalar(policy.Name))
			writeBlockString(&builder, 4, "document", policy.Document)
		}
	}

	return builder.String()
}

func parseInlinePolicies(node *yaml.Node, filePath string, pointer string) ([]AwsInlinePolicy, error) {
	if node == nil {
		return []AwsInlinePolicy{}, nil
	}

	entries, err := expectSequence(node, filePath, pointer)
	if err != nil {
		return nil, err
	}

	policies := make([]AwsInlinePolicy, 0, len(entries))

	for index, entry := range entries {
		entryPointer := fmt.Sprintf("%s[%d]", pointer, index)
		policy, err := expectMapping(entry, filePath, entryPointer)
		if err != nil {
			return nil, err
		}

		name, err := expectNonEmptyString(policy["name"], filePath, entryPointer+".name")
		if err != nil {
			return nil, err
		}

		document, err := expectNonEmptyString(policy["document"], filePath, entryPointer+".document")
		if err != nil {
			return nil, err
		}

		normalized, err := normalizeJSONDocument(document, filePath, entryPointer+".document")
		if err != nil {
			return nil, err
		}

		policies = append(policies, AwsInlinePolicy{
			Name:     name,
			Document: normalized,
		})
	}

	return policies, nil
}

func parseLegacyInlinePolicies(node *yaml.Node, filePath string, pointer string) ([]AwsInlinePolicy, error) {
	if node == nil {
		return []AwsInlinePolicy{}, nil
	}

	entries, err := expectSequence(node, filePath, pointer)
	if err != nil {
		return nil, err
	}

	policies := make([]AwsInlinePolicy, 0, len(entries))

	for index, entry := range entries {
		entryPointer := fmt.Sprintf("%s[%d]", pointer, index)
		policy, err := expectMapping(entry, filePath, entryPointer)
		if err != nil {
			return nil, err
		}

		name, err := expectNonEmptyString(policy["name"], filePath, entryPointer+".name")
		if err != nil {
			return nil, err
		}

		document, err := expectNonEmptyString(policy["json"], filePath, entryPointer+".json")
		if err != nil {
			return nil, err
		}

		normalized, err := normalizeJSONDocument(document, filePath, entryPointer+".json")
		if err != nil {
			return nil, err
		}

		policies = append(policies, AwsInlinePolicy{
			Name:     name,
			Document: normalized,
		})
	}

	return policies, nil
}

func parsePermissionStatements(node *yaml.Node, filePath string, pointer string) ([]PermissionStatement, error) {
	if node == nil {
		return []PermissionStatement{}, nil
	}

	entries, err := expectSequence(node, filePath, pointer)
	if err != nil {
		return nil, err
	}

	permissions := make([]PermissionStatement, 0, len(entries))

	for index, entry := range entries {
		entryPointer := fmt.Sprintf("%s[%d]", pointer, index)
		statement, err := expectMapping(entry, filePath, entryPointer)
		if err != nil {
			return nil, err
		}

		effect, err := expectEffect(statement["effect"], filePath, entryPointer+".effect")
		if err != nil {
			return nil, err
		}

		actions, err := expectRequiredStringArray(statement["actions"], filePath, entryPointer+".actions")
		if err != nil {
			return nil, err
		}

		resources, err := expectRequiredStringArray(statement["resources"], filePath, entryPointer+".resources")
		if err != nil {
			return nil, err
		}

		permissions = append(permissions, PermissionStatement{
			Effect:    effect,
			Actions:   uniqueStrings(actions),
			Resources: uniqueStrings(resources),
		})
	}

	return permissions, nil
}

func normalizeJSONDocument(value string, filePath string, pointer string) (string, error) {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()

	var parsed any

	if err := decoder.Decode(&parsed); err != nil {
		return "", newError("invalid JSON document ("+err.Error()+")", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return "", newError("invalid JSON document (multiple JSON values)", ErrorDetails{
				FilePath: filePath,
				Pointer:  pointer,
			})
		}

		return "", newError("invalid JSON document ("+err.Error()+")", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	if _, ok := parsed.(map[string]any); !ok {
		return "", newError("expected JSON object document", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	var buffer bytes.Buffer

	if err := json.Indent(&buffer, []byte(strings.TrimSpace(value)), "", "  "); err != nil {
		return "", newError("invalid JSON document ("+err.Error()+")", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	return buffer.String(), nil
}

func expectEffect(node *yaml.Node, filePath string, pointer string) (Effect, error) {
	value, err := expectNonEmptyString(node, filePath, pointer)
	if err != nil {
		return "", err
	}

	switch Effect(value) {
	case EffectAllow, EffectDeny:
		return Effect(value), nil
	default:
		return "", newError(`expected one of "Allow" or "Deny"`, ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}
}

func expectMapping(node *yaml.Node, filePath string, pointer string) (map[string]*yaml.Node, error) {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, newError("expected mapping object", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	fields := make(map[string]*yaml.Node, len(node.Content)/2)

	for index := 0; index < len(node.Content); index += 2 {
		fields[node.Content[index].Value] = node.Content[index+1]
	}

	return fields, nil
}

func expectSequence(node *yaml.Node, filePath string, pointer string) ([]*yaml.Node, error) {
	if node == nil || node.Kind != yaml.SequenceNode {
		return nil, newError("expected array", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	return node.Content, nil
}

func expectExactString(node *yaml.Node, expected string, filePath string, pointer string) (string, error) {
	value, err := expectNonEmptyString(node, filePath, pointer)
	if err != nil {
		return "", err
	}

	if value != expected {
		return "", newError(`expected "`+expected+`"`, ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	return value, nil
}

func expectNonEmptyString(node *yaml.Node, filePath string, pointer string) (string, error) {
	if node != nil && node.Kind == yaml.ScalarNode && node.Tag == "!!str" && strings.TrimSpace(node.Value) != "" {
		return node.Value, nil
	}

	return "", newError("expected non-empty string", ErrorDetails{
		FilePath: filePath,
		Pointer:  pointer,
	})
}

func optionalNonEmptyString(node *yaml.Node, filePath string, pointer string) (*string, error) {
	if node == nil {
		return nil, nil
	}

	value, err := expectNonEmptyString(node, filePath, pointer)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

func expectRequiredStringArray(node *yaml.Node, filePath string, pointer string) ([]string, error) {
	values, err := optionalStringArray(node, filePath, pointer)
	if err != nil {
		return nil, err
	}

	if len(values) == 0 {
		return nil, newError("expected non-empty string array", ErrorDetails{
			FilePath: filePath,
			Pointer:  pointer,
		})
	}

	return values, nil
}

func optionalStringArray(node *yaml.Node, filePath string, pointer string) ([]string, error) {
	if node == nil {
		return []string{}, nil
	}

	entries, err := expectSequence(node, filePath, pointer)
	if err != nil {
		return nil, err
	}

	values := make([]string, 0, len(entries))

	for index, entry := range entries {
		value, err := expectNonEmptyString(entry, filePath, fmt.Sprintf("%s[%d]", pointer, index))
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, nil
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		result = append(result, value)
	}

	return result
}

func stringPtr(value string) *string {
	return &value
}
