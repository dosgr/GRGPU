# GRGPU ∞ · Web Widget study

Status of this document: **PROPOSED**. The Web Widget is **NOT SUPPORTED**. Functional code was not changed. No website was modified. No domain was purchased.

Date: 2026-12-26.

The widget depends on the future Web Client and on an optional Web Gateway. Those are also **NOT SUPPORTED** today. See `GRGPU-WEB-ARCHITECTURE.md`.

## 1. Purpose

A university, company, open-source project, or other site owner may later offer a visitor an optional way to donate idle compute.

Example labels:

- Donate Computing Power
- Support Science
- Support Open Source
- Join GRGPU
- Donate Your Idle GPU
- Compute for Humanity

The visitor's compute starts only after explicit consent inside the GRGPU experience. A site owner must not be able to turn on a visitor's CPU or GPU by embedding a script.

**Your Idle GPU. Someone Else's Opportunity.**

## 2. Recommended embed

**PROPOSED** order of preference:

1. A link or button that opens the GRGPU Web Client. This is the safest first form.
2. An iframe whose `src` is the GRGPU origin. Consent, keys, and workers stay on that origin.
3. A Web Component that only renders the button and opens the iframe or the GRGPU page.
4. A WordPress block that inserts the same iframe or button.
5. A small Website SDK that does the same, with no compute in the host page.

A script that runs workers on the host origin is rejected for the first design. The host page would then share an origin with the compute code, and a compromised host page could start work or read widget state.

Cross-origin messages use `postMessage` with an exact origin check. The widget may tell the host page that the visitor closed the panel, or that a consented donation session started or stopped. It must not send private keys, Recovery QR contents, or job inputs to the host page.

The iframe must not be allowed to navigate the host page. The host page must not be allowed to script the iframe.

## 3. Consent

The embedded panel starts with sharing off.

The visitor sees:

- which site offered the widget
- which project or donation policy will receive verified work
- CPU or GPU choice
- duration
- a clear statement that visiting the host page did nothing
- Stop

If the visitor closes the panel, compute stops.

The host site cannot pass a parameter that means "start immediately".

## 4. Verified donation per project

A widget donation uses the same receipt rules as the compute donation study:

- allowlisted job
- verified result
- chunk id counted once
- no credit mint from unverified work
- guest mode earns no spendable credits
- the mandatory 1% applies only to compute the visitor chose to offer

Public project totals are optional and require the visitor's consent to be named. Anonymous donation stays available.

A corporate donation agent may later publish a project id that a widget can name. The agent still cannot start compute on a visitor's browser.

## 5. Optional statistics

A site may later show a verified total for its project. The number must come from signed receipts. The widget must not invent a visitor count, a GPU percentage, or an energy saving.

## 6. Security

| Threat | Control |
|---|---|
| Host page starts compute | No worker on the host origin. No auto-start parameter. |
| Host page reads keys | Keys stay on the GRGPU origin. |
| Clickjacking | The consent controls live in the iframe. A later implementation should refuse to run consent inside a nested unexpected frame. |
| Fake widget | The iframe URL is a known GRGPU origin chosen by the site owner. This study does not approve a domain. |
| Tracking | No advertising tracker. The host page learns only the small status messages the visitor's session already implies. |
| Third-party cookies | Not required. |

## 7. What the widget is not

The widget is not a native client, not a Genesis node, and not a payment form. It does not install software. It does not require an account. It does not give the host site protocol control.

## 8. MVP

The widget waits until the Web Client MVP has consent, stop, and verified guest donation. A first widget can be only a button that opens that page. The iframe comes after the page itself has passed the consent tests.

## 9. Acceptance tests for a later implementation

**PLANNED**:

- Loading the host page does not start a worker.
- The host page cannot read the iframe's storage.
- A start message from the host origin is ignored.
- Closing the iframe stops compute.
- A failed verification does not increase the project total.
- Greek and English labels both render.
- No payment destination appears in the widget.

## 10. Before Genesis installation

No widget work is required before the two Genesis nodes are installed.
