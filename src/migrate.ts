import type { AwsRoleSpec, LegacyAwsManifest, RoleIdentity } from './model.js';
import { SPEC_API_VERSION } from './model.js';

export function migrateLegacyAwsManifest(manifest: LegacyAwsManifest): AwsRoleSpec {
  const role = deriveRoleIdentity(manifest.name);

  return {
    sourcePath: manifest.sourcePath,
    apiVersion: SPEC_API_VERSION,
    kind: 'RoleSpec',
    metadata: {
      name: manifest.name,
    },
    spec: {
      target: 'aws',
      role,
      assignments: {
        users: [...manifest.user],
      },
      aws: {
        trust: {
          type: 'saml',
          audience: 'https://signin.aws.amazon.com/saml',
        },
        managedPolicies: [...manifest.awsManagedIamPolicies],
        bundleRefs: [...manifest.predefinedPolicies],
        inlinePolicies: manifest.inlinePolicies.map((policy) => ({
          name: policy.name,
          document: policy.document,
          parsedDocument: policy.parsedDocument,
        })),
      },
    },
  };
}

function deriveRoleIdentity(name: string): RoleIdentity {
  const tokens = name.split('-').filter((token) => token.length > 0);

  if (tokens.length < 2) {
    return {
      function: name,
    };
  }

  return {
    project: tokens[0],
    function: tokens.slice(1).join('-'),
  };
}
