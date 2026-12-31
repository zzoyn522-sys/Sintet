import test from "node:test";
import assert from "node:assert/strict";
import { generateKeyPairSync, sign, createHash } from "node:crypto";
import { createLinuxAlphaHandler } from "./linux-alpha.mjs";
import worker from "./index.mjs";

const keys = generateKeyPairSync("ed25519");
const hex = keys.publicKey.export({format:"der",type:"spki"}).subarray(-32).toString("hex");
const handler = createLinuxAlphaHandler(hex);
const version = "1.1.28-alpha10";
const prefix = "launcher/linux/alpha/";
const root = "/linux/alpha/";
const name = "Sintet-" + version + "-linux-x86_64.tar.gz";
const bytes = Buffer.from("test binary not a real package");
const payload = {
 schema:1,platform:"linux",arch:"amd64",channel:"alpha",version,
 url:"https://sintet-updates.zzoyn522.workers.dev"+root+name,
 size:bytes.length,sha256:createHash("sha256").update(bytes).digest("hex"),
};
function manifest(p = payload) {
 const raw = Buffer.from(JSON.stringify(p));
 return Buffer.from(JSON.stringify({ payload:raw.toString("base64"),signature:sign(null,raw,keys.privateKey).toString("base64") }));
}
function fixture() {
 const values = new Map([[prefix+"latest.json",manifest()],[prefix+name,bytes]]);
 const reads = [];
 const bucket = {
  get(key) {reads.push(["GET",key]); const b=values.get(key);return b && {size:b.length,body:b,arrayBuffer:async()=>Uint8Array.from(b).buffer}},
  head(key){reads.push(["HEAD",key]);const b=values.get(key);return b && {size:b.length}},
 };
 const fetch = (path,method="GET")=>handler(new Request("https://test.local"+path,{method}),bucket);
 return { values,reads,fetch,bucket };
}
test("valid signed Linux Alpha head binds exact immutable asset; HEAD no body",async()=>{
 const {fetch,reads}=fixture();
 let r=await fetch(root+"latest.json");assert.equal(r.status,200);assert.equal(r.headers.get("cache-control"),"no-store");
 assert.ok(Buffer.from(await r.arrayBuffer()).equals(manifest()));assert.deepEqual(reads,[["GET",prefix+"latest.json"],["HEAD",prefix+name]]);
 r=await fetch(root+name);assert.equal(r.status,200);assert.equal(r.headers.get("Content-Type"),"application/gzip");assert.ok(Buffer.from(await r.arrayBuffer()).equals(bytes));
 for(const path of [root+"latest.json",root+name]){
  const head=await fetch(path,"HEAD");assert.equal(head.status,200);assert.equal(await head.text(),"");
 }
});
test("invalid metadata, missing or mismatched asset, bad signature fail closed",async()=>{
 for(const p of [{...payload,platform:"windows"},{...payload,arch:"arm64"},{...payload,channel:"stable"},{...payload,schema:2},{...payload,version:"1.1.28-alpha08"},{...payload,size:bytes.length+1},{...payload,url:payload.url+"?test"},{...payload,url:"https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-2.0.1.57.exe"},{...payload,sha256:"bad"}]){
  const {fetch,values}=fixture();values.set(prefix+"latest.json",manifest(p));assert.equal((await fetch(root+"latest.json")).status,404);
 }
 const {fetch,values}=fixture();values.delete(prefix+name);assert.equal((await fetch(root+"latest.json")).status,404);
 values.set(prefix+name,bytes);const env=JSON.parse(manifest());env.signature=Buffer.alloc(64).toString("base64");values.set(prefix+"latest.json",Buffer.from(JSON.stringify(env)));
 assert.equal((await fetch(root+"latest.json")).status,404);
});
test("Linux namespace cannot access other release objects or write anything",async()=>{
 const {fetch,reads}=fixture();
 for(const path of ["/stable/latest.json","/beta/rollback.json","/linux/stable/latest.json","/linux/alpha/rollback.json",
 "/linux/alpha/%53intet-1.1.28-alpha10-linux-x86_64.tar.gz","/linux/alpha/Sintet-1.1.28-alpha10-linux-aarch64.tar.gz",
 "/linux/alpha/Sintet-2.0.1.57.exe",root+"anything.json"]) assert.equal((await fetch(path)).status,404);
 for(const method of ["POST","PUT","DELETE","PATCH","OPTIONS"]) assert.equal((await fetch(root+"latest.json",method)).status,method==="OPTIONS"?200:405);
 assert.deepEqual(reads,[]);
 const {bucket}=fixture();assert.equal((await worker.fetch(new Request("https://test.local/linux/arm64/latest.json"),{RELEASES:bucket})).status,404);
});
