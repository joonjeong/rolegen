import { readFileSync } from 'node:fs';
import { join } from 'node:path';

export function fixturePath(...segments: string[]): string {
  return join(process.cwd(), 'test', 'fixtures', ...segments);
}

export function readFixture(...segments: string[]): string {
  return readFileSync(fixturePath(...segments), 'utf8');
}
