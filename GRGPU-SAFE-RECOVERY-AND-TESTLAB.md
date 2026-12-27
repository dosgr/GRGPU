# GRGPU ∞ · Safe Recovery and remote TestLab tests

Status: procedure for the owner. These real tests were not executed on Windows, on a physical GPU, or over the real Internet in this build.

Use this only after the owner has the new alpha.6b Windows client and, for remote tests, after the owner has upgraded the Genesis nodes. This local build did not upgrade those servers. Test Center reads Genesis status by the public names GENESIS 01 ∞ and GENESIS 02 ∞.

## Recovery test

1. Use a spare identity or an identity the owner is willing to restore. Do not use a Recovery QR that must stay the only copy of a live identity unless a second safe copy already exists.
2. On the Windows client, open Identity and save the Recovery QR as PNG on the same computer.
3. Close the QR dialog. Do not photograph the QR. Do not send the PNG or the payload to chat, email, or a ticket.
4. Open Advanced settings, then Recover from Recovery QR.
5. Choose the PNG, or drop it on the drop area. Confirm the pasted field starts with `grgpu-recovery-v1` and does not start with `grgpu-test-pair-v1`.
6. Recover. Confirm the identity returns to Ready.
7. Delete extra copies of the PNG if the owner does not want them on disk. Keep the one offline copy the owner already decided to keep.
8. A Developer Pairing PNG must be rejected by the Recovery dialog.

If the Recovery QR and the root key are both lost, nobody can restore the identity.

## Stop tests

1. Create a Developer Pairing only for a named test node.
2. Accept it on the test computer from the dashboard. The token must not appear.
3. Run only an allowed test such as ping.
4. On the controller, press Stop tests and confirm.
5. The result must say local authorizations were revoked.
6. If a Genesis address is set and the test node is reachable, the result must count the remote authorization that confirmed the stop.
7. A later ping with the old grant must fail.
8. If the remote node does not answer, the result must say the remote authorization was not confirmed. That grant remains until the node receives the stop or the grant expires.

## Remote TestLab, after Genesis install

Do this only when the owner has decided the servers and the firewall.

1. Both Genesis health checks answer on localhost.
2. The signed registry contains the real node ids and public addresses.
3. TCP 7741 is reachable from the Windows test computers and from the controller. TCP 7742 stays closed to the Internet.
4. The Windows test node connects outbound. It does not open an inbound port.
5. The controller connects outbound to Genesis. It does not connect directly to the Windows computer.
6. Pair, ping, reject shell, then Stop tests.
7. Record PASS or FAIL from the Windows computers. A Linux result is not a Windows result.
8. A physical GPU result is recorded only from the owner's machine, and only if the owner confirms the adapter. A browser name or a pixel check is not that confirmation.

## What not to do

- Do not paste a Recovery payload into a remote form.
- Do not send the registry seed.
- Do not treat an unanswered remote stop as a completed remote revocation.
- Do not start Agent, Web Client, Web Widget, or corporate donation tests as part of this alpha.6a check.
