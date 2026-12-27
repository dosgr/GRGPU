# GRGPU ∞ · 0.1.0-alpha.6d · Field verification
27 December 2026 · Independent offline review · Experimental pre-release · English / Ελληνικά

## English

**Both jobs reconcile.** Two different self IDs, each matching the opposite history, on two reported windows/amd64 clients. All 100 records are accounted for (A 58, B 42). A and B label the CPU requester and WebGPU requester respectively. The operator reports two Windows computers over the Internet, automatic discovery without manual Station Cards and production Genesis 6b. The files identify the active relay, not its software version or the original onboarding steps.

|Engine|Requester → provider|Job ID|Pixels · iterations|Chunks|complete.MS|queued → complete|
|---|---|---|---|---|---|---|
|CPU|A → B|618a7a7c50fe4f9895873a2834b36b15|256 × 256 · 128|8/8|808 ms|813 ms|
|WebGPU|B → A|0a457a4097ab912686a13965b8e0f0fc|512 × 512 · 256|16/16|2753 ms|2758 ms|

|PNG|SHA256|
|---|---|
|CPU|7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d|
|WebGPU|ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0|

Each requester has one queued and one complete event. Each 32-row block has exactly one accepted, running and sent event on the provider and one verified event on the requester. Attempt 1 throughout. Y starts at 0 and increases by 32 through 224 or 480. No gaps, overlapping ranges, recorded retries, duplicate completions or errors. All 24 sent/verified SHA256 pairs match. All verified events specify relay via GENESIS 01 ∞. No separate executed event exists. Plus, minus and pending are zero on both, consistent with disabled test credits. These jobs do not test accounting.

The independent implementation reconstructed the square Mandelbrot images from block counts and the fixed-point algorithm. It tried every integer iteration limit from 32 to 1024 (993 per job). Exactly one setting per image reproduced every block and the Go-encoded PNG digest above. This checks the result, not the physical device or who performed the computation. No original PNG file was supplied for byte comparison. The logs are unsigned and do not establish completeness outside their window.

The difference verified.At − sent.At is +1026 to +1030 ms for CPU and −914 to −904 ms for WebGPU. The two clocks appear offset. Neither this difference nor complete.MS measures WAN latency. Use local durations. No evidence of direct transport, a production failover, sustained load, arbitrary code execution or a particular GPU model.

CHECK-PAIR.html was run in headless Chrome with the originals. Its warning is expected. It tests two 8-block CPU jobs with a fixed result and ±8 credits, and reports 16/8 on this WebGPU job. Do not use it as a mixed-engine acceptance gate.

In the accompanying Evidence directory run the commands below. The Python check reads pseudonymized events and the manifest. The Go check independently computes the manifest digests without importing GRGPU. Compare with chunks.csv and recomputed.txt. Absolute timestamps and original peer IDs are withheld. Job IDs and hashes remain linkable. Review consent before sharing.

    python3 verify.py > local.csv
    diff -u chunks.csv local.csv
    go run recompute.go > local.txt
    diff -u recomputed.txt local.txt

## Ελληνικά

**Οι δύο εργασίες συμφωνούν πλήρως μεταξύ των εξαγωγών.** Τα δύο διαφορετικά self IDs αντιστοιχούν στους απέναντι κόμβους. Οι δύο clients δηλώνουν windows/amd64 και alpha.6d. Ελέγχθηκαν 58 εγγραφές του Α και 42 του Β. Σύμφωνα με τον χειριστή, η δοκιμή έγινε μέσω Internet με αυτόματη ανακάλυψη, χωρίς χειροκίνητες Station Cards, σε παραγωγική υποδομή 6b. Τα JSON δείχνουν τον ενεργό relay. Δεν πιστοποιούν την έκδοση του server ή τα αρχικά βήματα σύνδεσης.

Ο Α ζήτησε από τον Β CPU 256 × 256 με 128 επαναλήψεις. Ο Β ζήτησε από τον Α WebGPU 512 × 512 με 256 επαναλήψεις. Οι παραπάνω πίνακες παραθέτουν τα ακριβή Job IDs, τα SHA256 των PNG, το πεδίο MS της ολοκλήρωσης και τη χρονική διαφορά από την εισαγωγή στην ουρά στον ίδιο υπολογιστή.

Ανά εργασία βρέθηκε μία εγγραφή queued και μία complete. Ανά τμήμα 32 γραμμών βρέθηκαν ακριβώς μία accepted, running και sent στον πάροχο και μία verified στον αιτούντα. Όλες στην πρώτη προσπάθεια. Το Y αυξάνεται κατά 32 από 0 έως 224 και 480 αντίστοιχα. Καλύπτονται οι γραμμές 0–255 και 0–511 χωρίς κενά ή επικαλύψεις. Τα 24 ζεύγη sent/verified έχουν ίδια SHA256. Και οι 24 επαληθεύσεις καταγράφουν relay μέσω GENESIS 01 ∞. Δεν καταγράφηκαν επαναλήψεις, διπλές ολοκληρώσεις ή σφάλματα. Δεν υπάρχει χωριστό συμβάν executed. Plus, minus και pending είναι μηδενικά και στους δύο, συμβατά με απενεργοποιημένα credits. Η λογιστική δεν δοκιμάστηκε εδώ.

Με βάση το πλήθος τμημάτων και τον αλγόριθμο σταθερής υποδιαστολής ανακατασκευάστηκαν ανεξάρτητα οι τετράγωνες εικόνες Mandelbrot. Ελέγχθηκαν και οι 993 ακέραιες τιμές επαναλήψεων από 32 έως 1024 ανά εικόνα. Μία μόνο τιμή ανά εικόνα αναπαρήγαγε όλα τα τμήματα και το SHA256 του PNG με την κωδικοποίηση της Go. Δεν παραδόθηκαν τα αρχικά PNG για σύγκριση byte προς byte. Τα ανυπόγραφα αρχεία επιτρέπουν έλεγχο αποτελέσματος. Δεν αποδεικνύουν φυσική GPU, ταυτότητα εκτελεστή ή πληρότητα εκτός του συγκεκριμένου ιστορικού.

Η διαφορά verified.At − sent.At είναι +1026 έως +1030 ms στη CPU και −914 έως −904 ms στη WebGPU. Πιθανή απόκλιση ρολογιών. Χρησιμοποιούμε μόνο τοπικές διάρκειες. Δεν προκύπτει καθυστέρηση WAN, απευθείας σύνδεση, παραγωγικό failover, παρατεταμένο φορτίο ή δυνατότητα αυθαίρετης εκτέλεσης κώδικα.

Το CHECK-PAIR.html εκτελέστηκε σε headless Chrome με τα πρωτότυπα και έδωσε προειδοποίηση. Αναμένει δύο CPU εργασίες των 8 τμημάτων με συγκεκριμένο αποτέλεσμα και ±8 credits. Εμφανίζει 16/8 στη WebGPU και δεν είναι κατάλληλο κριτήριο για αυτή τη μικτή δοκιμή.

Οι παραπάνω τέσσερις εντολές εκτελούνται στον φάκελο Evidence με Python 3 και Go 1.27.5. Η Python συγκρίνει τα ψευδωνυμοποιημένα συμβάντα με το jobs.json. Η Go επανυπολογίζει τα αποτελέσματα χωρίς εισαγωγή του GRGPU. Τα αρχεία αναφοράς είναι chunks.csv και recomputed.txt. Οι αρχικές χρονικές σημάνσεις At/at και τα peer IDs έχουν αφαιρεθεί. Τα Job IDs και τα SHA256 επιτρέπουν συσχέτιση. Χρειάζεται έλεγχος πριν από οποιαδήποτε κοινοποίηση.
