# Emergency changes to protected branches

Nobody can push to `main` or merge into it without a second maintainer's approval, admins included. This page explains how an admin can make an exception during an emergency, and how to undo it straight afterwards.

## What is protected

| What | Rule | Who can bypass |
|---|---|---|
| `main` (ruleset "Main Branch") | Changes go through a PR with 1 approval and a passing `build` check. An approval is dismissed when new commits are pushed, and the last push must be approved by someone else. No force-push, no deletion. | Nobody |
| `beta` (ruleset "Beta Branch") | PR with 1 approval and a passing `build` check. No force-push, no deletion. | Repository admins, so they can push a test release |
| `v*` tags (ruleset "Release tags") | Release tags can't be deleted or moved. | Nobody |
| `release` environment | A release needs approval from a reviewer other than the person who triggered it. | Nobody |
| GitHub Actions | The default workflow token is read-only, and workflows can't approve PRs. | Not applicable |

Admins can still change these settings. Ruleset changes are logged in the organization audit log as `repository_ruleset.update`, which org owners can see. Merges that bypassed a rule show under **Settings → Rules → Insights**. That record is why the procedure below has to be followed exactly.

## When to use this

Use it only when the normal PR flow can't work in time. For example:

* A broken release is hurting users, and no other maintainer can review the fix soon enough.
* A rules or CI misconfiguration blocks every merge, including the PR that would fix it.
* There is an active security incident.

Don't use it to skip a slow review or for convenience. If another maintainer can review within a reasonable time, wait for them.

## Procedure

### Before you start

* Use `gh` logged in as a repository admin, with `jq` installed.
* Run every command in **one bash session**. If your shell is fish or something else that isn't POSIX, run `bash` first. Later steps reuse `$R` and `$ID` from step 3, so don't switch terminals.

Check that `gh` is using your admin account. It must print `true`; if not, run `gh auth switch`:

```sh
gh api repos/algorandfoundation/nodekit --jq .permissions.admin
```

This matters because GitHub only shows a ruleset's bypass list to admins. Anyone else sees nothing at all, so the checks below would wrongly report that no bypass is set.

### 1. Prepare the fix

* Open a PR with the smallest change that fixes the problem, with nothing unrelated in it.
* Let CI run.

Do this before turning the bypass on, so the bypass is only on for the merge.

### 2. Announce it

Post in the nodekit Slack channel:

* who you are;
* why the normal flow won't work;
* a link to the PR;
* how long you expect the bypass to be on.

### 3. Back up the ruleset

```sh
R=repos/algorandfoundation/nodekit
ID=$(gh api $R/rulesets --jq '.[] | select(.name=="Main Branch") | .id')
test -n "$ID" || echo "STOP: Main Branch ruleset not found"
gh api $R/rulesets/$ID > ~/main-ruleset.backup.json
jq -e '.bypass_actors' ~/main-ruleset.backup.json >/dev/null || echo "STOP: the backup has no bypass list, so gh is not using an admin account"
```

If either command prints `STOP`, don't go on.

### 4. Turn the bypass on, for yourself only

This adds you as the only bypass actor, in `pull_request` mode. You can then merge a PR without the usual requirements, but direct pushes stay blocked, so the change keeps a PR as its record.

```sh
ME=$(gh api user --jq .id)
gh api $R/rulesets/$ID \
  --jq "{name, target, enforcement, conditions, rules, bypass_actors: [{actor_id: $ME, actor_type: \"User\", bypass_mode: \"pull_request\"}]}" \
  | gh api -X PUT $R/rulesets/$ID --input -
gh api $R/rulesets/$ID --jq .current_user_can_bypass   # should print pull_requests_only
```

Don't change the bypass mode unless you have to:

* Use `"always"` only if a direct push is unavoidable, for example when the PR flow itself is broken. It also lets you force-push to `main` or delete it. Don't do either.
* Never use `"exempt"`. It skips the rules without leaving a bypass record in the audit log.

If GitHub rejects the `User` bypass actor, use `{actor_id: 5, actor_type: "RepositoryRole", ...}` instead. That lets every repository admin bypass, so keep the window as short as you can and say so in the channel.

### 5. Merge

On the PR, tick **Merge without waiting for requirements to be met (bypass rules)** and merge. Alternatively, run:

```sh
gh pr merge <number> --admin
```

The option is only available while the bypass is on.

### 6. Turn the bypass off

Do this straight away, even if the fix didn't work. If you need another attempt, go back to step 4 later.

```sh
gh api $R/rulesets/$ID \
  --jq '{name, target, enforcement, conditions, rules, bypass_actors: []}' \
  | gh api -X PUT $R/rulesets/$ID --input -
gh api $R/rulesets/$ID --jq '.bypass_actors // error("bypass list not returned: use an admin account") | length'   # should print 0
```

Then ask a second admin to run the last command and confirm in the channel that the bypass is off. Nothing else will notice if this step is forgotten.

If anything looks wrong, restore the backup:

```sh
jq '{name, target, enforcement, conditions, rules, bypass_actors}' ~/main-ruleset.backup.json \
  | gh api -X PUT $R/rulesets/$ID --input -
```

### 7. Follow up

Within one working day:

* Post in the nodekit Slack channel that the bypass is off. Link the PR and its entry under **Settings → Rules → Insights**.
* Ask another maintainer to review the merged change after the fact. If they find a problem, fix it through the normal PR flow.
* If the emergency showed that a rule is wrong, change it through a PR or a ticket, not by leaving the bypass on.

## Release tags

The "Release tags" ruleset has no bypass, so a published `v*` tag can't be moved or deleted. Don't do either, even in an emergency. Users rely on a tag always pointing at the same commit. Fix forward instead: merge the fix and let the pipeline publish a new version.

## Releasing without a second reviewer

The `release` environment needs a reviewer other than the person who triggered the release, and admins can't bypass it. If no second reviewer is available in an emergency, follow the same steps:

* Announce it in the nodekit Slack channel.
* In **Settings → Environments → release**, tick **Allow administrators to bypass configured protection rules**.
* Approve and run the release.
* Untick the box straight away.
* Follow up as in step 7.
