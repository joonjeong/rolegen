import {
  DEFAULT_SAML_AUDIENCE,
  type AwsInlinePolicy,
  type AwsPermissionBundle,
  type AwsRoleSpec,
  type Effect,
  type JsonObject,
  type JsonValue,
  type LegacyAwsManifest,
  type PermissionStatement,
  SPEC_API_VERSION,
} from './model.js';
import { fail } from './errors.js';
import { parseYamlFile, stringifyYaml } from './yaml.js';

type UnknownRecord = Record<string, unknown>;

export function loadRoleSpec(filePath: string): AwsRoleSpec {
  const root = expectRecord(parseYamlFile(filePath), filePath, 'root');

  expectExactString(root.apiVersion, SPEC_API_VERSION, filePath, 'apiVersion');
  expectExactString(root.kind, 'RoleSpec', filePath, 'kind');

  const metadata = expectRecord(root.metadata, filePath, 'metadata');
  const spec = expectRecord(root.spec, filePath, 'spec');
  const role = expectRecord(spec.role, filePath, 'spec.role');
  const assignments = expectRecord(spec.assignments, filePath, 'spec.assignments');
  const aws = expectRecord(spec.aws, filePath, 'spec.aws');
  const trust = expectRecord(aws.trust, filePath, 'spec.aws.trust');

  expectExactString(spec.target, 'aws', filePath, 'spec.target');

  return {
    sourcePath: filePath,
    apiVersion: SPEC_API_VERSION,
    kind: 'RoleSpec',
    metadata: {
      name: expectNonEmptyString(metadata.name, filePath, 'metadata.name'),
    },
    spec: {
      target: 'aws',
      role: {
        function: expectNonEmptyString(role.function, filePath, 'spec.role.function'),
        project: optionalNonEmptyString(role.project, filePath, 'spec.role.project'),
      },
      assignments: {
        users: uniqueStrings(
          optionalStringArray(assignments.users, filePath, 'spec.assignments.users'),
        ),
      },
      aws: {
        trust: {
          type: expectExactString(trust.type, 'saml', filePath, 'spec.aws.trust.type'),
          audience:
            optionalNonEmptyString(trust.audience, filePath, 'spec.aws.trust.audience') ??
            DEFAULT_SAML_AUDIENCE,
          principalArn: optionalNonEmptyString(
            trust.principalArn,
            filePath,
            'spec.aws.trust.principalArn',
          ),
        },
        managedPolicies: uniqueStrings(
          optionalStringArray(aws.managedPolicies, filePath, 'spec.aws.managedPolicies'),
        ),
        bundleRefs: uniqueStrings(
          optionalStringArray(aws.bundleRefs, filePath, 'spec.aws.bundleRefs'),
        ),
        inlinePolicies: parseInlinePolicies(
          aws.inlinePolicies,
          filePath,
          'spec.aws.inlinePolicies',
        ),
      },
    },
  };
}

export function loadPermissionBundle(filePath: string): AwsPermissionBundle {
  const root = expectRecord(parseYamlFile(filePath), filePath, 'root');

  expectExactString(root.apiVersion, SPEC_API_VERSION, filePath, 'apiVersion');
  expectExactString(root.kind, 'PermissionBundle', filePath, 'kind');

  const metadata = expectRecord(root.metadata, filePath, 'metadata');
  const spec = expectRecord(root.spec, filePath, 'spec');
  const aws = expectRecord(spec.aws, filePath, 'spec.aws');

  expectExactString(spec.target, 'aws', filePath, 'spec.target');

  return {
    sourcePath: filePath,
    apiVersion: SPEC_API_VERSION,
    kind: 'PermissionBundle',
    metadata: {
      name: expectNonEmptyString(metadata.name, filePath, 'metadata.name'),
    },
    spec: {
      target: 'aws',
      aws: {
        includes: uniqueStrings(optionalStringArray(aws.includes, filePath, 'spec.aws.includes')),
        permissions: parsePermissionStatements(aws.permissions, filePath, 'spec.aws.permissions'),
      },
    },
  };
}

export function loadLegacyAwsManifest(filePath: string): LegacyAwsManifest {
  const root = expectRecord(parseYamlFile(filePath), filePath, 'root');

  return {
    sourcePath: filePath,
    name: expectNonEmptyString(root.name, filePath, 'name'),
    user: uniqueStrings(optionalStringArray(root.user, filePath, 'user')),
    awsManagedIamPolicies: uniqueStrings(
      optionalStringArray(root.aws_managed_iam_policies, filePath, 'aws_managed_iam_policies'),
    ),
    predefinedPolicies: uniqueStrings(
      optionalStringArray(root.predefined_policies, filePath, 'predefined_policies'),
    ),
    inlinePolicies: parseLegacyInlinePolicies(root.inline_policies, filePath, 'inline_policies'),
  };
}

export function renderRoleSpecYaml(roleSpec: AwsRoleSpec): string {
  const trust: Record<string, unknown> = {
    type: roleSpec.spec.aws.trust.type,
  };

  if (roleSpec.spec.aws.trust.audience !== DEFAULT_SAML_AUDIENCE) {
    trust.audience = roleSpec.spec.aws.trust.audience;
  }

  if (roleSpec.spec.aws.trust.principalArn !== undefined) {
    trust.principalArn = roleSpec.spec.aws.trust.principalArn;
  }

  const document = {
    apiVersion: roleSpec.apiVersion,
    kind: roleSpec.kind,
    metadata: {
      name: roleSpec.metadata.name,
    },
    spec: {
      target: roleSpec.spec.target,
      role: compactObject({
        function: roleSpec.spec.role.function,
        project: roleSpec.spec.role.project,
      }),
      assignments: {
        users: roleSpec.spec.assignments.users,
      },
      aws: {
        trust,
        managedPolicies: roleSpec.spec.aws.managedPolicies,
        bundleRefs: roleSpec.spec.aws.bundleRefs,
        inlinePolicies: roleSpec.spec.aws.inlinePolicies.map((policy) => ({
          name: policy.name,
          document: policy.document,
        })),
      },
    },
  };

  return stringifyYaml(document);
}

function parseInlinePolicies(value: unknown, filePath: string, pointer: string): AwsInlinePolicy[] {
  if (value === undefined) {
    return [];
  }

  return expectArray(value, filePath, pointer).map((entry, index) => {
    const policy = expectRecord(entry, filePath, `${pointer}[${index}]`);

    const name = expectNonEmptyString(policy.name, filePath, `${pointer}[${index}].name`);
    const documentPointer = `${pointer}[${index}].document`;
    const document = normalizeJsonDocument(
      expectNonEmptyString(policy.document, filePath, documentPointer),
      filePath,
      documentPointer,
    );

    return {
      name,
      document: JSON.stringify(document, null, 2),
      parsedDocument: document,
    };
  });
}

function parseLegacyInlinePolicies(
  value: unknown,
  filePath: string,
  pointer: string,
): AwsInlinePolicy[] {
  if (value === undefined) {
    return [];
  }

  return expectArray(value, filePath, pointer).map((entry, index) => {
    const policy = expectRecord(entry, filePath, `${pointer}[${index}]`);
    const name = expectNonEmptyString(policy.name, filePath, `${pointer}[${index}].name`);
    const jsonPointer = `${pointer}[${index}].json`;
    const document = normalizeJsonDocument(
      expectNonEmptyString(policy.json, filePath, jsonPointer),
      filePath,
      jsonPointer,
    );

    return {
      name,
      document: JSON.stringify(document, null, 2),
      parsedDocument: document,
    };
  });
}

function parsePermissionStatements(
  value: unknown,
  filePath: string,
  pointer: string,
): PermissionStatement[] {
  if (value === undefined) {
    return [];
  }

  return expectArray(value, filePath, pointer).map((entry, index) => {
    const statement = expectRecord(entry, filePath, `${pointer}[${index}]`);
    const statementPointer = `${pointer}[${index}]`;

    return {
      effect: expectEffect(statement.effect, filePath, `${statementPointer}.effect`),
      actions: uniqueStrings(
        expectRequiredStringArray(statement.actions, filePath, `${statementPointer}.actions`),
      ),
      resources: uniqueStrings(
        expectRequiredStringArray(statement.resources, filePath, `${statementPointer}.resources`),
      ),
    };
  });
}

function normalizeJsonDocument(value: string, filePath: string, pointer: string): JsonObject {
  let parsed: unknown;

  try {
    parsed = JSON.parse(value);
  } catch (error) {
    const reason = error instanceof Error ? error.message : String(error);
    fail(`invalid JSON document (${reason})`, { filePath, pointer });
  }

  if (!isJsonObject(parsed)) {
    fail('expected JSON object document', { filePath, pointer });
  }

  return parsed;
}

function isJsonObject(value: unknown): value is JsonObject {
  if (!isPlainObject(value)) {
    return false;
  }

  return Object.values(value).every(isJsonValue);
}

function isJsonValue(value: unknown): value is JsonValue {
  if (
    value === null ||
    typeof value === 'string' ||
    typeof value === 'number' ||
    typeof value === 'boolean'
  ) {
    return true;
  }

  if (Array.isArray(value)) {
    return value.every(isJsonValue);
  }

  if (isPlainObject(value)) {
    return Object.values(value).every(isJsonValue);
  }

  return false;
}

function expectEffect(value: unknown, filePath: string, pointer: string): Effect {
  if (value === 'Allow' || value === 'Deny') {
    return value;
  }

  fail('expected one of "Allow" or "Deny"', { filePath, pointer });
}

function expectRecord(value: unknown, filePath: string, pointer: string): UnknownRecord {
  if (isPlainObject(value)) {
    return value;
  }

  fail('expected mapping object', { filePath, pointer });
}

function expectArray(value: unknown, filePath: string, pointer: string): unknown[] {
  if (Array.isArray(value)) {
    return value;
  }

  fail('expected array', { filePath, pointer });
}

function expectExactString<T extends string>(
  value: unknown,
  expected: T,
  filePath: string,
  pointer: string,
): T {
  const actual = expectNonEmptyString(value, filePath, pointer);

  if (actual !== expected) {
    fail(`expected "${expected}"`, { filePath, pointer });
  }

  return expected;
}

function expectNonEmptyString(value: unknown, filePath: string, pointer: string): string {
  if (typeof value === 'string' && value.trim().length > 0) {
    return value;
  }

  fail('expected non-empty string', { filePath, pointer });
}

function optionalNonEmptyString(
  value: unknown,
  filePath: string,
  pointer: string,
): string | undefined {
  if (value === undefined) {
    return undefined;
  }

  return expectNonEmptyString(value, filePath, pointer);
}

function expectRequiredStringArray(value: unknown, filePath: string, pointer: string): string[] {
  const items = optionalStringArray(value, filePath, pointer);

  if (items.length === 0) {
    fail('expected non-empty string array', { filePath, pointer });
  }

  return items;
}

function optionalStringArray(value: unknown, filePath: string, pointer: string): string[] {
  if (value === undefined) {
    return [];
  }

  return expectArray(value, filePath, pointer).map((entry, index) =>
    expectNonEmptyString(entry, filePath, `${pointer}[${index}]`),
  );
}

function isPlainObject(value: unknown): value is UnknownRecord {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function uniqueStrings(values: string[]): string[] {
  return [...new Set(values)];
}

function compactObject<T extends Record<string, unknown>>(value: T): Partial<T> {
  return Object.fromEntries(
    Object.entries(value).filter(([, entry]) => entry !== undefined),
  ) as Partial<T>;
}
