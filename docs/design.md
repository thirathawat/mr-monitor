# Design

The interface answers one question first: what should I do next? This describes the decisions that a change should keep.

## What each page is for

- **Queue** leads each row with the next step in words, because that is what differs from the list that GitLab has. The title links to GitLab, where the work happens. There is no page about a single merge request.
- **Flow** gives three numbers with the ones before, then the merge requests behind them. It does not judge a number as good or bad.

## Rules

- **Words before color.** The color of a step repeats its kind: fix, respond or merge. Each step also reads differently, so nothing is told by color alone.
- **Quiet actions.** Snooze, self-review and unfollow look the same on each row and never outweigh its title.
- **Nothing disappears silently.** After an action, a text says what happened. The focus moves to it when the pressed button is gone, but never away from where somebody works.
- **Old data stays in view.** When a load fails, the last queue stays below the problem. When the period of the flow changes, the last numbers stay, dimmed, while the new ones load. If those fail, only the problem is left, because old numbers under the name of another period would mislead.
- **Filters live in the address,** so that a reload, a bookmark and the back button keep them.
- **The chart has its numbers as a table.** The bars are for the eye; "Show the numbers" gives every value to a keyboard and a screen reader.

## Style

Colors, sizes and spaces are tokens in `src/client/styles/tokens.css`. Each color has a light and a dark value, chosen by the setting of the computer. The font is the one of the system, so the page loads nothing from elsewhere.

Text has a contrast of at least 4.5 to 1, except for numbers that are dimmed because others are loading. Sizes are in `rem`, so the text size of the browser works. A page must fit 320 pixels with doubled text. Controls are 44 pixels high on a touch screen.

## Text

Write in plain English, in sentence case and to the reader: "Nothing waits for you." A problem says what happened, then what to do. Name a control by what it does, such as "Try again".

## Check a change

`npm run test:e2e` looks for broken accessibility rules in light and dark, sideways scrolling and lost letters or focus in three browsers. To look at the pages without an account, start the made-up GitLab of those tests and the app beside it:

```sh
go run ./e2e/fakegitlab
```

```sh
GITLAB_URL=http://localhost:8081 GITLAB_TOKEN=made-up WATCHED_BRANCHES=beta go run ./cmd/mrmonitor
```

Pictures in the documentation come from there. Never add one of a real GitLab.
