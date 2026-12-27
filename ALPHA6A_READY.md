# GRGPU ∞ · alpha.6a readiness notes

The development registry contains no public Genesis address. After the real servers exist, create the authority key with `grgpu registry init`, sign the registry, and install the signed file. Do not invent addresses before that.

Local discovery uses a signed UDP beacon on port 7743. The mesh stays on TCP 7741. Health stays on localhost TCP 7742.

A client can find a local infrastructure node without typing an address. A signed registry can add a later node without a client upgrade. An unsigned or forged registry is rejected.

Verified chunk IDs and the 1% contribution chunk IDs are stored on disk and survive a reload.

Remote TestLab through the Genesis mesh is not finished. Cursor Cloud still cannot reach the owner's machines. The developer API remains loopback-only.

Measured local benchmark numbers are in the Greek report. They are loopback heap and connection measurements, not production capacity.
