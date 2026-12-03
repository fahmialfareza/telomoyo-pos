import type { NativeIntent } from "expo-router";

/**
 * The POS has no legitimate inbound deep links, but expo-router exposes every
 * file route to the exported activity's `sewamotor://` intent filter. Without
 * this filter, another app or a web link could open a route with parameters,
 * for example `transactions/<id>/print?autoPrint=1`, and trigger a print and a
 * signed print-attempt record with no tap from the cashier.
 *
 * Every system-delivered URL is therefore discarded. A cold start opens the
 * root route, where the normal auth and tenant guards decide where to go. A
 * URL arriving while the app is running leaves the current screen unchanged.
 * In-app navigation does not pass through this hook.
 */
export const redirectSystemPath: NativeIntent["redirectSystemPath"] = ({
  initial,
}) => (initial ? "/" : null);
