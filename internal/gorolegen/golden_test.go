package gorolegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAWSRolePlanningAndRendering(t *testing.T) {
	roleSpec, err := LoadRoleSpec(fixturePath(t, "aws", "role-spec.yaml"))
	if err != nil {
		t.Fatalf("LoadRoleSpec failed: %v", err)
	}

	bundles := []AwsPermissionBundle{
		mustLoadBundle(t, fixturePath(t, "aws", "permission-bundles", "common-read.yaml")),
		mustLoadBundle(t, fixturePath(t, "aws", "permission-bundles", "s3-readonly.yaml")),
	}

	plan, err := PlanAWSRole(roleSpec, bundles)
	if err != nil {
		t.Fatalf("PlanAWSRole failed: %v", err)
	}

	resolvedNames := []string{}
	for _, bundle := range plan.ResolvedBundles {
		resolvedNames = append(resolvedNames, bundle.Name)
	}

	expectedNames := []string{"common-read", "s3-readonly"}
	if strings.Join(resolvedNames, ",") != strings.Join(expectedNames, ",") {
		t.Fatalf("unexpected resolved bundle order: got %v want %v", resolvedNames, expectedNames)
	}

	roleYAML := RenderRoleYAML(plan)
	if roleYAML != readFixture(t, "aws", "expected", "role.yaml") {
		t.Fatalf("role YAML mismatch\n%s", diffMessage(roleYAML, readFixture(t, "aws", "expected", "role.yaml")))
	}

	terraform := RenderTerraform(plan)
	if terraform != readFixture(t, "aws", "expected", "main.tf") {
		t.Fatalf("terraform mismatch\n%s", diffMessage(terraform, readFixture(t, "aws", "expected", "main.tf")))
	}
}

func TestDetectsBundleIncludeCyclesWithFileContext(t *testing.T) {
	roleSpec, err := LoadRoleSpec(fixturePath(t, "aws", "role-spec.yaml"))
	if err != nil {
		t.Fatalf("LoadRoleSpec failed: %v", err)
	}

	roleSpec.Spec.AWS.BundleRefs = []string{"cycle-a"}

	cycleBundles := []AwsPermissionBundle{
		{
			SourcePath: "test/fixtures/aws/permission-bundles/cycle-a.yaml",
			APIVersion: SpecAPIVersion,
			Kind:       "PermissionBundle",
			Metadata: struct{ Name string }{
				Name: "cycle-a",
			},
			Spec: struct {
				Target Target
				AWS    struct {
					Includes    []string
					Permissions []PermissionStatement
				}
			}{
				Target: TargetAWS,
				AWS: struct {
					Includes    []string
					Permissions []PermissionStatement
				}{
					Includes:    []string{"cycle-b"},
					Permissions: []PermissionStatement{},
				},
			},
		},
		{
			SourcePath: "test/fixtures/aws/permission-bundles/cycle-b.yaml",
			APIVersion: SpecAPIVersion,
			Kind:       "PermissionBundle",
			Metadata: struct{ Name string }{
				Name: "cycle-b",
			},
			Spec: struct {
				Target Target
				AWS    struct {
					Includes    []string
					Permissions []PermissionStatement
				}
			}{
				Target: TargetAWS,
				AWS: struct {
					Includes    []string
					Permissions []PermissionStatement
				}{
					Includes:    []string{"cycle-a"},
					Permissions: []PermissionStatement{},
				},
			},
		},
	}

	_, err = PlanAWSRole(roleSpec, cycleBundles)
	if err == nil {
		t.Fatal("expected cycle detection error")
	}

	message := err.Error()
	expected := "test/fixtures/aws/permission-bundles/cycle-b.yaml: spec.aws.includes[0]: bundle include cycle detected"
	if !strings.Contains(message, expected) {
		t.Fatalf("unexpected cycle error: %s", message)
	}
}

func TestMigratesLegacyInputIntoRoleSpec(t *testing.T) {
	manifest, err := LoadLegacyAwsManifest(fixturePath(t, "aws", "legacy-manifest.yaml"))
	if err != nil {
		t.Fatalf("LoadLegacyAwsManifest failed: %v", err)
	}

	migrated := MigrateLegacyAWSManifest(manifest)
	got := RenderRoleSpecYAML(migrated)
	want := readFixture(t, "aws", "expected", "migrated-role-spec.yaml")

	if got != want {
		t.Fatalf("migrated role spec mismatch\n%s", diffMessage(got, want))
	}
}

func mustLoadBundle(t *testing.T, path string) AwsPermissionBundle {
	t.Helper()

	bundle, err := LoadPermissionBundle(path)
	if err != nil {
		t.Fatalf("LoadPermissionBundle failed: %v", err)
	}

	return bundle
}

func fixturePath(t *testing.T, segments ...string) string {
	t.Helper()

	root, err := repoRoot()
	if err != nil {
		t.Fatalf("repoRoot failed: %v", err)
	}

	parts := append([]string{root, "test", "fixtures"}, segments...)
	return filepath.Join(parts...)
}

func readFixture(t *testing.T, segments ...string) string {
	t.Helper()

	contents, err := os.ReadFile(fixturePath(t, segments...))
	if err != nil {
		t.Fatalf("readFixture failed: %v", err)
	}

	return string(contents)
}

func repoRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	return filepath.Abs(filepath.Join(cwd, "..", ".."))
}

func diffMessage(got string, want string) string {
	return "got:\n" + got + "\nwant:\n" + want
}
