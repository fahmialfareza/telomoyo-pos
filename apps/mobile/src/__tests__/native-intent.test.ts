import { redirectSystemPath } from "@/app/+native-intent";

describe("redirectSystemPath", () => {
  it("opens the guarded root route for a cold-start deep link", () => {
    expect(
      redirectSystemPath?.({
        path: "sewamotor:///transactions/01J00000000000000000000000/print?autoPrint=1",
        initial: true,
      }),
    ).toBe("/");
  });

  it("ignores external links that arrive while the app is running", () => {
    for (const path of [
      "sewamotor:///transactions/01J00000000000000000000000/print?autoPrint=1",
      "sewamotor:///transactions/01J00000000000000000000000/print-qris",
      "/print-failure?message=Hubungi%20nomor%20ini",
      "exp+telomoyo-pos://packages/abc/edit",
    ]) {
      expect(redirectSystemPath?.({ path, initial: false })).toBeNull();
    }
  });
});
