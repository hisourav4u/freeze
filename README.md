# freeze

Change-freeze-as-code. Deploys get blocked on weekends, holidays, peak windows and
during active incidents — enforced by a CI gate, not by someone remembering to nag
the channel.

```
$ freeze -f freeze.yaml
FROZEN — weekend freeze (Saturday)      # exit 1 → the deploy job fails
```

Most teams "have a freeze" as a Slack message and a hope. `freeze` turns the
calendar into a file in the repo and a gate in the pipeline: if it's frozen, the
step exits non-zero and the deploy doesn't happen.

## The calendar

Flat `key: value`, repeatable keys, timezone-aware — no YAML dependency:

```yaml
timezone: Asia/Kolkata
weekends: true
holiday: 2026-12-25
holiday: 2026-01-01
window: 2026-11-27..2026-11-30   # Black Friday / Cyber Monday peak — hands off
```

The timezone matters: `01:00` on the 25th in Kolkata is still the 24th in UTC, and
the freeze follows *your* calendar day.

## Use

```bash
go install github.com/hisourav4u/freeze@latest

freeze -f freeze.yaml                          # now
freeze -f freeze.yaml -at 2026-12-25T10:00:00Z # evaluate a specific time
freeze -f freeze.yaml -active-incident         # always freezes
```

Exit code is the contract: **0 = allowed, 1 = frozen** — so `freeze && deploy.sh`
does the right thing anywhere.

## In CI (GitHub Actions)

```yaml
- uses: hisourav4u/freeze@v1
  with:
    policy: freeze.yaml
    active-incident: ${{ vars.INCIDENT_ACTIVE }}   # wire to your incident system
# subsequent deploy steps only run if this one passed
```

See [`.github/workflows/example.yml`](.github/workflows/example.yml).

## Notes

- Freeze windows and holidays are inclusive calendar dates in the policy timezone.
- `active-incident` is an override you feed from your incident tooling — freeze
  doesn't guess whether you're in an incident, it just honours the flag.
- Break-glass is intentional and out of band: a human with merge rights can bypass
  the gate, and that bypass is visible in the run history. The gate is for the
  routine case, not for stopping a determined operator at 2am.

## Licence

MIT — see [LICENSE](LICENSE).
