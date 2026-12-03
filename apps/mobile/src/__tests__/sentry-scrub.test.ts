import type { ErrorEvent } from "@sentry/react-native";

import { redactText, scrubBreadcrumb, scrubEvent } from "@/observability/scrub";

const SESSION_TOKEN = "q3Zl7yX0bVv1oK9sQm2uR8tW4eH6aJ5cN0pL3dF7gT1"; // 43-char base64url
const TERMINAL_KEY = "a".repeat(64);
const QRIS =
  "00020101021126570011ID.DANA.WWW011893600915000000000102091000000000303UMI51440014ID.CO.QRIS.WWW0215ID10200000000000303UMI5204599953033605802ID5910TELOMOYO6007MALANG61056514163046B1A";

describe("redactText", () => {
  it("removes bearer tokens, session tokens and hex keys", () => {
    const text = redactText(
      `Authorization: Bearer ${SESSION_TOKEN} key=${TERMINAL_KEY}`,
    );
    expect(text).not.toContain(SESSION_TOKEN);
    expect(text).not.toContain(TERMINAL_KEY);
    expect(text).toContain("Bearer [redacted]");
  });

  it("removes QRIS payloads and phone numbers", () => {
    const text = redactText(
      `bind failed for ${QRIS} customer 0812-3456-7890 / +6281234567890`,
    );
    expect(text).not.toContain("0002010102");
    expect(text).not.toContain("3456");
    expect(text).toContain("[redacted-qris]");
    expect(text).toContain("[redacted-phone]");
  });

  it("keeps ULIDs, UUIDs and ordinary messages readable", () => {
    const text =
      "transaction 01ARZ3NDEKTSV4RRFFQ69G5FAV in 00000000-0000-4000-8000-000000000100 failed: 409";
    expect(redactText(text)).toBe(text);
  });
});

describe("scrubBreadcrumb", () => {
  it("drops query strings and bodies from HTTP breadcrumbs", () => {
    const crumb = scrubBreadcrumb({
      category: "fetch",
      data: {
        method: "GET",
        status_code: 200,
        url: "https://api.example.com/api/v1/transactions?search=TRX&token=abc",
        request_body: { password: "x" },
      },
    });
    expect(crumb?.data).toEqual({
      method: "GET",
      status_code: 200,
      url: "https://api.example.com/api/v1/transactions",
    });
  });

  it("keeps only the redacted message of console breadcrumbs", () => {
    const crumb = scrubBreadcrumb({
      category: "console",
      message: `session ${SESSION_TOKEN}`,
      data: { arguments: [{ token: SESSION_TOKEN }] },
    });
    expect(crumb?.data).toBeUndefined();
    expect(crumb?.message).toBe("session [redacted-secret]");
  });
});

describe("scrubEvent", () => {
  it("removes request headers and redacts exception values", () => {
    const event = scrubEvent({
      type: undefined,
      request: {
        url: "https://api.example.com/api/v1/sync/push?x=1",
        headers: { Authorization: `Bearer ${SESSION_TOKEN}` },
        cookies: { a: "b" },
        data: "body",
      },
      exception: {
        values: [{ type: "Error", value: `SQLITE: bind 081234567890 ${QRIS}` }],
      },
    } as ErrorEvent);
    expect(event.request?.headers).toBeUndefined();
    expect(event.request?.cookies).toBeUndefined();
    expect(event.request?.data).toBeUndefined();
    expect(event.request?.url).toBe("https://api.example.com/api/v1/sync/push");
    const value = event.exception?.values?.[0]?.value ?? "";
    expect(value).not.toContain("081234567890");
    expect(value).not.toContain(QRIS);
  });
});
