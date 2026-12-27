# GRGPU ∞ · Corporate and institutional participation

Status of this document: **PROPOSED**. Organization identity, fleet control, corporate donation agents, and contributor badges are **NOT SUPPORTED** in alpha.6a. Functional code was not changed.

Date: 2026-12-26.

## 1. Purpose

A company or institution should be able to offer unused compute through authorized agents and lightweight workers. The organization does not receive protocol control because its contribution is large. It does not need a specific AI provider. The global network stays decentralized. Fleet management may be centralized inside the organization.

**Computing Power for Humans & AI Agents.**

## 2. Organization identity

**PROPOSED**:

- An organization root key, separate from any employee root key
- Organization certificates for corporate and institutional agents
- Independent revocation of each agent
- Optional public profile, only with consent
- No access by a corporate agent to an employee's Recovery QR or private root key

Today there is human identity and device certificates. **ALREADY IMPLEMENTED**. Organization identity is **NOT SUPPORTED**.

## 3. Corporate and institutional donation agents

Example: a company with 100 GPUs offers unused capacity at night, or when its own jobs are idle. The agent follows the organization's policy. When the company needs the GPUs, donation pauses.

**PROPOSED** controls:

- Fleet inventory of servers and GPUs
- Scheduled donation windows
- Dynamic use of spare capacity
- Automatic pause when local demand returns
- Checkpoint and reassignment only where the job type supports it
- Limits: CPU, GPU utilization, temperature, power, bandwidth, concurrent jobs
- Allowed projects and job types
- Security policy of the organization
- Independent revoke of each corporate agent
- Headless workers on each server, without the graphical client

A corporate agent that only consumes compute needs a thin runtime or a gateway the organization operates. A corporate agent that offers GPUs needs a worker on those machines. MCP alone does not donate a GPU.

Hundreds or thousands of GPUs are a fleet problem. Genesis nodes route and store metadata. They do not run the GPUs and they do not need a GPU.

## 4. Centralization boundary

Allowed: one controller inside the company that talks to that company's workers.

Not allowed: a mandatory global Agent Gateway, a mandatory GRGPU cloud, or preferential scheduling because a donor is large.

Genesis remains reachable without that company controller. A worker that can speak the protocol can dial Genesis directly.

## 5. Verification of corporate contribution

The same rules as personal donation:

- Signed receipts
- Verified job results
- Chunk ids counted once
- No credit and no public total from self-reported utilization
- Test work kept out of public totals
- The mandatory 1% applies to compute the organization actually offered

A company dashboard may show internal telemetry for its own operators. Public numbers must come from verified receipts.

## 6. Recognition

**PROPOSED** categories, display only with consent:

- GRGPU Community Contributors
- GRGPU Compute Donors
- GRGPU Corporate Contributors
- GRGPU Institutional Contributors
- GRGPU Infrastructure Contributors
- GRGPU Genesis Contributors
- GRGPU Founding Partners
- GRGPU Research Partners
- GRGPU Open Source Partners
- GRGPU Sponsors & Supporters

Sponsors who give money are not the same list as compute donors. A money sponsor does not appear as a verified compute donor unless compute was actually verified.

Optional: public or anonymous participation, logos, website links, badges, certificates, history, supported projects, and export to PDF, JSON, CSV, and HTML, including CSR reports.

An embeddable badge must read a signed public receipt. It must not invent a number. It must not claim measured energy unless a meter exists. It must not publish a name or logo without consent.

## 7. Incentives that do not break the protocol

Possible reasons for companies, cloud providers, and research institutes:

- Use idle capacity
- Support science, education, or open source
- Receive a consented public record of verified contribution
- Pause immediately when they need the machines
- Keep internal policy and fleet control

Not offered: purchased credits, protocol veto, preferential global scheduling, or administrator rights from a compute grant.

## 8. Privacy

No organization data is published without consent. Anonymous participation must remain available. Badges and certificates show only what the organization agreed to publish.

## 9. Historical references

BOINC, World Community Grid, Folding@home, and SETI@home show volunteer pause, project choice, and public recognition. They also show the cost of a mandatory central scheduler. GRGPU should reuse the volunteer lessons and keep Genesis as a relay, not as a global job owner. Details and licenses are in `GRGPU-AGENT-ARCHITECTURE.md`.

## 10. Resource notes

A fleet controller can be a small headless process. Each GPU server needs a worker sized for the jobs it accepts. Genesis resource estimates stay those of a light relay: no GPU, no inference. Internet capacity of the two real Genesis nodes is **NOT TESTED**.

Headless operation on Linux servers is the corporate path. Docker is feasible and was not packaged in this study. Windows servers can run a worker later. That path is **NOT TESTED** for donation.

## 11. Acceptance tests for a later implementation

**PLANNED**:

- A corporate agent cannot grant more than the organization grant.
- Revoking one corporate agent leaves the others running.
- A worker pauses when the local policy says the GPUs are needed.
- A public badge shows zero until a verified receipt exists.
- An anonymous donor is absent from the public name list.
- Financial sponsorship does not appear as compute donation.
- A large donor cannot change Genesis routing rules.

## 12. Recommendation before Genesis installation

No corporate code is required before the two Genesis installs. Organization discovery and fleet roles can wait for alpha.8, after the delegated agent MVP.
