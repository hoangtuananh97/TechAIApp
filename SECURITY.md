# Security

Please report security problems privately: open the [Security tab](https://github.com/hoangtuananh97/TechAIApp/security/advisories/new) and choose "Report a vulnerability". Do not open a public issue.

Tell us the version of TechAIApp, the system, the steps, and what an attacker could do. Leave out private documents and keys.

Fixes go into the newest version only, so please check that the problem is still there in the [latest release](https://github.com/hoangtuananh97/TechAIApp/releases/latest).

Of special interest:

- a document, web page, model or imported workflow that reads, changes or sends files without the person's OK,
- a request that leaves the computer although nobody asked for it,
- a way around the signature of an update or the checksum of a download,
- access to the engines, which listen on 127.0.0.1, from another program or a website.

## Check a download

Each release has a `SHA256SUMS` file and a proof of where the packages were built:

```sh
gh attestation verify techaiapp-mac-arm64.dmg --repo hoangtuananh97/TechAIApp
```

The app only installs updates whose list is signed with the key of the project.

<!-- Changed for TechAIApp: names and links. Original: Emree - Local AI, see NOTICE. -->
