import { describe, expect, it } from 'bun:test';

import { planAwsRole } from '../src/planner.js';
import { renderRoleYaml } from '../src/render-role.js';
import { renderTerraform } from '../src/render-terraform.js';
import { loadPermissionBundle, loadRoleSpec } from '../src/spec.js';
import type { AwsPermissionBundle } from '../src/model.js';
import { fixturePath, readFixture } from './helpers.js';

describe('AWS role planning and rendering', () => {
  it('renders a normalized role document and Terraform deterministically', () => {
    const roleSpec = loadRoleSpec(fixturePath('aws', 'role-spec.yaml'));
    const bundles = [
      loadPermissionBundle(fixturePath('aws', 'permission-bundles', 'common-read.yaml')),
      loadPermissionBundle(fixturePath('aws', 'permission-bundles', 's3-readonly.yaml')),
    ];
    const plan = planAwsRole(roleSpec, bundles);

    expect(plan.resolvedBundles.map((bundle) => bundle.name)).toEqual([
      'common-read',
      's3-readonly',
    ]);
    expect(renderRoleYaml(plan)).toBe(readFixture('aws', 'expected', 'role.yaml'));
    expect(renderTerraform(plan)).toBe(readFixture('aws', 'expected', 'main.tf'));
  });

  it('detects bundle include cycles with file context', () => {
    const roleSpec = loadRoleSpec(fixturePath('aws', 'role-spec.yaml'));
    const cycleRoleSpec = {
      ...roleSpec,
      spec: {
        ...roleSpec.spec,
        aws: {
          ...roleSpec.spec.aws,
          bundleRefs: ['cycle-a'],
        },
      },
    };

    const cycleBundles: AwsPermissionBundle[] = [
      {
        sourcePath: 'test/fixtures/aws/permission-bundles/cycle-a.yaml',
        apiVersion: 'rolegen/v1beta1',
        kind: 'PermissionBundle',
        metadata: { name: 'cycle-a' },
        spec: {
          target: 'aws',
          aws: {
            includes: ['cycle-b'],
            permissions: [],
          },
        },
      },
      {
        sourcePath: 'test/fixtures/aws/permission-bundles/cycle-b.yaml',
        apiVersion: 'rolegen/v1beta1',
        kind: 'PermissionBundle',
        metadata: { name: 'cycle-b' },
        spec: {
          target: 'aws',
          aws: {
            includes: ['cycle-a'],
            permissions: [],
          },
        },
      },
    ];

    expect(() => planAwsRole(cycleRoleSpec, cycleBundles)).toThrow(
      /test\/fixtures\/aws\/permission-bundles\/cycle-b\.yaml: spec\.aws\.includes\[0\]: bundle include cycle detected/,
    );
  });
});
