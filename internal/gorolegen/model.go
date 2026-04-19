package gorolegen

const (
	SpecAPIVersion      = "rolegen/v1beta1"
	RoleAPIVersion      = "rolegen/v1alpha1"
	DefaultSAMLAudience = "https://signin.aws.amazon.com/saml"
)

type Effect string
type Target string
type AwsTrustType string

const (
	EffectAllow Effect = "Allow"
	EffectDeny  Effect = "Deny"

	TargetAWS Target = "aws"

	AwsTrustTypeSAML AwsTrustType = "saml"
)

type RoleIdentity struct {
	Function string
	Project  *string
}

type Assignments struct {
	Users []string
}

type PermissionStatement struct {
	Effect    Effect
	Actions   []string
	Resources []string
}

type AwsTrust struct {
	Type         AwsTrustType
	Audience     string
	PrincipalARN *string
}

type AwsInlinePolicy struct {
	Name     string
	Document string
}

type AwsRoleSpec struct {
	SourcePath string
	APIVersion string
	Kind       string
	Metadata   struct {
		Name string
	}
	Spec struct {
		Target      Target
		Role        RoleIdentity
		Assignments Assignments
		AWS         struct {
			Trust           AwsTrust
			ManagedPolicies []string
			BundleRefs      []string
			InlinePolicies  []AwsInlinePolicy
		}
	}
}

type AwsPermissionBundle struct {
	SourcePath string
	APIVersion string
	Kind       string
	Metadata   struct {
		Name string
	}
	Spec struct {
		Target Target
		AWS    struct {
			Includes    []string
			Permissions []PermissionStatement
		}
	}
}

type ResolvedBundle struct {
	Name        string
	Includes    []string
	Permissions []PermissionStatement
}

type CanonicalRolePlan struct {
	Name            string
	Target          Target
	Role            RoleIdentity
	Assignments     Assignments
	ManagedPolicies []string
	BundleRefs      []string
	ResolvedBundles []ResolvedBundle
	InlinePolicies  []AwsInlinePolicy
	Trust           AwsTrust
}

type LegacyAwsManifest struct {
	SourcePath            string
	Name                  string
	User                  []string
	AWSManagedIAMPolicies []string
	PredefinedPolicies    []string
	InlinePolicies        []AwsInlinePolicy
}
