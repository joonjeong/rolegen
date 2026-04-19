package gorolegen

import "strings"

func MigrateLegacyAWSManifest(manifest LegacyAwsManifest) AwsRoleSpec {
	role := deriveRoleIdentity(manifest.Name)

	var roleSpec AwsRoleSpec
	roleSpec.SourcePath = manifest.SourcePath
	roleSpec.APIVersion = SpecAPIVersion
	roleSpec.Kind = "RoleSpec"
	roleSpec.Metadata.Name = manifest.Name
	roleSpec.Spec.Target = TargetAWS
	roleSpec.Spec.Role = role
	roleSpec.Spec.Assignments.Users = append([]string{}, manifest.User...)
	roleSpec.Spec.AWS.Trust.Type = AwsTrustTypeSAML
	roleSpec.Spec.AWS.Trust.Audience = DefaultSAMLAudience
	roleSpec.Spec.AWS.ManagedPolicies = append([]string{}, manifest.AWSManagedIAMPolicies...)
	roleSpec.Spec.AWS.BundleRefs = append([]string{}, manifest.PredefinedPolicies...)
	roleSpec.Spec.AWS.InlinePolicies = append([]AwsInlinePolicy{}, manifest.InlinePolicies...)

	return roleSpec
}

func deriveRoleIdentity(name string) RoleIdentity {
	tokens := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-'
	})

	if len(tokens) < 2 {
		return RoleIdentity{
			Function: name,
		}
	}

	project := tokens[0]

	return RoleIdentity{
		Function: stringsJoin(tokens[1:], "-"),
		Project:  &project,
	}
}
