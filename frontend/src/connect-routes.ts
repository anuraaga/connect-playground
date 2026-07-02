import { type ConnectRouter } from "@connectrpc/connect";
import { FrontendService } from "@/gen/playground/frontend/v1/frontend_pb";
import { elizaClient } from "@/lib/server/clients";
import { requireStore } from "@/lib/server/context";

// The BFF serves its own FrontendService — the browser never talks to the Eliza
// or auth services directly. Each handler fans out to backend services and
// reshapes their responses into the UI's own contract; the API key rides along
// to Eliza via the AsyncLocalStorage propagation interceptor (see clients.ts).
export default (router: ConnectRouter) => {
  router.service(FrontendService, {
    // The auth interceptor has already resolved the caller into the request
    // store; project the auth service's Profile into the UI-shaped User.
    getSession() {
      const { profile } = requireStore();
      if (profile === undefined) {
        return { user: undefined };
      }
      return {
        user: {
          displayName: profile.displayName,
          avatar: profile.avatarUrl,
          tagline: profile.tagline,
        },
      };
    },
    // Send an empty name to Eliza: it resolves the caller's real name from the
    // propagated API key, not from anything the browser sent.
    async *greet() {
      for await (const res of elizaClient.introduce({ name: "" })) {
        yield { text: res.sentence };
      }
    },
    async *sendMessage(req) {
      for await (const res of elizaClient.tell({ sentence: req.text })) {
        yield { text: res.sentence };
      }
    },
  });
};
