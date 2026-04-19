import { ROLE_API_VERSION, type CanonicalRolePlan } from './model.js';
import { stringifyYaml } from './yaml.js';

export function renderRoleYaml(plan: CanonicalRolePlan): string {
  const trust: Record<string, unknown> = {
    type: plan.trust.type,
    audience: plan.trust.audience,
  };

  if (plan.trust.principalArn !== undefined) {
    trust.principalArn = plan.trust.principalArn;
  }

  const document = {
    apiVersion: ROLE_API_VERSION,
    kind: 'Role',
    metadata: {
      name: plan.name,
    },
    spec: {
      target: plan.target,
      role: compactObject({
        function: plan.role.function,
        project: plan.role.project,
      }),
      assignments: {
        users: plan.assignments.users,
      },
      permissions: {
        managedPolicies: plan.managedPolicies,
        bundleRefs: plan.bundleRefs,
        resolvedBundles: plan.resolvedBundles.map((bundle) => ({
          name: bundle.name,
          includes: bundle.includes,
          permissions: bundle.permissions.map((permission) => ({
            effect: permission.effect,
            actions: permission.actions,
            resources: permission.resources,
          })),
        })),
        inlinePolicies: plan.inlinePolicies.map((policy) => ({
          name: policy.name,
          document: policy.document,
        })),
      },
      provider: {
        aws: {
          trust,
        },
      },
    },
  };

  return stringifyYaml(document);
}

function compactObject<T extends Record<string, unknown>>(value: T): Partial<T> {
  return Object.fromEntries(
    Object.entries(value).filter(([, entry]) => entry !== undefined),
  ) as Partial<T>;
}
