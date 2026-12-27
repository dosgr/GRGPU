# GRGPU ∞ · v0.1.0-alpha.6d

[Current architecture / Τρέχουσα αρχιτεκτονική](docs/alpha6d/Technical.md) · [Guide / Οδηγίες](docs/alpha6d/Guide.md) · [Windows](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md)

## Historical reference / Ιστορικά στοιχεία

# GRGPU ∞ · DIRECT SHARING · v0.1.0-alpha.5b

| Term | Meaning |
|---|---|
| GRGPU Peer ID | Identity of one device. Verify through another trusted channel before granting access. |
| Swarm ID | Short label for the shared private group. It cannot grant membership or authorize work. |
| Short connection code | Temporary lookup when both parties can reach the same Rendezvous. |
| Full invitation | Private single-use pairing link such as `grgpu://invite/…`. Carries temporary secret and routing details. |
| Station card | Private infrastructure access such as `grgpu://station/…`. Neither group membership nor a compute grant. |
| Direct | Peers exchange data without a relay. |
| Rendezvous, Relay, Bundle | Peer discovery, forwarding an encrypted stream, or both roles in one Station. |



On a trusted LAN try the full invitation procedure below first. Check local access and avoid guest Wi-Fi with client isolation. Automatic discovery cannot enroll a stranger. Issue one invitation per new member. A direct connection can take priority even with a Station online.



**In the tested setup, B hosted the Relay and imported its own Station card as well.** This workaround succeeded on alpha.4 and alpha.5b. It establishes neither a universal requirement nor a code defect. **Station Online only confirms that this client reaches that infrastructure. It does not confirm pairing or peer connectivity.**

### 1. On B, the infrastructure host

1. Open GRGPU → Infrastructure Center → Host private infrastructure. Choose bundle, a fixed TCP port such as 49917 and the reachable external address with port. Replace the illustrative `relay.example.org:49917` with your own authorized endpoint.
2. Verify permitted inbound TCP access. Behind NAT use an existing reachable route or approved forwarding from the external port to the Station's internal IP and port. Keep firewalls enabled. Restrict access to approved participants where possible.
3. For Windows under VirtualBox NAT on Linux check VM Settings → Network → NAT adapter → Advanced → Port Forwarding. Example TCP rule uses the intended host interface, host port 49917, guest private IP and guest port 49917. Check hosting-provider filters, Linux and Windows separately. A second upstream NAT needs its own route. Do not expose the loopback management interface.
4. UPnP and NAT-PMP require consent. Client port mapping and Station port mapping are distinct options. Under CGNAT or double NAT, mapping the nearest router alone may be insufficient. Use an approved reachable private Relay. STUN observation does not open a port.
5. Start hosting. Copy the complete Station card and transmit it privately. Check saved cards. Remove all clears active entries too. Use it only after privately preserving the ones you still need.
6. On B itself paste the new card into the import field and press Add cards. Reopen Infrastructure Center and confirm Online.

### 2. On A

Open Infrastructure Center, review obsolete entries, paste the exact same card and press Add cards. Verify Online and independently confirm the card's origin. If previously paired peers reconnect automatically, skip issuing a new invitation.

### 3. Pair and verify

Choose Connection code, a lifetime and the intended recipient ID where possible. Avoid starting a second host when one is already active. Create and privately send the ID and full invitation. Keep the issuer running. On the other PC choose Connect, enter the ID and paste just the code in its field without clipboard labels. Press Connect. After restart check the same Swarm ID and the other peer on each PC. For the reported topology look for Relay · E2E. Direct is a working route but does not demonstrate Relay use.



1. On A select CPU, GPU — WebGPU or GPU — WebGL2. Set duty, thermal cap, assumed W and daily Wh budget. A 50% duty setting controls pacing and cannot guarantee utilization. The Wh estimate tracks provider work per UTC day. Missing temperature readings block computation when a thermal cap is active.
2. Review previous grants before Start. Start and confirm. Keep the GPU window open. In Peer permissions verify B, select Grant, the matching backend and a short duration such as 15 minutes. Apply. Legacy both covers CPU and WebGPU only. Use webgl2 or the explicit three-engine scope for WebGL2.
3. On B select New job, the specific engine and A as provider. Try 512 × 512 at 256 iterations. Submit. Inspect incoming work on A, outgoing work on B, 16/16 verified tiles and PNG output. B recomputes every 32-row tile on CPU before assembly and needs no GPU. Remote swarm may mix engines. Hybrid adds a local CPU lane.
4. Pause suspends supply. Resume reprobes a browser worker. Stop ends supply but does not revoke all grants. Revoke or block separately. Requester jobs have separate controls. Stop the Station separately when finished.

[Manual](MANUAL.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
