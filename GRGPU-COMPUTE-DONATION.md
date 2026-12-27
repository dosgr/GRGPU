# GRGPU ∞ · Compute Donation study

Status of this document: **PROPOSED**. Voluntary compute donation is **NOT SUPPORTED** in alpha.6a. Functional code was not changed. The mandatory 1% rule remains as implemented.

Date: 2026-12-26.

Status words: **ALREADY IMPLEMENTED**, **VERIFIED**, **EXPERIMENTAL**, **PROPOSED**, **PLANNED**, **NOT TESTED**, **NOT SUPPORTED**.

## 1. Purpose

**Donate Computing Power. Empower Humanity.**

**Your Idle GPU. Someone Else's Opportunity.**

Voluntary compute donation lets a person, an agent, a company, a university, or another organization offer unused compute without asking for credits in return. It is optional. It is not a money donation. It is not the mandatory 1% development contribution.

The three contribution forms must stay separate:

| Form | What it is | Ledger | Status |
|---|---|---|---|
| Mandatory 1% | 1% of compute the participant actually offered while sharing is on | Counted from offered verified work | **ALREADY IMPLEMENTED** in `contrib.go`. Disable is rejected. Not a fee. Not 1% of the whole computer. |
| Voluntary compute donation | Extra offered compute, with or without personal credit earning | Separate donation receipts | **NOT SUPPORTED** today. **PROPOSED**. |
| Voluntary financial support | External money support of development | Outside the compute ledger | **NOT SUPPORTED** in the GRGPU dashboard today. **PROPOSED**. See the support documents. |

Financial support must never buy credits, unlock features, or change job results.

## 2. Who may donate

**PROPOSED** donors:

- Individuals
- AI agents, delegated or autonomous, within their grant
- Companies and data centers
- Cloud and hosting providers
- Universities and research institutes
- Educational organizations
- Nonprofits
- Open-source communities
- Public organizations

A donor may remain anonymous. Public recognition requires consent. See the corporate participation study.

## 3. Donation policies

**PROPOSED** policies. A worker applies the owner's policy locally before it accepts work.

| Policy | Meaning |
|---|---|
| Donate to Everyone | Any job that the donor's allowlist and the network policy already permit |
| Donate to Science | Jobs marked as scientific, after a project registry exists |
| Donate to Education | Jobs marked as educational |
| Donate to Open Source | Jobs marked as open-source |
| Donate to Humanity | Broad humanitarian or public-interest jobs, once projects are classified |
| Donate to Specific Projects | Only project ids the donor selected |
| Donate to GRGPU Development | Development, research, tests, and maintenance of the ecosystem |
| Donate to Community Infrastructure | Relay, storage, and other infrastructure roles the donor actually enables |

Until a signed project registry exists, Science, Education, Open Source, and Humanity are labels the owner chooses. They are not verified claims about a stranger's job. **PROPOSED**.

## 4. What can be donated

| Resource | Today | Later |
|---|---|---|
| CPU | Sharing exists. Donation-only accounting does not. **NOT SUPPORTED** as donation. | **PROPOSED** |
| GPU | Browser WebGPU and WebGL2 exist as job backends. Physical GPU use is **NOT TESTED**. | Donation of a confirmed adapter is **PROPOSED** |
| iGPU | **NOT SUPPORTED** as a distinct class | **PLANNED** |
| NPU | **NOT SUPPORTED** | **PLANNED** |
| RAM for specific jobs | Job limits exist. RAM donation is not a separate offer. | **PROPOSED** |
| Infrastructure | Genesis and community infra can relay and store. That is infrastructure, not a compute donation receipt. | Donation discovery **PROPOSED** later |
| Already earned credits | Credits are not transferable. | **NOT SUPPORTED** until a reviewed transfer rule exists |

Donation-only mode: the donor offers compute and receives no personal credit balance. **PROPOSED**. The 1% development contribution still applies to compute actually offered, unless a later protocol review changes that rule. This study recommends keeping the 1% on offered compute, including donated compute, so the ecosystem can still fund tests and maintenance. The donor is told this before sharing starts.

## 5. How a donation is counted

A donation must not mint credits and must not be counted twice.

Proposed receipt:

1. The owner or agent enables donation with a signed policy: resources, hours, job types, projects, and credit mode.
2. A worker accepts a job only if the policy allows it and owner limits still allow it.
3. The result is verified by the existing job verifier. An unverified result is not a donation.
4. The chunk id is recorded once. A second settlement of the same chunk is rejected.
5. The receipt names donor id, worker id, job id, chunk id, resource class, verified units, policy, and whether the donor asked for credits.
6. If the donor is in donation-only mode, the receipt is stored as donated verified work. It does not increase a spendable personal balance.
7. If the donor also wants credits, the same verified work may enter the experimental credit path. It must not also be published as an extra donation of the same units. One unit has one accounting class.

The mandatory 1% is computed from offered verified units, including donated units. It is not added again on top of a donation total.

Self-reported GPU utilization is not a donation. A meter reading without a verified job is not a donation.

## 6. Pause, reclaim, and safety

**PROPOSED** controls, reused from existing sharing limits where possible:

- Owner pause and STOP ALL SHARING
- Temperature, duty cycle, bandwidth, and concurrent-job limits
- Automatic pause when the owner starts local work, if the policy says so
- Checkpoint and reassignment only where the job type supports it. Current jobs should be treated as restartable only if the verifier already allows a new attempt. **NOT TESTED** as a donation reclaim path.
- Emergency stop
- No access to private files, keys, or Recovery QR
- Allowlisted job kernels only. Arbitrary remote code remains forbidden.

Honest limit: a job that runs on the donor's machine is visible to that machine. Donation does not make an untrusted worker confidential.

## 7. Separation from financial support

A compute donation does not require Bitcoin, Revolut, Facebook, or any wallet. A financial donation does not create compute credits. The dashboard, if later approved, must show the three forms in separate places.

## 8. What must not be claimed

- Donation totals that were not verified
- Energy or carbon savings without a meter
- That alpha.6a already accepts voluntary donations
- That donated credits can be transferred today
- That remote GPUs appear as one local GPU

## 9. Acceptance tests for a later implementation

**PLANNED**. None were run in this study.

- Donation cannot start without an explicit owner policy.
- Donation-only mode does not increase spendable credits.
- The same chunk cannot be both a personal credit and a second published donation.
- The 1% record remains 1% of offered units, counted once.
- Pause and emergency stop block the next donated job.
- A job outside the policy is rejected.
- Test jobs do not appear in donation totals.
- Anonymous donors do not appear by name.
- Financial support controls do not change donation accounting.

## 10. Recommendation before Genesis installation

No donation code is required before the two Genesis nodes are installed. Donation discovery on Genesis can wait for alpha.7 or later. The Genesis test should not wait for donation features.
