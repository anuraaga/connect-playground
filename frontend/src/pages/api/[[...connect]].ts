import { nextJsApiRouter } from "@connectrpc/connect-next";
import type { NextApiRequest, NextApiResponse } from "next";
import routes from "@/connect-routes";
import { authenticate } from "@/lib/server/auth-interceptor";
import { AUTH_HEADER, authStore } from "@/lib/server/context";

const { handler } = nextJsApiRouter({
  routes,
  // Authenticate every inbound RPC before it reaches a handler.
  interceptors: [authenticate],
});

// Wrap the whole Connect handler in the request-scoped auth store, seeded
// synchronously from the inbound header. Wrapping here (rather than inside an
// interceptor) guarantees the store stays active for the entire request,
// including while a server-streaming response is still being produced.
export default function connectHandler(req: NextApiRequest, res: NextApiResponse) {
  const apiKey = (req.headers[AUTH_HEADER] as string | undefined) ?? "";
  return authStore.run({ apiKey }, () => handler(req, res));
}

// Connect parses request bodies itself, so Next.js must not.
export const config = {
  api: {
    bodyParser: false,
  },
};
