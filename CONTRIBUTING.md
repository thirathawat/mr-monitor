# Contributing

Keep each change focused on one problem, and describe that problem in the commit or pull request.

## Set up

Install the packages with `npm ci`. For work on the client, start the server and the development client in two terminals, with the variables of the [quick start](README.md#quick-start) or the [made-up GitLab](docs/design.md#check-a-change), and open <http://localhost:5173>:

```sh
npm run dev:server
```

```sh
npm run dev
```

The browser tests need their browsers once:

```sh
npx playwright install chromium firefox webkit
```

To vet the Go code before each commit, install [pre-commit](https://pre-commit.com/) and enable it:

```sh
pre-commit install
```

## Run the checks

| Command                     | Checks                                                |
| --------------------------- | ----------------------------------------------------- |
| `gofmt -l cmd internal e2e` | Go formatting; it should print nothing                |
| `go vet ./...`              | Common mistakes in the Go code                        |
| `go test -race ./...`       | Rules, questions to GitLab, storage and the server    |
| `npm test`                  | Client scripts                                        |
| `npm run lint`              | ESLint, including which folders may import which      |
| `npm run typecheck`         | Types                                                 |
| `npm run format:check`      | Prettier                                              |
| `npm run build`             | The production build                                  |
| `npm run test:e2e`          | The built app in three browsers with a made-up GitLab |

Run `npm run build` before `npm run test:e2e`, because the browser tests use the files in `dist`. Add `--project=chrome` to use one browser: `npm run test:e2e -- --project=chrome`. CI runs the same checks, and also builds and starts the Docker image.

Two TypeScript versions are installed on purpose. `tsc` is TypeScript 7, from the `@typescript/native` alias. ESLint loads TypeScript 6 through the `typescript` alias, because `typescript-eslint` does not support version 7 yet. Update both by hand; Dependabot may skip aliased packages.

## Make the change

- Read [Architecture](docs/architecture.md) for where code belongs, and [Design](docs/design.md) before changing the interface.
- Cover a changed behavior with a test that fails without the change.
- When the JSON between client and server changes, change both sides together with the samples in `internal/server/testdata`.
- Keep the app read-only towards GitLab.
- Use made-up names in tests, samples and pictures: `git.example.com`, `shop/api`, `mint`.
- Update the document that owns a fact when the fact changes, instead of repeating it elsewhere.
