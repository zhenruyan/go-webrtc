# Security Policy

## Supported Versions

Security fixes are applied to the latest minor release line. Until a `v1.0.0`
release is tagged, only the `main` branch is actively maintained.

| Version | Supported          |
| ------- | ------------------ |
| main    | :white_check_mark: |
| < 1.0   | best effort        |

## Reporting a Vulnerability

Please **do not** open public GitHub issues for security vulnerabilities.

Instead, report privately via GitHub Security Advisories
("Report a vulnerability" under the Security tab), or contact the maintainers
directly.

When reporting, please include:

- A description of the vulnerability and its impact
- Steps to reproduce or a proof of concept
- Affected versions / commit
- Any suggested remediation

We aim to acknowledge reports within 72 hours and provide a remediation
timeline after triage. Coordinated disclosure is appreciated: please give us a
reasonable window to release a fix before public disclosure.

## Scope

gowebrtc delegates the ICE/DTLS/SCTP transport stack to
[pion/webrtc](https://github.com/pion/webrtc). Vulnerabilities in the underlying
transport should also be reported upstream to the pion project. Issues in this
project's own code (signaling protocol, client SDK, API layer, web SDK) are in
scope here.
