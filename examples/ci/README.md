# ChangeTwin CI template

`changetwin-pr-gate.yml` is an example GitHub Actions workflow that runs
`changetwin check-diff` on every pull request touching a lab config or
topology file.

## How to use it

1. Copy `changetwin-pr-gate.yml` to `.github/workflows/changetwin-pr-gate.yml`
   in your repository.
2. Set `LAB_SUBDIR` (the directory holding `topology.clab.yml` and
   `configs/*.conf`) and optionally `LAB_POLICY` in the job `env`.
3. Add `FIREWORKS_API_KEY` as a repository secret.
4. Use a **self-hosted runner with Docker privileges** (the template sets
   `runs-on: self-hosted`): containerlab deploys FRR containers that cannot run
   on GitHub-hosted runners.
5. Open a PR whose description is the change ticket. The workflow extracts the
   base snapshot with `--git-ref origin/<base>...HEAD`, posts/updates a single
   PR comment (`pr-gate.md`), uploads `review-card.html` and `result.json` as
   artifacts, and fails the job on exit 1 (blocked) or 3 (error), as well as
   exit 2 (inconclusive).

The PR body is passed through an environment variable into a ticket file and
never interpolated directly into a shell line, avoiding script injection.

The base branch is passed to the gate step through the `BASE_REF` environment
variable and used as `origin/${BASE_REF}...HEAD`; no `${{ }}` expression is
interpolated inside the shell script.
