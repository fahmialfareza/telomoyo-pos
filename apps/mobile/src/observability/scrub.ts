import type { Breadcrumb, ErrorEvent } from "@sentry/react-native";

/**
 * Crash reports leave the device, so they must not carry credentials or
 * customer data. No current code path logs these, but an unexpected error
 * message (for example a SQLite error echoing bound parameters) or a future
 * console call could. These scrubbers are the last line before Sentry.
 */
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

const REDACTIONS: [RegExp, (match: string) => string][] = [
  // Authorization headers and bearer tokens.
  [/\bBearer\s+[A-Za-z0-9._~+/=-]+/gi, () => "Bearer [redacted]"],
  // QRIS payloads: EMV header 000201 up to the CRC tag 6304 and its 4 hex digits.
  [/\b000201[\s\S]*?6304[0-9A-Fa-f]{4}/g, () => "[redacted-qris]"],
  // Long opaque secrets: 43-char base64url session tokens, 64-char hex keys.
  // ULIDs (26 chars) and dashed UUIDs stay readable for debugging.
  [
    /[A-Za-z0-9_-]{32,}/g,
    (match) => (UUID.test(match) ? match : "[redacted-secret]"),
  ],
  // Indonesian phone numbers (+62 / 62 / 08 prefixes).
  [/(?:\+62|\b62|\b0)8[0-9][0-9 -]{6,12}[0-9]/g, () => "[redacted-phone]"],
];

export function redactText(value: string): string {
  return REDACTIONS.reduce(
    (text, [pattern, replace]) => text.replace(pattern, replace),
    value,
  );
}

function stripQuery(url: unknown): unknown {
  return typeof url === "string" ? url.replace(/[?#].*$/, "") : url;
}

export function scrubBreadcrumb(breadcrumb: Breadcrumb): Breadcrumb | null {
  const next: Breadcrumb = { ...breadcrumb };
  if (typeof next.message === "string") next.message = redactText(next.message);
  if ((next.category === "fetch" || next.category === "xhr") && next.data) {
    // Keep method, status and path; drop query strings and bodies.
    next.data = {
      method: next.data.method,
      status_code: next.data.status_code,
      url: stripQuery(next.data.url),
    };
  } else if (next.category === "console") {
    // Console arguments can hold arbitrary objects; keep only the message.
    delete next.data;
  }
  return next;
}

export function scrubEvent(event: ErrorEvent): ErrorEvent {
  const next: ErrorEvent = { ...event };
  if (next.request) {
    const request = { ...next.request };
    if (typeof request.url === "string") {
      request.url = stripQuery(request.url) as string;
    }
    delete request.headers;
    delete request.cookies;
    delete request.data;
    delete request.query_string;
    next.request = request;
  }
  if (typeof next.message === "string") next.message = redactText(next.message);
  if (next.exception?.values) {
    next.exception = {
      ...next.exception,
      values: next.exception.values.map((value) =>
        typeof value.value === "string"
          ? { ...value, value: redactText(value.value) }
          : value,
      ),
    };
  }
  if (next.breadcrumbs) {
    next.breadcrumbs = next.breadcrumbs
      .map((breadcrumb) => scrubBreadcrumb(breadcrumb))
      .filter((breadcrumb): breadcrumb is Breadcrumb => breadcrumb !== null);
  }
  return next;
}
