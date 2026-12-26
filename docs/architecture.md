# Architecture

One Go server answers the JSON API and delivers the built web client. It reads GitLab for each request and keeps only the notes of the viewer. [Rules](rules.md) defines the terms used here.

```mermaid
flowchart LR
  client[Web client] -->|JSON| server[internal/server]
  server --> review[internal/review]
  server --> delivery[internal/delivery]
  server --> flow[internal/flow]
  server --> gitlab
  gitlab[internal/gitlab] --> review
  gitlab --> delivery
  gitlab --> flow
  sqlite[internal/sqlite] --> review
  gitlab -->|GraphQL, REST| api[(GitLab)]
  sqlite --> file[(marks.db)]
```

Arrows between packages are imports. `cmd/mrmonitor` imports all of them to wire them together. `server` imports `gitlab` only for its errors, which it turns into codes.

## Server

| Package             | Owns                                                                                | Must not know         |
| ------------------- | ----------------------------------------------------------------------------------- | --------------------- |
| `internal/review`   | The queue: next steps, order, stacks, snoozes, self-reviews, follows                | JSON, HTTP, storage   |
| `internal/delivery` | Whether commits are on watched branches                                             | JSON, HTTP, storage   |
| `internal/flow`     | How fast merge requests get merged                                                  | JSON, HTTP, storage   |
| `internal/gitlab`   | Questions to GitLab, paging, and the translation of its words into those of the app | The routes of the app |
| `internal/sqlite`   | The file with the notes                                                             | HTTP, GitLab          |
| `internal/server`   | Routes, status codes, the JSON of the client, and the built client                  | Storage               |
| `cmd/mrmonitor`     | Configuration, wiring, startup and shutdown                                         |                       |

`review`, `delivery` and `flow` each declare what they need to read as an interface, and `gitlab` implements all three. They do not import each other, so a rule of one can change alone.

- **A rule changes**, such as what counts as a reply: `review`, `delivery` or `flow` with its tests, and [Rules](rules.md).
- **GitLab adds a word or renames a field:** `gitlab` only. An unknown reason why something cannot be merged already shows as "Check what blocks it".
- **A step is added:** `review`, the samples in `internal/server/testdata`, and the label in `src/modules/queue`.

## Client

| Folder              | Holds                                                                                      |
| ------------------- | ------------------------------------------------------------------------------------------ |
| `src/client`        | The entry point and the global styles                                                      |
| `src/common`        | Components, hooks and functions that know nothing about merge requests                     |
| `src/modules/api`   | Everything about the server: requests, the shape of replies, cached queries, problem texts |
| `src/modules/queue` | The queue page                                                                             |
| `src/modules/flow`  | The flow page                                                                              |
| `src/modules/root`  | Routes, navigation and the frame around every page                                         |

`common` imports no module. `queue` and `flow` import only `api` and `common`; `root` imports the pages. ESLint checks this.

Each script has a folder of its own: `index.tsx` or `index.ts`, its spec beside it, and `types.ts`, `constants.ts`, `mappers.ts`, `locales.ts` and `styles.module.css` where it needs them. Every text that a person reads is in a `locales.ts`.

Valibot checks each reply before the client uses it. The bodies in `internal/server/testdata` are read by the tests of both sides, so a change on one side alone fails.

## Routes

| Route                                          | Does                                                    |
| ---------------------------------------------- | ------------------------------------------------------- |
| `GET /api/queue`                               | The queue by group                                      |
| `GET /api/deliveries`                          | The watched branches of each merge request              |
| `GET /api/flow?days=30&timeZone=Europe/Berlin` | The numbers of 7, 30 or 90 days                         |
| `PUT /api/snoozes/{id}`, `DELETE`              | Snoozes a merge request as it was shown, or wakes it up |
| `PUT /api/self-reviews/{id}`, `DELETE`         | Notes a self-review of a commit, or takes it back       |
| `POST /api/follows`                            | Follows the merge request behind a link                 |
| `DELETE /api/follows/{id}`                     | Unfollows it                                            |
| `GET /healthz`                                 | Answers 204 while the server runs                       |

A refusal is `{"error":{"code":"…"}}`. The client has the texts, and the log has the cause.

The branches have a route of their own because reading them can take a minute, and the queue should not wait for that.

## Questions to GitLab

GitLab scores each GraphQL question and refuses one above its limit, which is 200 without a token and 250 with one on GitLab.com. Two choices follow from that:

- Threads are read for each merge request that has open ones, not with the list. With the list, 50 merge requests took GitLab.com 11 seconds.
- Followed merge requests are looked up five at a time.

Fields that only a paid edition has, such as the number of missing approvals, are not used.

Questions run one after another. It keeps the load on GitLab low and the order of the answers simple, at the cost of a longer first load.

## Notes

`marks.db` has one table with a row for each note: the address of the GitLab, the merge request, the kind and a value. The value of a snooze is the time of the last activity with the next step, and that of a self-review is the latest commit. A note counts only while its value still fits, so nothing has to run in the background to end one.

## Security

The app has no sign-in, because it serves one person on one computer. These keep others out:

- It listens on `127.0.0.1` by default.
- It refuses a request whose `Host` is not this machine, so that a web page cannot read it by pointing its own name at `127.0.0.1`.
- It refuses changes that come from another site.
- The client opens only `http` and `https` links from GitLab.

The token is read from the environment, is sent only to `GITLAB_URL`, and is never logged, stored or given to the client. The client of GitLab follows no redirect, which could take the token elsewhere. Any other program of the same user can read the app and its environment; that risk is accepted.
