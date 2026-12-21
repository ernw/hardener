   # Changelog

   ## Unreleased

   - `scripts/build-release.sh <tag>` builds any tag from a temporary clean
     checkout into `dist/<tag>/` and always uses the official Go toolchain
     it pins instead of the local Go. A patched distribution Go (nixpkgs)
     produced different binaries before; the v1.3 binaries rebuilt on Linux
     now match the published ones byte for byte

   ## v1.3 : 2026-12-21

   Release:

   - Binaries for linux-amd64, linux-arm64 and darwin-arm64 with one
     `SHA256SUMS` file. Releases are not signed; builds are reproducible
     with `scripts/build-release.sh <tag>` (pinned Go version, `-trimpath`,
     clean checkout), so a binary can be checked by rebuilding it. See
     "Verifying a Release" in the README
   - The stale `hardener.sha256` in the repository root is removed

   ### Level-aware reporting and a `--fail-on` gate

   - Failed checks now print their security level, an urgency wording for it,
     the description, the risk note and the fix (or the manual procedure)
     next to the expected value, the actual output and the command. A bare
     id/expected/got line no longer hides that an optional control failing on
     an unmodified system is a deferrable hardening step.
   - After the run, a findings recap groups every failure by urgency: MUST
     (baseline), SHOULD (medium, high), MAY (optional). Command errors and
     fixes that did not take effect are marked; manual and skipped checks are
     not findings. Manual baseline checks get their own recap line, "MUST
     confirm by hand", since the gate cannot see them.
   - The check pass rate is reported per security level and overall, the
     overall labelled unweighted. The rate itself is unchanged: skipped and
     manual checks stay out, and a fix counts only when its re-check passed.
   - Report JSON gains the optional `security_level` and `risk_level` fields
     per check, the same pattern as the existing `error`, `manual` and
     `skip_reason` fields. Reports from before this change load unchanged.
   - New `--fail-on <level>` flag on `audit` and `fix`: the run exits with
     code 2 when a check at that level or a more required one fails, errors,
     or was fixed without effect. Manual and skipped checks never block;
     without the flag the exit-code behaviour is unchanged.

   Fix verification and rollback safety (issues #13 to #18):

   - Checks are re-run after each fix; only a passing re-check counts as
     fixed. Fixes that exit 0 but leave the check failing are reported as
     "not effective" (#13)
   - Rollback removes files that a fix created instead of leaving them empty,
     and recreates files that a fix deleted (#14)
   - A fix is skipped when its pre-fix backup cannot be taken; file modes are
     read with `sudo stat` instead of being guessed (#15)
   - Rollback records are written before the fix runs and completed after it;
     an interrupted fix leaves a pending record that rollback can still
     restore (#16)
   - Rollback checks that a file still holds the post-fix content and
     re-reads it before replacing it (#17)
   - Live kernel values referenced by a check are recorded and restored on
     rollback on Linux (#18, partial: package transactions are not covered)
   - New `runs.json` fields are optional; records from older versions still
     roll back

   Bug fixes:

   - A counting grep that matches nothing is a failure, not an error, in every
     spelling of the flag (`-ic`, `-Eci`, `-v -c`, `--count`, `egrep -c`), not
     only the literal `grep -c`, also inside a quoted `sh -c '...'`. Every
     command the old rule accepted is still accepted. Fixes
     airdrop-discoverability-restricted and filevault-recovery-present-check
     in the macOS 26 ruleset
   - `security_level: optional` checks can run: `--security-level optional`
     selects every check. `high` still excludes them. Levels are
     case-insensitive, an unknown `--security-level` is rejected instead of
     silently running baseline, and checks with an unknown level are listed
   - `fix --dry-run` was ignored and applied every fix; it now audits and
     lists the fixes it would apply. `--arch`, which never had an effect, is
     deprecated
   - Suite summaries count errors from the recorded error instead of searching
     the output for "error", and count manual checks separately. Manual checks
     no longer raise the check pass rate, and audits no longer print a 0% fix
     rate
   - A failed check shows the command and expected value of the distro
     override that ran
   - `--path` mode keeps `--profile`, `--label` and the distro name, and
     matches the guide's `arch` like suites do (case-insensitive, `amd64` =
     `x86_64`)
   - Suites declaring `os: linux` no longer run, fixes included, on macOS;
     per-check `os`/`arch` lists are applied. `aarch64` matches `arm64` like
     `x86_64` matches `amd64`
   - The report message names the file actually written (under the working
     directory, not the binary's)
   - A directory as `affected_file` no longer blocks the fix (`/var/log`,
     `/var/log/journal`, `/etc/apparmor.d/` in the Linux ruleset); rollback
     does not cover it
   - Rollback handles `systemctl mask` links: the fix's record completes, and
     rollback removes the link instead of failing and skipping the live-state
     hooks for all other files. It never writes through such a link
   - The rollback hook restarts `sshd.service` or `ssh.service`, whichever
     exists, and only if running; it reloads systemd after restoring unit files
   - A `---` line inside a block scalar (e.g. a heredoc in a `fix: |`) no
     longer splits the YAML document; `---` elsewhere separates documents at
     any indentation, as before
   - Test harness: summaries wrapped at a hyphen (`distro- skipped`) are
     parsed, and fixes that were not effective count as still failing in FX_F

   Fix mode and output (found testing on a macOS 27 device):

   - A fix no longer runs when its check exits with an error (any non-zero
     exit other than a counting grep that matched nothing): the current state
     is unknown and the re-check would fail the same way. The report records
     the reason in the new optional field `fix_skipped`; `fix --dry-run` lists
     it instead of the planned fix. Manual fixes are unaffected.
     **Ruleset impact:** a check that signals non-compliance through its exit
     code (`grep -q ... && [ ! -f ... ]`, `grep -c` on a file the fix creates)
     is no longer fixed. Write checks that exit 0 and print a value, e.g.
     `grep -c ... 2>/dev/null || echo 0`. The current Linux ruleset already
     does; against ernw/hardening revisions c06afc0 and fa44478 the pass and
     fix results are unchanged, against older revisions only fixes that were
     already not effective are skipped
   - A fix command that exits non-zero is reported in the new optional field
     `fix_error`; `output` keeps the value the check found instead of the fix
     output. Manual fixes also keep the check's value
   - Without a terminal (pipe, log file, `ssh` without `-t`) messages are no
     longer wrapped at 60 columns and carry no trailing spaces, so quoted
     commands can be copied. On a terminal the output is unchanged
   - Runtime errors print once, without cobra's usage text
   - The macOS hardware overview no longer prints the serial number, hardware
     UUID or provisioning UDID, which ended up in logs and shared reports

   ## v1.2 : 2026-08-30

   - Rollback compares the restored content with the SHA-256 recorded before
     the fix and refuses to write the file when they differ

   ## v1.1 : 2026-08-30

   Reference build for the term paper. Additions over v1.0:

   - Distro-specific overrides via `distro:` YAML map with family fallback
   - Role profiles via `--profile` (`server`, `client`)
   - Suite label filtering via `--label`
   - Per-check `requires_command` / `requires_file` guards
   - Numeric comparison via `expected_op` (`>=`, `>`, `<=`, `<`)
   - PATH prepend of `/usr/local/sbin`, `/usr/sbin`, `/sbin`
   - Cross-distro test harness (`testing/`) with KVM/Vagrant integration
   - Published SHA-256 checksums for release binaries

   ## v1.0 — 2026-02-23

   Initial release; published as ERNW White Paper 77.
