# GRGPU ∞ · Συνολική αρχιτεκτονική

Ημερομηνία κατάστασης: 2026-12-26. Έκδοση σε εξέλιξη: `0.1.0-alpha.6b`. Πρωτόκολλο: `0.6a`. Δεν είναι σταθερή έκδοση.

Αυτό είναι το τρέχον συνολικό κείμενο αρχιτεκτονικής. Διατηρεί τις εγκεκριμένες μελέτες και ξεχωρίζει τι έχει υλοποιηθεί, τι είναι μόνο μελέτη, και τι πρέπει να γίνει πριν εγκατασταθούν οι δύο πραγματικοί Genesis Nodes.

Η ιστορική προδιαγραφή `GRGPU-MASTER-ARCHITECTURE-SPECIFICATION.md` μένει ως αναφορά μεγάλης διάρκειας μέχρι τη Stable 1.0. Η δημοσιευμένη alpha.5b, το tag και τα release assets της μένουν ανέπαφα.

Λέξεις κατάστασης: **ALREADY IMPLEMENTED**, **VERIFIED**, **EXPERIMENTAL**, **PROPOSED**, **PLANNED**, **NOT TESTED**, **NOT SUPPORTED**.

## 1. Τρέχουσα προτεραιότητα

Ολοκλήρωση και σταθεροποίηση της alpha.6a, ώστε αμέσως μετά να εγκατασταθούν οι δύο πραγματικοί Genesis και να ξεκινήσουν οι δοκιμές μέσω Internet.

Σε αυτή τη φάση δεν υλοποιούνται:

- Agent Ecosystem
- Web Client
- Web Widget
- Εταιρική δωρεά υπολογιστικής ισχύος

Οι μελέτες εγκρίθηκαν ως βάση μελλοντικής ανάπτυξης. Δεν είναι τρέχων κώδικας.

## 2. Εγκεκριμένες μελέτες, διατηρημένες

| Μελέτη | Αρχεία | Κατάσταση |
|---|---|---|
| Οικοσύστημα agents | `GRGPU-AGENT-ARCHITECTURE.md`, `GRGPU-AGENT-ARCHITECTURE.el.md`, `GRGPU-AGENT-UI-MOCKUP.html` | PROPOSED |
| Δωρεά υπολογιστικής ισχύος | `GRGPU-COMPUTE-DONATION.md`, `GRGPU-COMPUTE-DONATION.el.md` | PROPOSED |
| Εταιρική συμμετοχή | `GRGPU-CORPORATE-PARTICIPATION.md`, `GRGPU-CORPORATE-PARTICIPATION.el.md` | PROPOSED |
| Χορηγοί και υποστηρικτές | `GRGPU-SUPPORT-AND-SPONSORS.md`, `GRGPU-SUPPORT-AND-SPONSORS.el.md` | PROPOSED |
| Web Client | `GRGPU-WEB-ARCHITECTURE.md`, `GRGPU-WEB-ARCHITECTURE.el.md`, `GRGPU-WEB-UI-MOCKUP.html` | PROPOSED |
| Web Widget | `GRGPU-WEB-WIDGET.md`, `GRGPU-WEB-WIDGET.el.md` | PROPOSED |

Συμπεράσματα που ισχύουν για την επόμενη εγκατάσταση:

- Οι δύο Genesis μπορούν να εγκατασταθούν για τη δοκιμή Internet της alpha.6a χωρίς Web Client και χωρίς περιβάλλον agents.
- Ο browser δεν ανοίγει το Genesis TLS 1.3 στην TCP 7741. Ένα μελλοντικό Web Gateway, αν κατασκευαστεί, μένει προαιρετικό και δεν γίνεται υποχρεωτική κεντρική υπηρεσία.
- Agents, cloud controllers και εταιρικοί δότες δεν μπορούν να χρησιμοποιήσουν το σημερινό stdio MCP ή το loopback developer API ως δημόσια διεπαφή.
- Ο διαμοιρασμός μένει κλειστός μέχρι ο κάτοχος του υπολογιστή να τον επιτρέψει ρητά.
- Τα credits μένουν πειραματικά, μη μεταβιβάσιμα και χωρίς χρηματική αξία. Το υποχρεωτικό 1% αφορά μόνο την ισχύ που προσφέρει ο χρήστης όσο μοιράζεται.

## 3. Τι είναι ήδη η alpha.6a

Ένα Go binary, το `grgpu`, εξυπηρετεί τον desktop client και τους ρόλους υποδομής.

| Μέρος | Κατάσταση |
|---|---|
| Desktop dashboard στο `127.0.0.1` | ALREADY IMPLEMENTED |
| Τοπικό API με token συνεδρίας και έλεγχο Origin | ALREADY IMPLEMENTED |
| Ταυτότητα και ένα Recovery QR ανά ταυτότητα | ALREADY IMPLEMENTED |
| Εργασίες Mandelbrot, Monte Carlo, εικόνα, ήχος, πίνακες | ALREADY IMPLEMENTED, ορισμένες EXPERIMENTAL |
| Μηχανές CPU, WebGPU, WebGL2 | ALREADY IMPLEMENTED. Η φυσική GPU μένει ανεπιβεβαίωτη μέχρι τη δοκιμή σε πραγματικό hardware |
| Genesis mesh, TLS 1.3, TCP 7741 | ALREADY IMPLEMENTED. Η πραγματική διαδρομή Internet είναι NOT TESTED |
| Health στο `127.0.0.1:7742` | ALREADY IMPLEMENTED |
| UDP 7743 μόνο για τοπικό beacon | ALREADY IMPLEMENTED |
| Ανανέωση υπογεγραμμένου registry | ALREADY IMPLEMENTED. Το ενσωματωμένο registry είναι άδειο |
| Developer pairing, remote TestLab, stdio MCP | ALREADY IMPLEMENTED για την ιδιωτική δοκιμή |
| Πειραματικά credits και υποχρεωτικό 1% όσο υπάρχει διαμοιρασμός | EXPERIMENTAL |
| Windows x64 portable client | Χτίστηκε. Η εκτέλεση αυτού του νέου build από τον δημιουργό είναι NOT TESTED εδώ |
| Linux x64 πακέτο υποδομής | Χτίστηκε και ξεκίνησε ως τοπική διεργασία. Η εγκατάσταση σε πραγματικό server είναι NOT TESTED |

Οι Genesis του ίδιου χειριστή βοηθούν relay, discovery, αποθήκευση και συγχρονισμό. Δεν είναι ανεξάρτητοι Byzantine validators.

## 4. Σταθεροποίηση alpha.6a σε αυτό το build

Εγκρίθηκαν και υλοποιήθηκαν:

1. Η Διακοπή δοκιμών ανακαλεί τις τοπικές εξουσιοδοτήσεις και στέλνει υπογεγραμμένη με MAC διακοπή στους απομακρυσμένους Test Nodes που απαντούν. Το dashboard ζητά επιβεβαίωση και μετά δείχνει το αποτέλεσμα.
2. Η ανάκτηση δέχεται επικόλληση, αρχείο PNG και drag and drop. Ένα Developer Pairing απορρίπτεται ως Recovery.
3. Η βοήθεια ανοίγει στη γλώσσα του dashboard.
4. Το Developer Pairing γίνεται δεκτό από το dashboard με επικόλληση, PNG ή drag and drop. Το token δεν εμφανίζεται.
5. Το όνομα adapter του browser αναφέρεται ως `name-reported`. Το UI λέει ότι η φυσική GPU δεν έχει επιβεβαιωθεί. Ο έλεγχος pixel δεν θεωρείται απόδειξη φυσικού adapter.
6. Οι προηγούμενες διορθώσεις μένουν καλυμμένες από τα Go regression tests.
7. Ο Windows client και η Linux υποδομή χτίζονται από την ίδια πηγή και το ίδιο πρωτόκολλο. Η εκτέλεση στα Windows είναι χωριστή εκκρεμής δοκιμή.
8. Υπάρχει ασφαλής διαδικασία για μεταγενέστερες δοκιμές Recovery και απομακρυσμένου TestLab από τον δημιουργό.
9. Υπάρχει ασφαλής διαδικασία για μελλοντικό production registry authority key υπό τον αποκλειστικό έλεγχο του δημιουργού.

Η απομακρυσμένη διακοπή απαιτεί το MAC της εξουσιοδότησης. Διακοπή χωρίς εξουσιοδότηση απορρίπτεται. Αν ένας απομακρυσμένος κόμβος δεν απαντήσει, η εξουσιοδότησή του μένει μέχρι να λάβει τη διακοπή ή να λήξει. Το dashboard το αναφέρει.

## 5. Εμπιστοσύνη και κλειδιά

Το τρέχον ενσωματωμένο δημόσιο κλειδί registry authority είναι:

`214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`

Αυτό είναι το υπάρχον δοκιμαστικό authority για την ιδιωτική δοκιμή Genesis. Το ιδιωτικό seed μένει εκτός σύνδεσης, εκτός repository και εκτός πακέτου των servers.

Μελλοντικό production authority key δημιουργείται μόνο από τον δημιουργό, εκτός σύνδεσης, και μόνο όταν αποφασίσει να αντικαταστήσει το δοκιμαστικό authority. Βλέπε `GRGPU-PRODUCTION-REGISTRY-KEY.el.md`.

Το Recovery QR είναι το μόνο μέσο ανάκτησης ταυτότητας. Όποιος το έχει ελέγχει την ταυτότητα. Δεν επικολλάται σε συνομιλία, logs, tickets ή screenshots που φεύγουν από τον υπολογιστή του δημιουργού.

## 6. Όριο δικτύου για την επόμενη εγκατάσταση

Όταν ο δημιουργός εγκρίνει αργότερα την εγκατάσταση:

- Η TCP 7741 είναι η μόνη θύρα που χρειάζονται οι Genesis από το Internet.
- Η TCP 7742 μένει στο localhost.
- Το UDP 7743 είναι μόνο για το τοπικό δίκτυο.
- Οι Windows Test Nodes και ο controller κάνουν εξερχόμενη σύνδεση στην TCP 7741. Δεν χρειάζονται εισερχόμενη θύρα διαχείρισης.
- Οι δημόσιες διευθύνσεις Genesis γράφονται στο registry μόνο αφού υπάρξουν οι πραγματικοί servers. Αυτή η αρχιτεκτονική δεν επινοεί διευθύνσεις.

Καμία αλλαγή firewall, εγκατάσταση server, αγορά domain, push ή release δεν ανήκει σε αυτό το build.

## 6b. Τοπικές προσθήκες alpha.6b

**EXPERIMENTAL**, μόνο τοπικά:

- Η σύζευξη δοκιμάζει την απευθείας διαδρομή, έπειτα την υπάρχουσα διαδρομή Station, έπειτα το Genesis relay.
- Το relay στον ίδιο Genesis και ανάμεσα σε δύο Genesis δοκιμάστηκε με τοπικούς clients station-only. Δεν είναι δοκιμή πραγματικού Internet.
- Τα δημόσια ονόματα είναι GENESIS 01 ∞ και GENESIS 02 ∞.
- Οι εγγραφές παρουσίας υπογράφονται, λήγουν και είναι ιδιωτικές από προεπιλογή. Η δημόσια εγγραφή δεν δίνει άδεια υπολογισμού.
- Ο explorer χαρακτηρίζει τις μετρήσεις μερικές.
- Η οικονομική υποστήριξη επαναχρησιμοποιεί τους ενεργούς προορισμούς του PYTHAGORAS. Οι χορηγοί μένουν κενοί.
- Δεν ανοίχτηκε νέα δημόσια θύρα. Οι εγκατεστημένοι Genesis δεν άλλαξαν.

## 7. Μεταγενέστερη εργασία, μη ξεκινημένη

Μετά τις δοκιμές Internet της alpha.6a, και μόνο με νεότερη έγκριση:

- Προαιρετικό Web Gateway και Web Client, όπως μελετήθηκαν.
- Προαιρετικό Web Widget με ρητή συγκατάθεση διαμοιρασμού.
- Διεπαφές agents που δεν αδυνατίζουν την ταυτότητα, το pairing ή την απαγόρευση απομακρυσμένου shell.
- Εταιρική δωρεά και αρχεία χορηγών, χωριστά από την εξουσία υπολογισμού.
- Production registry authority, αν ο δημιουργός αποφασίσει ότι το δοκιμαστικό authority πρέπει να αντικατασταθεί πριν από ευρύτερη διανομή.

## 8. Σχετικές διαδικασίες

- Ελληνικός οδηγός εγκατάστασης Genesis: `GENESIS_INSTALL.el.md`
- Ασφαλείς δοκιμές Recovery και απομακρυσμένου TestLab: `GRGPU-SAFE-RECOVERY-AND-TESTLAB.el.md`
- Production registry authority: `GRGPU-PRODUCTION-REGISTRY-KEY.el.md`
- Roadmap: `ROADMAP.el.md`
