# MR Monitor

[![CI](https://github.com/thirathawat/mr-monitor/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/thirathawat/mr-monitor/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

MR Monitor shows which GitLab merge requests wait for you, and what to do next on each. It runs on your own computer, works with GitLab.com and self-managed GitLab, and only reads from GitLab.

![The queue: merge requests that wait for you, led by the next step such as resolving conflicts, then those that wait for others](docs/assets/queue.png)

- **Queue** sorts your merge requests, and those you were asked to review, by whom they wait for. You can snooze one until it changes, note that you read your own diff, or follow one in which you have no part.
- **Flow** shows how many of your merge requests were merged, how long that took, and which open ones are older than usual.

![The flow: three numbers next to the period before, the merges per day and the slowest merges](docs/assets/flow.png)

The pictures show made-up merge requests.

## Quick start

You need a [personal access token](https://docs.gitlab.com/user/profile/personal_access_tokens/) with the `read_api` scope, [Node.js](https://nodejs.org/) 24.15 or a later 24.x release, or 26 and later, and [Go](https://go.dev/) 1.26.12 or later. With [Docker](https://www.docker.com/) you need neither Node.js nor Go; see [Run with Docker](docs/operations.md#run-with-docker).

1. Get the source, install the packages and build the client:

   ```sh
   git clone https://github.com/thirathawat/mr-monitor.git
   cd mr-monitor
   npm ci && npm run build
   ```

2. Set the token without leaving it in the history of your shell. Paste it after this command and press Enter:

   ```sh
   read -rs GITLAB_TOKEN && export GITLAB_TOKEN
   ```

3. Set the address of your GitLab, unless it is GitLab.com:

   ```sh
   export GITLAB_URL=https://gitlab.example.com
   ```

4. Start the app:

   ```sh
   go run ./cmd/mrmonitor
   ```

5. Open <http://localhost:8080>.

[Operations](docs/operations.md) covers the other settings, such as watched branches, and what to do when something fails.

## What it keeps

The app has no account and sends nothing to anybody but your GitLab. The token stays in the memory of the process. Snoozes, self-reviews and follows are in one SQLite file on your computer.

## Tested with

The browser tests use a made-up GitLab. The questions were checked against the public schema of GitLab.com. No self-managed version has been tested yet; if yours refuses a question, please [open an issue](https://github.com/thirathawat/mr-monitor/issues/new/choose) with its version.

## Technology

| Part    | Built with                                                      |
| ------- | --------------------------------------------------------------- |
| Client  | React, TypeScript and Vite, with CSS Modules and TanStack Query |
| Server  | Go, with a JSON API for the client                              |
| Storage | SQLite                                                          |
| Tests   | Go tests, Vitest and Playwright                                 |

## Documentation

| Document                             | Read it to                                                |
| ------------------------------------ | --------------------------------------------------------- |
| [Rules](docs/rules.md)               | Learn why a merge request is where it is                  |
| [Operations](docs/operations.md)     | Configure and run the app, and solve problems             |
| [Architecture](docs/architecture.md) | Find where code belongs and how the parts work together   |
| [Design](docs/design.md)             | Change the interface without breaking its rules           |
| [Contributing](CONTRIBUTING.md)      | Set up the checks and prepare a change                    |
| [Security](SECURITY.md)              | Report a vulnerability and see how the token is protected |

## License

Released under the [MIT License](LICENSE).
