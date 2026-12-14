import { onRequest as ____path___mjs_onRequest } from "/workspace/worker/functions/[[path]].mjs"

export const routes = [
    {
      routePath: "/:path*",
      mountPath: "/",
      method: "",
      middlewares: [],
      modules: [____path___mjs_onRequest],
    },
  ]