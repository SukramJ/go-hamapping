# Brief: go-hamapping review, phase 0, threat model (Opus)

Read-only on code. Your ONLY output file: /home/markus/Dokumente/GitHub/go-hamapping-review/held/threat-model.md (untracked, git-excluded). Do not edit or commit anything else. No sub-agents. Do not run make ci/race/lint or any repo-wide gate; `go test -run X` of a probe in a scratch copy under /tmp/claude-1000/-home-markus-Dokumente-GitHub/8386bab7-32b7-4ab5-9009-814391741b54/scratchpad/tm/ is fine (copy the tree there, never stash).

Code at review/p0 d717de6 in /home/markus/Dokumente/GitHub/go-hamapping-review (another agent writes fuzz tests in ../go-hamapping-p0-fuzz; ignore it). Read: notes/review/2026-11-28/README.md (all; the plan), decisions.md (rows 6, 9, 10, 19, 86-90, "Lessons carried in"), CLAUDE.md. Shape model: ../go-hamqtt-review/notes/review/2026-11-28/threat-model.md (read its structure, not all of it).

## Content
Assets, trust boundaries, entry points, then per surface the threats with IDs HM-P0-<theme>-20..49 (themes in README "Finding IDs"), severity high/medium/low/note, file:line, measured (you read/ran it) vs inferred, proposed fix:
1. Home Assistant entity data (decision 6: untrusted) into Map and Apply: types, sizes, deep nesting, NaN/±Inf, unknown units, option lists and labels beyond ModeSelect bounds, strings into Matter's bounded strings (cut at UTF-8 boundary), descriptions that change between Map and Apply, unavailable/unknown flapping; resource bounds a peer can push (allocation per Apply, per-call costs).
2. A commissioned Matter controller (decision 90: a peer, values untrusted beyond what go-fabric enforces): writes and commands into binding.emit/render/derive → model.Command payload (JSON validity, key injection, range edges), refuse → contract.StatusError messages naming peer data, the delivery callbacks (deliver/deliverDiscard inline in the controller's request, "must not block").
3. The ports the consumer implements (door lock, WebRTC/camera; trusted caller, but what peer data reaches them).
4. Rows and the generator as supply chain (build-time input; FuzzParse; duplicate YAML keys in yaml.v3 into structs).
5. CI/release/settings: .github/workflows/* (permissions, pins, caches with write tokens, concurrency on main, timeouts, release-on-tag '**' with contents:write and disabled job), dependabot.yml + dependabot-auto-merge.yml (family modules excluded), repository settings read with `gh api` GET only (repos/SukramJ/go-hamapping: branches/main/protection, rulesets, actions/permissions + selected-actions, immutable releases, secret scanning, code-scanning alerts). Never a write call. Proposed settings changes as exact `gh api` calls for the owner.
6. Logs and error text: peer data into errors and logs.
End with "Questions for the owner" (each with options and a recommendation first).

## Report back (short)
Count per severity, the high/medium list (ID, one line), the owner questions, anything not done.
