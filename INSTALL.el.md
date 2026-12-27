[Windows AMD64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Windows-AMD64.zip) · [Linux AMD64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Linux-AMD64.tar.gz) · [Source / Κώδικας](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Source.zip) · [Docs / Οδηγοί](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/GRGPU-alpha6d-Documentation.zip) · [SHA256SUMS](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.6d/SHA256SUMS)

# GRGPU ∞ · 6d · Two computers / Δύο υπολογιστές

## English

### Install and restart

Open the [official alpha.6d release](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.6d). Expand Assets and download the Windows AMD64 ZIP or Linux AMD64 tar.gz plus SHA256SUMS. The automatic source archives do not include executables. Follow this guide in place of the older CPU-only lab notes in the unchanged packages. Compare the entire archive SHA256 with the matching line in SHA256SUMS from a trusted source. Stop on mismatch. The binaries are unsigned. Keep system protections enabled. Quit older clients and extract to a new folder. The following commands assume the archive is in your current directory.

Windows AMD64 · PowerShell

    Get-FileHash .\GRGPU-alpha6d-Windows-AMD64.zip -Algorithm SHA256

After verification, right-click the ZIP, Extract All, open the extracted folder and double-click START-6D.bat. Keep the console running.

Linux AMD64 · terminal

    sha256sum GRGPU-alpha6d-Linux-AMD64.tar.gz

After verification use a fresh directory, enter the extracted folder containing the launcher and run it without sudo.

    mkdir grgpu-lab
    tar -xzf GRGPU-alpha6d-Linux-AMD64.tar.gz -C grgpu-lab
    cd grgpu-lab
    find . -name START-6D.sh

From the directory reported by find run ./START-6D.sh or sh START-6D.sh. Use a graphical session with a current browser.

The launcher starts Core and opens a local Dashboard. Check 6d, My GRGPU ID and an active Genesis connection. A new profile generates a local identity on first launch. Windows uses %LOCALAPPDATA%\GRGPU-alpha6d-Lab and Linux uses ${XDG_CONFIG_HOME:-$HOME/.config}/GRGPU-alpha6d-Lab. Use the same account, launcher and profile on restart. Never copy a profile between PCs. A separate self-hosted Station is optional. Do not start it for this test. Stop sharing, revoke grants and use Quit before closing the terminal. Closing the tab alone can leave Core running. To roll back, quit 6d and start the previous installation in its original profile.

### Pair once

1. Start both PCs. Wait for a stable relay on both. Compare the full, distinct My GRGPU IDs privately. Avoid Explorer or Developer Pairing IDs.
2. On A choose Connection code. Enter B’s ID. Leave local hosting and port mapping off. Send A’s ID and the full temporary grgpu://invite/ link privately to B.
3. On B choose Connect and enter both. Check that the group matches and each sees the other ID. A short code depends on a common reachable Station. No manual Station Cards, server IP or port forwarding should be necessary for this flow.
4. Check Direct or Relay for the peer. The route of each verified block is stronger evidence than a current status indicator. Pairing alone does not grant compute access.

### CPU job and reverse WebGPU job

![Sharing controls](docs/alpha6d/sharing-en.png)

1. On **B** select Sharing, Engine CPU, a modest duty cycle (for example 50%, a scheduling setting), test credits off, Start and confirm. In Peer permissions verify A’s full ID, Grant cpu for 15 minutes and Apply. Use + ID only for a verified member.

2. On **A** open + New job, select Mandelbrot (mandelbrot-i32-v1), CPU swarm (or Remote swarm with only B offering CPU), select B explicitly, 256 pixels and 128 iterations. Disable test credits. Submit once. Expect 8 verified on A and 8 sent on B. Wait for complete. Stop B’s sharing and revoke its grant.

![New job dialog](docs/alpha6d/job-en.png)

*Lab screenshots from an isolated Linux client. No remote provider is connected in these images.*

3. On **A** run Test WebGPU. A successful test means the browser adapter can complete the test. Software rendering is possible. Keep the browser awake, avoid switching remote desktop sessions and export GPU diagnostics privately if necessary. Select WebGPU sharing, start, confirm and Grant webgpu to B.

4. On **B** use + New job, not the CPU-only simple form. Select Mandelbrot, Mode GPU — WebGPU and tick A as the only provider, 512 pixels, 256 iterations, credits off. If the interface offers engine-specific swarm filters, select the matching engine and confirm the exact provider. Submit once. Expect 16 verified on B and 16 sent on A. Check both PNG digests in the field report. Stop sharing and revoke the grant.

5. Watch the progress indicator. On the requester open Outgoing, then History and the resulting image. On the provider check Incoming and History. Match each Job ID, row offset and digest across both computers. Compare with the [field report](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md).

### CHECK-PAIR.html

Use separate clean profiles for this optional check. Run 256 × 256 CPU at 128 iterations once each way with credits enabled on both sides. Wait for 8 credited blocks each and no pending receipts. Export both files after both jobs. Open CHECK-PAIR.html locally, select both files together and inspect the two 8/8 rows and ±8 per computer. Never upload the originals.

### FAQ and recovery

- Missing provider? Confirm the same group, full ID, unexpired engine grant, active sharing and compatible engine. Leave the picker open for refresh. Never broaden permissions to fix discovery.
- ROUTE during pairing? Check the issuer is online and both relay sessions have settled. Check group membership before issuing a fresh full invitation. A connected relay alone does not guarantee a route to the issuer.
- Job uncertain after disconnect? Check Outgoing on the requester, Incoming on the provider and history by Job ID before attempting anything else. Never submit again blindly.
- WebGPU missing? Check browser support, acceleration, drivers and adapter diagnostics. A CPU run is a separate test. Stop if the computer overheats or becomes unresponsive.
- After both jobs use Export P2P JSON on each PC. Keep originals private. Compare Job, Y, Attempt, Engine, reciprocal Peer, sent/verified Digest, Route, Relay and complete. CHECK-PAIR.html runs locally with two files in Edge or Chrome for the separate two-CPU, credits-on scenario only. See the field report for mixed verification.

## Ελληνικά

### Εγκατάσταση και επανεκκίνηση

Άνοιξε την [επίσημη alpha.6d](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.6d). Στα Assets κατέβασε το ZIP Windows AMD64 ή το tar.gz Linux AMD64 και το SHA256SUMS. Τα αυτόματα αρχεία πηγαίου κώδικα δεν περιέχουν εκτελέσιμα. Ακολούθησε αυτόν τον οδηγό για τη μικτή δοκιμή. Οι παλιές σημειώσεις στα αμετάβλητα πακέτα αφορούν μόνο CPU. Σύγκρινε ολόκληρο το SHA256 με τη σωστή γραμμή του SHA256SUMS από έμπιστη πηγή. Αν διαφέρει, σταμάτησε. Τα εκτελέσιμα είναι ανυπόγραφα. Διατήρησε ενεργές τις προστασίες. Κλείσε τους παλιούς clients με Έξοδο. Χρησιμοποίησε νέο φάκελο.

Windows AMD64 · Άνοιξε PowerShell στον φάκελο λήψης.

    Get-FileHash .\GRGPU-alpha6d-Windows-AMD64.zip -Algorithm SHA256

Μετά τον έλεγχο πάτησε δεξί κλικ στο ZIP, Εξαγωγή όλων και διπλό κλικ στο START-6D.bat μέσα στον αποσυμπιεσμένο φάκελο. Άφησε ανοιχτή την κονσόλα.

Linux AMD64 · Άνοιξε τερματικό στον φάκελο λήψης.

    sha256sum GRGPU-alpha6d-Linux-AMD64.tar.gz

Μετά τον έλεγχο εκτέλεσε χωρίς sudo σε γραφική συνεδρία με ενημερωμένο browser.

    mkdir grgpu-lab
    tar -xzf GRGPU-alpha6d-Linux-AMD64.tar.gz -C grgpu-lab
    cd grgpu-lab
    find . -name START-6D.sh

Στον φάκελο του εκκινητή εκτέλεσε ./START-6D.sh ή sh START-6D.sh.

Ο εκκινητής ανοίγει το Core και το τοπικό Dashboard. Έλεγξε έκδοση 6d, My GRGPU ID και ενεργή σύνδεση Genesis. Την πρώτη φορά δημιουργείται η τοπική ταυτότητα στο %LOCALAPPDATA%\GRGPU-alpha6d-Lab ή στο ${XDG_CONFIG_HOME:-$HOME/.config}/GRGPU-alpha6d-Lab. Για επανεκκίνηση χρησιμοποίησε τον ίδιο λογαριασμό, εκκινητή και προφίλ. Μην αντιγράψεις προφίλ μεταξύ PC. Δεν χρειάζεται να ανοίξεις χωριστό Station. Σταμάτησε την παροχή, ανάκαλε τις άδειες και πάτησε Έξοδο πριν κλείσεις το τερματικό. Το κλείσιμο της καρτέλας μπορεί να αφήσει το Core ενεργό. Για επιστροφή κλείσε τη 6d και άνοιξε την προηγούμενη εγκατάσταση στο δικό της προφίλ.

### Αρχικό pairing

1. Ξεκίνα και τα δύο PC. Περίμενε σταθερή σύνδεση relay και στα δύο. Σύγκρινε ιδιωτικά τα πλήρη, διαφορετικά My GRGPU IDs. Απόφυγε τα IDs του Explorer ή του Developer Pairing.
2. Στον Α επίλεξε Κωδικός σύνδεσης. Βάλε το ID του Β. Άφησε ανενεργά την τοπική φιλοξενία και τη χαρτογράφηση θύρας. Στείλε ιδιωτικά στον Β το ID του Α και ολόκληρο τον προσωρινό σύνδεσμο grgpu://invite/.
3. Στον Β πάτησε Σύνδεση και εισήγαγε και τα δύο. Έλεγξε κοινή ομάδα και εμφάνιση του άλλου ID. Ο σύντομος κωδικός εξαρτάται από κοινό προσβάσιμο Station. Η διαδικασία με πλήρη πρόσκληση δεν θα πρέπει να απαιτεί Station Cards, IP server ή προώθηση θυρών.
4. Έλεγξε Direct ή Relay. Η διαδρομή κάθε verified τμήματος τεκμηριώνει καλύτερα την εργασία από τη στιγμιαία ένδειξη. Η συμμετοχή στην ομάδα δεν δίνει αυτόματα άδεια χρήσης πόρων.

### Εργασία CPU και αντίστροφη εργασία WebGPU

![Διαμοιρασμός](docs/alpha6d/sharing-el.png)

1. Στον **Β** επίλεξε Διαμοιρασμός, Μηχανή CPU, συντηρητικό ποσοστό λειτουργίας (π.χ. 50% ως ρύθμιση χρονοπρογραμματισμού), δοκιμαστικά credits κλειστά και Έναρξη. Επιβεβαίωσε. Στις Άδειες κόμβων έλεγξε το πλήρες ID του Α, επίλεξε Έγκριση cpu για 15 λεπτά και Εφαρμογή. Χρησιμοποίησε + ID μόνο για επιβεβαιωμένο μέλος.

2. Στον **Α** πάτησε + Νέα εργασία, Mandelbrot (mandelbrot-i32-v1), CPU swarm (ή Απομακρυσμένη ομάδα με μόνο τον Β να παρέχει CPU), επίλεξε τον Β, 256 pixels και 128 επαναλήψεις. Κλείσε τα δοκιμαστικά credits. Πάτησε Ανάθεση μία φορά. Αναμένονται 8 verified στον Α και 8 sent στον Β. Περίμενε complete. Σταμάτησε την παροχή του Β και ανάκαλε την άδεια.

![Νέα εργασία](docs/alpha6d/job-el.png)

*Εργαστηριακά στιγμιότυπα απομονωμένου Linux client χωρίς συνδεδεμένο πάροχο.*

3. Στον **Α** εκτέλεσε Δοκιμή WebGPU. Η επιτυχία δείχνει ότι ο διαθέσιμος προσαρμογέας του browser ολοκλήρωσε τον έλεγχο. Μπορεί να είναι λογισμικό. Διατήρησε τον browser ενεργό, απόφυγε αλλαγές συνεδρίας απομακρυσμένης επιφάνειας εργασίας και εξήγαγε ιδιωτικά τα διαγνωστικά GPU αν χρειαστεί. Επίλεξε παροχή WebGPU, Έναρξη, επιβεβαίωση και άδεια webgpu στον Β.

4. Στον **Β** χρησιμοποίησε + Νέα εργασία. Η απλή φόρμα αφορά CPU. Επίλεξε Mandelbrot, Τρόπος GPU — WebGPU και επίλεξε μόνο τον Α, 512 pixels, 256 επαναλήψεις και credits κλειστά. Αν υπάρχουν φίλτρα μηχανής, επίλεξε το αντίστοιχο και επιβεβαίωσε τον ακριβή πάροχο. Πάτησε Ανάθεση μία φορά. Αναμένονται 16 verified στον Β και 16 sent στον Α. Σύγκρινε τα SHA256 των PNG με την αναφορά. Σταμάτησε την παροχή και ανάκαλε την άδεια.

5. Παρακολούθησε την πρόοδο. Στον αιτούντα άνοιξε Εξερχόμενα, Ιστορικό και την τελική εικόνα. Στον πάροχο έλεγξε Εισερχόμενα και Ιστορικό. Αντιστοίχισε Job ID, θέση γραμμής και SHA256 ανά τμήμα και σύγκρινε με την [αναφορά](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md).

### CHECK-PAIR.html

Για τον προαιρετικό έλεγχο χρησιμοποίησε χωριστά καθαρά προφίλ. Εκτέλεσε CPU 256 × 256 με 128 επαναλήψεις μία φορά προς κάθε κατεύθυνση με credits ενεργά και στις δύο πλευρές. Περίμενε 8 credited ανά PC και μηδενικές εκκρεμότητες. Μετά τις δύο εργασίες εξήγαγε και τα δύο αρχεία. Άνοιξε το CHECK-PAIR.html τοπικά, επίλεξε μαζί τα δύο αρχεία και έλεγξε δύο σειρές 8/8 και ±8 ανά PC. Μην ανεβάσεις τα πρωτότυπα.

### Συχνές ερωτήσεις και ανάκτηση

- Λείπει ο πάροχος; Έλεγξε ομάδα, ID, ισχύ άδειας για τη σωστή μηχανή, ενεργή παροχή και συμβατότητα. Άφησε το παράθυρο επιλογής ανοιχτό για ανανέωση. Μη διευρύνεις τα δικαιώματα.
- ROUTE στο pairing; Έλεγξε ότι ο εκδότης είναι συνδεδεμένος και ότι σταθεροποιήθηκαν οι δύο συνεδρίες relay. Έλεγξε την ομάδα πριν εκδοθεί νέα πλήρης πρόσκληση. Ο ενεργός relay μόνος του δεν εγγυάται διαδρομή προς τον εκδότη.
- Αβέβαιη εργασία μετά από αποσύνδεση; Έλεγξε Εξερχόμενα στον αιτούντα, Εισερχόμενα στον πάροχο και ιστορικό με το ίδιο Job ID. Απόφυγε τυφλή επανυποβολή.
- Λείπει η WebGPU; Έλεγξε browser, επιτάχυνση, οδηγούς και διαγνωστικά προσαρμογέα. Η CPU μετρά ως χωριστή δοκιμή. Σταμάτησε σε υπερθέρμανση ή πάγωμα.
- Μετά τις δύο εργασίες πάτησε Εξαγωγή P2P JSON σε κάθε PC. Φύλαξε ιδιωτικά τα πρωτότυπα. Σύγκρινε Job, Y, Attempt, Engine, αντίστροφα Peer, Digest των sent/verified, Route, Relay και complete. Το CHECK-PAIR.html ανοίγει τοπικά σε Edge ή Chrome με δύο αρχεία για το χωριστό σενάριο δύο CPU εργασιών με credits. Για μικτή δοκιμή δες την αναφορά.
