import { run } from './cli.js';
import { toErrorMessage } from './errors.js';

try {
  const exitCode = run(process.argv.slice(2));
  process.exit(exitCode);
} catch (error) {
  process.stderr.write(`${toErrorMessage(error)}\n`);
  process.exit(1);
}
