# Development handoff

Read [`AGENTS.md`](AGENTS.md) first. This file records the current state for the next session.

## Current state

- **Version:** 1.3.1, from `VERSION` (1.0.0 was the first release).
- **Repository and update feed:** `TechSavage1989/weightmaxer` (public). Source and
  releases live here; installed copies read
  `https://api.github.com/repos/TechSavage1989/weightmaxer/releases/latest`.
- **Product name:** WeightMaxxer. Repository, website domain, data paths and identity
  marker retain their established names for compatibility.
- **Release assets:** primary `WeightMaxxer-win-x64.zip` (contains `WeightMaxxer.exe`,
  `README.txt`, `THIRD_PARTY_NOTICES.txt`), compatible `Weightmaxer-win-x64.zip`
  (contains `Weightmaxer.exe` plus the same documents), and `SHA256SUMS.txt`.
  The executables are identical. Existing updaters keep requesting the original package
  and replace the running filename, preserving shortcuts.
- **Platform:** Windows 10/11 x64 with the WebView2 Runtime. Built by cross-compiling
  with Go; no C toolchain.
- **Website:** https://weightmaxer.techsavage3d.com/ (custom domain; the old
  `techsavage1989.github.io/weightmaxer/` address redirects to it), the same `web/` interface in
  web mode (browser storage, export/import, no updater), deployed by the `pages` CI job
  on every push to `main` after all checks pass.

## Build and test

| Step | Command | Where it runs |
| --- | --- | --- |
| Release build and package | `python3 scripts/build.py` | Linux CI, any OS locally |
| Reproducibility | build twice, `cmp` the zips | Linux CI |
| Unit tests | `go test ./...` | Linux CI and Windows CI |
| Repository checks | `python3 -m unittest discover -s scripts -p "test_*.py" -v`, `python3 scripts/check_public_source.py` | Linux CI |
| Browser tests | `npm ci --prefix tests && npm test --prefix tests` | Linux CI |
| Release exe opens its window | `WeightMaxxer.exe --self-test=<file>` | Windows CI |
| End-to-end update | `go test ./tests/e2e -v -timeout 25m` | Windows CI |
| Website build | `python3 scripts/build_site.py` | Linux CI (then served and browser-tested) |
| Live feed after publishing | `go run ./cmd/wmxtool feedcheck --expect <version>` | publish job |

## Settings and data paths

- `%APPDATA%\Weightmaxer\data.json` (+ `data.json.bak`): plan, weigh-ins, units, diet style.
- `%LOCALAPPDATA%\Weightmaxer\`: `WebView2\`, `logs\weightmaxer.log` (rotates at 1 MB),
  `update-cache.json`, `updates\` (downloads, staging, `pending.json`, `result.json`),
  `backup\` (exactly one previous version).
- Nothing persistent is written beside `Weightmaxer.exe`. During an install a
  short-lived `<exe>.new` exists next to it and is renamed over the target.

## Known limitations

- `Weightmaxer.exe` is not code-signed. SmartScreen may warn on first start, and a
  matching SHA-256 shows the file came from this repository's release, not who signed it.
- The app can't update itself from a read-only folder such as Program Files; it says so
  and doesn't ask for elevation.
- "Online" is detected from failed requests (backoff), not from Windows network events.
- Focus return is detected by polling the foreground window once a second.
- README screenshots are captured from the real interface (`web/index.html`) in Chromium,
  the engine WebView2 uses, not from a screenshot of the Windows window.
- No manual testing on a Windows 10 or 11 desktop has been done yet. Windows checks run
  on GitHub's hosted Windows Server runner.
- Web version data lives only in one browser's storage for `weightmaxer.techsavage3d.com`;
  users must export to back it up or move it. Private windows lose it on close.

## Documentation

- README follows the shared standard; `scripts/test_release_metadata.py` checks its
  heading anchors, quick links, image paths and that downloads link `releases/latest`.
- `docs/images/icon.png` must equal `assets/icon.png` (checked); regenerate both with
  `node scripts/render_icon.cjs`. Recapture screenshots with `node tests/browser/screenshots.cjs`.
- No documentation exceptions to the shared standard.

## Branches

- `main`: released code. Work happens on short-lived `feat/`, `fix/`, `docs/`, `chore/`
  or `release/` branches merged by pull request on green checks, then deleted.
- No other branches carry unmerged work.

## Task history

### 2026-11-05: initial app and 1.0.0 release

- Requested: a Windows desktop app built from the earlier weight-loss calculator, with
  reliable updates and a handoff. Added during the task: calorie minimums below 1,500 kcal
  (user-set, 800 kcal floor, with a warning), weight-gain planning, and macro recommendations.
- Approvals given for this task only: source upload and public publication to
  `TechSavage1989/weightmaxer`, pull request creation, merge into `main` after checks,
  and the `v1.0.0` tag and release with its assets. They don't authorize later work.
- Results: merged as TechSavage1989/weightmaxer#1 (merge commit `49b0fe3`) after all checks passed.
  Release `v1.0.0` was published by CI from that commit:
  `Weightmaxer-win-x64.zip` SHA-256 `3fb99d6026437352c2361b973e8cdd33c6eff39249fee3fd2c7898ccfcf1c893`.
  The published zip was downloaded and checked against `SHA256SUMS.txt`, matched a
  local rebuild of `main` byte for byte, and passed `wmxtool feedcheck` (live API check,
  download, verification, cached repeat check).
- Windows CI on GitHub's hosted runner passed the release exe self-test (visible WebView2
  window), the 0.9.0 → 0.9.1 end-to-end update with relaunch, cleanup, one backup and
  preserved data, the tampered-checksum rejection and the rollback. The update from a
  published release to a newer published release first happens with 1.1.0.

### 2026-11-05: website on GitHub Pages

- Requested: also maintain Weightmaxer as a website that runs from GitHub Pages.
- Delivered: web mode in `web/app.js` (browser storage, export/import, updater hidden),
  `scripts/build_site.py`, CI deployment to Pages after all checks, docs and tests.
- Same approvals as the task above (push, pull request, merge after checks); the request
  itself asked for publication on GitHub Pages. No `VERSION` bump: website-only change.

### 2026-11-05: phone layout fixes for the website

- Reported from an iPhone: page wider than the screen, Settings tab cut off, tabs wrapping,
  date fields sticking out of their cards, overlapping BMI labels.
- Fixed in `web/app.css` and `web/app.js`: phone breakpoints (two-row top bar, 16 px inputs,
  single-column details, schedule without the Burn column, stacked macros), iOS date-field
  rules, and BMI labels placed by measuring them: centred under their tick, kept inside the
  card, pushed apart or moved to a second row when they'd collide, ordered by value (a
  follow-up report showed the first, rule-based version still overlapped near the ends). A 390 px browser test fails on any
  side-scrolling, cut-off control, wrapped tab, overlapping label or small text field.
- The Windows app picks up the same CSS in its next release; no `VERSION` bump for this
  website fix. Same approvals as above (push, pull request, merge after checks).

### 2026-11-06: 1.1.0 (chart dates, light/dark mode, desktop overlap fix)

- Requested: the BMI label overlap also happens in the Windows app (1.0.0 predates the fix
  on `main`), weight charts configurable by weeks or dates, and a light/dark mode button.
- Delivered: **Weeks / Dates** axis on both charts (saved as `axis`), top-bar theme button
  and Settings › Appearance (saved as `theme`; `data-theme` on `<html>` overrides the
  device), axis labels that never collide, browser tests for all of it.
- Released as `VERSION` 1.1.0, the first update installed copies of 1.0.0 are offered.
- Approval: the owner wrote "permission granted to merge" for this change, which publishes
  the 1.1.0 release through CI. PR #4 (custom domain) is separate and waits for the domain.
- Results: merged as TechSavage1989/weightmaxer#5 (merge commit `eceb800`); CI published
  `v1.1.0` (latest; `v1.0.0` unchanged). `Weightmaxer-win-x64.zip` SHA-256
  `3760ab6387f88d98a9f68848e5d03236f08b192b451c0dfa25f6d6e9638f87e0` matched
  `SHA256SUMS.txt` and a local rebuild of `main`, and `wmxtool feedcheck --expect 1.1.0`
  passed against the live feed. The website redeployed in the same run.

### 2026-11-06: custom domain for the website

- Requested: serve the website from the owner's domain. Chosen: `weightmaxer.techsavage3d.com`
  (a subdomain, because techsavage3d.com already hosts another website).
- Owner's part: DNS CNAME `weightmaxer` → `techsavage1989.github.io`, the custom domain in
  Settings › Pages, Enforce HTTPS, and optionally domain verification in account settings.
- Repository part: links, `SITE_URL` canonical/Open Graph metadata in `scripts/build_site.py`,
  docs. Merged only after the domain served the site. Same approvals as above.
- Data saved by the web version at the old github.io address stays there; users export it
  there and import it at the new address.

### 2026-11-07: 1.2.0 (chart readout)

- Requested: pointing at the weight chart shows the weight and the actual date at that point,
  on the website and in the Windows app.
- Delivered: hover/touch/keyboard readout on both charts (date, week, planned weight,
  nearby weigh-in), tests for mouse, touch, keyboard, values matching the schedule and the
  readout staying inside the chart; weigh-ins screenshot shows it.
- Release `VERSION` 1.2.0. The owner approved the merge ("merge") and gave a standing
  instruction: merging and releasing no longer need asking (recorded in AGENTS.md).


### 2026-11-23: 1.3.0 (WeightMaxxer and weigh-in forecasts)

- Requested: change the name to WeightMaxxer and update the schedule/goal with weigh-ins.
- Updated visible Windows/web branding and new downloads; retained the original release
  package for installed updaters, shared data folders, browser storage key, domain, API
  path, mutex and executable identity marker. Both package formats have strict verifiers.
- The latest valid weigh-in dated between the original plan start and today anchors
  the remaining forecast. Adding, correcting, deleting, importing or loading entries
  recomputes calories, macros, BMI, schedule and estimated finish. Original start details
  and the chosen goal remain intact. Pace keeps its weekly rate; target date keeps its
  deadline and recomputes the required rate, with calorie minimums still applied.
- Goal attainment is based on the original direction and shows maintenance. Pre-plan and
  future entries stay in history; invalid calendar dates are rejected. Calendar-day
  offsets keep charts and schedules aligned across daylight-saving changes. Historical
  progress compares with the original plan, independently of the revised forecast.
- Regression coverage includes both modes, chronological edits/deletes, gain/loss goal
  crossing, saved-data reload/import, old storage compatibility, DST and chart bounds.
- CI checks both Windows packages, the primary executable window, existing updater paths,
  browser/phone layouts, the built website and published downloads. Real README captures
  are produced by the screenshot script with fictional data.

### 2026-12-05: 1.3.1 (bridge for the move to TechSavageWorks)

- Requested: keep updates working when the repository moves from the `TechSavage1989`
  account to the `TechSavageWorks` organization (same repository name).
- Delivered: `update.Owners` lists both owners; download addresses and the "Read more"
  link are accepted under either, with HTTPS, the host allowlist, sizes, SHA-256 and
  the executable checks unchanged. The feed still asks `TechSavage1989`; the API's
  redirect to `/repositories/<id>/...` stays on `api.github.com` and is followed.
  Tests cover the old owner, the new owner, the redirect and a rejected third owner.
- Not changed: identity marker, AppId, module path, release asset names, feed URL,
  website deployment and custom domain (left for the owner). The domain's DNS CNAME
  points at `techsavage1989.github.io`; after the move, check Settings › Pages still
  shows the custom domain with HTTPS, and plan to point the CNAME at
  `techsavageworks.github.io` (and verify the domain for the organization if it was
  verified on the user account).
- Copies older than 1.3.1 accept only `TechSavage1989` download addresses, so they stop
  updating after the move; users should be on 1.3.1 first.
