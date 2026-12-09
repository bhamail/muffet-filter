# Update vendored file action

This composite action downloads a file from a public GitHub repository, updates the matching file in the checked-out repository, and creates or updates a pull request for the change. The caller must check out its repository first and grant the workflow `contents: write` and `pull-requests: write` permissions.

The repository or organization must also allow GitHub Actions to create pull requests in its Actions settings. Pull requests created with the default `GITHUB_TOKEN` generally do not trigger other workflows, so required PR checks may not run. To trigger those workflows, supply a GitHub App installation token via the `token` input, with appropriate repository contents and pull request permissions; configure checkout to use that token too. Store credentials as secrets, not in the workflow file.

After this action is committed to the `main` branch of `bhamail/muffet-filter`, a consumer can schedule it like this:

```yaml
name: Update muffet-filter wrapper

on:
  workflow_dispatch:
  schedule:
    - cron: '0 12 * * 1'

permissions:
  contents: write
  pull-requests: write

jobs:
  update-wrapper:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: bhamail/muffet-filter/.github/actions/update-vendored-file@main
        with:
          source-repository: bhamail/muffet-filter
          source-file: .muffet-filter/mfw
          destination-file: .muffet-filter/mfw
          executable: 'true'
          pull-request-branch: automation/update-muffet-filter-wrapper
          pull-request-title: Update muffet-filter wrapper
          commit-message: Update muffet-filter wrapper
```

In this example, the workflow checks out the consumer repository, then runs the reusable action from `bhamail/muffet-filter`. The action fetches `.muffet-filter/mfw` from that upstream repository's `main` branch (the action's default `source-ref`), and compares it with `.muffet-filter/mfw` in the checked-out consumer repository. If the contents differ, it commits the updated file to `automation/update-muffet-filter-wrapper` and opens or updates a pull request with the given title and commit message. If the files already match, there is no file change to propose. The permissions allow the workflow token to push the update branch and manage the pull request.

The action preserves permissions on an existing destination. For a new destination, `executable: 'true'` makes the wrapper executable; the default is `false` for non-executable files. Only the destination is staged for the pull request. Updating replaces any local customizations, so review the changes before merging.

The `main` reference above tells GitHub to use the action files from that branch, so action changes take effect automatically. For a pinned version, use an exact release tag or commit SHA instead.

## Client setup example

1. In your GitHub repository, enable **Settings → Actions → General → Allow GitHub Actions to create and approve pull requests** (your organization may also need to allow it).
2. Create `.github/workflows/update-mfw.yml` in your repository with the complete YAML example above. If your wrapper is elsewhere, change `destination-file` to its path.
3. Commit and push the workflow to your default branch. In the **Actions** tab, select **Update muffet-filter wrapper** and choose **Run workflow** to check immediately; it will also run weekly.
4. If the upstream wrapper differs, review and merge the resulting pull request. If it matches, no update PR is needed. See the token note above if your PR checks must run automatically.

Depending on your repository's Actions settings, a maintainer may need to approve workflow runs on a bot-created pull request before they run. This approval does not trigger workflows suppressed by the default `GITHUB_TOKEN`.
