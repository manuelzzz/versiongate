export type UpdateAction = 'continue' | 'optional' | 'required';

export interface LatestRelease {
  version: string;
  build_number: number;
}

export interface UpdateCheckResponse {
  action: UpdateAction;
  latest_release?: LatestRelease;
}

export class VersionGateError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = 'VersionGateError';
    this.status = status;
    this.code = code;
  }
}

export interface CheckUpdateParams {
  baseUrl: string;
  applicationIdentifier: string;
  version: string;
  buildNumber?: number;
  timeoutMs?: number;
}

export async function checkUpdate({
  baseUrl,
  applicationIdentifier,
  version,
  buildNumber,
  timeoutMs = 5000,
}: CheckUpdateParams): Promise<UpdateCheckResponse> {
  const url = new URL('/update-check', baseUrl);
  url.searchParams.set('application_identifier', applicationIdentifier);
  url.searchParams.set('version', version);
  if (buildNumber !== undefined) {
    url.searchParams.set('build_number', String(buildNumber));
  }

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);

  try {
    const response = await fetch(url.toString(), {
      method: 'GET',
      signal: controller.signal,
    });

    if (response.ok) {
      return (await response.json()) as UpdateCheckResponse;
    }

    let code = `http_${response.status}`;
    let message = response.statusText || 'Request failed';
    try {
      const body = (await response.json()) as {
        error?: { code?: string; message?: string };
      };
      if (body.error?.code) code = body.error.code;
      if (body.error?.message) message = body.error.message;
    } catch {
      // Keep fallback status code and message for non-JSON responses.
    }

    throw new VersionGateError(response.status, code, message);
  } finally {
    clearTimeout(timer);
  }
}
