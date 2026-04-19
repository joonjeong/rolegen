import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { afterEach, describe, expect, it } from 'bun:test';

import { loadRoleSpec } from '../src/spec.js';

const tempDirectories: string[] = [];

afterEach(() => {
  for (const directory of tempDirectories.splice(0)) {
    rmSync(directory, { force: true, recursive: true });
  }
});

describe('runtime validation', () => {
  it('includes file path and pointer for invalid inline policy documents', () => {
    const directory = mkdtempSync(join(tmpdir(), 'rolegen-'));
    tempDirectories.push(directory);

    const fixturePath = join(directory, 'invalid-role.yaml');
    writeFileSync(
      fixturePath,
      [
        'apiVersion: rolegen/v1beta1',
        'kind: RoleSpec',
        'metadata:',
        '  name: invalid-role',
        'spec:',
        '  target: aws',
        '  role:',
        '    function: app-developer',
        '  assignments:',
        '    users: []',
        '  aws:',
        '    trust:',
        '      type: saml',
        '    inlinePolicies:',
        '      - name: broken',
        '        document: |',
        '          {',
        '            "Version": "2012-10-17",',
        '            "Statement": [',
        '          }',
        '',
      ].join('\n'),
      'utf8',
    );

    expect(() => loadRoleSpec(fixturePath)).toThrow(
      new RegExp(
        `${fixturePath.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}: spec\\.aws\\.inlinePolicies\\[0\\]\\.document:`,
      ),
    );
  });
});
