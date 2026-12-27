// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
const cacheName="genesis-0.1.0-alpha.6d-frontend7"
self.addEventListener("install",e=>e.waitUntil(caches.open(cacheName).then(c=>c.addAll(["/","/app.js","/gpu.js","/worker.js","/qr.js","/jsQR.js","/extra.js","/network.js","/alpha6.js","/explorer.js","/support.js","/help.html","/help.js","/app.css","/mark.svg","/app.webmanifest","/support/qr/bitcoin.png","/support/qr/revolut.png","/support/qr/facebook.png","/support/logos/bitcoin.svg","/support/logos/revolut.png","/support/logos/facebook.svg"]))))
self.addEventListener("fetch",e=>{if(e.request.method==="GET"&&new URL(e.request.url).origin===location.origin&&!new URL(e.request.url).pathname.startsWith("/api/"))e.respondWith(fetch(e.request).catch(()=>caches.match(e.request)))})
