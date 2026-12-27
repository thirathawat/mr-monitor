# Security

## Report a vulnerability

Report a vulnerability through [GitHub's private vulnerability reporting](https://github.com/thirathawat/mr-monitor/security/advisories/new). Do not open an issue for one that is not fixed yet.

Include the release or commit you tested, the impact and the steps to reproduce it. Leave out real tokens, and the names and addresses of merge requests that are not public.

Fixes go to the `main` branch and into the next release. Earlier releases are not updated.

## How the token is protected

[Architecture](docs/architecture.md#security) describes how the token is handled, who can reach the app and which risk is accepted. Give the token only the `read_api` scope: the app needs no other.
