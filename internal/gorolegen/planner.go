package gorolegen

import "fmt"

func PlanAWSRole(roleSpec AwsRoleSpec, bundles []AwsPermissionBundle) (CanonicalRolePlan, error) {
	bundleIndex, err := createBundleIndex(bundles)
	if err != nil {
		return CanonicalRolePlan{}, err
	}

	resolvedBundles, err := resolveBundles(roleSpec, bundleIndex)
	if err != nil {
		return CanonicalRolePlan{}, err
	}

	inlinePolicies := make([]AwsInlinePolicy, 0, len(roleSpec.Spec.AWS.InlinePolicies))
	for _, policy := range roleSpec.Spec.AWS.InlinePolicies {
		inlinePolicies = append(inlinePolicies, AwsInlinePolicy{
			Name:     policy.Name,
			Document: policy.Document,
		})
	}

	return CanonicalRolePlan{
		Name:            roleSpec.Metadata.Name,
		Target:          roleSpec.Spec.Target,
		Role:            roleSpec.Spec.Role,
		Assignments:     Assignments{Users: append([]string{}, roleSpec.Spec.Assignments.Users...)},
		ManagedPolicies: append([]string{}, roleSpec.Spec.AWS.ManagedPolicies...),
		BundleRefs:      append([]string{}, roleSpec.Spec.AWS.BundleRefs...),
		ResolvedBundles: resolvedBundles,
		InlinePolicies:  inlinePolicies,
		Trust:           roleSpec.Spec.AWS.Trust,
	}, nil
}

func createBundleIndex(bundles []AwsPermissionBundle) (map[string]AwsPermissionBundle, error) {
	index := make(map[string]AwsPermissionBundle, len(bundles))

	for _, bundle := range bundles {
		if duplicate, exists := index[bundle.Metadata.Name]; exists {
			return nil, newError(
				fmt.Sprintf(`duplicate bundle "%s" already loaded from %s`, bundle.Metadata.Name, duplicate.SourcePath),
				ErrorDetails{
					FilePath: bundle.SourcePath,
					Pointer:  "metadata.name",
				},
			)
		}

		index[bundle.Metadata.Name] = bundle
	}

	return index, nil
}

func resolveBundles(roleSpec AwsRoleSpec, bundleIndex map[string]AwsPermissionBundle) ([]ResolvedBundle, error) {
	resolved := []ResolvedBundle{}
	resolvedNames := map[string]struct{}{}
	stack := []string{}

	var visit func(bundleName string, filePath string, pointer string) error

	visit = func(bundleName string, filePath string, pointer string) error {
		for _, current := range stack {
			if current == bundleName {
				cycle := append(append([]string{}, stack...), bundleName)
				return newError("bundle include cycle detected: "+stringsJoin(cycle, " -> "), ErrorDetails{
					FilePath: filePath,
					Pointer:  pointer,
				})
			}
		}

		if _, exists := resolvedNames[bundleName]; exists {
			return nil
		}

		bundle, exists := bundleIndex[bundleName]
		if !exists {
			return newError(fmt.Sprintf(`referenced bundle "%s" was not provided`, bundleName), ErrorDetails{
				FilePath: filePath,
				Pointer:  pointer,
			})
		}

		stack = append(stack, bundleName)

		for index, include := range bundle.Spec.AWS.Includes {
			if err := visit(include, bundle.SourcePath, fmt.Sprintf("spec.aws.includes[%d]", index)); err != nil {
				return err
			}
		}

		stack = stack[:len(stack)-1]
		resolvedNames[bundleName] = struct{}{}

		permissions := make([]PermissionStatement, 0, len(bundle.Spec.AWS.Permissions))
		for _, permission := range bundle.Spec.AWS.Permissions {
			permissions = append(permissions, PermissionStatement{
				Effect:    permission.Effect,
				Actions:   append([]string{}, permission.Actions...),
				Resources: append([]string{}, permission.Resources...),
			})
		}

		resolved = append(resolved, ResolvedBundle{
			Name:        bundle.Metadata.Name,
			Includes:    append([]string{}, bundle.Spec.AWS.Includes...),
			Permissions: permissions,
		})

		return nil
	}

	for index, bundleRef := range roleSpec.Spec.AWS.BundleRefs {
		if err := visit(bundleRef, roleSpec.SourcePath, fmt.Sprintf("spec.aws.bundleRefs[%d]", index)); err != nil {
			return nil, err
		}
	}

	return resolved, nil
}

func stringsJoin(values []string, separator string) string {
	switch len(values) {
	case 0:
		return ""
	case 1:
		return values[0]
	}

	result := values[0]
	for _, value := range values[1:] {
		result += separator + value
	}

	return result
}
