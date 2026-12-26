# Operations

One process serves the web client and the JSON API to one person. It reads GitLab with the token of that person.

## Run with Docker

You need [Docker](https://www.docker.com/) and the variable `GITLAB_TOKEN`, set as in the [quick start](../README.md#quick-start).

1. Build the image:

   ```sh
   docker build --tag mr-monitor .
   ```

2. Start the app. Leave `GITLAB_URL` out for GitLab.com:

   ```sh
   docker run --rm --publish 127.0.0.1:8080:8080 --volume mr-monitor:/data --env GITLAB_TOKEN --env GITLAB_URL=https://gitlab.example.com mr-monitor
   ```

3. Open <http://localhost:8080>.

Keep `127.0.0.1` in `--publish`. The app has no sign-in, so without it anyone in your network could read your merge requests. The volume `mr-monitor` keeps your snoozes, self-reviews and follows.

## Run without Docker

The [quick start](../README.md#quick-start) builds the client and runs the server from the source. To build a program that starts faster:

```sh
go build -trimpath -o bin/mrmonitor ./cmd/mrmonitor
./bin/mrmonitor
```

Start it from the project folder, or set `WEB_DIR` to the built client. It prints its address once it answers requests. Stop it with Ctrl+C.

## Configuration

| Variable           | Default                                                                                 | Purpose                                                                               |
| ------------------ | --------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `GITLAB_TOKEN`     | none, required                                                                          | Personal access token with the `read_api` scope                                       |
| `GITLAB_URL`       | `https://gitlab.com`                                                                    | Address of your GitLab, with its path if it has one                                   |
| `WATCHED_BRANCHES` | none                                                                                    | [Branches to look for your commits on](rules.md#watched-branches), such as `beta,dev` |
| `PORT`             | `8080`                                                                                  | Port the server listens on                                                            |
| `HOST`             | `127.0.0.1`                                                                             | Address it listens on: `localhost`, a loopback address, `0.0.0.0` or `::`             |
| `DATABASE_PATH`    | `mr-monitor/marks.db` in the [folder for settings](https://pkg.go.dev/os#UserConfigDir) | File that keeps your notes                                                            |
| `WEB_DIR`          | `dist`                                                                                  | Folder of the built client                                                            |

`0.0.0.0` and `::` are for containers. The server then refuses requests that name another host than this machine, but anyone who can reach the port can claim that name. Never use them on a computer without a firewall in front of the port.

## What it asks GitLab

- The queue is loaded every minute while its page is in view.
- Watched branches are checked every five minutes, one after another. A check ends after a minute; the branches left by then are "unclear".
- Flow is loaded when you open it, choose another period or come back to its window, unless that report is less than five minutes old. An open page does not reload it by itself.

All requests are reads. A large queue can take several seconds, because the threads of each merge request that has open ones are a question of their own.

## When something fails

The page names the problem and what to do about it. The output of the server has the details, such as the question that GitLab refused. The token is in neither.

If a snooze or another note is not saved, check that the server may write to the file in `DATABASE_PATH`. To forget all notes, stop the app and delete that file; this cannot be undone.
