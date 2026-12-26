# Rules

This is how MR Monitor decides where a merge request stands and what its numbers mean. The code is in `internal/review`, `internal/delivery` and `internal/flow`.

## Which merge requests are in the queue

The queue holds the open merge requests that you wrote, those you were asked to review, and those you follow. One that you wrote and review yourself counts as written by you.

Being an assignee does not put a merge request in the queue, because GitLab does not say what an assignee has to do.

## The next step

Each open merge request has one next step: the first in this list that applies.

### You are the author

| Step                   | When                                                                                    | Group              |
| ---------------------- | --------------------------------------------------------------------------------------- | ------------------ |
| Finish the draft       | It is a draft                                                                           | Drafts             |
| Resolve conflicts      | It conflicts with its target branch                                                     | Waiting for you    |
| Rebase                 | The project wants it rebased                                                            | Waiting for you    |
| Fix the pipeline       | Its latest pipeline failed, or the project requires one that passed and none is running | Waiting for you    |
| Make requested changes | A reviewer asked for changes                                                            | Waiting for you    |
| Reply to comments      | Somebody else wrote last in an open thread                                              | Waiting for you    |
| Pipeline is running    | The pipeline is not done                                                                | Waiting for others |
| Needs approval         | An approval is missing, or reviewers were asked and nobody approved                     | Waiting for others |
| Needs a reply          | You wrote last in every open thread                                                     | Waiting for others |
| GitLab is checking     | GitLab does not know yet whether it can be merged                                       | Waiting for others |
| Merge                  | GitLab says it can be merged                                                            | Waiting for you    |
| Check what blocks it   | GitLab names a reason that the app does not know                                        | Waiting for you    |

### You are a reviewer

| Step             | When                                                        | Group              |
| ---------------- | ----------------------------------------------------------- | ------------------ |
| Up to the author | It is a draft                                               | Waiting for others |
| Review           | You have not reviewed it, or were asked again               | Waiting for you    |
| Read the reply   | Somebody else wrote last in an open thread that you started | Waiting for you    |
| Up to the author | Nothing of the above                                        | Waiting for others |

One that you only follow says "Following" and waits for others. After it was merged or closed, it stays under "Merged or closed" until you unfollow it.

Notes that GitLab writes into a thread, such as those about a push, are not replies.

## The order

"Waiting for you" is sorted by step: conflicts, rebase, pipeline, requested changes, replies, reviews, replies to you, merges, and unknown reasons. Within a step, and in the other groups, the oldest merge request comes first.

A merge request is stacked on another when its target is the source branch of an open one in your queue, in the same project and not from a fork. Within a group, a stack stands together from its base up, at the place of its first member. If the target is a long-lived branch such as `develop` that itself has an open merge request, the merge requests into it count as stacked on that one.

## What you can note

These notes stay on your computer. GitLab does not know about them.

- **Snooze** hides a merge request until there is activity on it or its next step changes. A check by GitLab does not end a snooze. Neither does the result of a check during which you snoozed. A snooze that ended stays over, also when the merge request looks as before again.
- **Self-review** notes that you read your own diff through. It ends with the next commit.
- **Follow** adds a merge request by its link.

## Watched branches

With `WATCHED_BRANCHES` set, each of your open merge requests tells whether its commits are on those branches, for example on one that a test environment is deployed from.

| Text                          | Meaning                                                                |
| ----------------------------- | ---------------------------------------------------------------------- |
| On beta                       | Every commit is there, in this version or a later one                  |
| Older version on beta         | Only some commits are there, or one is from before you changed it      |
| Not on beta                   | No commit is there                                                     |
| Unclear whether it is on beta | There were too many commits to read them all, or GitLab did not answer |

A project without such a branch, or whose code you may not read, shows nothing about it.

A commit counts as the same when its author email and its author date are the same, because a cherry-pick and a rebase keep both. This has limits:

- Squashed commits are not found.
- A rebase after the cherry-pick shows "Older version", also when nothing else changed.
- A commit that was reverted on the branch still counts as there.
- Two commits that one author wrote in the same second count as one.
- At most 100 commits of a merge request and the latest 1,000 of a branch are compared.

## Flow

Flow is about the merge requests that you wrote, in the last 7, 30 or 90 days with today. A day begins at midnight in the time zone of your browser, or in UTC when the browser does not tell its time zone.

- **Time to merge** runs from opening to merging, nights, weekends and the time as a draft included.
- **Median** is the time that half of the merges took at most.
- **Three quarters merged within** is the third quartile, between the two nearest merges in proportion.
- **Slowest merges** are the five that took longest.
- **Open longer than usual** are your open merge requests, except drafts, that are older than the third quartile. Without a merge in the period, there is nothing to compare with.

Each number stands next to the one of the same number of days before.
