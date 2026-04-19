import { resolve } from 'node:path';

import { RolegenError, fail } from './errors.js';
import { writeTextFile } from './fs.js';
import { migrateLegacyAwsManifest } from './migrate.js';
import { planAwsRole } from './planner.js';
import { renderRoleYaml } from './render-role.js';
import { renderTerraform } from './render-terraform.js';
import {
  loadLegacyAwsManifest,
  loadPermissionBundle,
  loadRoleSpec,
  renderRoleSpecYaml,
} from './spec.js';

type ParsedArguments = {
  positionals: string[];
  flags: Map<string, string[]>;
};

export function run(argv: string[]): number {
  if (argv.length === 0 || argv.includes('--help')) {
    writeOutput(getHelpText());
    return 0;
  }

  const [command, ...rest] = argv;

  if (command === 'render') {
    return handleRender(rest);
  }

  if (command === 'migrate') {
    return handleMigrate(rest);
  }

  throw new RolegenError(`unknown command "${command}"`);
}

function handleRender(argv: string[]): number {
  const [subcommand, ...rest] = argv;
  const parsed = parseArguments(rest);
  const specPath = resolve(requireSingleFlag(parsed, '--spec'));
  const bundlePaths = requireRepeatedFlag(parsed, '--bundle').map((value) => resolve(value));
  const outputPath = optionalSingleFlag(parsed, '--out');
  const roleSpec = loadRoleSpec(specPath);
  const bundles = bundlePaths.map((bundlePath) => loadPermissionBundle(bundlePath));
  const plan = planAwsRole(roleSpec, bundles);

  let output: string;

  if (subcommand === 'role') {
    output = renderRoleYaml(plan);
  } else if (subcommand === 'terraform') {
    output = renderTerraform(plan);
  } else {
    fail('expected "role" or "terraform" after "render"');
  }

  emitOutput(output, outputPath);
  return 0;
}

function handleMigrate(argv: string[]): number {
  const [subcommand, ...rest] = argv;

  if (subcommand !== 'aws-legacy') {
    fail('expected "aws-legacy" after "migrate"');
  }

  const parsed = parseArguments(rest);
  const inputPath = resolve(requireSingleFlag(parsed, '--input'));
  const outputPath = optionalSingleFlag(parsed, '--out');
  const legacyManifest = loadLegacyAwsManifest(inputPath);
  const roleSpec = migrateLegacyAwsManifest(legacyManifest);
  const output = renderRoleSpecYaml(roleSpec);

  emitOutput(output, outputPath);
  return 0;
}

function parseArguments(argv: string[]): ParsedArguments {
  const positionals: string[] = [];
  const flags = new Map<string, string[]>();

  for (let index = 0; index < argv.length; index += 1) {
    const token = argv[index];

    if (!token.startsWith('--')) {
      positionals.push(token);
      continue;
    }

    const value = argv[index + 1];

    if (value === undefined || value.startsWith('--')) {
      fail(`missing value for ${token}`);
    }

    const existing = flags.get(token) ?? [];
    existing.push(value);
    flags.set(token, existing);
    index += 1;
  }

  if (positionals.length > 0) {
    fail(`unexpected positional arguments: ${positionals.join(', ')}`);
  }

  return {
    positionals,
    flags,
  };
}

function requireSingleFlag(parsed: ParsedArguments, flagName: string): string {
  const values = parsed.flags.get(flagName) ?? [];

  if (values.length !== 1) {
    fail(`expected exactly one ${flagName}`);
  }

  return values[0];
}

function requireRepeatedFlag(parsed: ParsedArguments, flagName: string): string[] {
  return parsed.flags.get(flagName) ?? [];
}

function optionalSingleFlag(parsed: ParsedArguments, flagName: string): string | undefined {
  const values = parsed.flags.get(flagName) ?? [];

  if (values.length > 1) {
    fail(`expected at most one ${flagName}`);
  }

  return values[0];
}

function emitOutput(output: string, outputPath?: string): void {
  if (outputPath === undefined) {
    writeOutput(output);
    return;
  }

  writeTextFile(resolve(outputPath), output);
}

function writeOutput(output: string): void {
  process.stdout.write(output);
}

function getHelpText(): string {
  return [
    'rolegen',
    '',
    'Commands:',
    '  render role --spec <file> [--bundle <file> ...] [--out <file>]',
    '  render terraform --spec <file> [--bundle <file> ...] [--out <file>]',
    '  migrate aws-legacy --input <file> [--out <file>]',
    '',
  ].join('\n');
}
