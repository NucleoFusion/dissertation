# Dissertation - Nucleo 
Attested node identity for SPIRE when the server isn't reachable at boot, using AMD SEV-SNP.

> **Status:** early design stage. Nothing is implemented yet unless a phase below says so.

## Overview

**Problem.** SPIRE assumes a node can reach the SPIRE server when it boots. Edge nodes often can't. Existing TEE-based SPIRE attestors work as a live challenge with the server, and the usual workaround is to keep retrying until the server answers. Until then, the node has no identity at all.

**Idea.**
1. At boot, the node creates its own keypair inside a SEV-SNP VM.
2. It asks the AMD Secure Processor for a signed report that includes a hash of its public key.
3. A peer that already holds a SPIRE identity checks the report and, if valid, issues a short-lived **provisional** credential.
4. When the server is reachable, the node upgrades to a full SVID through normal node attestation.

**Scope.** Boot and reboot only. Peers are configured in advance. Peer discovery, multi-peer approval and ongoing SVID renewal are future work.

## Structure

```
attester/     Attester interface; fake implementation (testing) and real SEV-SNP implementation
keystore/     identity key generation; wrapping with the SP-derived key; reload on reboot
attcert/      self-signed certificate carrying the report; evidence extraction
verifier/     checks the report, AMD chain, key binding and policy
challenge/    nonce issuing and checking; signature over the nonce
peer/         peer verification and provisional credential issuing
spireplugin/  SPIRE node attestor plugin (agent and server sides)
cmd/          small demo programs
```

## Phases

| # | Phase | What it contains | Done when | Status |
|---|---|---|---|---|
| 1 | Attestation with the SP | Keypair, report bound to the key hash, attested certificate, verifier, key wrapping and reboot continuity | Verifier accepts valid evidence and rejects tampered evidence, in fake mode and on a real VM | In Progress |
| 2 | Peer verification | Nonce challenge, peer checks evidence, short-lived provisional credential, time-capped extension | A peer issues or extends a credential only after fresh evidence | Not started |
| 3 | Testing and proof-checking | Attack tests (replay, unregistered TEE, wrong measurement, expired or over-cap identity), real-hardware runs, latency and size | Each attack fails for the right reason, and results are labelled simulated or real | Not started |
| 4 | SPIRE/SPIFFE plugin | Node attestor plugin that accepts TEE-attested reports | A node attests to a SPIRE server through the plugin | Not started |
| 5 | Upgrade on live connection | Provisional identity upgraded to a full SVID once the server is reachable, linked by the same key | A node with a provisional identity receives a full SVID | Not started |
| 6 | Write-up | Design, limitations, future work | Draft reviewed by mentor | Not started |
