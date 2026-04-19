export type ErrorDetails = {
  filePath?: string;
  pointer?: string;
};

export class RolegenError extends Error {
  readonly details: ErrorDetails;

  constructor(message: string, details: ErrorDetails = {}) {
    super(formatRolegenMessage(message, details));
    this.name = 'RolegenError';
    this.details = details;
  }
}

export function toErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  return String(error);
}

export function fail(message: string, details: ErrorDetails = {}): never {
  throw new RolegenError(message, details);
}

function formatRolegenMessage(message: string, details: ErrorDetails): string {
  const segments = [details.filePath, details.pointer].filter(
    (segment): segment is string => segment !== undefined && segment.length > 0,
  );

  if (segments.length === 0) {
    return message;
  }

  return `${segments.join(': ')}: ${message}`;
}
