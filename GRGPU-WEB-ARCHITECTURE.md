# GRGPU ∞ · Web Client architecture study

Status of this document: **PROPOSED**. No Web Client, Web Gateway, or Web Widget was implemented. Functional code was not changed. No domain was purchased. No website was installed. The two real Genesis nodes are not installed. Internet communication among Genesis nodes, Windows Test Nodes, and Cursor Cloud remains **NOT TESTED**.

Date of research: 2026-12-26. Code baseline: alpha.6a. The previous Agent Ecosystem study remains unchanged.

Status words: **ALREADY IMPLEMENTED**, **VERIFIED**, **EXPERIMENTAL**, **PROPOSED**, **PLANNED**, **NOT TESTED**, **NOT SUPPORTED**.

Browser support notes below were read from caniuse, the WebGPU implementation-status wiki, MDN, and libp2p documentation on 2026-12-26. They describe documented browser features. They are not GRGPU tests. This study did not run a new browser benchmark.

## 1. Verdict

A future visitor can join GRGPU from a browser without installing the desktop application. That path does not exist today.

What already exists:

- The desktop dashboard is already a local web UI, served by the Go client on `127.0.0.1`. **ALREADY IMPLEMENTED**. It is not a public Web Client. Closing the page does not stop the local node.
- WebGPU and WebGL2 Mandelbrot kernels run in `ui/worker.js`. **ALREADY IMPLEMENTED** as local browser backends of the desktop client. Physical GPU use remains unconfirmed in the owner's latest Test Center report. **NOT TESTED** as a public web contribution path.
- A service worker and web manifest already cache the local dashboard. **ALREADY IMPLEMENTED**. This is not a hosted PWA.
- Job types, verification, the experimental ledger, identity files, and the 1% rule live in the Go core. **ALREADY IMPLEMENTED**. The ledger is **EXPERIMENTAL**.
- Genesis listens with TLS 1.3 on TCP 7741. Health stays on `127.0.0.1:7742`. **ALREADY IMPLEMENTED**. A browser cannot open that raw TCP socket.

What does not exist:

- A public HTTPS Web Client, a Web Gateway, browser identity storage, guest mode, or a Web Widget. **NOT SUPPORTED**.
- Direct browser connection to the current Genesis port. **NOT SUPPORTED**.

Recommendation: install the two Genesis nodes for the alpha.6a Internet test without a Web Gateway and without a protocol change. A browser needs a later, optional gateway. That gateway can be added by an independent upgrade. It must not become a mandatory central service. The full Web Client must not delay the alpha.6a Internet tests.

**No Installation. No Borders.** applies only after explicit consent. Visiting a page must never start compute.

## 2. What can be reused

The current `ui/` directory is about 180 KB, including the QR library. The Go sources outside vendor are about 53 files. Those sizes are file measurements, not a performance result.

| Part | Reuse | Notes |
|---|---|---|
| Dashboard HTML, CSS, help, QR | High | Same visual language. The Web Client needs its own consent screens. |
| `worker.js` WebGPU and WebGL2 Mandelbrot | High | Already a fixed kernel. Network input does not supply shader source. |
| Job manifests and verification rules | High | Keep one verifier. The requester recomputes deterministic jobs. |
| Identity model | High | Same Ed25519 root, device certificate, recovery prefix. Storage changes. |
| Experimental ledger rules | High | Same reserve, verify, settle, duplicate chunk rejection. Browser is not the ledger authority. |
| Genesis TLS mesh | High | Keep TCP 7741 for native nodes. Add a bridge later. |
| go-libp2p TCP client | Partial | The current client dials TCP only. Browser libp2p cannot dial raw TCP. |
| Entire Go binary compiled to WebAssembly | Low | The binary uses local files, process control, gopsutil, TCP listeners, and OS services. A full WASM port would be a second runtime without a strong reason. |

Do not create a second independent core. Keep Go as the native core and the source of job and ledger rules. Use JavaScript for the browser UI, workers, WebGPU, WebGL2, and browser transports. A later small WASM module is acceptable for a pure kernel or a shared verifier, if a measurement shows it is worth the extra build. That measurement was not made in this study.

Common UI between desktop and web is possible because the desktop UI is already HTML. Common identity and credits are possible if the browser holds a device key and the desktop root signs that device. The root private key must not be required in the browser.

### 2.1 Jobs

| Job | Browser today | Native client |
|---|---|---|
| Mandelbrot WebGPU / WebGL2 | Kernel exists inside the desktop dashboard | **ALREADY IMPLEMENTED** |
| Mandelbrot CPU | Not a public web path. A JavaScript or WASM CPU kernel is **PROPOSED**. | **ALREADY IMPLEMENTED** |
| matrix, montecarlo | Go CPU only today | **ALREADY IMPLEMENTED** |
| image resize, convert, compress, batch | Go only today. Browser image APIs could do some of this later. **NOT TESTED**. | **ALREADY IMPLEMENTED** |
| audio convert, analyze | Go only today | **ALREADY IMPLEMENTED** |

A browser can later execute the kernels that have a browser implementation and a matching verifier. Native client remains required for headless service, tray or background operation after the window closes, GPU backends that browsers do not expose, TestLab developer control, and any job that needs local files outside the browser sandbox.

## 3. Browser technologies

| Technology | Documented browser status on 2026-12-26 | GRGPU use |
|---|---|---|
| WebAssembly | Widely available | Optional later kernel. Not required for the Mandelbrot GPU path. |
| WASM SIMD | Baseline, about 96.75% on caniuse | Optional speedup. **NOT TESTED** in GRGPU. |
| WASM threads | Baseline, needs cross-origin isolation | Optional. Do not require it for the first MVP. |
| Web Workers | Widely available | Required so compute does not freeze the page. Already used by the desktop dashboard. |
| SharedArrayBuffer | Widely available only with COOP and COEP | Needed only if threads or shared WASM memory are used. |
| WebGPU | Chrome and Edge from 113 on several desktops. Safari from 26 on current Apple systems. Firefox partial: Windows and Apple silicon Mac in the status read for this study. Linux Chrome depends on hardware. Firefox Linux and Firefox Android were not enabled by default in that status page. | Reuse `worker.js`. Always keep a CPU fallback. |
| WebGL2 | Broad, older fallback | Already implemented as a fallback kernel. |
| WebRTC | Widely available | Later browser-to-browser or browser-to-native data path. Needs signaling. |
| Secure WebSockets | Widely available on HTTPS pages | Best first bridge from browser to an optional gateway. |
| WebTransport | Baseline since March 2026, including Safari 26.4, according to caniuse and MDN | Optional later. Not required for the first gateway. |
| Web Crypto | Widely available in secure contexts | Ed25519 support must be tested per browser before identity ships. **NOT TESTED** here. |
| IndexedDB | Widely available | Non-extractable or wrapped device keys, with the limits in section 6. |
| OPFS | Widely available, secure context | Job scratch files. Cleared when the user clears site data. |
| Service workers and PWA | Need HTTPS, except localhost | Cache the static app. Never cache private keys in a shared cache without a separate design. |
| libp2p in the browser | js-libp2p documents WebSockets, WebTransport, and WebRTC. TCP is not available in browsers. | Optional later. The first gateway can be a simpler WSS job bridge. |

HTTPS and a secure context are required for the useful browser APIs. A public Web Client cannot be an HTTP-only page.

COOP and COEP are required only if the design uses SharedArrayBuffer or WASM threads. They also restrict third-party embeds. A widget on another website should therefore use an iframe to the GRGPU origin, not a script that demands cross-origin isolation on the host page.

CORS applies to gateway HTTP APIs. A gateway must allow only the approved Web Client origins. Content Security Policy should forbid inline third-party script and unexpected connections.

This study made no native-versus-browser timing measurement. Any speed ratio would be an invention. The honest statement is qualitative: a native Go worker can keep running after the window closes, can use more of the machine under owner policy, and is not paused by tab throttling. A browser worker is easier to start and easier for the browser to suspend. WebGPU may be fast for the existing Mandelbrot kernel, but physical-adapter confirmation and a public-web measurement are still **NOT TESTED**.

## 4. Browser and device compatibility

These rows are capability notes. None of them is a GRGPU Web Client test.

| Target | Expected first path | Main limit |
|---|---|---|
| Windows, Chrome or Edge | CPU worker, WebGPU where the adapter works | Background tabs are throttled. |
| Windows, Firefox | CPU worker. WebGPU is documented on Windows Firefox in the status read here. | **NOT TESTED** with GRGPU. |
| Linux, Chrome | CPU worker. WebGPU depends on GPU and driver. | Same physical-GPU uncertainty as today. |
| Linux, Firefox | CPU worker. WebGPU was not enabled by default in the status read here. | Use WebGL2 or CPU. |
| macOS, Chrome or Safari 26+ | CPU and, where documented, WebGPU | Safari before the documented version has no WebGPU. |
| Android, Chrome | CPU worker. WebGPU only on devices Chrome accepts. | Battery, heat, and tab suspension. |
| Android, Firefox | CPU worker | WebGPU was not the default in the status read here. |
| iOS and iPadOS, Safari 26+ | Short CPU or WebGPU session after consent | The browser can suspend a background tab. A locked phone is not a reliable donor. |
| Chromebook | Chrome path, similar to desktop Chrome | Device policy may block WebGPU or workers. **NOT TESTED**. |
| Tablets and phones | Same engines as the browser on that OS | Small memory, heat, and short sessions. |
| PWA | Same as the browser, after install by the user | Still sandboxed. Not a native service. |

A visitor who never installed GRGPU can later open the page, read the consent text, and choose not to share. That visit must leave sharing off.

## 5. Connecting a browser to the current network

The current Genesis speaks TLS 1.3 on TCP 7741. The current desktop client speaks libp2p over TCP. Browsers cannot dial either socket directly. libp2p documentation states that browsers cannot use raw TCP or QUIC transports.

```mermaid
flowchart LR
  Browser[Web Client]
  Widget[Optional widget iframe]
  Static[Static HTTPS site]
  GW[Optional Web Gateway]
  G1[Genesis TCP 7741]
  G2[Genesis TCP 7741]
  Native[Desktop or headless client]
  Browser --> Static
  Widget --> Browser
  Browser -->|WSS 443| GW
  GW -->|TLS 1.3| G1
  Native -->|TLS 1.3| G1
  G1 --- G2
```

| Option | Fit | Status |
|---|---|---|
| WebSocket gateway | Best first bridge. Browser opens WSS. Gateway speaks the existing mesh or a narrow job API. | **PROPOSED** |
| WebRTC gateway | Useful later for direct browser data paths. Still needs signaling. | **PROPOSED** later |
| WebTransport gateway | Documented in current browsers. Extra server support. | **PLANNED** after WSS works |
| Browser libp2p | Possible with js-libp2p and a WSS or WebRTC listener on the Go side. Current GRGPU does not listen that way. | **PROPOSED**, not required for MVP |
| Native-to-web protocol bridge | The gateway translates browser messages into existing job and relay messages. | **PROPOSED** |
| Browser-to-browser P2P | Possible with WebRTC after signaling. Many networks will fail and fall back to relay. | **NOT TESTED** |
| Browser-to-native P2P | Same WebRTC limit. Native node still needs a browser-compatible path. | **NOT TESTED** |
| Browser-to-Genesis | Only through a gateway. Genesis itself should keep TCP 7741. | **PROPOSED** |
| Browser-to-agent | Later, through the same gateway or a local agent runtime. | **PLANNED** |
| HTTPS reverse proxy on 443 | Suitable for the static site and for WSS. Must not publish health or management. | **PROPOSED** |
| Independent Web Gateway nodes | Preferred. A community can run one. Genesis does not have to. | **PROPOSED** |

HTTPS 443 can terminate on a reverse proxy in front of the static files and in front of a gateway WSS port. The Genesis health endpoint must stay on localhost. The developer API must stay on loopback. A proxy must not forward those ports.

An existing Genesis can gain web connectivity later without reinstalling the mesh: run a separate gateway process on the same host or on another host, upgrade that process alone, and leave TCP 7741 unchanged. Putting WSS inside the Genesis binary is optional and should stay off by default so the relay stays light.

There must be no mandatory central Web Gateway. A browser needs some reachable gateway, but that gateway may be run by the project, by a community, or by the visitor's own organization. If every gateway is down, native clients can still use TCP 7741.

## 6. Identity and recovery

**PROPOSED** browser identity uses the same model as the desktop client:

- Root key stays on the user's desktop or offline recovery copy whenever the user already has one.
- The Web Client creates a device key.
- The desktop signs a device certificate after Device Pairing.
- Recovery QR stays `grgpu-recovery-v1` and is shown only in a deliberate recovery flow.
- Agent Pairing stays a different QR prefix, as in the agent study.
- Credits, if later enabled for the web device, use the same experimental ledger. The current credits are not transferable and have no cash value.

A browser cannot protect a key the way a locked native file with OS permissions can. IndexedDB and OPFS are origin storage. Script on that origin can use the key. XSS, a malicious extension, or a compromised page script can steal or misuse it. Clearing site data, private browsing, and some mobile cleanup delete the key. The user must be told that the Recovery QR, kept offline, is the recovery path.

Private browsing should not offer a lasting identity. Guest mode is the honest default there.

The safe way to attach a Web Client to an existing desktop identity is pairing: the desktop shows a short-lived code or QR, the browser creates a device key, and the desktop signs that device. The browser never receives the root private key. Email, username, password, and a central account are not required.

Web Crypto Ed25519 support must be checked on the browsers in the MVP before this design is implemented. That check is **NOT TESTED** in this study.

## 7. Visitor mode and donation

**PROPOSED** modes, all off until the visitor chooses:

- Guest Mode: temporary key, no lasting profile
- Temporary Identity
- Donation-only Mode
- Earn Credits Mode, only after identity and verified work
- Compute Consumer Mode
- Science, Open Source, and Education donation modes

A visitor may offer CPU or GPU for a chosen time without wanting credits.

Verification stays the same as today: allowlisted job, verified result, chunk id counted once. A guest identity is cheap to create, so guest work must not mint credits. Donation receipts may count verified guest work for a consented public project total. They must not become a spendable balance. Converting a temporary identity to a permanent one may attach already verified receipts to the new device only after the visitor proves control of the temporary key. Unverified work is discarded. No credits are created by the conversion itself.

Sybil resistance for open guest donation is incomplete. Rate limits, job verification, and no free credit mint are the available controls. They do not make unlimited anonymous identities safe for earning credits.

The mandatory 1% applies only to compute the visitor chose to offer.

## 8. Consent and resource controls

Sharing starts off. No job for someone else starts without a prior explicit consent screen.

The visitor may choose a CPU target, a GPU target, worker count, a RAM budget, a duration, allowed job types, pause, and immediate stop. "Only when idle" may be offered only as a best effort. A browser cannot reliably see whole-machine idle state, temperature, or battery on every platform.

The UI must not present a CPU or GPU percentage as a hard guarantee. The current desktop UI already says that duty cycle does not guarantee a GPU percentage. The Web Client must say the same.

The browser may throttle a background tab, suspend the page, lose the GPU context, close the tab, or drop the network. An unfinished job is not a completed contribution. The existing recovery idea applies: the job can be reassigned, and only a verified result counts. A closed tab stops that visitor's work.

Hidden compute, cryptojacking, mining, and automatic start on page visit are forbidden.

## 9. Hosting

The Web Client frontend can be a static site. The current UI is already static files plus a local API. A public build would replace the local API with the gateway API.

Possible static hosts, none of them approved or installed by this study: GitHub Pages, Apache, Nginx, cPanel hosting, a CDN, object storage, and community mirrors. Each public host needs HTTPS for the browser features above. GitHub Pages can serve static files over HTTPS. It cannot run the Genesis mesh or the ledger.

Keep two costs separate:

- Static frontend: HTML, CSS, JavaScript, about the size of today's UI plus a gateway client. Bandwidth is the first page load and later updates. A CDN or mirror can serve this.
- Connection services: Web Gateway, Genesis relay, discovery, storage, and ledger. These hold connections and job data. They cost CPU, RAM, and bandwidth in proportion to active sessions and job size, not in proportion to the static page size.

Planning estimates, not measurements:

| Concurrent visitors | Static frontend | Gateway and relay |
|---|---|---|
| 100 | One small static host or mirror is enough | One small gateway process, if each visitor is idle or briefly active |
| 1,000 | CDN or several mirrors | Gateway connection limits and job bandwidth dominate |
| 10,000 | Static hosting is still the easy part | Several gateways, strict rate limits, and job size caps |
| 100,000 | Static files can be mirrored | This is a relay and storage capacity problem. Two Genesis nodes are not that capacity plan. |

Current infrastructure defaults are a small test envelope: 64 peers, 128 connections, 32 relay jobs, 1 MiB messages, 4 MiB/s. Those defaults cannot be treated as a 100,000-visitor design. Internet capacity of the two real Genesis nodes is **NOT TESTED**.

Direct P2P can reduce gateway bandwidth when WebRTC succeeds. It does not remove the need for signaling, relay fallback, or verification. Job inputs and results remain the main bandwidth cost.

A static host needs little CPU and RAM. A gateway needs enough memory for its connection limit and enough bandwidth for job payloads. Exact numbers require a later measurement.

## 10. Native client and Web Client

| Topic | Desktop Client | Web Client |
|---|---|---|
| Install | Native application | Page or optional PWA |
| Network | libp2p TCP and Genesis TLS 7741 | HTTPS site plus WSS or later WebRTC, through a gateway |
| Background work | Can continue after the window closes | Stops or throttles when the tab is closed or suspended |
| GPU | WebGPU and WebGL2 today, other backends planned | Same browser backends only |
| Keys | Files on the local machine | Origin storage, weaker against XSS and site-data deletion |
| Headless server | Yes | No |
| Best use | Long sharing, recovery, developer tools | Easy visit, short donation, later light consumer use |

## 11. Risks

| Risk | Why it matters | Proposed control |
|---|---|---|
| Cryptojacking | A page or widget could compute without consent | Sharing off by default. No auto-start. Widget cannot start compute on the host page. |
| XSS | Script can use a browser key and submit jobs | Strict CSP, no root key in the browser, short device grants |
| Malicious extension | Can read page memory | State the limit. Do not claim browser storage equals native key storage. |
| Site data deletion | Identity and unfinished jobs disappear | Recovery QR kept offline. Jobs reassigned. |
| Guest Sybil | Many temporary identities | No credits for guest mode. Verify results. Rate-limit. |
| Tab close | Work stops mid-job | Reassign. Count only verified results. |
| Gateway centralization | One gateway becomes a required control point | Optional gateways. Native TCP path remains. |
| Health exposure | A reverse proxy could publish localhost health | Proxy only the static site and the gateway port |
| False GPU claim | Adapter name is not proof of a physical GPU | Keep the current unconfirmed-adapter warning |
| Credit minting | Browser self-report | Same verifier and duplicate chunk rule as the native client |

## 12. Smallest safe Web MVP

Only after the alpha.6a Internet test, and only with a new approval:

1. Static HTTPS page, sharing off by default.
2. Explicit consent, pause, and stop.
3. Guest donation of one verified CPU job, with no credits.
4. One optional WSS gateway that does not expose health or management.
5. Desktop pairing later, before any web credit balance.
6. No widget, no WebTransport requirement, no WASM thread requirement, and no public claim of browser support until those browsers are tested.

## 13. Updated roadmap

1. Finish the pending alpha.6a Windows checks that the owner separately approves.
2. Install the two Genesis nodes and run the real Internet test. No Web Gateway required.
3. Decide the production registry key before official distribution.
4. alpha.7 remains the agent MVP from the previous study, unless the owner reorders it.
5. After that, a Web Client MVP: static page, consent, guest donation, one optional gateway.
6. Then desktop pairing, shared credits, PWA install, and browser consumer jobs.
7. Then the Web Widget, extra gateways, WebRTC, and optional WebTransport.
8. Corporate widgets and public badges stay later, and only with consent and verified receipts.

The Web Client can follow agents or precede them. It should not precede the Genesis Internet test.

## 14. Changes before Genesis installation

No Web Client change is required before the two Genesis installs.

Keep:

- TCP 7741 as the Genesis mesh port
- health on localhost
- no public management API
- protocol `0.6a` until a reviewed later version exists

Do not add a web port, a reverse proxy, or a registry field as a condition of the first Genesis test.

Can wait for a later version: Web Client, Web Gateway, WSS on 443, WebRTC, WebTransport, browser identity, guest mode, widget, PWA hosting, and any WASM build.

## 15. Acceptance tests for a later implementation

**PLANNED**. None were run as Web Client tests in this study.

- Opening the page does not start compute.
- Refusing consent leaves sharing off.
- Stop ends the worker.
- Closing the tab stops that browser's work.
- A guest result that fails verification earns nothing and is not counted as a donation.
- A duplicate chunk is not counted twice.
- The page never asks for the desktop root private key.
- Device pairing does not accept a Recovery QR as a device grant.
- The gateway rejects an unexpected Origin.
- A reverse proxy does not publish `/health` or the developer API.
- CPU and GPU controls are labeled as targets, not guarantees.
- Greek and English, light and dark, work on a phone-width layout.
- A widget iframe cannot start compute before consent inside the GRGPU origin.

## 16. Answers needed before the Genesis decision

The two Genesis nodes can be installed for the alpha.6a Internet test without a Web Client change. The remaining conditions are the ones already stated in the agent study: owner custody of the registry seed, treating the Cursor Cloud key as a test key, real addresses only after the servers exist, and no firewall change until the owner chooses.

A future browser needs an optional gateway. That gateway does not have to exist before the first Genesis test, and it does not have to run on the Genesis nodes.
