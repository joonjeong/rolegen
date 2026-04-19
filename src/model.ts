export const SPEC_API_VERSION = 'rolegen/v1beta1';
export const ROLE_API_VERSION = 'rolegen/v1alpha1';
export const DEFAULT_SAML_AUDIENCE = 'https://signin.aws.amazon.com/saml';

export type Effect = 'Allow' | 'Deny';
export type Target = 'aws';
export type AwsTrustType = 'saml';

export type JsonValue =
  | string
  | number
  | boolean
  | null
  | JsonValue[]
  | {
      [key: string]: JsonValue;
    };

export type JsonObject = {
  [key: string]: JsonValue;
};

export type RoleIdentity = {
  function: string;
  project?: string;
};

export type Assignments = {
  users: string[];
};

export type PermissionStatement = {
  effect: Effect;
  actions: string[];
  resources: string[];
};

export type AwsTrust = {
  type: AwsTrustType;
  audience: string;
  principalArn?: string;
};

export type AwsInlinePolicy = {
  name: string;
  document: string;
  parsedDocument: JsonObject;
};

export type AwsRoleSpec = {
  sourcePath: string;
  apiVersion: typeof SPEC_API_VERSION;
  kind: 'RoleSpec';
  metadata: {
    name: string;
  };
  spec: {
    target: Target;
    role: RoleIdentity;
    assignments: Assignments;
    aws: {
      trust: AwsTrust;
      managedPolicies: string[];
      bundleRefs: string[];
      inlinePolicies: AwsInlinePolicy[];
    };
  };
};

export type AwsPermissionBundle = {
  sourcePath: string;
  apiVersion: typeof SPEC_API_VERSION;
  kind: 'PermissionBundle';
  metadata: {
    name: string;
  };
  spec: {
    target: Target;
    aws: {
      includes: string[];
      permissions: PermissionStatement[];
    };
  };
};

export type ResolvedBundle = {
  name: string;
  includes: string[];
  permissions: PermissionStatement[];
};

export type CanonicalRolePlan = {
  name: string;
  target: Target;
  role: RoleIdentity;
  assignments: Assignments;
  managedPolicies: string[];
  bundleRefs: string[];
  resolvedBundles: ResolvedBundle[];
  inlinePolicies: AwsInlinePolicy[];
  trust: AwsTrust;
};

export type LegacyAwsManifest = {
  sourcePath: string;
  name: string;
  user: string[];
  awsManagedIamPolicies: string[];
  predefinedPolicies: string[];
  inlinePolicies: AwsInlinePolicy[];
};
