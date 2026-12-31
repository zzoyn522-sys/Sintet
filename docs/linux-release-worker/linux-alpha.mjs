// Read-only Cloudflare Worker route. All objects live under launcher/linux/alpha.
// No Windows feed, rollback or asset route is ever used for this namespace.
const root = "/linux/alpha/";
const origin = "https://sintet-updates.zzoyn522.workers.dev";
const keyPrefix = "launcher" + root;
const publicReleaseKey = "6465d83b4eece79f1bae8ef11c302271f9c79683c4b3cf38f5a2e5c8fa5ae99f";
const versionPattern = /^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-alpha([1-9][0-9]{0,8})$/;
const hexPattern = /^[a-f0-9]{64}$/;
const namePattern = /^Sintet-((?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})-alpha[1-9][0-9]{0,8})-linux-x86_64\.tar\.gz$/;
const cap = 350 * 1024 * 1024;
const headers = {
  "Access-Control-Allow-Origin": "*",
  "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
  "Access-Control-Allow-Headers": "Content-Type",
  "X-Content-Type-Options": "nosniff",
  "Cache-Control": "no-store",
};

function missing(request) {
  return new Response(request.method === "HEAD" ? null : JSON.stringify({error:"No Linux Alpha release published"}), {
    status:404, headers:{...headers,"Content-Type":"application/json; charset=utf-8"},
  });
}
const decode64 = s => {
  if (typeof s !== "string" || !/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(s)) throw Error("invalid encoding");
  return Uint8Array.from(atob(s), a => a.charCodeAt(0));
};
const nameFor = v => "Sintet-" + v + "-linux-x86_64.tar.gz";
function valid(p) {
  return p && p.schema === 1 && p.platform === "linux" && p.arch === "amd64" && p.channel === "alpha" &&
    typeof p.version === "string" && versionPattern.test(p.version) && p.url === origin + root + nameFor(p.version) &&
    typeof p.sha256 === "string" && hexPattern.test(p.sha256) &&
    Number.isSafeInteger(p.size) && p.size > 0 && p.size <= cap &&
    (p.notes === undefined || Array.isArray(p.notes) && p.notes.length <= 32 &&
      p.notes.every(n => typeof n === "string" && new TextEncoder().encode(n).length <= 512));
}
export function createLinuxAlphaHandler(pubkeyHex = publicReleaseKey) {
  if(!hexPattern.test(pubkeyHex)) throw Error("invalid Linux Alpha public key");
  const publicKey = Uint8Array.from(pubkeyHex.match(/../g), s => parseInt(s,16));
  return async function handle(request, releases) {
    if(request.method === "OPTIONS") return new Response(null,{headers});
    if(request.method !== "GET" && request.method !== "HEAD") return new Response("Method not allowed",{status:405,headers});
    try {
      const path = new URL(request.url).pathname;
      if(path === root+"latest.json") {
        const object = await releases.get(keyPrefix+"latest.json");
        if(!object || object.size <= 0 || object.size > 64 * 1024) return missing(request);
        const manifest = await object.arrayBuffer();
        if(manifest.byteLength !== object.size) return missing(request);
        const envelope = JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(manifest));
        const raw = decode64(envelope.payload), signature = decode64(envelope.signature);
        if(signature.length !== 64) return missing(request);
        const key = await crypto.subtle.importKey("raw",publicKey,{name:"Ed25519"},false,["verify"]);
        if(!(await crypto.subtle.verify("Ed25519",key,signature,raw))) return missing(request);
        const p = JSON.parse(new TextDecoder("utf-8",{fatal:true}).decode(raw));
        if(!valid(p)) return missing(request);
        const asset = await releases.head(keyPrefix+nameFor(p.version));
        if(!asset || asset.size !== p.size) return missing(request);
        return new Response(request.method==="HEAD"?null:manifest,{
          headers:{...headers,"Content-Type":"application/json; charset=utf-8","Content-Length":String(manifest.byteLength)},
        });
      }
      const name = path.startsWith(root) ? path.slice(root.length) : "";
      if(!namePattern.test(name)) return missing(request);
      const object = request.method==="HEAD"?await releases.head(keyPrefix+name):await releases.get(keyPrefix+name);
      if(!object || !Number.isSafeInteger(object.size) || object.size<1 || object.size>cap) return missing(request);
      return new Response(request.method==="HEAD"?null:object.body,{
        headers:{...headers,"Content-Type":"application/gzip","Content-Length":String(object.size),"Content-Disposition":'attachment; filename="'+name+'"'},
      });
    } catch {return missing(request)}
  };
}
export const linuxAlpha=createLinuxAlphaHandler();
