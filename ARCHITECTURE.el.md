# GRGPU ∞ · ARCHITECTURE

Κάθε κόμβος έχει και τους δύο ρόλους. Η Go ενσωματώνει την τοπική διεπαφή. Το mesh.go ανακαλύπτει κόμβους, το access.go συνδέει συσκευές, το api.go ελέγχει συνεδρίες, το hardware.go παρακολουθεί όρια και το work.go αναθέτει, υπολογίζει και επαληθεύει. Οι προαιρετικοί αναμεταδότες μεταφέρουν κρυπτογραφημένα δεδομένα. Η λειτουργία συνεχίζεται χωρίς ιστοσελίδα.

```mermaid
flowchart TD
 A[Requester] --> B[Local tile queue]
 D[mDNS / PEX / private DHT] --> B
 B --> C[Provider A ACL]
 B --> E[Provider B ACL]
 C --> F[CPU or WebGPU]
 E --> G[CPU or WebGPU]
 G --> H[CPU verification]
 F --> H
 H -->|retry| B
 H -->|verified| I[PNG and optional test credits]
```

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
