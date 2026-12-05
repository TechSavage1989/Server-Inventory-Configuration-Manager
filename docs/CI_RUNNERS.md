# Self-hosted Windows runners

CI and releases can run their Windows jobs on the owner's own build server
instead of waiting for GitHub's Windows machines (AGENTS.md rule 179). Nothing
changes until the repository variable below is set, and the jobs go back to
GitHub's machines by themselves when the runners are offline.

## How the choice is made

`scripts/ci_pick_runner.sh` runs first in `ci.yml` (job `plan`) and
`release.yml` (job `runner`) and prints what `runs-on` takes:

| Setting | Where | Meaning |
|---|---|---|
| `SIMM_WINDOWS_RUNNER` | Repository variable | Comma-separated labels of the runners, for example `self-hosted,windows,simm-ci`. Empty: GitHub's machines. |
| `SIMM_WINDOWS_RUNNER_MIN` | Repository variable | How many of those runners must be online (default 1). |
| `RUNNER_STATUS_TOKEN` | Repository secret | Fine-grained token for this repository only, **Administration: Read-only**. With it the runners are used only while enough are online; without it the variable alone decides. |

A pull request from a fork always runs on GitHub's machines, because this
repository is public. The published-upgrade check stays on a clean GitHub
machine. Signing is unchanged: the OIDC token comes from the job's `release`
environment, not from the machine.

## What a runner machine needs

The Windows tests change the machine they run on: they install DHCP, DNS, IIS,
NPS and Print Server, create and remove services, firewall rules and shares,
attach virtual disks, set per-user browser policies and use WinRM to
localhost. So each runner must be a **disposable Windows Server VM** that goes
back to a clean checkpoint after every job (runner registered with
`--ephemeral`), never the host itself. One runner runs one job at a time and a
CI run starts about 15 Windows jobs, so use four to six runner VMs.

Each VM: Windows Server 2022 or 2025, 4 vCPU, 8 GB, 80 GB disk; git, Python 3,
Microsoft Edge, Chocolatey, WinRM enabled, Windows PowerShell 5.1; the runner
running interactively under an auto-logon administrator (the native tests draw
real windows and read shell icons, which a service session cannot).
