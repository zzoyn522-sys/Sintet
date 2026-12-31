import { linuxAlpha } from './linux-alpha.mjs';

const headers = {
  "Access-Control-Allow-Origin": "*",
  "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
  "Access-Control-Allow-Headers": "Content-Type",
  "X-Content-Type-Options": "nosniff",
  "Cache-Control": "public, max-age=60",
};
const betaHeaders = { ...headers, "Cache-Control": "no-store", Vary: "User-Agent" };
const betaHeadPath = "/beta/latest.json";
const betaRollbackPath = "/beta/rollback.json";
const legacyBetaUpdater = "Sintet-Updater/2.0.1.52";
const archiveKey = ".releases/public-beta/rollback-2.0.1.52.json";
const archiveSize = 483;
// Digest of the original, verified signed public 1.1.26 BETA manifest.
const archiveSHA = "e4ed1900bbbc56494c151f7dd7bfa22d74bc641a471cc97316daaa79c80df877";
const archiveAssetKey = "launcher/stable/Sintet-2.0.1.52.exe";
const archiveAssetSize = 39450112;

function missingBeta(request) {
  const options = { status: 404, headers: { ...betaHeaders, "Content-Type": "application/json; charset=utf-8" } };
  return new Response(request.method === "HEAD" ? null : JSON.stringify({ error: "No beta release published" }), options);
}

async function betaRollback(request, releases) {
  try {
    const object = await releases.get(archiveKey);
    if (!object || object.size !== archiveSize) return missingBeta(request);
    const manifest = await object.arrayBuffer();
    if (manifest.byteLength !== archiveSize) return missingBeta(request);
    const digest = await crypto.subtle.digest("SHA-256", manifest);
    const hex = Array.from(new Uint8Array(digest), byte => byte.toString(16).padStart(2, "0")).join("");
    if (hex !== archiveSHA) return missingBeta(request);
    const asset = await releases.head(archiveAssetKey);
    if (!asset || asset.size !== archiveAssetSize) return missingBeta(request);
    return new Response(request.method === "HEAD" ? null : manifest, {
      headers: { ...betaHeaders, "Content-Type": "application/json; charset=utf-8" },
    });
  } catch {
    return missingBeta(request);
  }
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    // The Linux namespace is completely isolated from Windows release objects.
    if (url.pathname.startsWith('/linux/')) return linuxAlpha(request, env.RELEASES);
    const betaRoute = url.pathname === betaHeadPath || url.pathname === betaRollbackPath;
    const routeHeaders = betaRoute ? betaHeaders : headers;
    if (request.method === "OPTIONS") return new Response(null, { headers: routeHeaders });
    if (request.method !== "GET" && request.method !== "HEAD") return new Response("Method not allowed", { status: 405, headers: routeHeaders });
    if (url.pathname === betaRollbackPath || (url.pathname === betaHeadPath && request.headers.get("User-Agent") === legacyBetaUpdater)) {
      return betaRollback(request, env.RELEASES);
    }
    if (url.pathname === "/test/folk/Sintet-Folk-Update.exe") {
      const object=await env.RELEASES.get("launcher/test/folk/Sintet-Folk-Update.exe");
      if(!object)return new Response("Not found",{status:404,headers});
      return new Response(request.method==="HEAD"?null:object.body,{headers:{...headers,"Cache-Control":"no-store","Content-Type":"application/vnd.microsoft.portable-executable","Content-Length":String(object.size),"Content-Disposition":"attachment; filename=Sintet-Folk-Update.exe","ETag":object.httpEtag}});
    }
    if (url.pathname === "/stable/latest.json" || url.pathname === "/stable/official.json" || url.pathname === betaHeadPath) {
      const object = await env.RELEASES.get("launcher"+url.pathname);
      if (!object) {
        if (betaRoute) return missingBeta(request);
        return Response.json({ error: "No stable release published" }, { status: 404, headers });
      }
      return new Response(request.method === "HEAD" ? null : object.body, {
        headers: { ...routeHeaders, "Content-Type": "application/json; charset=utf-8", "ETag": object.httpEtag },
      });
    }
    const match = url.pathname.match(/^\/stable\/(Sintet-[0-9]+\.[0-9]+\.[0-9]+(?:\.[0-9]+)?\.exe)$/);
    if (!match) return new Response("Not found", { status: 404, headers });
    const object = await env.RELEASES.get(`launcher/stable/${match[1]}`);
    if (!object) return new Response("Not found", { status: 404, headers });
    return new Response(request.method === "HEAD" ? null : object.body, {
      headers: { ...headers, "Content-Type": "application/vnd.microsoft.portable-executable", "Content-Length": String(object.size), "ETag": object.httpEtag },
    });
  },
};
