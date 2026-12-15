#!/usr/bin/env bash
# Run on a disposable CI checkout. Never execute the merged tree with write access.
set -euo pipefail
tag=$(gh api repos/dagucloud/dagu/releases/latest --jq .tag_name)
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
git fetch --no-tags https://github.com/dagucloud/dagu.git "refs/tags/$tag"
sha=$(git rev-parse 'FETCH_HEAD^{commit}')
echo "$tag $sha"
if git merge-base --is-ancestor "$sha" HEAD; then exit 0; fi
branch="upgrade/$tag"
if [[ -n $(gh pr list --head "$branch" --state all --json number --jq '.[0].number // empty') ]]; then exit 0; fi
if git ls-remote --exit-code origin "refs/heads/$branch" >/dev/null; then exit 0; fi
git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git merge --no-commit --no-ff "$sha" || git rev-parse --verify MERGE_HEAD
# Preserve our workflows and the initial archived copies across upgrades.
git restore --source=HEAD --staged --worktree -- .github/workflows .github/upstream-workflows
files=$(git diff --name-only --diff-filter=U)
if [[ -n $files ]]; then
  title="Resolve Dagu $tag merge conflicts"
  if [[ -z $(gh issue list --state all --search "in:title $title" --json title --jq '.[].title' | grep -Fx "$title" || true) ]]; then
    gh issue create --title "$title" --body "Upstream $sha conflicts with $(git rev-parse HEAD). Deployment unchanged. Review these paths before preparing a manual upgrade PR.

$files"
  fi
  echo "::warning::Merge conflicts for $tag. Production remains unchanged."
  exit 0
fi
git commit -m "Merge Dagu $tag for compatibility review"
echo "candidate=$(git rev-parse HEAD)" >> "$GITHUB_OUTPUT"
git push origin "HEAD:refs/heads/$branch"
compare="https://github.com/$GITHUB_REPOSITORY/compare/custom...$branch?expand=1"
gh pr create --base custom --head "$branch" --title "Review Dagu $tag" --body "## Summary
Evaluate upstream $tag ($sha) with the local CLI continuation features.

## Changes
Merge the upstream release while retaining private CI workflows.

## Core change
Review the upstream diff and release notes at https://github.com/dagucloud/dagu/releases/tag/$tag.

## Testing
See the compatibility job on the upgrade branch. Verify a local data snapshot before deployment.

## Performance
Review upstream runtime changes before approving.

## Compatibility
No automatic deployment. Compare upstream workflow files separately. Require a snapshot for rollback." ||
  gh issue create --title "Review Dagu $tag" --body "Open the upgrade PR manually at $compare. Check the compatibility job before merging."
