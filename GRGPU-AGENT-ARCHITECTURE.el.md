# GRGPU ∞ · μελέτη αρχιτεκτονικής οικοσυστήματος agents

Κατάσταση εγγράφου: **PROPOSED**. Δεν υλοποιήθηκε υποσύστημα agents. Δεν άλλαξε ο λειτουργικός κώδικας. Οι δύο πραγματικοί Genesis δεν έχουν εγκατασταθεί. Η επικοινωνία μέσω Internet μεταξύ Genesis, Windows Test Nodes και Cursor Cloud είναι **NOT TESTED**.

Ημερομηνία έρευνας: 2026-12-26. Βάση κώδικα: alpha.6a, Windows client στο commit `323e89aa`. Το τοπικό commit του οδηγού `6abef51` δεν έγινε push.

Λέξεις κατάστασης:

- **ALREADY IMPLEMENTED**: υπάρχει στον σημερινό κώδικα.
- **VERIFIED**: ελέγχθηκε με συγκεκριμένη δοκιμή. Αναφέρεται το περιβάλλον.
- **EXPERIMENTAL**: υπάρχει, αλλά δεν είναι έτοιμο για παραγωγή.
- **PROPOSED**: προτεινόμενος σχεδιασμός, όχι υλοποίηση.
- **PLANNED**: μελλοντική εργασία, όχι υλοποίηση.
- **NOT TESTED**: δεν δοκιμάστηκε στο απαιτούμενο περιβάλλον.
- **NOT SUPPORTED**: δεν υπάρχει.

Τα GitHub stars διαβάστηκαν από το GitHub API στις 2026-12-26. Τα stars δείχνουν προσοχή, όχι καταλληλότητα.

## 1. Συμπέρασμα

Ο σημερινός πυρήνας alpha.6a μπορεί να στηρίξει αργότερα οικοσύστημα agents χωρίς αντικατάσταση του mesh, της μηχανής εργασιών ή των κλειδιών ταυτότητας. Σήμερα δεν μπορεί να φιλοξενήσει αυτό το οικοσύστημα.

Υπάρχουν και μπορούν να επαναχρησιμοποιηθούν:

- Ένα binary Go με χωριστές λειτουργίες client, infrastructure, TestLab και test-node. **ALREADY IMPLEMENTED**.
- Genesis mesh με TLS 1.3 στην TCP 7741, υπογεγραμμένο registry και έλεγχο συμβατότητας πρωτοκόλλου. **ALREADY IMPLEMENTED**. Υπάρχουν τοπικοί έλεγχοι Linux. Το πραγματικό Internet mesh είναι **NOT TESTED**.
- Ανθρώπινη ταυτότητα Ed25519, πιστοποιητικά συσκευής, recovery `grgpu-recovery-v1`, pairing και ανάκληση συσκευής. **ALREADY IMPLEMENTED**. Η ανάκτηση στα Windows από αρχείο PNG δεν έχει ολοκληρωθεί ως ροή χρήστη. **NOT TESTED**.
- Developer pairing `grgpu-test-pair-v1`, επιτρεπόμενες απομακρυσμένες δοκιμές, HMAC, ανάκληση και emergency stop. **ALREADY IMPLEMENTED**. Οι τοπικές δοκιμές λογισμικού πέρασαν. Το Internet TestLab του ιδιοκτήτη είναι **NOT TESTED**.
- Τοπικό MCP μέσω stdio, με όνομα `grgpu-testlab` και έκδοση `2024-11-05`. Τα εργαλεία είναι μόνο health, capabilities, κατάσταση υποδομής και TestLab. **ALREADY IMPLEMENTED**. Δεν είναι το μελλοντικό Agent API.
- Developer API μόνο στο `127.0.0.1`, με `-developer-api`. **ALREADY IMPLEMENTED**.
- Πειραματικό ledger με υπογεγραμμένη ακολουθία, reserve, release, settle και χωριστά test credits. **EXPERIMENTAL**.
- Υποχρεωτικό 1% της προσφερόμενης υπολογιστικής ισχύος όσο το sharing είναι ανοιχτό. **ALREADY IMPLEMENTED**.

Δεν υπάρχουν:

- Ταυτότητα agent, Agent Pairing QR, Agent Manager, Agent Gateway, Agent SDK, REST/OpenAPI για agents, απομακρυσμένο MCP, A2A, δωρεά compute, ταυτότητα οργανισμού, fleet και badges. **NOT SUPPORTED**.
- Ένας cloud agent δεν μπορεί σήμερα να χρησιμοποιήσει το GRGPU μόνο με MCP ή REST, εκτός αν δίπλα του τρέχει ήδη διεργασία GRGPU που φτάνει Genesis. Πλατφόρμες που καλούν μόνο δημόσιο HTTPS δεν φτάνουν το σημερινό stdio MCP ούτε το loopback developer API. **NOT SUPPORTED**.

Πρόταση: οι δύο Genesis να εγκατασταθούν για τη δοκιμή Internet της alpha.6a χωρίς υπηρεσίες agents. Να μην αλλάξει το πρωτόκολλο Genesis πριν από αυτή τη δοκιμή. Οι agents να υλοποιηθούν μόνο με νέα έγκριση, και αφού ο ιδιοκτήτης αποφασίσει αν το κλειδί registry του Cursor Cloud μένει κλειδί δοκιμών.

## 2. Αξιολόγηση της alpha.6a

| Υποσύστημα | Σημερινή κατάσταση | Επαναχρησιμοποίηση |
|---|---|---|
| Client | Dashboard, τοπικές εργασίες, ταυτότητα, διευθύνσεις Genesis | Μένει η κονσόλα του ανθρώπου. Ο agent δεν χρειάζεται dashboard. |
| Infrastructure | `grgpu infra`, ρόλοι, όρια, health στο localhost | Μένει ελαφρύ. Οι ρόλοι agent μπαίνουν αργότερα και είναι κλειστοί από προεπιλογή. |
| TestLab | Επιτρεπόμενες τοπικές και απομακρυσμένες δοκιμές | Μένει χωριστό από το Agent API. |
| Developer API | Loopback, αρχείο token, test pairing | Πρότυπο για μελλοντικό τοπικό Agent API. Το developer token δεν δίνεται σε agents. |
| MCP | Εργαλεία TestLab μέσω stdio | Χρειάζεται χωριστός agent MCP server. |
| Ταυτότητα | Root key, πιστοποιητικά συσκευής, recovery | Ο delegated agent παίρνει πιστοποιητικό, ποτέ το root key. |
| Ledger | Πειραματικά credits | Δεν εκδίδονται credits agents πριν από έλεγχο του ledger. |

Υλοποιημένες εργασίες: mandelbrot, εικόνα, ήχος, matrix, montecarlo. Backends που δηλώνονται: cpu, webgpu, webgl2. CUDA, ROCm, OpenCL, Vulkan, Metal, DirectML, NPU, video, rendering και distributed LLM είναι planned και δεν έχουν υλοποιηθεί.

Από την αναφορά του ιδιοκτήτη για το build `323e89aa`: START.bat, dashboard, επιλογή εργασίας, τοπική εργασία, verified chunks, βοήθεια, Κέντρο υποδομών, διευθύνσεις Genesis, Developer Pairing QR, υπάρχουσα ταυτότητα, άνοιγμα και κλείσιμο Recovery, Test Center. Test Center: 7 PASS, 3 WARNING, 10 NOT TESTED, 1 NOT SUPPORTED, 0 FAIL. Τα pixel checks WebGPU και WebGL2 πέρασαν. Δεν επιβεβαιώθηκε φυσική GPU. Αυτή η μελέτη δεν επανέλαβε τις δοκιμές Windows.

Εκκρεμότητες Windows, χωρίς αλλαγή σε αυτή τη μελέτη:

- Η Διακοπή δοκιμών δεν δείχνει επιβεβαίωση.
- Η ανάκτηση χρειάζεται εισαγωγή Recovery QR από PNG, και αξίζει να εξεταστεί drag and drop.
- Η βοήθεια πρέπει να ακολουθεί τη γλώσσα του dashboard.
- Η αποδοχή Developer Pairing χρειάζεται γραφική ροή. Σήμερα γίνεται με τοπικό API.
- Η αναγνώριση φυσικού GPU adapter μένει ανοιχτή.
- Recovery και απομακρυσμένο TestLab χρειάζονται πραγματικές δοκιμές.

## 3. Προτεινόμενη αρχιτεκτονική

Ένα πρωτόκολλο και ένας επαληθευτής εργασιών. Χωριστές διεργασίες μόνο όπου χρειάζεται μικρότερη εγκατάσταση.

```mermaid
flowchart LR
  Human[Dashboard ανθρώπου]
  Agent[AI agent]
  Thin[Λεπτό runtime agent]
  Worker[Headless worker]
  GW[Προαιρετικό τοπικό Agent Gateway]
  G1[Genesis 01]
  G2[Genesis 02]
  Donor[Worker δωρεάς]
  Human --> G1
  Agent --> Thin
  Thin --> GW
  GW --> G1
  Worker --> G1
  Donor --> G2
  G1 --- G2
```

| Πακέτο | Ρόλος | Χρειάζεται για consumer agent | Χρειάζεται για provider |
|---|---|---|---|
| Client | UI ανθρώπου | Όχι | Όχι |
| Headless node | Ταυτότητα, εργασίες, mesh | Ναι, ή λεπτό runtime με το ίδιο πρωτόκολλο | Ναι |
| Infrastructure | Relay, registry, αποθήκευση | Χωρίς GPU και χωρίς inference | Όχι |
| Agent Gateway | Τοπικό MCP και REST μπροστά από το headless node | Προαιρετικό | Όχι |
| Worker | Εκτελεί επιτρεπόμενες εργασίες | Όχι | Ναι |
| TestLab | Δοκιμές developer | Όχι | Όχι |

Το Agent Gateway είναι τοπικός προσαρμογέας. Δεν είναι υποχρεωτικό παγκόσμιο κέντρο ελέγχου. Ένας cloud agent που καλεί μόνο HTTPS χρειάζεται κάποιο προσβάσιμο gateway του χρήστη ή του οργανισμού. Αυτό το gateway μπορεί να τρέχει στον server του χρήστη. Δεν πρέπει να γίνει υποχρεωτικό cloud του GRGPU.

Κοινός πυρήνας: protocol, identity, jobs, mesh, policy. Τα SDK καλούν αυτόν τον πυρήνα ή το τοπικό gateway. Δεν ξαναγράφουν την επαλήθευση.

## 4. Σύνδεση

| Μέθοδος | Σήμερα | Πρόταση |
|---|---|---|
| MCP τοπικό stdio | Μόνο TestLab, **ALREADY IMPLEMENTED** | Χωριστό `grgpu agent-mcp` |
| MCP απομακρυσμένο | **NOT SUPPORTED** | Streamable HTTP σε HTTPS που ελέγχει ο ιδιοκτήτης |
| REST / OpenAPI | Developer API loopback, **ALREADY IMPLEMENTED** | `/agent/v1`, χωριστά από το `/dev/v1` |
| Native P2P SDK | Το mesh υπάρχει για clients και test nodes | Πρώτα Go SDK |
| A2A | **NOT SUPPORTED** | Προαιρετικός προσαρμογέας αργότερα |
| CLI | Υπάρχει για client, infra, test-node, registry, identity | Εντολές `grgpu agent` |
| Python και JS/TS SDK | **NOT SUPPORTED** | Λεπτοί clients πάνω από REST ή MCP |
| Web | Το dashboard είναι τοπικό | Browser agent μόνο μέσω τοπικού gateway |

Ο consumer agent δεν χρειάζεται το πλήρες γραφικό client. Χρειάζεται runtime που κρατά το grant, καλεί Genesis και επαληθεύει αποτελέσματα.

Ο provider agent χρειάζεται worker στον υπολογιστή που έχει την CPU ή την GPU. Το MCP μόνο του δεν προσφέρει GPU.

Δεν απαιτείται συνδρομή σε AI provider ούτε συνδρομή GRGPU.

### 4.1 Συμβατότητα πλατφορμών

Η τεκμηριωμένη υποστήριξη MCP δεν είναι δοκιμασμένη συμβατότητα GRGPU. Σε αυτή τη μελέτη το GRGPU δεν συνδέθηκε με αυτές τις πλατφόρμες.

| Πλατφόρμα | Τεκμηριωμένο MCP | Δοκιμή GRGPU | Σημείωση |
|---|---|---|---|
| ChatGPT | Plugins στο web, stdio ή Streamable HTTP σε desktop, Codex CLI και IDE. Custom servers στο ChatGPT web τεκμηριώνονται για Business και Enterprise. | **NOT TESTED** | Το stdio θέλει τοπική διεργασία. |
| Codex | MCP για το Codex host, stdio και Streamable HTTP. | **NOT TESTED** | |
| Cursor | Μπορεί να τρέξει τοπικό MCP. | Το σημερινό stdio TestLab MCP δοκιμάστηκε τοπικά σε προηγούμενη εργασία alpha.6a. Το Agent MCP είναι **NOT TESTED**. | Το Cursor Cloud χρειάζεται εξερχόμενη πρόσβαση σε Genesis ή σε gateway του ιδιοκτήτη. |
| Claude | Remote MCP connectors. Η Anthropic δηλώνει ότι η σύνδεση γίνεται από το cloud της, άρα ο server πρέπει να είναι προσβάσιμος σε HTTPS 443 εκτός αν υπάρχει tunnel. | **NOT TESTED** | Τα loopback API του GRGPU δεν είναι προσβάσιμα έτσι. |
| Claude Code | MCP, stdio και remote. | **NOT TESTED** | Πρώτο ρεαλιστικό μονοπάτι: τοπικό stdio. |
| Gemini CLI | stdio, SSE και Streamable HTTP. Υπάρχει και τεκμηριωμένη μετάβαση του CLI για ορισμένα επίπεδα. | **NOT TESTED** | Να επανελεγχθεί πριν από οποιαδήποτε δήλωση συμβατότητας. |
| Grok | Δημόσιες σελίδες περιγράφουν MCP connectors. | **NOT TESTED** | |
| OpenClaw | MCP client για stdio, Streamable HTTP και SSE. | **NOT TESTED** | |
| LangChain | MCP adapter. Η σελίδα που διαβάστηκε το χαρακτηρίζει beta. Άδεια MIT. | **NOT TESTED** | |
| CrewAI | MCP μέσω stdio, HTTP και SSE. Άδεια MIT. | **NOT TESTED** | |
| AutoGen | Υπάρχει MCP workbench. Το GitHub αναφέρει το `microsoft/autogen` ως archived, 62037 stars, πεδίο άδειας CC-BY-4.0, τελευταίο push 2026-11-12. | **NOT TESTED** | Να μην γίνει εξάρτηση του GRGPU. |
| Ollama | Τοπικό runtime μοντέλων. Σε αυτή τη μελέτη δεν βρέθηκε το Ollama τεκμηριωμένο ως MCP host από μόνο του. | **NOT TESTED** | |
| LM Studio | Από την έκδοση 0.3.17 μπορεί να φιλοξενεί MCP servers. | **NOT TESTED** | |
| Τοπικά LLMs και custom agents | Εφικτό αν μπορούν να ξεκινήσουν stdio MCP ή να καλέσουν τοπικό REST. | **NOT TESTED** |
| Μελλοντικά frameworks | Εφικτό μέσω MCP, REST ή native SDK. | **NOT TESTED** | |

## 5. Ρόλοι

Οι ρόλοι είναι σημαίες στον ίδιο κόμβο.

Ένας agent μπορεί, μέσα στο grant του, να προσφέρει πόρους, να χρησιμοποιεί ισχύ, να δωρίζει ισχύ και να υποστηρίζει συγκεκριμένα projects. Δεν παίρνει δικαιώματα διαχειριστή ή developer από ένα grant εκτέλεσης εργασιών.

Το υποχρεωτικό 1% ισχύει για την ισχύ που ο agent ή ο οργανισμός προσφέρει πραγματικά. Δεν ισχύει για αδρανές υλικό που δεν προσφέρθηκε. Δεν είναι χρηματική χρέωση.

## 6. Ταυτότητα και εξουσιοδότηση

**Delegated agent.** Το root του ανθρώπου ή του οργανισμού υπογράφει πιστοποιητικό για το κλειδί του agent. Το πιστοποιητικό ορίζει δικαιώματα, λήξη, όριο credits, όρια πόρων και επιτρεπόμενες εργασίες. Ο agent δεν παίρνει το ιδιωτικό root key ούτε το Recovery QR.

**Autonomous agent.** Ο agent δημιουργεί δικό του κλειδί Ed25519. Το δημόσιο κλειδί είναι το Agent ID.

Απαιτούνται: Agent ID, πιστοποιητικό, Agent Pairing QR με πρόθεμα `grgpu-agent-pair-v1`, προσωρινός κωδικός για headless pairing, όρια, λήξη, ανάκληση, παύση, emergency stop, audit χωρίς μυστικά, περιστροφή κλειδιού, nonce κατά του replay, και απαγόρευση μεταβίβασης περισσότερων δικαιωμάτων.

Το Agent Pairing QR είναι διαφορετικό από Recovery QR, Developer Pairing QR, Device Pairing QR και Invitation QR.

Ανάκληση σε partition:

- Ο συνδεδεμένος κόμβος απορρίπτει τον agent μόλις έχει την ανάκληση.
- Ο αποσυνδεδεμένος κόμβος κρατά το τελευταίο grant μέχρι να επανασυνδεθεί ή να λήξει το grant.
- Κάθε grant χρειάζεται σύντομη λήξη.
- Το emergency stop είναι άμεσο στον υπολογιστή που το λαμβάνει. Αν το δίκτυο είναι κομμένο, μένουν η λήξη και η τοπική διακοπή του ιδιοκτήτη.
- Δύο Genesis βελτιώνουν την παράδοση. Δεν κάνουν την ανάκληση στιγμιαία μέσα σε partition.

## 7. Agent Manager

**PROPOSED**: Οι Agents μου / My Agents. Το mockup είναι το `GRGPU-AGENT-UI-MOCKUP.html`.

Απλή όψη: προσθήκη, όνομα, online, παύση, ανάκληση, emergency stop.

Προχωρημένη όψη: δικαιώματα, όρια, λήξη, εργασίες, credits, δωρεές, προσφερόμενοι και χρησιμοποιούμενοι πόροι, ιστορικό.

Ελληνικά και Αγγλικά. Light και Dark. Κανένα ιδιωτικό κλειδί στη λίστα.

## 8. Agent API και εργαλεία MCP

**PROPOSED**: `grgpu_discover`, `grgpu_capabilities`, `grgpu_balance`, `grgpu_estimate`, `grgpu_submit_job`, `grgpu_job_status`, `grgpu_job_progress`, `grgpu_get_result`, `grgpu_cancel_job`, `grgpu_benchmark`, `grgpu_share`, `grgpu_donate`, `grgpu_donation_status`, `grgpu_agent_status`.

Οι εργασίες είναι ασύγχρονες. Το submit επιστρέφει job id. Χρειάζονται idempotency, rate limits, timeouts, version negotiation, επανάκτηση με το ίδιο job id, ακύρωση, δέσμευση credits και επαλήθευση αποτελέσματος.

Το Agent API μένει χωριστό από το Developer API και το TestLab. Τα εργαλεία που βλέπει ο agent περιορίζονται στο grant του.

## 9. Συνεργασία agents

**PROPOSED** μετά το delegated MVP. Ανακάλυψη capabilities, ανάθεση με στενότερο grant, επαλήθευση με τον υπάρχοντα ελεγκτή, ανάκτηση εργασίας, χωρίς υποχρεωτικό κεντρικό orchestrator. Το A2A μπορεί αργότερα να μεταφέρει μηνύματα εργασιών. Η εξουσιοδότηση compute μένει στα πιστοποιητικά GRGPU.

## 10. Συμβατότητα Genesis πριν από την εγκατάσταση

Να μην αλλάξει το πρωτόκολλο alpha.6a πριν από τη δοκιμή Internet των δύο κόμβων.

Να διατηρηθούν: πρωτόκολλο `0.6a`, ταυτότητα κόμβου στο `node.seed`, health στο localhost, Genesis χωρίς GPU και χωρίς inference, management API έξω από τη δημόσια θύρα mesh.

Μπορούν να περιμένουν: agent discovery, identity registry, capability registry, revocation gossip, donation discovery, νέα μηνύματα, απομακρυσμένο MCP πάνω στον Genesis.

Ανεξάρτητες αναβαθμίσεις: πρώτα ο ένας Genesis, μετά ο δεύτερος, μετά οι clients, μετά οι agents. Ένας νεότερος client πρέπει να αρνείται καθαρά όταν λείπει προαιρετική υπηρεσία.

Το seed υπογραφής registry που δημιουργήθηκε στο Cursor Cloud είναι **κλειδί δοκιμών**. Πριν από την επίσημη διανομή, ο ιδιοκτήτης πρέπει να δημιουργήσει production authority key σε μηχανή που ελέγχει ο ίδιος, να ξαναχτίσει τους clients με το νέο δημόσιο κλειδί και να κρατήσει το seed εκτός σύνδεσης. Η ιδιωτική δοκιμή των δύο κόμβων μπορεί να χρησιμοποιήσει το κλειδί δοκιμών μόνο αν ο ιδιοκτήτης πάρει το seed υπό τον έλεγχό του και αποδεχθεί ότι εκείνα τα clients εμπιστεύονται το κλειδί δοκιμών.

## 11. Μελλοντικές εργασίες

| Εργασία | Καταλληλότητα Internet | Κατάσταση |
|---|---|---|
| Monte Carlo, matrix, ανεξάρτητα κομμάτια εικόνας ή ήχου | Καλή, αν η είσοδος είναι μικρή και το αποτέλεσμα επαληθεύεται | Αρκετοί από αυτούς τους τύπους είναι **ALREADY IMPLEMENTED** τοπικά |
| Batch επιστημονική CPU εργασία | Καλή | **PROPOSED** |
| Video encode ανεξάρτητων chunks | Εφικτό, βαρύ σε bandwidth | **PLANNED** |
| Διαδραστικό rendering, στενό multi-GPU training, αποκωδικοποίηση LLM token προς token στο δημόσιο Internet | Κακή. Κυριαρχούν latency και bandwidth. | **NOT SUPPORTED** |
| Τοπικό LLM inference σε μία δωρισμένη GPU | Εφικτό ως ολόκληρη εργασία σε έναν worker | **PLANNED** |
| Distributed LLM σε μη έμπιστες GPU μέσω Internet | Δεν είναι τίμιο να παρουσιαστεί ως μία τοπική GPU | **NOT SUPPORTED** |

Το GRGPU δεν πρέπει να παρουσιάζει σύνολο απομακρυσμένων μηχανών ως μία τοπική GPU, εκτός αν συγκεκριμένο runtime δίνει πραγματικά αυτό το μοντέλο μνήμης. Το σημερινό προϊόν δεν το δίνει.

Τα backends CUDA, ROCm, OpenCL, Vulkan, Metal, DirectML και NPU μένουν **PLANNED**. Τα WebGPU και WebGL2 υπάρχουν ως backends browser. Η επιβεβαίωση φυσικής GPU μένει ανοιχτή.

## 12. Credits

Οι agents πρέπει αργότερα να χρησιμοποιούν το ίδιο πειραματικό accounting. **PROPOSED**. Το σημερινό ledger είναι **EXPERIMENTAL**.

Τα credits δεν είναι χρήματα, κρυπτονόμισμα ή επενδυτικό προϊόν. Δεν αγοράζονται, δεν πωλούνται, δεν ανταλλάσσονται με κρυπτονομίσματα. Δεν υπάρχει mining και δεν υπάρχει υποχρεωτικό blockchain. Δεν δημιουργείται credit χωρίς επαληθευμένη συνεισφορά. Τα test credits μένουν χωριστά. Η δωρεά ήδη αποκτημένων credits είναι **NOT SUPPORTED** μέχρι να ελεγχθεί κανόνας μεταφοράς. Το σημερινό API δηλώνει ότι τα credits δεν μεταβιβάζονται.

Η αρχική πρόσβαση νέου χρήστη ή agent χωρίς credits μένει άλυτη και δεν πρέπει να κόβει ανεπαλήθευτα credits.

## 13. Ασφάλεια, ιδιωτικότητα και threat model

Απαγορεύονται αυθαίρετη εκτέλεση κώδικα, μη εξουσιοδοτημένη χρήση πόρων, πρόσβαση σε ιδιωτικά αρχεία, κλειδιά και Recovery QR, απεριόριστα credits, παράκαμψη ορίων, υποχρεωτική τηλεμετρία, κρυφές συνδέσεις, υποχρεωτικός AI provider και υποχρεωτικός ένας Genesis.

| Απειλή | Σημερινός έλεγχος | Απαιτούμενη προσθήκη |
|---|---|---|
| Κακόβουλος agent | Τα test grants είναι allowlisted | Agent grants, λήξη, nonce, φίλτρο εργαλείων |
| Κακόβουλος provider | Επαλήθευση αποτελέσματος για τις σημερινές εργασίες | Ο ίδιος επαληθευτής. Η φήμη είναι μόνο ένδειξη. |
| Prompt injection | Τα εργαλεία MCP είναι λίγα και σταθερά | Οι περιγραφές εργαλείων δεν φέρουν μυστικά. Η έξοδος του agent δεν μεγαλώνει το grant. |
| Κατάχρηση MCP | Το stdio είναι τοπικό | Το απομακρυσμένο MCP θέλει authentication, έλεγχο Origin και localhost από προεπιλογή |
| DoS και εξάντληση πόρων | Όρια peers, συνδέσεων, εργασιών, μηνυμάτων, ρυθμού και bandwidth | Ποσοστώσεις ανά agent |
| Replay | Τα test requests έχουν nonce και HMAC | Το ίδιο για τα agent requests |
| Κλοπή ταυτότητας | Πιστοποιητικά συσκευής και ανάκληση | Πιστοποιητικά agent, περιστροφή, χωρίς εξαγωγή root key |
| Sybil | Δεν έχει λυθεί | Όρια ρυθμού, επαληθευμένη εργασία, χωρίς δωρεάν έκδοση credits |
| Supply chain | Vendored Go build | Καρφίτσωμα εκδόσεων SDK. Οι υπογεγραμμένες ενημερώσεις υπάρχουν πειραματικά. |
| Δεδομένα εργασίας σε μη έμπιστο υπολογιστή | Δεν είναι εμπιστευτικά | Να δηλώνεται καθαρά ότι ο απομακρυσμένος worker βλέπει την είσοδο που λαμβάνει |

Τίμιο όριο: αν η εργασία τρέξει σε μη έμπιστο υπολογιστή, το GRGPU μπορεί να ελέγξει το αποτέλεσμα και, για ντετερμινιστική εργασία, να το επανελέγξει. Δεν μπορεί να υποσχεθεί ότι ο απομακρυσμένος χειριστής δεν διάβασε την είσοδο. Εμπιστευτική εργασία θέλει έμπιστο worker ή τοπική εκτέλεση.

Το sandboxing είναι **PROPOSED**. Οι σημερινές εργασίες είναι allowlisted kernels. Ένας μελλοντικός inference worker θέλει ισχυρότερο sandbox πριν δεχθεί μη έμπιστα μοντέλα.

Οι agents δεν αποκτούν δικαιώματα διαχειριστή ή developer από ένα grant εκτέλεσης εργασιών.

## 14. Έρευνα

Τα stars διαβάστηκαν στις 2026-12-26 και δείχνουν προσοχή, όχι καταλληλότητα.

### Model Context Protocol

- Ιστότοπος: https://modelcontextprotocol.io
- Repository: https://github.com/modelcontextprotocol/modelcontextprotocol
- Άδεια: μετάβαση από MIT σε Apache-2.0. Η τεκμηρίωση εκτός προδιαγραφής είναι CC-BY-4.0.
- Stars: 10007. Τελευταίο push: 2026-12-25.
- Κατάσταση: ενεργή προδιαγραφή. Μεταφορές: stdio και Streamable HTTP. Η αναθεώρηση 2026-07-28 αλλάζει τη συμπεριφορά συνεδρίας του Streamable HTTP, άρα η υλοποίηση πρέπει να καρφιτσώσει έκδοση πρωτοκόλλου.
- Πλεονέκτημα: είναι ήδη το κοινό interface εργαλείων για τις πλατφόρμες της ενότητας 4.1.
- Περιορισμός: το MCP εξουσιοδοτεί εργαλεία για ένα μοντέλο. Δεν δίνει από μόνο του ταυτότητα GRGPU, credits ή επαλήθευση εργασιών.
- Ταιριάζει με AGPL αν υλοποιηθεί το πρωτόκολλο ή αν ενσωματωθεί SDK MIT/Apache με τα notices.
- Ενσωμάτωση: ναι, ως μεταφορά εργαλείων agent. Το σημερινό MCP του GRGPU είναι μικρό υποσύνολο stdio και πρέπει να αντικατασταθεί από επίσημο SDK ή από προσεκτικά εκδομένη υλοποίηση.

| SDK | Repository | Άδεια | Stars | Καταλληλότητα |
|---|---|---|---|---|
| Go | https://github.com/modelcontextprotocol/go-sdk | Μετάβαση MIT / Apache-2.0 | 5509 | Καλύτερη εφαρμογή στον πυρήνα Go |
| TypeScript | https://github.com/modelcontextprotocol/typescript-sdk | Μετάβαση άδειας | 13993 | Για μελλοντικό JS SDK |
| Python | https://github.com/modelcontextprotocol/python-sdk | MIT | 25254 | Για μελλοντικό Python SDK |

### A2A

- Ιστότοπος: https://a2a-protocol.org
- Repository: https://github.com/a2aproject/A2A
- Άδεια: Apache-2.0
- Stars: 27078. Προδιαγραφή που αναφέρει το project: 1.0.0. Project του Linux Foundation.
- Πλεονέκτημα: ανακάλυψη agents και ανταλλαγή εργασιών χωρίς κοινή χρήση εσωτερικών εργαλείων.
- Περιορισμός: δεν προγραμματίζει GPU και δεν επαληθεύει αποδείξεις compute.
- Ενσωμάτωση: προαιρετικός προσαρμογέας στην alpha.8. Δεν απαιτείται για το MVP.

### Volunteer computing

| Project | Ιστότοπος | Κώδικας | Άδεια | Stars | Σημείωση |
|---|---|---|---|---|---|
| BOINC | https://boinc.berkeley.edu | https://github.com/BOINC/boinc | LGPL-3.0 | 2553 | Ενεργό. Κεντρικοί servers μοιράζουν εργασία. |
| World Community Grid | https://www.worldcommunitygrid.org | Χρησιμοποιεί BOINC | Το client είναι BOINC. Δεν είναι όλες οι ερευνητικές εφαρμογές ανοιχτές. | n/a | Ξεκίνησε ως φιλανθρωπία IBM και πέρασε στο Jurisica Lab / UHN. |
| Folding@home | https://foldingathome.org | https://github.com/FoldingAtHome/fah-client-bastet | GPL-3.0 για το client repository που διαβάστηκε | 185 | Οι servers του project μένουν υπό τον φορέα του project. |
| SETI@home | ιστορικό | Project BOINC | n/a | n/a | Σταμάτησε να μοιράζει εργασία το 2020. Αποσύρθηκε. |

Μαθήματα προς χρήση: παύση όταν επιστρέφει ο ιδιοκτήτης, allowlist projects, επαληθευμένα αποτελέσματα, δημόσια αναγνώριση μόνο με συγκατάθεση, καμία δήλωση ενέργειας χωρίς μετρητή.

Μαθήματα που δεν αντιγράφονται: υποχρεωτικός κεντρικός scheduler, κλειστά ερευνητικά binaries και badges από ανεπαλήθωτη αυτοδήλωση.

Κώδικας BOINC ή Folding δεν μπαίνει στο GRGPU χωρίς ρητή απόφαση και τήρηση αδειών.

### Άλλα frameworks

| Project | Ιστότοπος | Repository | Άδεια | Stars | Χρήση |
|---|---|---|---|---|---|
| Ollama | https://ollama.com | https://github.com/ollama/ollama | MIT | 191404 | Τοπικό runtime που ένας worker μπορεί αργότερα να καλέσει. Σε αυτή τη μελέτη δεν βρέθηκε ως MCP host από μόνο του. |
| LangChain | https://docs.langchain.com | https://github.com/langchain-ai/langchain | MIT | 151189 | Καταναλωτής MCP. Δεν γίνεται εξάρτηση του GRGPU. |
| CrewAI | https://crewai.com | https://github.com/crewAIInc/crewAI | MIT | 62258 | Το ίδιο. |
| AutoGen | https://microsoft.github.io/autogen/ | https://github.com/microsoft/autogen | Πεδίο άδειας CC-BY-4.0. Το repository είναι archived. | 62037 | Να μην γίνει εξάρτηση. |
| LM Studio | https://lmstudio.ai | προϊόν, όχι απαιτούμενη βιβλιοθήκη | proprietary εφαρμογή | n/a | Τεκμηριωμένος MCP host από την 0.3.17. **NOT TESTED** με το GRGPU. |

Η δημοτικότητα δεν είναι λόγος να ενσωματωθούν. Το GRGPU εκθέτει MCP και REST και αφήνει κάθε framework να συνδεθεί.

## 15. Πόροι και κλίμακα

Οι αριθμοί είναι εκτιμήσεις σχεδιασμού, όχι νέες μετρήσεις. Η χωρητικότητα Internet των δύο Genesis είναι **NOT TESTED**.

Genesis relay: 1 vCPU για μικρή δοκιμή, 1 GB RAM ελάχιστο και 2 GB προτιμότερο, λίγα GB δίσκου, δημόσια TCP 7741, χωρίς GPU.

Προεπιλογές υποδομής: 64 peers, 128 συνδέσεις, 32 εργασίες relay, μήνυμα 1 MiB, 600 αιτήματα το λεπτό, 4 MiB/s, αποθήκη 1024 MiB, 168 ώρες διατήρηση.

Δύο Genesis αρκούν για δοκιμή discovery, failover και relay. Δεν είναι σχέδιο παγκόσμιας χωρητικότητας. Εκατοντάδες εταιρικές GPU θέλουν πολλούς workers και ελεγκτή οργανισμού. Ο Genesis δρομολογεί και κρατά metadata.

Raspberry Pi, mini PC και NAS μπορούν να τρέξουν Genesis ή CPU worker αν φτάνουν RAM και δίσκος. Δεν θεωρούνται μηχανές μεγάλων GPU εργασιών. Το Docker είναι εφικτό για το headless binary και δεν συσκευάστηκε σε αυτή τη μελέτη.

Υπάρχουν cross-compiled builds για Windows, Linux, macOS, x64 και ARM64 από προηγούμενη εργασία. Σε αυτό το workspace εκτελέστηκε μόνο Linux x64. ARM και macOS είναι **NOT TESTED**.

## 16. Μικρότερο ασφαλές MVP

Μετά τις δοκιμές Internet της alpha.6a, και μόνο με νέα έγκριση:

1. Πιστοποιητικό delegated agent με λήξη, allowlist εργασιών, όριο credits και ανάκληση.
2. Headless κωδικός pairing και χωριστό Agent Pairing QR.
3. Τοπικό stdio MCP και loopback REST.
4. Ένας ντετερμινιστικός τύπος εργασίας που ήδη επαληθεύεται.
5. Χωρίς αυτόνομη απόκτηση credits πριν από τον έλεγχο του ledger.
6. Χωρίς δημόσιο απομακρυσμένο MCP πριν από authentication και έλεγχο Origin.
7. Χωρίς A2A, fleet και badges στο MVP.

## 17. Απαντήσεις στα κεντρικά ερωτήματα

1. Ναι, χωρίς αντικατάσταση του mesh ή της μηχανής εργασιών. Η ταυτότητα agent, τα grants και το χωριστό API πρέπει ακόμη να χτιστούν. Είναι επέκταση, όχι μικρό patch.
2. Δεν απαιτείται κώδικας agents πριν από την εγκατάσταση των δύο Genesis. Απαιτούνται: ο ιδιοκτήτης να κρατήσει το seed εκτός σύνδεσης, απόφαση ότι το σημερινό κλειδί είναι κλειδί δοκιμών, πραγματικές διευθύνσεις μόνο αφού υπάρξουν οι servers, και καμία αλλαγή firewall πριν το αποφασίσει ο ιδιοκτήτης. Πριν από επίσημη διανομή client απαιτείται production authority key υπό τον έλεγχο του ιδιοκτήτη.
3. Ναι, αργότερα, με λεπτό runtime ή τοπικό gateway. Σήμερα ο consumer χρειάζεται ακόμη διεργασία GRGPU.
4. Όχι σήμερα μόνο με απομακρυσμένο MCP ή REST. Υπάρχει τοπικό stdio MCP για TestLab. Μελλοντικός cloud agent μπορεί να χρησιμοποιήσει MCP ή REST αν είναι προσβάσιμο endpoint που ελέγχει ο ιδιοκτήτης. Οι remote connectors του Claude θέλουν δημόσιο HTTPS 443. Αυτό το μονοπάτι είναι **NOT TESTED** για το GRGPU.
5. Όχι σήμερα. Ο provider agent θα χρειαστεί worker και επαληθευμένες εργασίες πριν από οποιοδήποτε credit. Τα credits μένουν πειραματικά.
6. Όχι σήμερα. Αργότερα, με headless workers και ελεγκτή οργανισμού. Εκατοντάδες ή χιλιάδες GPU είναι πρόβλημα fleet, όχι inference πάνω στον Genesis.
7. Με υπογεγραμμένες αποδείξεις, chunk id που μετρά μία φορά και επαλήθευση αποτελέσματος. Η αυτοδηλωμένη χρήση δεν αρκεί.
8. Απόρριψη διπλού chunk id, απόρριψη ανεπαλήθευτου αποτελέσματος, λήξη grant, όριο ρυθμού σε νέες ταυτότητες και χωριστά test credits. Η αντίσταση σε Sybil μένει ατελής.
9. Οι agents καλούν Genesis ή gateway που τρέχει ο ιδιοκτήτης. Δεν υπάρχει υποχρεωτικό κεντρικό Agent Gateway.
10. Έκδοση και capability advertisement. MCP, REST και αργότερα προαιρετικό A2A ως προσαρμογείς πάνω στα ίδια grants και τις ίδιες εργασίες.
11. Ο Genesis μένει relay και registry. Οι υπηρεσίες agents μένουν προαιρετικές και κατά προτίμηση σε χωριστή διεργασία. Χωρίς GPU και χωρίς inference στον Genesis.
12. Παράθυρο συμβατότητας πρωτοκόλλου, υπογεγραμμένες ενημερώσεις και ανανέωση registry χωρίς αναβάθμιση client. Αναβάθμιση ενός Genesis κάθε φορά.
13. Delegated grant, τοπικό MCP και REST, ένας επαληθευμένος τύπος εργασίας, ανάκληση και λήξη. Χωρίς δημόσιο απομακρυσμένο API στο MVP.
14. Mesh, TLS, registry, κλειδιά ταυτότητας, ανάκληση συσκευής, επαληθευτής εργασιών, durable jobs, όρια, πρότυπο pairing του TestLab, σκελετός stdio MCP, πειραματικό reserve/settle, λογιστική του 1%.
15. Πιστοποιητικά agent, Agent Manager, Agent Gateway, OpenAPI, εξουσιοδοτημένο απομακρυσμένο MCP, κατηγορία donation στο ledger, ταυτότητα οργανισμού, πολιτική fleet, badges με συγκατάθεση.
16. Αρχική πρόσβαση ανθεκτική σε Sybil, εμπιστευτικός υπολογισμός σε μη έμπιστους hosts, ανάκληση μέσα σε partition, συναίνεση credits παραγωγής, ταυτότητα φυσικής GPU και πραγματικές δοκιμές Internet.
17. Τρία χωριστά αρχεία: υποχρεωτικό 1% της προσφερόμενης ισχύος, εθελοντική δωρεά compute, εθελοντική οικονομική υποστήριξη έξω από το πρωτόκολλο.
18. Αχρησιμοποίητη ισχύς, πρόσβαση σε έρευνα, δημόσια αναγνώριση με συγκατάθεση και δυνατότητα άμεσης παύσης. Όχι έλεγχος πρωτοκόλλου και όχι αγορασμένα credits.
19. Δημοσίευση μόνο επαληθευμένων συνόλων, μόνο με συγκατάθεση, με επιλογή ανωνυμίας. Τα badges διαβάζουν υπογεγραμμένες αποδείξεις. Καμία επινοημένη περιβαλλοντική δήλωση.
20. Πρώτα οι εκκρεμότητες Windows της alpha.6a και η πραγματική δοκιμή Internet των Genesis. Μετά απόφαση για production registry key. Μετά έγκριση του alpha.7 agent MVP. Η δοκιμή Genesis δεν καθυστερεί για ολόκληρο το οικοσύστημα agents.

## 18. Δοκιμές αποδοχής για μελλοντική υλοποίηση

Είναι **PLANNED**. Καμία δεν εκτελέστηκε ως δοκιμή agent σε αυτή τη μελέτη.

- Ο delegated agent υποβάλλει μία επιτρεπόμενη εργασία και δεν καλεί εργαλείο έξω από το grant.
- Το agent pairing απορρίπτεται από τους parsers recovery, developer pairing, device pairing και πρόσκλησης.
- Το Recovery QR απορρίπτεται από το agent pairing.
- Ληγμένο, ανακλημένο, σε παύση ή επαναλαμβανόμενο grant αποτυγχάνει.
- Το emergency stop μπλοκάρει την επόμενη εργασία.
- Αποσυνδεδεμένος worker δεν ξεκινά νέα εργασία μετά τη λήξη.
- Αποτέλεσμα χωρίς επαλήθευση δεν κάνει settle credits.
- Διπλό chunk id δεν πιστώνεται δεύτερη φορά.
- Τα test credits δεν μπαίνουν στο πειραματικό υπόλοιπο.
- Το developer token δεν γίνεται agent grant.
- Το απομακρυσμένο MCP απορρίπτει λάθος Origin και κλήση χωρίς authentication.
- Genesis χωρίς ρόλους agent συνεχίζει να κάνει relay σε clients alpha.6a.
- Το dashboard δείχνει Ελληνικά και Αγγλικά, light και dark, και δεν εμφανίζει ιδιωτικό κλειδί.
- Τα χειριστήρια οικονομικής υποστήριξης δεν αλλάζουν τα αποτελέσματα εργασιών.

## 19. Σχέδιο ενσωμάτωσης

1. Αξιολόγηση αυτής της μελέτης. Καμία αλλαγή κώδικα ακόμη.
2. Ολοκλήρωση των εγκεκριμένων διορθώσεων alpha.6a και της δοκιμής Internet των δύο κόμβων.
3. Απόφαση του ιδιοκτήτη για κλειδί δοκιμών ή production registry key.
4. Αν εγκριθεί, υλοποίηση του MVP της ενότητας 16 πίσω από flags, κλειστά από προεπιλογή.
5. Δοκιμή με έναν τοπικό agent host πριν από οποιαδήποτε δήλωση για cloud πλατφόρμα.
6. Μετά, donation mode, και ακόμη αργότερα corporate fleet και badges.

## 20. Αλλαγές πριν από την εγκατάσταση Genesis

Απολύτως απαραίτητα ως αποφάσεις και φύλαξη, όχι ως κώδικας agents:

- Ο ιδιοκτήτης κρατά το seed του registry εκτός σύνδεσης.
- Το seed του Cursor Cloud αντιμετωπίζεται ως κλειδί δοκιμών.
- Δεν γράφονται δημόσιες διευθύνσεις Genesis πριν υπάρξουν οι servers και τα ονόματα.
- Δεν ανοίγουν θύρες firewall πριν το αποφασίσει ο ιδιοκτήτης.
- Δεν εγκαθίστανται agents, donation ή πληρωμές ως προϋπόθεση της δοκιμής Genesis.

Μπορούν να περιμένουν την alpha.7 ή αργότερα: όλη η εργασία agent, gateway, SDK, donation, corporate, badges και support footer, μηνύματα πρωτοκόλλου `0.7`, ledger παραγωγής.

Οι εκκρεμείς διορθώσεις alpha.6a της ενότητας 2 προχωρούν μόνο με χωριστή έγκριση. Δεν ανήκουν σε αυτή την εντολή έρευνας.
