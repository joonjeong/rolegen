package gorolegen

import "strings"

func RenderRoleYAML(plan CanonicalRolePlan) string {
	var builder strings.Builder

	writeYAMLLine(&builder, 0, "apiVersion: "+RoleAPIVersion)
	writeYAMLLine(&builder, 0, "kind: Role")
	writeYAMLLine(&builder, 0, "metadata:")
	writeYAMLLine(&builder, 1, "name: "+yamlScalar(plan.Name))
	writeYAMLLine(&builder, 0, "spec:")
	writeYAMLLine(&builder, 1, "target: "+string(plan.Target))
	writeYAMLLine(&builder, 1, "role:")
	writeYAMLLine(&builder, 2, "function: "+yamlScalar(plan.Role.Function))

	if plan.Role.Project != nil {
		writeYAMLLine(&builder, 2, "project: "+yamlScalar(*plan.Role.Project))
	}

	writeYAMLLine(&builder, 1, "assignments:")
	writeStringList(&builder, 2, "users", plan.Assignments.Users)
	writeYAMLLine(&builder, 1, "permissions:")
	writeStringList(&builder, 2, "managedPolicies", plan.ManagedPolicies)
	writeStringList(&builder, 2, "bundleRefs", plan.BundleRefs)

	if len(plan.ResolvedBundles) == 0 {
		writeYAMLLine(&builder, 2, "resolvedBundles: []")
	} else {
		writeYAMLLine(&builder, 2, "resolvedBundles:")

		for _, bundle := range plan.ResolvedBundles {
			writeYAMLLine(&builder, 3, "- name: "+yamlScalar(bundle.Name))
			writeStringList(&builder, 4, "includes", bundle.Includes)

			if len(bundle.Permissions) == 0 {
				writeYAMLLine(&builder, 4, "permissions: []")
				continue
			}

			writeYAMLLine(&builder, 4, "permissions:")

			for _, permission := range bundle.Permissions {
				writeYAMLLine(&builder, 5, "- effect: "+string(permission.Effect))
				writeStringList(&builder, 6, "actions", permission.Actions)
				writeStringList(&builder, 6, "resources", permission.Resources)
			}
		}
	}

	if len(plan.InlinePolicies) == 0 {
		writeYAMLLine(&builder, 2, "inlinePolicies: []")
	} else {
		writeYAMLLine(&builder, 2, "inlinePolicies:")

		for _, policy := range plan.InlinePolicies {
			writeYAMLLine(&builder, 3, "- name: "+yamlScalar(policy.Name))
			writeBlockString(&builder, 4, "document", policy.Document)
		}
	}

	writeYAMLLine(&builder, 1, "provider:")
	writeYAMLLine(&builder, 2, "aws:")
	writeYAMLLine(&builder, 3, "trust:")
	writeYAMLLine(&builder, 4, "type: "+string(plan.Trust.Type))
	writeYAMLLine(&builder, 4, "audience: "+yamlScalar(plan.Trust.Audience))

	if plan.Trust.PrincipalARN != nil {
		writeYAMLLine(&builder, 4, "principalArn: "+yamlScalar(*plan.Trust.PrincipalARN))
	}

	return builder.String()
}
