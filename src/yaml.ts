import { parseDocument, stringify } from 'yaml';

import { RolegenError } from './errors.js';
import { readTextFile } from './fs.js';

export function parseYamlFile(filePath: string): unknown {
  const source = readTextFile(filePath);
  const document = parseDocument(source, {
    uniqueKeys: true,
  });

  if (document.errors.length > 0) {
    throw new RolegenError(document.errors[0].message, { filePath });
  }

  return document.toJS();
}

export function stringifyYaml(value: unknown): string {
  return `${stringify(value, {
    blockQuote: 'literal',
    indent: 2,
    lineWidth: 0,
  }).trimEnd()}\n`;
}
