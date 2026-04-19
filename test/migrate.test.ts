import { describe, expect, it } from 'bun:test';

import { migrateLegacyAwsManifest } from '../src/migrate.js';
import { loadLegacyAwsManifest, renderRoleSpecYaml } from '../src/spec.js';
import { fixturePath, readFixture } from './helpers.js';

describe('legacy AWS manifest migration', () => {
  it('migrates legacy input into a v1beta1 RoleSpec', () => {
    const manifest = loadLegacyAwsManifest(fixturePath('aws', 'legacy-manifest.yaml'));
    const migrated = migrateLegacyAwsManifest(manifest);

    expect(renderRoleSpecYaml(migrated)).toBe(
      readFixture('aws', 'expected', 'migrated-role-spec.yaml'),
    );
  });
});
