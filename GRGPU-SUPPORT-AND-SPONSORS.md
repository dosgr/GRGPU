# GRGPU ∞ · Support, sponsors, and technology services

Status of this document: **PROPOSED**. The GRGPU dashboard does not yet contain a support footer. Functional code was not changed. The official website was not changed. The PYTHAGORAS project was not changed.

Date: 2026-12-26.

## 1. What was studied

The public page https://pythagoras.dos.gr/ was read as a design and behavior template. The support destinations on that page are loaded from a public configuration file. Bitcoin, Revolut, and Facebook subscription are enabled there. PayPal is present and disabled.

Those destinations belong to the Pythagoras publication that was inspected. This study does **not** copy a Bitcoin address, a Revolut link, or a Facebook link into GRGPU. The owner must confirm, in a later approval, whether the same destinations are intended for GRGPU. No new address, account, or link was invented. No private key or wallet secret is included.

The Pythagoras page also has a discreet section **Αναζητάτε τεχνολογικές λύσεις;** and a sponsors section **Χορηγοί & Υποστηρικτές**. The technology text names professional services since 1996 and points to https://dos.gr/. GRGPU does not need a connection to dos.gr in order to run.

## 2. Proposed GRGPU footer

**PROPOSED**, after a later approval, at the bottom of the dashboard and, separately, on a future official site. The current research order does not authorize that implementation.

Place the block quietly at the end. Prefer a collapsed disclosure, as on Pythagoras. Do not use pop-ups, pressure messages, or required donation reminders. The application remains fully usable when the block is closed.

Greek and English. Light and dark.

### Support Creativity / Στήριξε τη δημιουργικότητα

Suggested text:

Support is entirely optional. Support GRGPU ∞ maintenance, research, development, and the creator's next free works.

English and Greek must say the same thing. The Greek wording requested for the application is:

Υποστηρίξτε προαιρετικά τη συντήρηση, την έρευνα, την ανάπτυξη του GRGPU ∞ και τις επόμενες δωρεάν δημιουργίες μου.

The block may later contain:

- Donate / Υποστήριξη
- Bitcoin (BTC): QR, verified address, copy button, and a clear note that this is external optional financial support
- Revolut: QR, verified link, open button, and a note that it is a one-time support
- Facebook subscription: QR, verified link, subscribe button, and a clear note that Facebook charges every month
- Sponsors & Supporters / Χορηγοί & Υποστηρικτές
- Room to add another support method later

Until the owner confirms destinations, the GRGPU footer must not show a payment address or payment link.

## 3. Sponsors and supporters

**PROPOSED**. Show a name, pseudonym, company name, logo, website, or contribution category only with consent. Empty categories stay hidden. There is no invented sponsor list.

Financial support gives no control of the project, the protocol, or the network. It does not unlock features, change performance, change results, grant compute priority, or allow credit purchase.

## 4. Technology solutions

**PROPOSED** discreet section:

Looking for Technology Solutions?

Professional technology solutions since 1996.

Television and Radio Streaming · Server management and optimization · Study and optimization of high-traffic websites and streaming · Technical support · Custom application and AI solution development.

Link: https://dos.gr/

Greek title: Αναζητάτε τεχνολογικές λύσεις;

Greek text, as requested:

Επαγγελματικές τεχνολογικές λύσεις από το 1996.

Τηλεοπτικό & Ραδιοφωνικό Streaming · Διαχείριση & βελτιστοποίηση διακομιστών · Μελέτη & βελτιστοποίηση ιστοτόπων και streaming υπερυψηλής επισκεψιμότητας · Τεχνική υποστήριξη · Ανάπτυξη εξατομικευμένων εφαρμογών & λύσεων AI.

No advertising trackers. No mandatory telemetry. No requirement to open dos.gr in order to use GRGPU.

## 5. Separation from compute

Voluntary financial donation is independent of:

- Mandatory 1% of offered compute
- Voluntary compute donation
- The experimental credit ledger

Accepting Bitcoin as an external optional donation does not make GRGPU a money network, a cryptocurrency, or a trading platform. Users are not required to hold a wallet. Mining is not allowed. No payment mechanism is added to the P2P protocol.

Required notice:

Support is entirely optional. GRGPU ∞ remains free, decentralized, and open source for everyone. Financial support helps maintenance, research, development, and new free applications, without affecting GRGPU operation or results.

Greek:

Η υποστήριξη είναι απολύτως προαιρετική. Το GRGPU ∞ παραμένει ελεύθερο, δωρεάν, αποκεντρωμένο και ανοικτού κώδικα για όλους. Η οικονομική υποστήριξή σας συμβάλλει στη συντήρηση, την έρευνα, την ανάπτυξη και τη δημιουργία νέων δωρεάν εφαρμογών, χωρίς να επηρεάζει τη λειτουργία ή τα αποτελέσματα του GRGPU.

## 6. Mockup

`GRGPU-AGENT-UI-MOCKUP.html` shows the proposed footer in Greek and English, light and dark. Payment destinations are intentionally absent. The mockup is not wired into the alpha.6a dashboard.

## 7. Acceptance tests for a later implementation

**PLANNED**:

- The application works fully with the support block closed.
- No donation dialog opens by itself.
- No Bitcoin address or payment link appears until the owner confirms destinations.
- Copy and open buttons, once destinations exist, do not change job results or credits.
- Greek and English both render.
- Light and dark both render.
- The technology section links to https://dos.gr/ and does not load a tracker.
- A sponsor appears only after consent.
- Compute donation totals do not include financial donations.

## 8. Recommendation before Genesis installation

No support footer is required before the two Genesis installs. Adding it later does not require a protocol change. Destination confirmation is an owner decision, not a Genesis prerequisite.
