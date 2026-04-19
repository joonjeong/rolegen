import { fail } from './errors.js';
import type {
  AwsPermissionBundle,
  AwsRoleSpec,
  CanonicalRolePlan,
  ResolvedBundle,
} from './model.js';

export function planAwsRole(
  roleSpec: AwsRoleSpec,
  bundles: AwsPermissionBundle[],
): CanonicalRolePlan {
  const bundleIndex = createBundleIndex(bundles);
  const resolvedBundles = resolveBundles(roleSpec, bundleIndex);

  return {
    name: roleSpec.metadata.name,
    target: roleSpec.spec.target,
    role: roleSpec.spec.role,
    assignments: {
      users: [...roleSpec.spec.assignments.users],
    },
    managedPolicies: [...roleSpec.spec.aws.managedPolicies],
    bundleRefs: [...roleSpec.spec.aws.bundleRefs],
    resolvedBundles,
    inlinePolicies: roleSpec.spec.aws.inlinePolicies.map((policy) => ({
      name: policy.name,
      document: policy.document,
      parsedDocument: policy.parsedDocument,
    })),
    trust: {
      type: roleSpec.spec.aws.trust.type,
      audience: roleSpec.spec.aws.trust.audience,
      principalArn: roleSpec.spec.aws.trust.principalArn,
    },
  };
}

function createBundleIndex(bundles: AwsPermissionBundle[]): Map<string, AwsPermissionBundle> {
  const index = new Map<string, AwsPermissionBundle>();

  for (const bundle of bundles) {
    const duplicate = index.get(bundle.metadata.name);

    if (duplicate !== undefined) {
      fail(
        `duplicate bundle "${bundle.metadata.name}" already loaded from ${duplicate.sourcePath}`,
        {
          filePath: bundle.sourcePath,
          pointer: 'metadata.name',
        },
      );
    }

    index.set(bundle.metadata.name, bundle);
  }

  return index;
}

function resolveBundles(
  roleSpec: AwsRoleSpec,
  bundleIndex: Map<string, AwsPermissionBundle>,
): ResolvedBundle[] {
  const resolved: ResolvedBundle[] = [];
  const resolvedNames = new Set<string>();
  const stack: string[] = [];

  const visit = (bundleName: string, filePath: string, pointer: string): void => {
    if (stack.includes(bundleName)) {
      fail(`bundle include cycle detected: ${[...stack, bundleName].join(' -> ')}`, {
        filePath,
        pointer,
      });
    }

    if (resolvedNames.has(bundleName)) {
      return;
    }

    const bundle = bundleIndex.get(bundleName);

    if (bundle === undefined) {
      fail(`referenced bundle "${bundleName}" was not provided`, { filePath, pointer });
    }

    stack.push(bundleName);

    bundle.spec.aws.includes.forEach((include, index) => {
      visit(include, bundle.sourcePath, `spec.aws.includes[${index}]`);
    });

    stack.pop();
    resolvedNames.add(bundleName);
    resolved.push({
      name: bundle.metadata.name,
      includes: [...bundle.spec.aws.includes],
      permissions: bundle.spec.aws.permissions.map((permission) => ({
        effect: permission.effect,
        actions: [...permission.actions],
        resources: [...permission.resources],
      })),
    });
  };

  roleSpec.spec.aws.bundleRefs.forEach((bundleRef, index) => {
    visit(bundleRef, roleSpec.sourcePath, `spec.aws.bundleRefs[${index}]`);
  });

  return resolved;
}
