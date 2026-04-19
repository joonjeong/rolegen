package gorolegen

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestIncludesFilePathAndPointerForInvalidInlinePolicyDocuments(t *testing.T) {
	directory := t.TempDir()
	fixturePath := filepath.Join(directory, "invalid-role.yaml")

	source := stringsJoin([]string{
		"apiVersion: rolegen/v1beta1",
		"kind: RoleSpec",
		"metadata:",
		"  name: invalid-role",
		"spec:",
		"  target: aws",
		"  role:",
		"    function: app-developer",
		"  assignments:",
		"    users: []",
		"  aws:",
		"    trust:",
		"      type: saml",
		"    inlinePolicies:",
		"      - name: broken",
		"        document: |",
		"          {",
		`            "Version": "2012-10-17",`,
		`            "Statement": [`,
		"          }",
		"",
	}, "\n")

	if err := os.WriteFile(fixturePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	_, err := LoadRoleSpec(fixturePath)
	if err == nil {
		t.Fatal("expected inline policy validation error")
	}

	pattern := regexp.MustCompile(regexp.QuoteMeta(fixturePath) + `: spec\.aws\.inlinePolicies\[0\]\.document:`)
	if !pattern.MatchString(err.Error()) {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}
