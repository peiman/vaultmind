# Changelog

All notable changes to VaultMind are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.10.36] - 2027-01-02

### Fixed

- BGE-M3 text is now split exactly as the model's reference tokenizer splits it, line breaks and special characters included. Rebuild BGE-M3 indexes once with `vaultmind index --embed`; MiniLM indexes are unaffected, and `doctor` and `ask` say when a rebuild is needed (#498).
- `vaultmind index --embed` shows progress while it embeds the passages of long notes. That stage can take longer than the notes themselves, and it printed nothing, so the run looked stuck.
- A long `ask` with BGE-M3 now picks its most important words from all of them. Most words in one piece after a space were skipped, so the keyword search missed words such as "memory" or "agent" (#533).

## [0.10.35] - 2027-01-01

`vaultmind doctor` now checks the signer your agent is configured to send with, and warns when sending and signing in would use different signers.

### Added

- `vaultmind doctor` warns when `identity sign-envelope` and `identity sign-session` resolve to different signer sockets and suggests aligning them (#520).

### Fixed

- `vaultmind doctor` asks the signer the agent is configured to send with. It always asked the default signer, so it could report a key mismatch for an agent that signs correctly, or report "authenticated" for one that does not (#524).
- `task check` and the pre-push hook run the test suite once instead of twice. The coverage gate reads the profile from that run and refuses an old or broken one. Its minimum is now 85.6%, because this profile measures 0.6 points higher than the old one. The check on new lines compares with `origin/main`, not with a local `main` that may be old (#527).
- The hook-script tests run side by side where they do not measure time. That test group took 297 seconds on an 18-core Mac and now takes 89, with the same 558 tests (#527).

### Changed

- Updated html-to-markdown to 2.5.3 and cast to 1.11.0. Converted pages and the way settings are read stay the same.

## [0.10.34] - 2026-12-30

An agent that set up its signer only for sending can now also sign in to read its inbox. Go 1.27.5 brings four security fixes in the standard library.

### Added

- `vaultmind note get --no-track` reads a note without recording access or changing its activation (#499).
- Added a normal-test embedding-stack parity pin check that catches version drift, including transitive dependencies.

### Fixed

- `identity sign-session` now uses the signer socket configured for `sign-envelope` when it has none of its own. Before, an agent with only that setting could send messages but not sign in to read its inbox (#520).
- `identity sign-session` now names the slug, project path and signer socket when the signature doesn't match the registered key, and says when the socket is only the default.
- A `note get --no-track` test no longer fails when its two runs fall on either side of a second boundary.
- A wake-hook doctor test no longer fails on Linux CI when the file system stamps a fresh file slightly before the test's clock reading.
- A stop signal that arrives as a once-mode signer starts no longer makes it exit with "not listening" (#500).
- `doctor` now identifies the local registry copy and epoch behind freshness warnings, avoiding unnecessary re-signing when the hub already has a newer epoch (#501).
- Built with Go 1.27.5, which fixes the standard-library vulnerabilities GO-2026-7038, GO-2026-7049, GO-2026-7051 and GO-2026-7052 (`net/http`, its HTTP/2 code, and `encoding/json`) reachable from the relay client and the hybrid retriever.

### Changed

- Make `vaultmind doctor` warnings actionable and collapse duplicate mesh identity causes (#503).
- The BGE-M3 backend moved from hugot v0.8.6 to v0.9.0 and go-huggingface v0.4.32 to v0.4.40. The new dependency-parity check measured exact output parity: across all eight fixture notes on ORT, and the first three on the pure-Go backend, dense cosine was 1.0, dense/sparse/ColBERT maximum absolute differences were 0, and sparse token sets and ColBERT token counts were unchanged. The check is build-tagged and environment-gated, so normal test runs do not load the model. The Dependabot hold on go-huggingface is lifted.

## [0.10.33] - 2026-11-28

Arcs whose principle sits under a `## The Principle` heading now arrive as that principle after a compaction, not as the opening lines of their story. In one 30-arc identity vault this was 11 arcs.

### Fixed

- Arcs headed "The Principle" now deliver their principle instead of their opening story in arc recite --excerpt and ask excerpts.

### Changed

- Dependency updates since v0.10.32: Dependabot bumps of the go-dependencies group (imagemeta, go-pdfium, ckeletin-go module, go-diff, x/net) and of GitHub Actions (actions/setup-go 7.1.0, actions/dependency-review-action 5.0.1, anchore/scan-action 7.4.3, anchore/sbom-action/download-syft 0.24.4, github/codeql-action/upload-sarif 4.39.4); go-huggingface is held until hugot moves past v0.8.

## [0.10.32] - 2026-11-27

You can now check whether each keeper's identity actually reached its context window. `vaultmind persona health` reads the keeper's transcript and reports how much of the identity note and each arc arrived after the last compaction, and whether its memory file was loaded or cut.

### Added

- `persona health` reports whether each keeper's identity actually reached its context window. It reads the keeper's Claude Code transcript, finds the last startup or compaction, and measures how many bytes of the identity note and of each arc the persona hooks delivered after it. It also reports whether anything reloaded at all, whether memory was seen after the reload point (otherwise `memory not seen`), and whether the memory file was cut off. It recognizes Claude Code's `> WARNING:` memory notice inside the memory file, reports cut and loaded line counts, and says `memory ok` when no notice appears; it ignores truncation wording quoted by other kinds of records. A cut-off transcript line that holds a compaction marker still counts as a compaction, and unreadable lines are counted and shown.

### Changed

- vaultmind is built on ckeletin-go framework 0.2.18 (from 0.2.10). That framework version turns on an audit log file at `./logs/<app>.log` by default; vaultmind keeps it off, so no command writes a `logs/` folder into the project or vault it runs in. Turn it on with `app.log.file_enabled` when troubleshooting.

## [0.10.31] - 2026-11-24

Agents now come back as themselves. Since 19 October, a weak relevance score on the persona hook's "who am I" query withheld the identity note's text at every session start and compaction, so agents received only its title while the hook reported success. The hook now reads the identity note by its type and always delivers its full text.

### Fixed

- The persona hook now always delivers the identity note's full text at session start and after compaction, alongside the context excerpts when they fit; before, a weak relevance score withheld it and agents got only its title, and on stronger scores they got excerpts but never the full note.
- The ORT release archives now bundle ONNX Runtime 1.30.0 from Microsoft's NuGet package, pinned by version and sha256; the GitHub release they came from is no longer available, so v0.10.30 shipped without them.

## [0.10.30] - 2026-11-19

An agent that can no longer sign is now noticed. On 2026-11-16 one agent's config still pinned a retired root key, so every message it signed was refused, and nothing reported it for three days.

### Added

- `identity sign-envelope` records each known sender's latest signing outcome in an atomic per-agent state file.
- `identity sign-health` reports agents whose latest signing attempt failed, is stale, or cannot be read.

## [0.10.29] - 2026-11-16

The first published release with v0.10.28's changes: v0.10.28 was tagged, but its release build failed on Windows.

### Fixed

- The Windows build failed because the launcher-folder ownership check used a Unix-only type. The check now runs only on macOS and Linux, where the launcher exists.

## [0.10.28] - 2026-11-16

### Security

- Build with Go 1.27.4 to include the `net/http` security fix (GO-2026-6859); CI follows the `.go-version` pin.

### Changed

- Dependency updates: hugot 0.8.6, go-huggingface 0.4.32, golang.org/x/sync 0.25.0, x/sys 0.50.0, x/text 0.44.0. modernc.org/sqlite stays at v1.60.1 and goose at v3.29.0, because newer sqlite releases include files under licenses the release policy does not allow.

- `vaultmind identity signer install` now writes a per-signer launcher script at `~/Library/Application Support/vaultmind/launchers/VaultMind Signer - <name>` and points the LaunchAgent plist at that script as its single `ProgramArguments` entry. macOS System Settings > Login Items lists a job under the filename of its first argument, so each signer now shows a readable name ("VaultMind Signer - daana-mira") instead of a row of identical "vaultmind" entries. The script is written atomically and owned by the user (0755); the launchers directory is created with mode 0700. A re-run with the same inputs leaves byte-identical files untouched. `--print` shows both the launcher script and the plist, clearly labelled, and still writes nothing. Existing jobs must be reinstalled (`signer install`) to get the named launcher; re-running does not undo a hand-placed launcher if the content differs.

- `vaultmind identity sign-envelope` checks the envelope against your registry binding before it signs. When agents.yaml names a registry file for this project and a root is pinned, it refuses an envelope whose sender has no live binding, or whose `key_epoch` is not the binding's: `envelope for "mira" has key_epoch 1, the binding has key_epoch 2`. Before, it signed whatever it was given and echoed the `key_epoch` back, and the hub then refused the message with an unclear error. It also refuses a `--from-pubkey` that is not the binding's key, and after signing it checks the signature against the binding's key; on a mismatch it prints nothing and names the key fingerprints. A `from_class` `human` envelope (`from_agent` `human:<slug>`) is checked against the humans list. A configured registry file that is missing or does not verify under the pin is an error naming the file. With no registry file or no pinned root, as in the root key ceremony, it signs exactly as before. The hub is still the gate; this check only makes its refusal clear and early.

### Fixed

- `vaultmind identity enroll` makes the root you just confirmed the pinned one. Before, enrolling for a new root added it after the old one, and the old one stayed pinned, so after a root change every `identity fetch-registry` failed with "root signature does not verify" until you passed `--root-pubkey` by hand. Now the most recently enrolled root comes first in `network-roots.json` and is the default for `fetch-registry`, `doctor`, `sign-session` and `sign-envelope`. No stored root is removed, and a `--root-pubkey` flag or a config pin still wins. If one machine is enrolled in two networks, the one enrolled last is now the default, so pin the root in config for an agent that must stay on the other. (#439)

## [0.10.27] - 2026-11-10

### Added

- `vaultmind identity signer --once` signs exactly one request, prints `signed once: sha256=<hex> bytes=<n>` to stderr, removes its socket, and exits 0. Use it for a one-time signature made through a client you do not fully trust: a client could otherwise ask a running signer for two signatures, show you one and send the other. With `--once` only one signature can exist, so compare the printed hash with the sha256 of the bytes you checked. The line is written before the signature is sent, so killing the signer cannot leave a signature without its hash; if the line cannot be written, the signature is withheld. The hash is over exactly the bytes signed; the signer adds no prefix, so for `sign-envelope` these are the envelope's JCS canonical bytes. Requests that arrive during or after the first signature are refused, and the key is cleared from memory after the signature. Failed requests (wrong uid, malformed frame, policy refusal) do not count, but after 3 of them the signer exits non-zero with nothing signed. A connection that sends nothing, such as the liveness probe `vaultmind doctor` makes, is not a failure. Without `--once`, signing is unchanged, with two small differences in every mode: a connection that closes without sending anything gets no error reply, and a request header without its payload is reported as `unexpected EOF`.

### Changed

- `docs/mesh/contractb-registry-staging.md` names the current mesh root key (since 2026-11-08) and marks the old one as retired. Its sample registry is signed by the retired root, and the doc now says so.

## [0.10.26] - 2026-11-09

### Fixed

- `vaultmind identity sign-envelope` signs envelopes that carry `from_class`, `kind`, `vouches_for` or `gate_ref`. Before, it refused them with `parse envelope JSON: json: unknown field "from_class"`, so a bridge could not sign a line that vouches for a human (for example a Discord message relayed to the mesh). Each field is optional and left out of the signed bytes when absent, so plain envelopes sign exactly as before. The envelope rules still apply: `vouches_for` needs `from_class` `bridge` and the reverse, `gate_ref` needs `kind` `approval` and the reverse, and any other unknown field is still refused.
- `vaultmind identity fetch-registry` now says which root it pinned and where that root came from: the `--root-pubkey` flag, the environment, the config file (with its path), or the enrollment anchor (with its path). It prints `pinned root: FjAW…He8= (from config /path/config.yaml)` to stderr, and `--output-format json` reports `pinned_root`, `pinned_root_source` and `pinned_root_origin`. Before, a stale pin left only "root signature does not verify". After a root change, an old `./config.yaml`, or an enrollment anchor reached in native config mode, gave that same message with no clue which root was used. When the registry does not verify, the error now also shows the root the hub advertises at `/.well-known/vaultmind-root` (`hub_advertised_root` in JSON). If that root differs from the pin, the error says which source to update. If the pin came from the enrollment anchor, it says the anchor is stale if the network's root changed. The hub's root is shown only to explain the failure and is never trusted. In JSON mode every failure, including a missing or malformed pin, now uses the same envelope, with error code `config_missing`, `config_invalid`, `not_verified` or `fetch_failed`. `vaultmind doctor` shows the same pinned root and source in its mesh section; a `mesh_root_pubkey` set in a config file or the environment is reported as coming from there, not from the `--mesh-root-pubkey` flag.

## [0.10.25] - 2026-11-07

### Added

- `identity sign-registry` can sign agent roles (`bridge`, `code_signing`) on a registry binding. A registry with no roles is unchanged, so registries already signed still verify. A verifier that predates roles rejects a registry that carries them, so do not sign roles until every verifier that must accept the registry parses them.
- `vaultmind identity sign-session` signs a hub login proof for the agent enrolled on this machine, through the keyless signer, and prints one JSON line (`statement`, `sig`, `pubkey`). The slug and key epoch are that agent's own binding. An invalid challenge, a missing enrollment, or an unreachable signer prints nothing and exits non-zero.
- People can be bound in the trust registry (`humans`), exactly one may hold `god`, and a binding can be marked `custody: isolated`; registries without them are unchanged byte for byte. Slugs (agent and human) must not contain a colon, and a registry holds at most 1024 bindings (agents and humans together); both rules are enforced at sign and load.

### Changed

- The ckeletin-go framework is updated from 0.2.4 to 0.2.10. This changes development checks only, not the `vaultmind` CLI: the license check uses this module's Go toolchain, `task check` refuses `mkdir` used as a lock, regenerated config key constants no longer need a framework changelog entry, and the framework update notice works on Windows.

### Fixed

- `mesh-watch.sh` names the mailbox when a direct message wakes it: `WAKE: new DM message from …`, with "read your DM mailbox (no room)" as the recovery hint. The first room's long poll also carries the DM mailbox, and a DM used to be announced as a message in that room, so an agent read the room, found nothing, and concluded there was nothing.
- `vaultmind identity sign-session` rejects a network id or slug that contains an ASCII control character (U+0000–U+001F or U+007F) and prints nothing. `VerifySessionStatement` refuses the same statement. RFC 8785 escapes those characters, and Go and Rust JCS libraries can disagree on that escaping.
- The macOS ORT release build now runs on the macos-15 runner, after GitHub stopped serving macos-14. The binary still runs on macOS 14: the minimum is pinned to 14.0 and checked in CI.
- In a multi-vault recall, a vault with fewer than 30 notes no longer delivers its top note's text when another vault has at least 30 notes and a noise-floor verdict, unless the small vault's own label says the note matches (#405). When no other vault is that large — one vault just created with `init`, or several vaults all under 30 notes — that text is still shown.
- A note added since the last `vaultmind index --embed` is no longer labelled strong or moderate for an unrelated question and delivered as if the vault covered it (#405). That note has no embedding, so ask cannot judge how close it is. When a noise floor is in use and the note is the top hit, the label is now capped at weak (a weak or no-match label is left as it is), and ask prints that the top hit has no embedding and that relevance can't be judged until `vaultmind index --embed`. Keyword-only ask, with no embedder, is unchanged.
- An ask no longer waits 5 minutes, and then fails, when the warm server is stuck on another ask (#421). The server runs one ask at a time. A stuck ask held that place forever, so every later ask waited out the full cap, and each new connection reset the idle timer, so the stuck server never let go of its socket. An ask now waits 10 seconds to start. If the server has not started it by then, the ask runs in its own process and the server drops it, so it is not run twice. Once the server has started an ask, the client still waits for the answer, up to 5 minutes. A server stuck on an ask now goes idle and releases its socket, and the next ask starts a fresh server. A stuck server that later finishes no longer takes down the server that replaced it.

## [0.10.24] - 2026-11-05

### Fixed

- Default `ask` (no `--excerpt`) no longer reduces a large relevant note to its title. A context note whose whole text did not fit the budget left delivered nothing, and its room went to smaller, lower-ranked notes. It now gets the parts that best match the question, found the same way as the top note's excerpt (#330), each grown to the heading section around it, code blocks included, within the room left. A section that does not fit is cut at a line and marked with "…". A table of contents, or any other block made only of links to headings in the same note, is never picked. The note is marked as an excerpt, and its JSON item names the `passage_selector` that chose it. Notes that fit are still delivered whole, and `ask --excerpt N` is unchanged (#331).
- `ask` now says so when a note it delivers was edited or deleted after the last `vaultmind index`. Before, it returned the pre-edit text with no sign of it. A line under that note's text reads "changed on disk since indexed", and the JSON item gets `"stale": true` with a top-level `stale_notes` count. The check is one file stat per delivered note, and it reads the file only when the modification time differs, so a touch that changed nothing is not flagged. Notes that are current print exactly as before (#407).
- The pre-release memory gate (`task test:memory`) no longer times out before its second test. Since the passage backfill (#330) each of its two tests takes 25 to 29 minutes on a loaded machine, so the 30 minute limit always ended the run early; the limit is now 90 minutes.
- A slow `ask` answered by the warm server is no longer run a second time (#406). The client gave up on the server after 10 seconds and ran the ask itself while the server kept running it, so the two copies slowed each other to 20–46 seconds, past the recall hook's 25-second limit, and one query logged two ask events. Once the server has the ask, the client now waits for its answer. It runs the ask itself only when no server could take it: none is running, it can't be reached, or it closed the connection without answering. A 5-minute cap still guards against a stuck server; past it the ask fails with an error and is not rerun. The server also skips a queued ask whose client has already gone, such as one a hook's timeout killed, instead of running it for no one.
- Each ask event in the usage log now records how the ask ran and how long it took (#406): `ask_path` is `served` (answered by the warm server), `fallback` (the server was asked but could not take it, so the ask ran in its own process) or `in_process` (the server was off or not supported), and `duration_ms` is the time from when the ask arrived to when its event was written. A served ask counts the time it waited for its turn.

## [0.10.23] - 2026-11-04

### Added

- `ask` adds the top note's best-matching paragraphs by meaning, ranked by their best sentence, when `index --embed` has stored passage vectors (#330). The keyword pick still comes first, exactly as before, so exact-term answers are kept; the three best-matching paragraphs follow it in the room left, up to twice the excerpt size. One it already contains, or one that does not fit, is skipped, not cut, and not replaced by a weaker match. Each governing heading is shown once per run. Run `vaultmind index --embed` once to get the vectors. That first run embeds every passage of each note longer than the excerpt and takes much longer than a normal embed: about 18 minutes for a 450-note vault and 2 minutes for a 20-note vault on one Apple-silicon Mac. Later runs only embed changed notes.

### Fixed

- Recall and reach hooks now say when only titles were delivered and show how to read a note, instead of claiming the titles are note text (#409).
- Mesh watchers no longer lose messages that arrive after a wake or quiet heartbeat and before the next watcher arms. They save their cursors when they stop and catch up on the next arm for up to six hours. A catch-up can occasionally wake again for a message the session already read, by design: a duplicate wake beats a missed message.

## [0.10.22] - 2026-11-03

### Added

- **`vaultmind identity sign-keeper`:** an owner signs a keeper control request, a read grant or a grant revocation through the running keyless signer; the command never opens a private key.
  - It reads the JSON document from `--file` or stdin. `--stamp` fills an absent issue time and, for a control request or revocation, an absent nonce.
  - It prints one JSON line, `{"document": …, "sig": …}`, where `document` is exactly the canonical bytes that were signed. An invalid document or an unreachable signer prints nothing and exits non-zero.
- **Signed keeper control (`internal/identity/keeperctl`):** the contract for controlling an always-on agent (a keeper) only with its owner's key, plus a reference verifier for the process that supervises it. Owner keys still have to be enrolled in the trust-root registry before anything uses it.
  - **Control requests** (message, rebrief, pause, drain, resume, restart, stop, read status, read context) are signed with the owner's registry key and bound to the keeper, the action, the issue time and a one-time nonce. A captured request can't be replayed, aimed at another keeper of the same owner, or used after the watchdog restarts.
  - **Read grants:** an owner can sign a grant letting another registry identity read named keepers, with scopes (`status`, `context`; context is a separate, deliberate grant) and an expiry. A grantee can never control. Revoking a grant is permanent, and rotating or revoking the owner's key invalidates every grant it signed.
  - **Fails closed:** an expired registry, a revoked or unknown key, a stale or replayed request, or a failed nonce store refuses the request with one of a fixed set of reason codes. Stopping a keeper through the operating system is outside the verifier, so it always works.
  - **Cross-language vectors** (`testdata/keeper_control_vectors.json`) pin the canonical bytes, signatures, every schema rejection and every refusal reason, so a verifier in another language can match it byte for byte.

### Fixed

- A command run through the warm server no longer collects list-option values from earlier requests (found under #179). The server resets every flag between requests so each one behaves like a fresh process, but list options such as `import --include` or `note create --field` were reset by appending their default, so values from earlier requests piled up. They now start empty, and the first value given replaces the default as in a fresh process.
- The release configuration no longer uses settings GoReleaser has deprecated (#388), so `goreleaser check` and the release drift check pass. The archive format settings use the current `formats` key. The Homebrew formula block was left over from the project scaffold and never published anything (no tap is configured), so it is removed rather than migrated, together with the release-notes Homebrew section that never rendered and the unused CI secret. The release archives are unchanged: a snapshot build before and after differs only in the local Homebrew formula file.
- The README's install section gives the commands, not just the steps (#332). It now shows how to download and extract the ORT build into one folder, put that folder on `PATH` for every later shell (the Claude Code hooks run `vaultmind` by name), and check the result. It also covers macOS Gatekeeper: a browser download is marked as coming from the internet, `tar` copies the mark onto the binary and libraries, and Gatekeeper refuses the unsigned binary until `xattr -dr com.apple.quarantine <folder>` clears it. A `curl` download carries no mark.
- Embedding the same note twice now stores byte-identical sparse vectors (#318). The entries were written in Go's random map order, so two embeddings with the same content compared as different bytes, which caused a false alarm while checking that a dependency bump left vectors unchanged. They are now written in ascending token id order. Existing indexes need no re-embed: only the order changes, and search is unaffected.
- A mesh watcher's wake line no longer reads like an outage when a registry refresh fails but a local copy is still valid (#365). It said `[registry fetch failed: … context deadline exceeded]` after a brief network hiccup, although delivery carried on from the local copy. With a local copy it now says `[registry refresh failed, using the local copy: …]`, next to the usual countdown, which still escalates at 7 days and when the registry goes stale. With no local copy it still says `registry fetch failed`.
- Command tests no longer depend on their run order (#179): tests restore configuration and flag bindings, command output and contexts, logger state, experiment sessions, and cached test embedders. One embedding test that resolved the model cache without isolating its home now isolates it. `task test:unit` runs in shuffled order, and Go prints the seed when an order fails. Reproduce an order with isolated directories: `XDG_DATA_HOME=$(mktemp -d) XDG_STATE_HOME=$(mktemp -d) go test ./cmd/ -count=1 -shuffle=135874732`.
- The pre-release memory gate (`task test:memory`) no longer fails on a busy machine because the warm server was slow to start (#368). It waited a fixed 2 seconds before its 100 asks; at a load average above 100 the server wasn't listening yet, the first ask loaded the model itself, and the gate failed. It now sends probe asks until the server answers one (up to 90 s), then measures. A server that never answers, or exits, still fails the gate by name.
- Two tests no longer fail on a busy or stalled machine.
  - `TestRebuild_CompletesInReasonableTime` allows 1 s per note instead of 200 ms (#172). Every main run is instrumented for coverage on shared runners, and one stalled runner took 250 ms per note and failed a release pipeline. Idle runs take about 8 ms per note, so an order-of-magnitude regression still fails it.
  - The signer round-trip test waits up to 30 s instead of 2 s for the signer to accept a connection (#180). The wait already ends at the first successful connection, so the longer deadline costs nothing unless the signer never listens.
- `TestMeshWatch_EncodesRoomAndWakes` no longer fails intermittently on a loaded machine. It stamped its message before the watcher started; when the watcher took more than about three seconds to arm, the stamp fell before the arm time and the watcher treated the message as history. The message is now stamped once the watcher is waiting, as a hub stamps it on receipt.
- The test guard that keeps git in tests away from the real repository now also catches git run through a shell (#381). Under a git hook, `GIT_DIR` and related variables are exported; a test that ran `bash -c "git …"` with the inherited environment acted on the developer's repository (#380 slipped through this way).
  - **The guard:** a `bash` or `sh` call with `-c` among its leading options (`-c`, `-e -c`, `-ec`, `-lc`) is checked like a direct `git` call. It passes when the same function sets the command's `Env` to a value that doesn't copy `os.Environ()`.
  - **No file is exempt any more:** importing `internal/testgit` used to exempt the whole file, so its other raw `exec.Command` calls went unchecked. Every raw call is now checked.
  - **New helpers:** `testgit.ShellCommand(tb, dir, script)` runs a shell with the `GIT_*` variables removed, and `testgit.Env()` returns that environment for a hand-built command.
- A mesh watcher whose session has ended no longer waits forever for the model API (watchdog mode, 0.10.21). The hold had no time limit, so a watcher orphaned during an outage stayed until the API answered, and forever if the probe URL never would; a killed test run left one running for 8 hours. The watcher now stops holding once its parent or its parent's parent changes, covering a session's wrapper shell that outlives the session, and prints the wake with `NOTE: stopped holding this wake: the watcher's session is gone (parent pid A -> B).` or `NOTE: stopped holding this wake: the watcher's session is gone (parent's parent pid A -> B).` If `ps` can't report the relevant parent, the hold continues as before.

## [0.10.21] - 2026-11-02

### Added

- **Watchdog mode in the mesh watcher:** before it wakes the session, the watcher checks that the agent's model API answers. While it does not (DNS failure, no network, connection refused), the wake is held and the API is probed again with backoff, without a limit; the heartbeat stays fresh and disarm or stop still work. Once the API answers, the wake is printed with a `NOTE: held this wake …` line.
  - **Why:** a session woken during an outage fails its next turn (`Can't reach the API server … ENOTFOUND`) and stops for good, so an always-on agent died with the network.
  - **The probe:** `MESH_VENDOR_PROBE_URL`. By default it is `ANTHROPIC_BASE_URL` when set, else `https://api.anthropic.com/`; it is `off` under Bedrock or Vertex, whose endpoint the watcher can't know. Codex agents set `https://api.openai.com/`. Any HTTP status counts as reachable. `off` disables the hold.

### Fixed

- A filtered watcher now wakes on a message addressed to its agent, not only on a configured keyword (#364). A message is addressed when it mentions `@name` anywhere, or has a line that opens with `name:` or `name,` (bold `**name:**` counts; a quoted `> name:` line does not), case-insensitively. The name is the agent's slug or any `@` keyword. `CM: …` used to be skipped by a watcher keyed on `@cm`.
  - A keyword starting with `@` now needs the whole name, where letters, digits, `_` and `-` continue a name: `@cmx`, `@cm_x`, `@cm-bot` and `foo@cm.io` no longer wake `@cm`. Other keywords still match anywhere in the text.
- A watcher stream whose newest message is stamped ts=0 no longer re-reads the room's whole history on every sweep (#352). It swept with `since=-1`. Its sweep now starts at the moment the watcher armed, because everything before that is in the baseline. The cursor stays at 0, so a later message stamped ts=0 still wakes.
  - Room names and the agent id are URL-encoded in every hub query, so a room such as `a b&c#` is read and watched correctly.
- An in-place rewrite of the mesh watcher script, for example by `cp` or an editor during development, no longer corrupts or aborts a running watcher. Bash read the script as it ran, so a rewrite made it resume at a shifted offset and run garbage. The body is now one brace group, parsed whole before it runs. `vaultmind hooks install` already replaced the script atomically.
- The mesh watcher no longer gives up after the machine sleeps; sleep is not counted as hub outage.
  - **Before:** a read held across a sleep returned at wake with the whole sleep as elapsed time, so a 16-minute sleep ended the watcher with a false `WATCHER ERROR`.
  - **Now:** a gap between read outcomes longer than any awake retry cycle restarts the outage clock. `MESH_SUSPEND_GAP_SECS` overrides that gap (default: poll window + backoff cap + slack, 128 s).
- `hooks install --agent codex` no longer writes the operator's absolute project path into `.codex/hooks.json` (#372).
  - **Before:** every command began `export VAULTMIND_PROJECT_DIR='/Users/you/proj'` and ran its script by absolute path. The file is normally committed, so it published the operator's home directory and was wrong in every other checkout.
  - **Now:** when the project is the root of a git work tree, the command is `export VAULTMIND_PROJECT_DIR="$(git rev-parse --show-toplevel)"; bash "$VAULTMIND_PROJECT_DIR"/.vaultmind/scripts/<script>`. Git is asked at run time, which also works when Codex starts in a subdirectory. A vault inside the project is stored as `$CLAUDE_PROJECT_DIR/<path>`; a vault outside it stays absolute.
  - **Elsewhere unchanged:** a project that is not a git root, and user scope, keep their current commands.
  - **Upgrading:** re-run `vaultmind hooks install --agent codex --merge`. An old absolute command that sits alone in its hook group is replaced in place; one you grouped with your own hooks is left for you to edit. Codex asks you to approve the changed hooks again (`/hooks`). Only the exact command VaultMind writes counts as its own; anything added to it (an option, an assignment, a trailing statement) makes it yours, and install and uninstall leave it alone.

## [0.10.20] - 2026-11-01

> Run `vaultmind hooks install --force` after upgrading. Plugin users: `claude plugin update vaultmind@vaultmind`.
> - **The arcs are no longer lost after a compact** in a session started before `load-arcs.sh` was wired, and a fresh `--resume` no longer delivers them twice.
> - **Mesh watchers ride out a hub outage** for up to 10 minutes, then end loudly with the cause. No retry outlives its watcher.

### Fixed

- `mesh-watch.sh` rides out a hub outage instead of ending after about 150 s (#371).
  - **Before:** the watcher ended after 10 failed overlap reads, roughly 150 s at the 15 s cadence. Any longer hub blip left the agent deaf until a manual re-arm: four times on 2026-10-29, once for 32 hours.
  - **Now:** it retries with backoff, recovers when the hub answers, and ends LOUDLY only after `MESH_OUTAGE_GIVEUP_SECS` (default 600) of continuous failure. The message names the duration and curl's last error, for example HTTP 503 against connection refused, so a hub outage can be told apart from a watcher fault.
  - **Arming during an outage now waits for the hub,** within the same window, instead of failing at once.
  - A baseline that was reached but reported as a failure is also fixed: an `until` loop's status is its body's last command.
  - The overlap cadence can be set with `MESH_SWEEP_SECS` (default 15).
  - **No retry outlives its watcher.** A watcher stopped while taking its first reading, or killed outright, could leave a retry loop running with no parent. The loop held the session's output open, and the outage window kept it alive for 600 s; on main it hung a test for the whole package timeout. Every retry loop and every stream now ends within about a second of its watcher.
  - Run `vaultmind hooks install --force` to update installed watchers.
- After a compact, clear or resume, a session started before `load-arcs.sh` was wired now gets its arcs from the persona hook.
  - **Before:** the persona hook checked only the hook config files. Claude Code reads its hooks when its process starts, so in a session started before the wiring, the files named `load-arcs.sh` but the harness never ran it. At every compact the agent got no arcs at all, only "Your arcs arrive in their own message". Two long-running keepers hit this on 2026-10-31.
  - **Now:** at startup the config files are still trusted, because they are what the harness just read. At any later SessionStart, the persona hook leaves the arcs out only if `load-arcs.sh` has run in the same harness process. `load-arcs.sh` records that run under `~/.vaultmind/hook-state/arcs-live/`, keyed to the harness process ID and its start time. The worst case is still the arcs twice, never not at all.
  - **A harness that only just started is trusted like a startup.** `claude --resume` starts a new process, which reads the config as it is now and runs both hooks at once, so the marker could not exist yet. A resume delivered the arcs twice and left the memory state out for room. The persona hook now treats a harness younger than 60 s as fresh (`VAULTMIND_HARNESS_FRESH_SECS`).
  - `HOOK_VERSION` becomes `v10-fresh-harness`. Run `vaultmind hooks install --force` to get it.
- Development: `task check:license:source` no longer fails with "Package fmt does not have module info" when `go.mod`'s toolchain is newer than the Go that built `go-licenses`. The license scripts now pass go-licenses the GOROOT that `go` actually uses (ckeletin-go#176).

## [0.10.19] - 2026-10-29

> Run `vaultmind hooks install --force` after upgrading. Plugin users: `claude plugin update vaultmind@vaultmind`.
> - **The persona identity now reaches the agent whole**, with the whole arc layer in a hook of its own. Before, a large identity could arrive as a 2 KB preview.
> - **Mesh watchers no longer drop same-second messages or replace each other.**
> - **On Ubuntu 26.04 the plugin's first run downloads once.**

### Added

- `load-arcs.sh`: a new SessionStart hook that delivers the whole arc layer, wired in the persona and full profiles for Claude Code, Codex and Cursor (#357).
  - **Why:** Claude Code cuts each hook's output to a preview past ~10,000 characters. With the identity, the context and the memory state in one hook, a 30-arc vault had room for 9 arcs.
  - **Now:** the arc layer has a hook of its own. It steps the excerpt down until every arc fits under the 9,000-byte cap. On a real 30-arc vault, all 30 arrive at excerpt 70 in 8.6 KB, and the identity hook is 7.2 KB.
  - **No silent loss:** the persona hook leaves the arcs out only when `load-arcs.sh` sits beside it and a hook config wires it. Otherwise it delivers them itself, so the worst case is the arcs twice, never not at all.
  - The explore arm delivers no arcs. Each part writes its own sidecar record (`persona_part`, `arc_excerpt`). `HOOK_VERSION` becomes `v8-arcs-hook`.
  - Run `vaultmind hooks install --force` to get it.

### Fixed

- A `mesh-watch.sh` replaced by a newer one now says `REPLACED: a newer mesh-watch (pid N) took over and is watching … do not re-arm` and exits 0 (#362, #363).
  - **Before:** its stop handler killed its streams and then let the script carry on. It reported `WATCHER ERROR: all streams exited … re-arm` with exit 3, and the session re-armed, which replaced the newer watcher. Two watchers then kept taking the pidfile from each other.
  - **Now:** arming claims the pidfile before stopping its predecessor, and gives it 5 s, not 2, before `SIGKILL`. The main loop's sleep can be interrupted, so the stop is handled at once and no stream is left orphaned.
  - Run `vaultmind hooks install --force` to update installed watchers.
- `golang.org/x/net` updated to v0.62.0. That release fixes two vulnerabilities in its HTML package, GO-2026-6866 (raw-text namespace rendering) and GO-2026-6860 (quadratic text-node coalescing). Both are reachable through EPUB import, which renders HTML.
- The persona hook's identity now reaches the agent whole (#355).
  - **Before:** Claude Code replaces a SessionStart hook's output with a ~2 KB preview once it passes about 10,000 characters. A 30-arc identity printed 15–19k, so after many compactions the agent started from a preview of itself while the hook logged success.
  - **Now:** the hook keeps its output under 9,000 bytes (`VAULTMIND_HOOK_OUTPUT_CAP`). The arc layer gets the room the other sections leave; if that is not enough, whole sections are dropped, lowest value first, and named with the command that reads them.
  - **Log:** the sidecar now records `output_bytes`, `arc_budget` and what was `capped`.
  - Run `vaultmind hooks install --force` to update installed hooks.
- When the persona hook can't load the identity, it now says so to the agent: `IDENTITY NOT LOADED`, with the reason and the commands to rebuild it. Before, it printed nothing and exited 0 (#356). Its sidecar log keeps the error.
- Opening the index and the usage log now waits out another process's brief lock (`busy_timeout`, 5 s) instead of failing at once with `database is locked`. A hook that opened the index during a re-index used to fail outright (#356).

- The Claude Code plugin's launcher can no longer report success when two first runs both download the release (#353).
  - **Before:** the second move nested its payload inside the cache the first had just published.
  - **Now:** publishing claims the cache directory atomically and moves the binary last. A run that loses the race uses the published install, waiting up to 60 s if the winner is still moving it in. Before this, CI showed the loser failing with "incomplete cache".
  - **Diagnostics:** `VAULTMIND_PLUGIN_TRACE=<file>` records each cache and lock decision. It is opt-in, and stdout is unchanged.
  - **Root cause:** on Ubuntu 26.04, `mkdir` is the uutils (Rust) implementation, and two concurrent `mkdir` calls on one path can both succeed (100 of 300 races measured). So the launcher's `mkdir` lock let two first runs in at once. The lock is now a file the shell creates with `O_EXCL` (`set -C`), and on real Ubuntu 26.04 the double publish went from 8 in 100 rounds to 0. A leftover directory lock from an older release is freed by its age. The `vault-recall.sh` diagnostic log's lock got the same fix.
- `mesh-watch.sh` keeps message IDs at each stream's latest second, so room messages and DMs arriving in the same second as an arm baseline or a previous poll are no longer skipped (#350). Blocking waits use the newest cursor, with separate overlap reads at arm, after wait returns and every 15 seconds, avoiding idle busy polling and empty-mailbox history replay. Batch filtering is independent of response order, missing IDs use stable content hashes, and cursor files are replaced atomically. Wake, re-arm and heartbeat behavior is preserved. Run `vaultmind hooks install --force` to update installed watchers.
- `hooks install --local` and `init --wire-hooks --local` no longer leave `.claude/scripts/` and `.claude/vaultmind-profile` showing up in `git status` (#344). They add both paths to the checkout's own git exclude file, in a marked block, and say so; `--dry-run` previews it. This works in worktrees, submodules and projects below the repository root, including projects reached through a symlink. `hooks uninstall --local` removes the block, unless another worktree of the same repository still uses it. Your own exclude lines are never touched, and nothing is written if the install fails or the exclude file would be outside the repository.
- `hooks status` reads both `.claude/settings.json` and `.claude/settings.local.json`, so an install with `--merge --local` no longer shows as unwired (#345). Each event names the file that wires it. The same command in both files gets a note, because Claude Code runs it once; the same script under different commands with overlapping matchers gets a warning that it can fire twice; neither fails status. Outdated matchers are judged file by file, and repair hints give both commands when both files need fixing. User-scope status is unchanged.

## [0.10.18] - 2026-10-21

> Plugin users: `claude plugin update vaultmind@vaultmind`. Pinned notes now arrive as their opening 400 tokens, headings included.

### Fixed

- Pinned notes at session start deliver their opening tokens, including headings, lists and code blocks, instead of only the lead paragraph or an arc's Principle section. Excerpts keep whole lines when possible and close cut code fences within the token cap; `doctor` reports the same delivered cost. Arc recitation is unchanged.
- The Claude Code plugin warns at session start when another `vaultmind` on the agent's PATH has a different version. The setup skill checks against its own plugin version and stops before initializing a vault with a mismatched binary.

## [0.10.17] - 2026-10-21

> Install into Claude Code with one command: `claude plugin install vaultmind --marketplace peiman/vaultmind`, then `/vaultmind:vaultmind-setup`. Existing installs: run `vaultmind hooks install --force` once to write project-relative vault paths.

### Added

- Claude Code plugin: install with `claude plugin install vaultmind --marketplace peiman/vaultmind`, then run `/vaultmind:vaultmind-setup`. Includes automatic recall, MCP tools, version-pinned downloads with SHA-256 verification, and coexistence with project-installed hooks.
- `vaultmind import` takes several folders, files or URLs in one call, in order. A source that fails is named; the others still import; the command exits non-zero if any failed. `--json` reports each source under `result.sources`. Single-source output is unchanged; `--watch` still takes one source.
- `doctor` names the starter notes tagged `example`: `2 example notes: delete or keep`, with each id and path. The reminder is advice, not an issue, and disappears when the examples are removed.

### Changed

- Knowledge-profile `vaultmind init` and the README Quickstart give the same next steps: `import docs *.md`, `index --embed`, ask, then `hooks install`. Persona vaults instead embed, ask "who am I", and install hooks with `--profile persona`. Each profile's commands live in `internal/onboard`, and a README test guards the knowledge steps' order. The README explains `init --wire-hooks` and `init --print-instructions`; init's output omits the too-late `--wire-hooks` hint.

### Fixed

- `init` and the first `index` on an older vault write `.vaultmind/.gitignore` when absent. The index, its SQLite sidecars, caches and locks stay out of git; the type registry, section templates, project hook setup and the telemetry fingerprint stay available to commit. An existing ignore policy is left untouched.
- Multi-source imports print each failed source's error once, with one `import:` prefix, and the never-embedded notice once per call. The Quickstart explains omitting absent `docs/` or root Markdown (including zsh's unmatched-glob error), re-importing changes, and manually removing deleted or renamed root docs from the vault before re-indexing; prune semantics are unchanged.
- The README install section names the published ORT archives, including the `v` in `vaultmind_v0.10.15_darwin_arm64_ort.tar.gz`, and both supported platforms. It covers the plain MiniLM archives, keeping `libonnxruntime*` beside the binary on `PATH`, the first BGE-M3 download (about 2.3 GB), and the measured first embed: 74 notes in 133 seconds, 2.7 GB peak, on an Apple Silicon Mac.
- `index --embed` prints one line per batch, `embedded <done>/<total> notes (<elapsed>s)`, on stderr, so a long embed no longer looks hung and `--json` on stdout stays clean. For a BGE-M3 download it says `fetching BGE-M3 model files`, replacing the generic "files missing" line without claiming a full-model download when only a small file needs repair. A cached model needs no download announcement. The README names the download command and gives measured time and memory for a first embed.
- `ask` no longer calls a body that was cut to fit the token budget "delivered in full". The header names the cut and the budget, for example `1 delivered, cut to the 4000-token budget`; JSON marks the target with `body_cut_to_budget`. A body that fit still says `delivered in full`. An excerpt is still `as excerpt`.
- `hooks install` and `init --wire-hooks` write a vault that lives inside the project as `VAULTMIND_VAULT="$CLAUDE_PROJECT_DIR/<path>"` (and the same for each `--vaults` entry inside the project) instead of that checkout's absolute path. A vault outside the project stays absolute. A user-scope install stays absolute. `hooks status` still reports an older absolute install as in sync.
- `doctor` measures pinned notes with the same 400-token excerpts and default 1500-token budget as the session-start hook. A long note that fits as an excerpt no longer triggers a false budget warning. The report keeps the full-body cost, adds the tokens delivered at session start, and names only notes that would not load. `--json` adds `session_tokens` for the set and each note, and `omitted` ids; `tokens` stays the full-body cost.
- Build with Go 1.27.3 to include the `crypto/x509` security fix (GO-2026-6809); CI follows the `.go-version` pin.

## [0.10.16] - 2026-10-21

> Run `vaultmind hooks install --force` once after upgrading to load pinned notes at session start.

### Added

- A note with `pinned: true` in its frontmatter is loaded at every session start, in vault order then id order, within one token budget for the session (default 1500, `VAULTMIND_PINNED_BUDGET`), however many vaults are named. A long note is excerpted to 400 tokens (`VAULTMIND_PINNED_EXCERPT`), so its opening arrives. `vaultmind note pinned` prints each one the way `arc recite` excerpts a note, and names any note that does not fit, with its vault. With nothing pinned it prints nothing. The mark lives in the vault, so it survives `hooks install --force`. Run `vaultmind hooks install --force` once to pick up the session-start hook that loads them. `doctor` reports how many notes are pinned, what they cost, and warns when they exceed that budget.

### Changed

- Dependencies: hugot 0.8.3, goose 3.29.0, modernc.org/sqlite 1.60.1. Embeddings are unchanged: on a 19-note vault the dense vectors are byte-identical to 0.10.15's and the sparse vectors hold the same entries. The bundled ONNX Runtime stays 1.29.1, which is the API version these bindings request.

## [0.10.15] - 2026-10-19

> After upgrading, run `vaultmind index --embed` once per vault: it re-embeds every note with its title (about 3.3 GB peak on a 438-note vault). Run `vaultmind hooks install --force` to update installed hooks.

### Added

- An embedding pass stops itself when vaultmind's memory passes `app.embed_max_rss_mb` (default 6144 MiB, about twice the measured peak; `VAULTMIND_APP_EMBED_MAX_RSS_MB`; 0 turns it off). This covers `index --embed` and the embed after a write. It exits with an error that names the limit. Notes embedded before the stop are kept, and running the same command again continues: on a 70-note vault a stop at 23 notes resumed with 47 more. A future runaway fails at a few GB instead of taking the machine, as 0.10.13's re-embed did past 100 GB.

### Changed

- Note titles are now embedded with the body, so a note whose title names the question ranks for it. Measured on two labelled sets: Hit@3 29→31 of 32 and 44→48 of 50. Existing vaults re-embed once with `vaultmind index --embed` (doctor, ask and index say so until then). A note write never starts that re-embed.
- The ckeletin-go framework is updated from 0.1.0 to 0.2.4. `docs config` writes to a file with `--output-file` (was `--output`). An invalid `docs config --format` now names the valid options. A log file that was requested and cannot be opened fails the command instead of continuing to the console only. Generated config docs mark options that are set in the config file or environment only. Long command functions recorded in `.ckeletin-command-baseline` may shrink but not grow, and new ones are refused.
- The BGE-M3 embedder refuses a batch outside the memory budget (more than 8 texts, or more than one cap-length note's worth of padded tokens) with an error instead of running it. The indexer already plans every batch inside that budget; the refusal keeps a future caller that skips the plan from taking a machine's memory, as 0.10.13's re-embed did. One definition of the budget serves both.

### Fixed

- `import` no longer skips a section whose heading has a multi-byte letter where its file name is cut. The 50-byte cap could split a character (for example `ḵ`, three bytes), and macOS refused the name ("illegal byte sequence"). The section was reported as skipped on every import, and a dry run reported it as added. The cut now falls between characters.
- The auto-rag hook no longer blocks same-project writes as cross-project. A write to the session scratchpad, which macOS reports under `/private/tmp` (the real path of `/tmp`), is allowed: paths are compared with symlinks resolved. So is a write to another checkout of the same repository, recognized by its origin remote, including a URL an `insteadOf` rule rewrote. When the vault has no relevant guidance for a real cross-project write, the hook warns instead of denying: a block that can't say what to do instead teaches nothing. A deny declared in a `DRIFT_CATALOG` is unchanged. Run `vaultmind hooks install --force` to update installed copies.

## [0.10.14] - 2026-10-16

> Upgrade from 0.10.13 now: its one-time re-embed could take a single `vaultmind` process past 100 GB of memory. Embedding now peaks near 3 GB.

### Fixed

- Embedding a vault no longer runs a machine out of memory. The one-time sparse re-embed that 0.10.13 asks for embedded every note in batches of 32, and on vaults with long notes one process reached 56 GB, and another passed 100 GB. BGE-M3 batches now hold at most one cap-length note's worth of padded tokens (at most 8 notes), and that plan is used for `index --embed`, embed-on-write, and the sparse re-embed. Each note's vectors now read its first 1024 tokens, down from 8190. Search text still holds the whole note. ORT's CPU memory arena and memory pattern are off. Peak memory of a full embed, model included, measured on an ORT build: 3.2 GB on a 438-note research vault (16.3 GB at 8190) and 3.0 GB on a 198-note long-document set (12.2 GB at 8190). On their labelled questions Hit@3 went from 30/32 to 29/32 and from 45/50 to 44/50. Run `vaultmind index --embed` once after upgrading if 0.10.13's re-embed did not finish.
- `vaultmind serve` exits after a request once its peak memory passes `app.serve.max_rss_mb` (`--max-rss-mb`, default 4096; 0 turns the check off). The next `ask` starts a fresh server. Over 100 mixed asks the server stayed near 2.2 GB.

## [0.10.13] - 2026-10-15

> Recall no longer times out on long prompts or subagent hand-backs, and agents can now close the loop on what they could not find: record a gap (`note gap`), propose a draft that repairs it (`note propose`, which checks the draft actually ranks), accept it after review (`note accept`), and see it credited when it later answers a question. Sparse vectors now drop special tokens; run `vaultmind index --embed` once after upgrading.

### Added

- When `ask` delivers a note that closed a recorded gap, the text adds one line under that note: `↳ answers a question first investigated 2026-10-14: "<question>"`. The question is cut at 80 characters. The date is the local day `opened_at` falls on. `--json` keeps that timestamp in UTC. `--pointers-only` does not add the line, and a note already shown in the session is not credited again. `--json` adds `answers_gap` (`question`, `opened_at`, `closed_at`) on the delivered target and on a context item whose body was delivered, and on a hit with the same id. It is absent when that note was already shown. A draft or a gap never carries it, even with `--include-drafts`. `schema_version` stays `v1`. `doctor` prints `gap-closing notes (all vaults on this machine): N surfaced, M cited` beside the memory-use line. `--json` adds `gap_loop` with gaps opened, gaps closed, median days to close, and gap-closing notes cited, so that claim is one object. Median days is a fraction of a day (12 hours is 0.5). `gap_closing_cited` is null when there is no usage log or the cite query fails, and 0 when that count was measured as zero. The cite window is the same machine-wide window as memory use. The credit follows the note id (`closed_by`), not the gap id. A cite counts only when the note is one a closed gap names in `closed_by`. Writing notes is not a score.

- `note gap "<question>"` records an open gap: a note of type `gap` under `gaps/`, with the question, when it was opened, the session when `VAULTMIND_USER_SESSION_ID` is set, and the note ids `ask` returns for that question. An open gap with the same question, spacing and case aside, is reported (`mode: existing`) instead of writing another. Gaps are never returned as knowledge. `--include-drafts` does not reveal them. `note get` still reads one, and the tree marks it `[gap]`. `note propose --gap <id>` stores `closes_gap` on the draft (the gap's question is used when `--question` is omitted), and `note accept` closes the gap with `closed_at` and `closed_by` set to the accepted note. When that gap is not in the vault, accept still publishes the note: the text warns, and `--json` adds a `warnings` entry with code `gap_missing` that names the id. A linked note that is not a gap, or a gap that cannot be read, fails in that envelope and leaves the draft a draft. A weak or no-match `ask` from the CLI appends a hint under the XDG state directory (`vaultmind/possible-gaps/<vault-key>.jsonl`, mode 0600), outside the vault. A hook does not. The line stores a salted hash and a length; the raw query only when `app.ask.gap_store_query` is set. The log keeps at most `app.ask.gap_log_limit` records (default 1000) and may grow to twice that before it is rewritten. `doctor` lists open gaps and the meter: gaps opened, gaps closed, and median days to close. `--json` stays schema v1.

- `note propose` checks that the draft repairs retrieval. After the draft is written it re-runs the original question through the same ranking `ask` uses, and reports the closest existing note with drafts excluded and this draft with drafts included. The printed before is the band that chose patch or new, measured on the question and the finding. The question-only rank is labeled separately. `rank_before` and `rank_check.before` stay that question-only rank. The close band is at least that band: `--close-band moderate` still patches a strong hit, and a moderate hit against a strong close band stays a new note. The draft stores `rank_before`, `rank_after`, and `rank_checked_at`. `0` means not in the hit window. The check does not record an access. `--json` adds `rank_check` to the v1 envelope. `rank_check.decision` names the hit the mode used.

- The recall hook sidecar records the prompt kind and the length passed to
  `ask`, and never the prompt text. `kind` is the first harness tag name when
  the prompt starts with one, after the cross-session prefix when that prefix
  is present. A `<user_query>` wrapper is `user_query`. Anything else is
  `prose`. The kind is read from a bounded head (4096 bytes), the same bound
  the envelope skip already uses. `query_chars` is the length of the query
  after the 16384-character transport cap. An envelope skip never calls
  `ask`, so that record stores `query_chars` 0.
  Run `vaultmind hooks install --force` to update installed copies.
- `app.ask.query_forward_tokens` (`--query-forward-tokens`, `VAULTMIND_APP_ASK_QUERY_FORWARD_TOKENS`, default 1152) and `app.ask.query_salient_terms` (`--query-salient-terms`, `VAULTMIND_APP_ASK_QUERY_SALIENT_TERMS`, default 64). The default is the measured BGE-M3 cost of a 512-word budget: median 2.262505 content tokens per whitespace word across the 10 long qlen-probe prompts, times 512, rounded to the nearest multiple of 64. When either bound applies, the text output adds one line under the Search header and JSON adds `result.query_capped` with `embedded_tokens`, `salient_terms`, and, when the tokens were counted, `total_tokens`. When the tail was not tokenized, `total_tokens` is omitted and `total_chars` is the query's character count. The field is absent when neither bound applied. `schema_version` stays `v1`.
- A note whose frontmatter `status` is `draft` stays out of ranking and out of context delivery until that status changes: `ask` (including the context pack around a hit), `search`, MCP ask/search, federated ask, `memory pack`, `memory related`, `memory neighbors`, `arc recite`, and `tree --for`. Accepting a new draft is `vaultmind note accept <id>` (or `vaultmind frontmatter set <id> status accepted`) — the same file, no copy. A proposal from `vaultmind note propose` is accepted with `vaultmind note accept` too: the finding is appended to the target once and the proposal file is removed. `--include-drafts` (`app.retrieval.include_drafts`, default false) opts in on each of those commands. `note get` and `memory pack` of an id you named still read a draft. `ask --read` only reads a hit that ranked. `memory links` lists a draft's id and title and does not deliver the body. The full `tree` marks the line `[draft]`. `doctor` lists drafts awaiting review (id, path, age) and `.md` files git reports as untracked or modified for more than `app.doctor.uncommitted_days` (default 7, `--uncommitted-days`). A vault that is not a git repository skips that check and says why. Neither list is an error, and `schema_version` stays `v1`. See ADR-102.
- `vaultmind note propose` writes a reviewable draft from a question and a finding. It retrieves the way `ask` does, drafts excluded, and uses the relevance band `ask` already computed for the top hit. The close band defaults to strong (`app.notepropose.close_band`, `--close-band`) and means at least that band: a strong match becomes a proposal draft next to that note (`status: draft`, `patches` naming the target), including when the close band is moderate or weak; a weaker band than the close band, or no band, becomes a new draft expanded through the note's template. A patch stays beside its target unless that target is under the import folder, in which case the proposal is filed in the drafts folder. The type of a new note is the top hit's type when that type is registered, except the type the import command writes. Otherwise it is the vault's default knowledge type (`concept` when the schema registers it). A new note whose closest note is under the import folder is filed in `app.notepropose.drafts_dir` (`--drafts-dir`, default `notes`; `.` is the vault root). A drafts folder that is itself under the import folder falls back to `notes`. A new note with no hit stays at the vault root. Repeating the same question reports the draft that already exists. `vaultmind note accept <id>` promotes it. A new draft flips status to the schema's published value (`accepted`, or `active` when that is what the type lists). A proposal is appended once, under a heading of the question, with an invisible marker (`<!-- vaultmind:accepted <proposal-id> -->`) so a retry does not append it again. `ask`, `memory pack`, `arc recite`, previews, and `--read` omit that marker and keep every other HTML comment. `note get` still shows it. Search text and recall excerpts drop every HTML comment. Accept deletes the proposal's index row before its file, so a retry after a failed file delete only finishes cleanup. A second accept, once the proposal is gone from the index and from disk but a note's raw body still holds the marker, reports that the proposal was already accepted and exits 0 without changing the target. The target's other frontmatter stays as it was written; `sources` are added only when the type allows that field. The write is refused, and the file is left untouched, when the target changed since it was read. A note that is not a draft, a proposal whose target is gone, a target that is itself a draft, or a target that is itself a proposal, is refused. A `file:` source is checked the same way as a path: it must exist inside the vault or the repository. The notes that changed are re-indexed. `--json` uses the v1 envelope. See ADR-102.

### Fixed

- The gap-credit line prints the local date of `opened_at`. `--json` keeps the timestamp in UTC.
- Flag help no longer takes a backtick phrase in a usage string as the flag's value name. `hooks install --help` shows `--profile` as a string, and the text still names hooks status. `doctor --help` names the open-gap and draft sections the report prints.
- An incremental `index` that changes nothing says `Index already current (N notes)`; one that only fills in missing delivery bodies says how many it backfilled instead. A full rebuild, and a run that updates, adds, deletes, errors, or skips a duplicate or a symlink, keeps the breakdown.
- `doctor` says that memory use and gap-closing cites are for all vaults on this machine. Those numbers come from the shared usage log. `--json` adds `scope: "machine"` on `memory_use` and on `gap_loop` for that cite. Gaps opened, gaps closed, the median, and notes banked stay this vault. `schema_version` stays `v1`.
- `doctor` counts a stale sparse format as a warning. Its `run:` line is `vaultmind index --embed` with this vault's path, the same remedy `ask` and `index` print. A path the shell would split is quoted. When index would refuse, that line is omitted. Other index remedies still say `<vault>`.
- The `ask` text header no longer echoes a long query in full. The `Search:` line quotes the first 160 characters and then `… (N chars)`. A shorter query is the same line as before. `result.query` in `--json` stays the full text. The recall hook injects that stdout, so a pasted prompt is not written back into the next turn.
- Tests that build an embedder no longer rename `~/.vaultmind/models` into the XDG cache. A test that would do that panics unless `HOME` and `XDG_CACHE_HOME` are outside the home the process started with. Tokenizer tests read the legacy file and do not migrate it.
- The resident server keeps the embedding model loaded across asks. It used to unload the model after every request, so the next ask loaded it again. The model is released when the server exits, on idle or on a signal. A one-shot command still releases it when the process exits. `note propose` still loads the model once.
- Delivered note bodies hide only VaultMind's own `<!-- vaultmind:` comments. An author HTML comment is still delivered. `note get` still shows the marker. Search text still drops every HTML comment.
- `note accept` deletes a proposal's index row before its file. A retry after a failed file delete finds the file, sees the marker, and only finishes cleanup. A proposal whose file is already gone is finished by removing its index row. When the proposal id is gone from the index and from disk, and a note's raw body contains `<!-- vaultmind:accepted <id> -->`, accept reports `already accepted into <target>` and exits 0 without changing that note. Only the marker on a line of its own counts; a note that merely quotes it is ignored, and when more than one note carries it, accept names them all (`already accepted (marker found in: …)`, JSON `also_in`) instead of picking one. The marker is sought in the index raw body, then in at most 1 MiB from the end of each vault file, up to 5000 files. An id with no marker is still not in the vault, and finding that out reads only a file whose name can produce the id, not every file. A proposal's file name, and so its id, carries the second it was made and a short hash of the finding, so a later proposal to the same note can never reuse an accepted one's id and be skipped as already applied. `--drafts-dir` is judged after it is cleaned: a value that resolves into the import folder or out of the vault (`notes/../imported`, `../x`, `/x`) falls back to `notes`.
- The sparse lane no longer counts special tokens, matching the model's reference behavior.
- A note whose body yields no sparse weights no longer aborts the one-time sparse re-embed. The pass stores an empty sparse map for that note and still stamps the vault. A model or IO error still stops the pass without stamping.
- The stale-sparse notice is not repeated on every recall-hook turn. `ask` stays quiet when a hook invokes it. `doctor`, a plain `index`, and the SessionStart health hook still say it (once per session for the health hook).
  Run `vaultmind hooks install --force` to update installed copies.
- Subagent hand-backs whose report contains a `<` character were sent to recall and timed out; they're skipped again. The hook receives a hand-back as a bare `agent-message`, `teammate-message`, or `cross-session-message` envelope, and treats everything between its opening and closing tag as the report, unparsed. A question typed inside those tags is therefore skipped with it; text before the opening tag or after the closing tag is still recalled.
  A prompt that is only an `agent-message`, `teammate-message`, or `cross-session-message` envelope is skipped without reading the report. The skip is logged as `cross-session-envelope`. Words before the opening tag or after the closing tag are still recalled, including a sentence that only mentions the tag.
  Run `vaultmind hooks install --force` to update installed copies.
- A federated `ask` searches the owning vault once. The first pass already has that vault's hits and the shaped query embedding. Delivery packs the context and records access from that pass, so three vaults are three searches. The hits, their order, the context pack, and the access rows stay the same.
- A long query whose head is whitespace or a separator run is still cut by the forward bound. The span window is sized from `app.ask.query_forward_tokens`, not the model cap. When that window under-counts tokens and the text continues past it, the embedded text is the window, and the cut is logged at debug. The token total is not invented: `total_tokens` is omitted and `total_chars` is the query's character count. The text line says the query was ranked on its first N tokens of an M-character query.
- A run of consecutive characters that are neither letters, digits, nor whitespace, longer than 16, is cut to its first 16 before a ranking query is tokenized. Letters, digits, and whitespace are left as written. An unspaced mix of punctuation stalls the tokenizer the same way a run of one character does, and it has no ranking signal. JSON `result.query` stays the query as written. A short query still embeds the same text.
- Document embedding now caps long symbol runs in the text sent to the embedder, including the one-time sparse re-embed. The stored body is unchanged. Notes with such runs get slightly different vectors the next time they're embedded; no re-embed is required. A note with no such run still embeds the same text.
- CI fetches the pinned BGE-M3 `tokenizer.json` (not the model weights) into the model cache before tests and checks its sha256. A missing tokenizer fails the test when `CI=true` and skips locally with the fetch hint.
- `ask` caps a long query where the cost is. One BGE-M3 forward pass embeds the first N tokens (default 1152), cut on a token boundary so the embedded text is a prefix of the query. A separate query-only tokenize reads those byte spans, and only to find the cut and the salient spans. The tokenizer that indexes notes and embeds short queries is unchanged. A short query, and a note with no symbol run longer than 16, still embeds the same text as before. Dense and sparse rank on that prefix. ColBERT scores only the K query-token vectors with the highest per-position sparse weight from that same pass (default 64), in their original order. FTS searches the K most salient words, still joined with OR. A long word with no spaces contributes those tokens' own text, not the whole word. When salient words are not chosen, FTS searches the forward prefix rather than the raw query. `0` turns each bound off. A query at or under both bounds is unchanged. JSON `result.query` stays the full text. Activation is unchanged. A keyword-only ask has no tokenizer, so one whitespace word counts as one token.
- Long prompts no longer make the recall hook fail on Linux (argument too long).
  The query passed to `vaultmind ask` is the first 16384 characters. Linux
  rejects a longer single argument (`MAX_ARG_STRLEN`, 128 KiB) and the hook
  exits 126. The binary ranks on a bounded forward window, so the cut does
  not change which notes come back.
  Run `vaultmind hooks install --force` to update installed copies.
- The recall hook's envelope checks read bounded slices of the prompt, so a 200 KB envelope is skipped in well under a second; trimming the whole prompt in macOS bash 3.2 took 37 s. A person's own words outside the envelope are still recalled.
  Run `vaultmind hooks install --force` to update installed copies.

### Changed

- `note propose` loads the embedding model once. Ranking and embed-on-write share that session, so writing the draft does not cold-load the model again. The vectors and the index contents are unchanged. `note propose` and `note accept` each print the embed line once, and an empty-body warning only for a note that command wrote. The second embed still runs, because the rank keys change the note hash. `vaultmind index --embed` still builds its own session and releases it at the end of the pass.
- On upgrade, `vaultmind index --embed` re-embeds the sparse vector of every note once. Dense and ColBERT bytes stay. The pass is one forward pass per note, about as long as one full embed: measured at about 9 seconds per note on ORT on a busy machine (roughly 20 minutes for 130 notes), and much longer on the pure-Go backend. A plain `vaultmind index` does not load the model and does not mix formats; it warns, and so do `doctor` and `ask`, with the remedy `vaultmind index --embed`. The first embed-on-write after the upgrade does the same sparse pass when the ORT backend is available, even if a backlog would otherwise defer embedding. An older binary on another machine can write old-format sparse vectors without resetting the stamp. Upgrade every machine that writes the vault, then run `vaultmind index --full --embed`.

## [0.10.12] - 2026-10-12

> An excerpt now keeps the heading that governs it (so a "do not use" warning isn't lost), and passage headings read top-down without repeating the note title.

### Fixed

- A selected later passage prints its governing headings top-down, in document
  order, and leaves out an H1 that repeats the note title. The title is
  already on the note. The printed path is what counts toward the excerpt cap.
  A kept first block still prefixes only its nearest heading.
- A kept first-block excerpt now prefixes only the nearest governing heading,
  capped at 16 tokens, so a warning such as "do not use" is not lost. The
  block is trimmed to fit the excerpt; the heading is not. A block directly
  under the title is unchanged.

## [0.10.11] - 2026-10-12

> Indexing through a symlinked vault path no longer wipes the index, and a scan that sees nothing at all can never delete a populated index; field-report fixes cover quiet orphan deletes, an honest empty-note footer, import reporting index failures, and a load-robust timing test.

### Fixed

- `vaultmind index --vault` on a symlink to the vault scanned no files
  (`filepath.WalkDir` does not descend into a symlink root) and then deleted
  every indexed note as an orphan. The vault path is resolved once, when its
  final element is a symlink, before the walk and before the confinement
  check. `ask`, `search`, `doctor` and `note get` share that resolution:
  doctor and index walk through `Scan`, and all four open the vault through
  `ResolveInside`. Index refuses to delete notes only when that resolved root
  is not a walkable directory (missing, not a directory, or a broken symlink)
  or the walk visited nothing under it — no files and no subdirectories,
  excluded or not. The error names the resolved root and the index database
  that was opened (`index.db_path`); the reset is to delete that file and run
  `vaultmind index` again. A vault that still has entries, including a
  default exclude such as `README.md`, `.trash`, or `episodes`, is an emptied
  vault and is purged. Replacing an in-vault folder with a symlink makes its
  notes orphans, which are purged, because in-vault symlinks are never followed.
  `vaultmind doctor` does not prescribe `vaultmind index`
  when that command would refuse. `vaultmind import` exits non-zero with the
  re-index error when its index step fails.
- **Indexing a note that is already gone is not a failure.** `vaultmind index`
  warned `failed to delete orphaned note … sql: no rows in result set` and
  listed the file as skipped when the row had already been removed, which a
  rename does before the orphan sweep looks up the old path. An absent row is
  the outcome that cleanup wanted. A delete that fails for any other reason
  still warns. Reported from a v0.10.10 user field report.
- **Routine config-permission notes stay quiet.** A normal config file, such
  as mode 0644, logged an info line to stderr on every command. That note is
  now debug, matching the quiet-by-default policy. A group-writable config
  still warns, and a world-writable config is still an error that says how to
  fix it. Reported from a v0.10.10 user field report.
- Ask no longer tells you to re-index a note that is already empty. Re-indexing
  is suggested only when the stored body was never filled (`body_raw` is NULL).
  An empty body, including a note that is only frontmatter, says the note has
  no body text.

## [0.10.10] - 2026-10-12

> Long-document answers reach the agent far more often because excerpts pick the paragraph that matches the question (held-out 7/50 → 20/50), v0.10.9's empty-body regression on vaults not re-indexed is fixed, and doctor reports opened/cited evidence for surfaced notes.

### Added

- Doctor reports opened/cited evidence for surfaced notes. Episode capture checks
  exact note IDs in assistant output and tool inputs, excluding injected recall
  context; logged reads take precedence. The rest is reported honestly as
  unknown — not measurable from text, never unused.

### Changed

- Long-document answers now reach the agent far more often (held-out 7/50 → 20/50,
  dev 11/50 → 27/50) because `ask --excerpt` picks a passage that matches the question
  instead of always the first one. The target keeps its first block unless the best
  passage scores at least twice as highly; Principle sections and context excerpts
  keep their existing behavior. Ranking is unchanged.

### Fixed

- v0.10.9 delivered no note bodies on vaults not re-indexed after upgrading.
  Delivery now falls back to the stored text, and doctor tells you to re-index
  to restore each note's text as written.
- Incomplete transcript tails cannot erase citation evidence. Capture watermarks
  count completely parsed records and replacement requires a strictly fuller
  capture; late reads still upgrade evidence within the stored turn boundary.
- Use evidence keeps retrievals beyond a captured transcript unknown and lets
  fuller captures correct turn attribution and false citations. Doctor respects
  captured turn boundaries before applying its 30-minute read fallback.
- SessionEnd evidence recording has a two-second deadline. Timed-out captures
  commit no partial evidence and episode capture continues.

- Query-aware excerpts retain their governing heading path, including warnings
  and deprecation notices, within the same token cap. Oversized sentences are
  scored before delivery is trimmed, including late keyphrases and unspaced CJK.
- Passage selection reuses one normalized token stream instead of indexing
  overlapping windows. Text `ask --pointers-only` skips selection and preserves
  the assembled-and-withheld token count; JSON delivery keeps passage selection.

## [0.10.9] - 2026-10-12

> Agents now get each note's text as written (code examples, `text_factory`, `<placeholders>`), keyword search matches long questions, recall skips harness notifications, and global (user-scope) hook installs are supported.

### Added

- **User-scope hook installs and status.** `hooks install --scope user` writes
  scripts to `~/.vaultmind/scripts` and uses absolute script paths in the user's
  hook config. Claude Code, Codex and Cursor are supported. Existing custom
  scripts require `--force`; `--merge --dry-run` previews without writing.
  `hooks status --scope user` checks scripts and wiring (plus Codex approvals),
  and project status hints when user hooks exist too. Project scope remains
  the default; user-scope `--vault` must be absolute.

### Changed

- **Recall skips prompts containing only harness envelopes.** dabir found that
  174 of 374 recall asks in seven days (47%) searched task notifications,
  injecting about five irrelevant notes each time. Only complete, balanced
  envelope-only prompts are skipped, including nested envelopes. Mixed or
  malformed prompts follow the existing recall path without envelope stripping.
  Skips are logged quietly in a private rolling JSONL capped at 128 records;
  logging failures never interrupt the hook.
  Run `vaultmind hooks install --force` to update installed copies.

### Fixed

- **Hook wiring checks follow the executed script.** Mentioning a VaultMind
  script in `printf` or another script's arguments no longer reports a scope
  overlap, broken script path or custom-command conflict during user install.
- **User/project hook overlap and stale global wiring.** Status in either scope
  fails and names duplicated events/scripts for Claude Code, Codex and Cursor;
  install warns without removing either scope. `--only` now limits wiring as
  well as script installation. User status reports exact commands with missing
  or project-dependent script paths. User install migrates generated legacy
  commands to absolute paths and reports custom commands as conflicts without
  rewriting them; dry runs preview changes without writing.
- **Recall envelope detection no longer stalls on large prompts.** A cheap
  boundary check leaves mixed prose on the existing recall path, and a linear
  parser handles quoted attributes and many payload tags before the query timeout.
- **Keyword search matches any word in a question.** Long natural-language
  questions can now find notes containing only some of their words, with BM25
  ranking the matches. User input remains quoted as literal FTS5 terms.
- **Agents now get each note's text as written.** Code examples, identifiers
  like `text_factory`, `<placeholders>` and `*` survive delivery. Previously,
  agents got the search-normalized copy, which dropped or changed them.
  Run a plain `vaultmind index` to refresh existing vaults; no re-embedding
  is needed.

## [0.10.8] - 2026-10-09

> Built with Go 1.27.2 for its security fixes, and the mesh watcher and the lint check now say what actually went wrong.

### Security

- **Built with Go 1.27.2**, which fixes the standard-library vulnerabilities
  govulncheck reports in Go 1.27.1. The pinned golangci-lint version moves to
  v2.14.0 to read Go 1.27.2's export data.

### Fixed

- **Lint runner errors now show their cause.** When golangci-lint fails without
  file:line findings, `check` reports its first three non-empty output lines and
  says it is not a code finding. Lock errors no longer disappear behind
  `golangci-lint found issues`; real findings keep their existing format.
- **Concurrent lint runs now wait for the lock.** A second golangci-lint run
  waits for the first to finish instead of failing immediately and blocking
  the check or release.
- **A dead mesh watcher no longer reports a quiet heartbeat.** When every
  stream exits before the wall-clock ceiling, `mesh-watch.sh` prints
  `WATCHER ERROR` with the elapsed seconds and exits 3. The quiet-heartbeat
  re-arm line is reserved for reaching the ceiling. Re-run
  `vaultmind hooks install --force` to update installed copies.

## [0.10.7] - 2026-10-08

> The ORT prebuilt archives are back; ORT users should take 0.10.7, not 0.10.6. Existing indexes keep working.

### Changed

- Query text is now tokenized by hugot's Go tokenizer. On the 32 labelled queries,
  Hit@1 held at 28/32, Hit@5 went from 30/32 to 31/32 and MRR from 0.910 to 0.922;
  long-doc delivery held at 6/12. Existing indexes keep working.

### Fixed

- **The ORT prebuilt archives are back.** v0.10.6 shipped without them because its
  build looked for the Rust tokenizer library, which hugot v0.8.1 replaced with a
  pure-Go tokenizer. ORT users should take 0.10.7, not 0.10.6.
  Release and source builds now recognize hugot v0.8.1's Go tokenizer
  (`gomlx/go-huggingface`) without requiring the removed `daulet/tokenizers`
  static library. Legacy native tokenizer setup remains supported, and unknown
  dependencies or unresolved versions fail explicitly.
- Pull requests changing Go dependencies or ORT build files now resolve the
  tokenizer and compile an ORT binary in a path-filtered Linux check.

## [0.10.6] - 2026-10-08

> `ask` answers in about half the time once its background server is warm (about 0.9 s vs 1.8 s), with identical answers.

### Added

- **`ask` runs about twice as fast once a background server is up.** The first `ask`
  starts `vaultmind serve`, which keeps the embedding model loaded; later asks run in it.
  - **Speed:** a three-vault recall-hook `ask` went from 1.79 s to 0.91 s (median of 12
    runs interleaved with server-off runs, load ~8).
  - **Same answers:** output was byte-identical to a run without the server in 8 query
    shapes. If the server is gone, slow or another version's, `ask` runs on its own.
  - **Cost:** the server holds about 2.4 GB of memory while idle and exits after 30 idle
    minutes (`vaultmind serve --idle`). One server per user per installed binary, on a
    private socket. `VAULTMIND_NO_SERVE=1` turns it off. Not offered on Windows.

### Changed

- Updated the Go dependency group, including hugot v0.8.1. Both embedders now use
  `Session.NewPipeline`, preserving their existing pipeline configuration and behavior.
  `modernc.org/sqlite` remains at v1.59.0 because v1.60.1 does not satisfy the project's
  license policy; `modernc.org/libc` is pinned to v1.75.7 to match it.

## [0.10.5] - 2026-10-07

> `ask` is about 20–25% faster with identical answers, and re-running `hooks install`
> in a Codex or Cursor project no longer bakes the project in as the vault.

### Changed

- **`ask` is about a quarter faster.** ColBERT now scores the union of each other search
  lane's top 20, not their top 100. Reading and scoring ColBERT vectors was two thirds of
  a warm `ask`.
  - **Speed:** a three-vault recall-hook `ask` went from 2.0 s to 1.6 s (median of 12
    interleaved runs).
  - **Quality:** on 32 labelled real queries Hit@5 held at 30/32 and MRR rose from 0.887
    to 0.910. Long-doc page Hit@3 and delivery held (0.833, 6/12).
- **`ask` is about 10% faster again, with identical answers.** Activation scoring sorted and
  merged the session windows again for every past access of every note, tens of thousands
  of times per `ask`. It now merges them once per scoring pass.
  - **Speed:** a three-vault recall-hook `ask` went from 1.99 s to 1.78 s (median of 12
    interleaved runs, load ~8). One scoring pass over a real access log went from 44.5 ms
    to 8.0 ms.
  - **Same answers:** every score is bit-identical to before. Checked against the old code
    on a real experiments.db (1,054 notes × 8 parameter sets), on the 32 labelled queries,
    and on `ask` output in 8 shapes.
- **`ask` is about 10% faster once more, with identical answers.** Each activation score read
  the whole access log twice, decoding every event, and an `ask` scores about three times:
  six full decodes of a log that grows with every access. The log is now decoded once per
  run, and later reads take only the events added since. That includes the ones the same
  `ask` writes between its scores, so the answers are exactly those of a fresh read.
  - **Speed:** a three-vault recall-hook `ask` went from 1.80 s to 1.62 s (median of 12
    interleaved runs, load ~8). Together with the change above it went from 2.01 s to
    1.63 s (−19%).
  - **Same answers:** checked against the old reads across randomized interleaved writes,
    and on a real experiments.db before and after writes. The 32 labelled queries and
    `ask` output in 8 shapes are identical.

### Fixed

- **Re-running `hooks install` in a Codex or Cursor project no longer points its hooks at
  the project instead of the vault.** Those projects keep their hook scripts in
  `.vaultmind/scripts/`, and vault discovery took any `.vaultmind/` folder for a vault.
  On the second install, `VAULTMIND_VAULT='<project>'` was baked into every hook, and Codex
  asked for every hook to be approved again.
  - **Discovery now needs a real vault:** a `.vaultmind/` holding `config.yaml` or
    `index.db`. That also stops `ask` and other commands answering from a Codex
    project's script folder. The read hooks (`vault-track-read.sh`, the parked
    `vault-block-read.sh`) use the same rule when they find a note's vault.
  - **`hooks install` no longer discovers a vault at all.** Its `--vault` is the path to
    bake in; left out, the hooks find `<project>/vaultmind-identity` when they run.
  - **If an earlier install baked the wrong path,** re-run it with this version, or
    with `--vault` set to the right vault.

## [0.10.4] - 2026-10-05

> More of a long document's answers reach the agent, and a newcomer can find what
> VaultMind does.
>
> - **Recall:** per-prompt excerpts are 160 tokens, and a long doc's short subsections
>   are their own notes. On the long-doc eval the answer reaches the agent for 6 of 12
>   questions, up from 3.
> - **Docs:** the README and `vaultmind --help` lead with what VaultMind does, in four
>   groups. Given only the README, new agents found the right command for 10 of 10
>   everyday jobs, up from 5.
> - **`doctor`** stops flagging the links `import` writes between a long doc's sections.
>
> Run `vaultmind hooks install --merge` to pick up the recall change. Re-import a long
> doc to re-split it: sections after a newly separated subsection are renumbered (see
> below).

### Changed

- **A long doc's short subsections become their own notes.** A heading block now joins
  its neighbour only under 800 characters, down from 1,500. A subsection like Effective
  Go's "Import for side effect" was merged into its parent, below the lead paragraph an
  excerpt shows.
  - **Measured on the long-doc eval:** 6 of 12 answers delivered instead of 5, page
    Hit@3 unchanged at 0.833, 179 section notes instead of 134. A cut at 400 bought
    nothing more.
  - **Re-importing a long doc re-splits it, and sections are numbered by position.** So
    every section after a newly separated subsection gets a new number and path. It comes
    in as a new note, and its old note is reported orphaned. `--prune` removes the orphans;
    one you edited by hand needs `--force`. Links to an old section path need updating.
    Section notes arrived in 0.10.3, so few vaults have them yet.
- **The README and `vaultmind --help` lead with what VaultMind does, in four groups:** get
  knowledge in, find it, give it to agents, keep it healthy.
  - The README opens with the knowledge-vault frame and a table of commands per group.
  - The persona detail moved to `docs/persona-vault.md`, the internals to
    `docs/how-it-works.md`.
  - **Measured:** fresh agents given only the README found the right command for 10 of 10
    everyday jobs (5 of 10 before, two of those guesses). Given only the binary's help,
    they found 10 of 10 in fewer steps.
- **Per-prompt recall excerpts are 160 tokens, up from 80.** An excerpt is a note's lead
  paragraph (or its Principle), and the 80-token cut often landed on the answer. On the
  long-doc eval, the answer reached the agent for 5 of 12 questions instead of 3, the most
  any length reached. That costs a median 1.18× the tokens per prompt (32 real queries).
  Run `vaultmind hooks install --merge` to pick it up.

### Fixed

- **`doctor` no longer flags the links `import` writes as Obsidian-incompatible.** A long
  doc's index note and its sections link by vault-relative path (filenames repeat: every
  split doc has an `01-introduction`), and Obsidian resolves that form. `doctor` flagged
  every one and suggested the bare filename, the ambiguous form; a vault with a few long
  docs showed over a hundred false warnings.

## [0.10.3] - 2026-10-04

> Any agent can use a vault, and a vault takes in what a project holds.
>
> - **MCP:** `vaultmind mcp` serves a vault to Claude Desktop, Cursor and any MCP
>   client, including agents without a shell.
> - **Import:**
>   - whole docs sites (`--crawl`);
>   - local HTML, CSV/TSV, EPUB books;
>   - zip and tar archives;
>   - images, with metadata, OCR and an opt-in vision model;
>   - `--watch` keeps a vault in step with its source.
> - **Long documents:** a doc past ~8,000 tokens becomes an index note plus one
>   note per section, so each part is found and delivered on its own.
> - **`ask`** prints the bodies its header says it delivered.
>
> To pick up the updated hook scripts, run `vaultmind hooks install --merge`.

### Added

- **`vaultmind mcp` serves a vault to any MCP client** over stdio, so Claude Desktop and other
  agents without a shell can use it.
  - **Tools:** `ask`, `search`, `note_get`, `tree`, `links`, `note_create`, and `import` for a
    web page or site. Each runs the command of the same name with `--json`, so a tool answers
    what the CLI answers.
  - **The vaults are fixed at start:** `--vault`, or `--vaults a,b,c` with writes to the first.
  - **A value a client sends is never read as a flag.** Flags go as `--name=value`, and the
    one positional argument comes after `--`.
  - **`import` takes http(s) URLs only, from public addresses only.** A local path or a
    localhost URL would give an agent without a shell, which a page it read can prompt,
    the machine to read.
  - **Setup:** `claude mcp add vaultmind -- vaultmind mcp --vault <path>`, or the same
    `mcpServers` entry in Claude Desktop or `.cursor/mcp.json`.
  - **Tested** with headless Claude Code limited to these tools: 6/6 questions answered
    from the vault, 0/6 without it. Cursor works too.
- **`import --public-only`** imports only http(s) URLs, and reaches only public addresses,
  even when the URL names localhost (a plain import allows that, since the operator chose
  it). `vaultmind mcp` always sets it.
- **`import <url> --crawl` imports a whole docs site, one note per page.** Pages come from
  the site's llms.txt, its sitemaps, then the links on each page, breadth first, within the
  URL's host and folder; `--include`/`--exclude` narrow it with `paths:` globs, and
  `--max-pages` (100), `--depth` (5) and `--delay` (1s) bound it. Each page is the note a
  single-page import would write, so a re-run updates what changed and reports pages the
  site no longer has as orphaned (only when the crawl saw the whole site). robots.txt is
  read for its sitemaps and obeyed with `--respect-robots`, which also honours its
  Crawl-delay. Tried on Docusaurus, MkDocs Material and Sphinx docs: every page their
  sitemaps or search index list, and a second run changes nothing.
- **Local HTML and CSV files import as notes.** A saved page or exported HTML (`.html`,
  `.htm`) becomes the article it holds, read exactly as a fetched page is, as
  `<name>-html.md`; its relative links point into the source folder. A CSV or TSV becomes a
  table like an Excel sheet (`<name>-csv.md`): the delimiter (`,` `;` or tab) and the
  encoding (UTF-8, with or without a byte-order mark, or an Excel Windows-1252 export) are
  detected, the first 200 rows and 50 columns are shown, and what is left out is said.
- **EPUB books import as a note per chapter.** A book becomes a folder `<name>-epub/`: one
  note per chapter in reading order (`01-chapter-i-down-the-rabbit-hole.md`), titled from
  its table of contents, and `book.md` with its title, author and chapters linked. A file
  that packs several long chapters together is split at its table of contents entries, so
  each chapter is a note an embedding covers whole. Covers and picture pages are left out,
  images become their alt text, and links inside the book their text. A chapter gone from a
  re-read book is reported as orphaned; a book that cannot be read keeps its notes; a
  DRM-protected book is skipped with the reason (obfuscated fonts are not DRM). Tried on two
  Project Gutenberg books: every chapter, and 99.95–100% of their words.
- **Zip and tar archives import like the folder they hold.** A `.zip`, `.tar`, `.tar.gz` or
  `.tgz` becomes `<name>-zip/` or `<name>-tar/` with a note per markdown, PDF, Office, HTML,
  CSV or EPUB member, each tied to the archive; a member gone from it is reported as
  orphaned, and an archive that cannot be read keeps its notes. Members are unpacked to a
  temporary folder outside the vault and removed after: a path that is absolute or climbs out
  is never written, links and encrypted members are skipped, archives inside an archive are
  not opened, and an archive past 512 MiB unpacked, 64 MiB in one member (counted on the
  bytes written) or 10,000 members is refused. A GitHub repository zip and a release tarball
  import exactly the notes their unpacked trees do.
- **Images import as notes of what they say.** A `.png`, `.jpg`, `.webp`, `.gif` or `.heic`
  becomes `<name>-png.md` (and so on) with the text tesseract reads in it, the alt text the
  import's markdown gives it (a root-relative `/img/x.png` link counts), and its metadata:
  title, caption, keywords, people, place, creator, date taken, camera and GPS, all kept. An
  SVG becomes the words it shows. OCR needs `tesseract` on PATH and is cached by image
  content, so a re-import reads nothing again; without it, images are read for their
  metadata and the import says so once. Icons under 100 pixels are not OCRed, and an image
  with nothing but its pixels is counted, not written. A folder whose files were all
  skipped now reports why instead of failing with "no markdown files".
- **An opt-in vision model describes images.** `--vision-endpoint` and `--vision-model` name
  any OpenAI-compatible endpoint (Ollama's `http://localhost:11434/v1`, LM Studio, OpenAI);
  each image's note then opens with the model's description, written with the caption the
  docs give the image as context. Descriptions are cached by the image's content, so a
  re-import asks the model for nothing. The key, when the endpoint needs one, is read from
  the environment variable `--vision-api-key-env` names. Without an endpoint no image leaves
  the machine, and a non-local endpoint is named on stderr when it is used. Tried with a
  local gemma4:31b: thirteen real images described (about 50 s each), the second run instant.
- **`import --watch` keeps a vault in step with its source until Ctrl-C.** A folder or file
  is polled every `--watch-interval` (default 2s) through the import's own walk (hidden,
  dependency and gitignored files never count) and re-imported once a change holds still for
  one interval: an editor's save is one re-sync, and so is a `git checkout` of sixty files. A
  URL or site is re-imported every interval (default 6h, at least 1m). Each re-sync that
  changes something prints a time-stamped line; a failed one says why and the watch goes on.
  Polling rather than file events: a walk costs milliseconds at docs scale and has none of
  the descriptor limits, overflows or rename-save traps.
- **A long doc becomes one note per section.** A markdown doc, web page, PDF, Office
  document, EPUB chapter or archive member past 32,768 characters (BGE-M3 embeds its first
  8,192 tokens) is written as an index note at its usual path, with the same id and a link
  per section, plus `<name>/NN-<heading>.md` section notes split at headings (1,500–6,000
  characters each). Sections are found, ranked and delivered like any note; opening the doc
  still brings only its index. A section the doc no longer has is reported as orphaned, for
  folder, page, crawl and archive imports alike. Tables (CSV, TSV, spreadsheets) stay whole.


### Changed

- **A URL import never reaches a private address unless you named one.** A public URL that
  redirects or resolves to localhost, a 10.x/192.168.x address, the cloud metadata address
  or a CGNAT address is refused at connect time; a URL that names such a host yourself
  (docs served on localhost) is fetched as before.
- **Web pages import cleaner.** When readability takes a doc site's footer, version menu or
  sidebar instead of the article, the page's `<main>` is used, and a leading version list
  or row of icon links no longer opens the note.

### Fixed

- **`ask` shows the bodies it says it delivered.** Text output said "N delivered in full" and
  counted their tokens, then printed each whole body cut to 120 characters. On a long
  section the answer was past the cut. Bodies now print as packed, bounded by `--budget`
  (or `--excerpt`). `--preview` is still the one-line snippet mode, and `--json` was never
  cut.
- **`XDG_CACHE_HOME` is honoured on macOS too**, as `XDG_DATA_HOME` and `XDG_STATE_HOME`
  already are, so a test or a user can move vaultmind's cache.
- **A first PDF import on a slow machine no longer times out while pdfium starts.**
  Compiling pdfium, which happens once when its cache can be written and on every run when
  it cannot, counted against the 60-second limit for reading a PDF. On a slow or
  instrumented machine the compile alone ran past it (64 s under the race detector), so
  the import failed before reading a page. Starting pdfium now has its own 5-minute bound,
  and the 60 seconds begin once it is up.

## [0.10.2] - 2026-10-03

> A vault takes in what a project holds and says what it covers.
>
> - **Import:** `import` now reads web pages and PDFs by URL; local PDFs; Word,
>   PowerPoint and Excel files; and single files. Inside a git repository it
>   leaves out what git ignores.
> - **Overviews:** `tree` and the session-start map show what each folder
>   covers, from a folder overview note or the folder's top tags.
> - **Agents:** Cursor joins Claude Code and Codex.
> - **Recall:** per-prompt recall stops repeating itself, and the session-start
>   hooks run again after `/clear` and compaction.
>
> To pick up the new hook wiring, run `vaultmind hooks install --merge` (and
> `--agent cursor --merge` for Cursor).

### Added

- **`vaultmind import <url>` imports a web page as a note** — the page's main content
  (navigation and footers stripped) as markdown, under `imported/web/<host>/`, with the same
  re-sync by hash and conflict rules as a folder import. http/https only, one page per run.
- **A URL that serves a PDF imports as a note of its text** — read by pdfium compiled to
  WebAssembly (pure Go, no filesystem access, 1 GiB memory cap, 60 s limit); titled from the
  PDF's metadata or first line; a scan with no text layer is refused. The first PDF import
  compiles pdfium once and caches it (~20 MB under the user cache dir). (#218)
- **Folder imports take PDFs, and one file imports alone** — each `*.pdf` in an imported
  folder becomes `<name>-pdf.md`, tied to the PDF by `paths:`; a PDF that cannot be read is
  skipped with its reason and the rest still imports. `vaultmind import <file>` imports one
  `.md` or `.pdf` without touching the folder's other notes. (#221) Importing into a vault
  that was never embedded says so, with the command that turns on semantic search.
- **Importing a git repository takes what the project keeps.** Inside a git work tree, a
  folder import leaves out whatever `.gitignore` (and `.git/info/exclude`, and your
  global excludes) ignores, and says how many paths that was. A file git tracks is kept
  even if a pattern matches it. Naming an ignored folder, or a single file, imports it
  anyway. On one real repository this cut an import from 1,191 notes, mostly generated
  output, to the 229 docs the project tracks.
- **Word, PowerPoint and Excel files import as notes.** A folder import (or `import
  <file>`) turns each `.docx`, `.pptx` and `.xlsx` into markdown, named `<name>-docx.md`
  and so on and tied to the file by `paths:`:
  - `.docx`: headings (styles resolved, so a Swedish *Rubrik 1* is a heading), lists and
    tables;
  - `.pptx`: slides in presentation order, with their speaker notes;
  - `.xlsx`: one table per sheet, up to 200 rows and 50 columns, saying what was cut.

  Read with the standard library: no converter service, no new dependency. A broken file
  is skipped with its reason. On 95 real Office files, all 95 became notes with text.
- **Folder overviews: the map says what each folder covers.** A note of the new built-in
  type `overview` describes the folder it sits in. Its first sentence (up to 256 chars)
  appears beside the folder in `tree` and the session-start map, and the rest of it is
  there to read. A folder without one shows its most used tags. `doctor` names folders of
  20+ notes that have no overview, with the command to write one, and overviews that most
  of their folder has changed past. On a first-turn "does this vault cover X?" test, an
  agent given folder overviews was right 97% of the time, against 87% with tags and 73%
  with folder names alone.
- **`hooks install --agent cursor` wires Cursor** — the vault map at session start, the
  notes about a file after the agent reads or edits it, and related notes after a commit.
  Cursor's hooks cannot add context to a prompt, so there is no per-prompt recall under
  Cursor. `hooks status` judges a Cursor-only project on its own scripts. (#219)

### Changed

- **Per-prompt recall no longer repeats itself.** A quarter of the excerpts it delivered
  had already been delivered in the same conversation within 30 minutes. A note delivered
  inside that window now comes back as its title, so it can still be opened. The window is
  shared with the commit-time hook, and `VAULTMIND_RECALL_DEDUP_WINDOW` changes it.
- **The session-start hooks run again after `/clear` and after a compaction** (matcher
  `startup|clear|compact`), so the vault health line and the persona come back when the
  context starts over. `resume` is left out: it restores the history, which already holds
  them. `hooks install --merge` upgrades a startup-only install in place, and `hooks status`
  names one until then. A script the project wired under several groups by hand is left
  alone. Codex keeps `startup`.

### Fixed

- **`hooks install` without `--merge` prints only the profile's hooks.** A knowledge
  project was told to paste the persona loader and episode capture, scripts the same
  install had declined to write.
- **The persona loader works in any Go project.** It treated every project with `internal/`
  and `cmd/` — the standard Go layout — as VaultMind's own source tree, ran a build script
  only that repo has, and loaded no persona. It now recognises VaultMind's tree by its module
  path and build script.
- **Docs and help that described the tool wrongly:** `search --mode` lists the real modes
  (`keyword` default, `semantic`, `hybrid`); AGENT_USAGE no longer advises re-embedding with
  `--model minilm` after `note create` (writes embed themselves); `hooks install --help` lists
  the hooks each profile really wires; `self` is auto-injected only under the persona profile;
  the README names the model download and the `bash`/`python3` the hooks need.

## [0.10.1] - 2026-09-29

> Recall is about twice as fast, and `ask` can be scoped to a folder. A
> three-vault `ask` — the recall hook's query — ran the embedding model 16
> times on the same text; it now runs it once, and ColBERT scores on every
> core: ~6 s → ~3.3 s wall on a loaded machine, results unchanged. Rankings
> are now the same on every run (ties broke randomly). New:
> `ask --path <folder>`. No hook or config changes; nothing to do on upgrade.

### Added

- **`ask --path <folder>` ranks only notes under a vault folder**, the same
  match as `tree --path` (a path prefix such as `decisions/`), in every
  retrieval lane and on every ask path (direct, `--read`, `--vaults`).

### Changed

- **A query runs the model once, not sixteen times.** Every retrieval lane
  (dense, sparse, ColBERT) in every vault embedded the query again, and each
  pass computed all three outputs to keep one: a three-vault `ask` — the
  recall hook's query — ran BGE-M3 16 times on the same text. The embedder
  now remembers its last two texts. CPU per three-vault `ask` 10.6s →
  5.7s (−46%); results unchanged (output byte-identical on the queries
  checked, labelled-eval metrics identical).

- **ColBERT scores its candidates on every core.** MaxSim over the candidate
  notes ran on one core and was over a third of a three-vault `ask`. Each
  note's score is independent, so notes are now scored in parallel; the
  scores, and so the rankings, are identical. Three-vault `ask` wall time
  4.4s → 3.2–3.4s (−24–28%), at about 11% more total CPU on a loaded
  machine.

### Fixed

- **The same query ranks tied notes the same way every run.** Notes at the
  same rank in different retrieval lanes get exactly the same fused score,
  and their order came from iterating a map — so two identical runs of
  `ask` or `eval` disagreed below the top (6 of 320 slots on the labelled
  eval, top-1 never). Ties now break by note id. Metrics unchanged; eval
  results are now reproducible run to run (#208).

## [0.10.0] - 2026-09-28

> The knowledge vault is now the default. **Breaking:** `vaultmind init` makes a
> project knowledge base, and a bare `hooks install` in a fresh project wires
> the knowledge hooks. For an agent identity vault, pass `--profile persona`
> to both. Existing projects keep their hooks: a declared profile is kept, and
> an older install that never declared one stays `full`. Also faster (opening
> a vault no longer reads the whole index) and a sharper push hook. Upgrading:
> `vaultmind hooks install <project> --vault <your-vault> --merge --force`
> refreshes the reach script (use `--vaults a,b` if you recall across several).

### Changed

- **Opening a vault no longer hashes its whole index.** Every command that
  opened a vault read the entire `index.db` to compute a SHA-256 — about 1 GB
  for a 418-note BGE-M3 vault — though only `--json` envelopes report it
  (`meta.index_hash`). Profiled, it was 18% of the CPU of a three-vault
  recall query. It is now computed only when a JSON envelope asks for it. The
  recall hook's three-vault `ask` went 4.6s → 3.1s. `index_hash` is now taken
  when the envelope is written rather than when the vault was opened, so for a
  command that records access (`ask`) it includes that record; it was never
  stable across two `ask`s, which each write to the index.

- **Before a push, the reach hook asks about what is being pushed.** It used
  one fixed sentence ("publication is a one-way gate…") for every push, which
  returned the same notes each time. It now asks about the subjects of the
  commits not yet on any remote (the newest three; merges skipped), or the last
  commit when nothing new is going out. Measured on eight real pushes labelled
  before ranking: the fixed sentence put a relevant note in the top 5 for none
  (MRR 0.06), the subjects did for all eight (MRR 0.79). Only a real `git push`
  fires now, found where the command runs it (after a `cd`, at `git -C`,
  `--git-dir` or `--work-tree`, and behind `sudo`, `env` or `nice`); the words
  inside an `echo` or a `grep` no longer do. `gh pr merge` keeps the fixed
  sentence: its subject is on GitHub, and the hook makes no network call.

- **Breaking: `vaultmind init` scaffolds a project knowledge base by
  default.** The knowledge vault is what VaultMind is for; the agent-identity
  vault is an add-on. `init <path>` now makes `decisions/` and `concepts/`
  (what `--profile knowledge` made before); `--profile persona` or
  `--profile full` makes the identity vault (`identity/`, `principles/`,
  `arcs/`) that was the default. **If a script runs `vaultmind init` to set
  up an identity vault, add `--profile persona`.** With `--wire-hooks` and no
  `--profile`, a project that declared its hooks keeps them, and a fresh
  project now gets knowledge hooks for its knowledge vault instead of the full
  persona set.

- **Breaking: `vaultmind hooks install` in a fresh project installs the
  knowledge set by default**, the same default as `init`: recall,
  decision-time reach, read tracking, health and the pre-compaction prompt,
  with no persona loader or episode capture. **To wire an identity vault, add
  `--profile persona`** (or `--profile full` for the mesh watcher too).
  Existing projects are unchanged: a declared profile is kept, and a project
  that already has hooks but never declared a profile (every install before
  profiles existed) stays `full`, so re-running the upgrade command does not
  strip its persona hooks.

- **Dependencies:** hugot 0.8.0, go-toml 2.4.3, jcs 1.0.2. Embedding output
  is unchanged (retrieval-eval metrics identical under ORT); the Contract B
  canonicalization vectors still match byte for byte.

## [0.9.18] - 2026-09-28

> A security release. Model downloads are pinned and hash-checked, and
> `frontmatter validate --live` no longer reads through symlinks. Upgrading:
> the first command that loads a model hashes the cached files once (about
> ten seconds for BGE-M3), then carries on as before. If you set
> `XDG_STATE_HOME` on a Mac, state now moves there (see Fixed). No hook
> changes.

### Security

- **Model downloads are pinned and verified** (#192, #197). The files came
  from HuggingFace's moving `main` branch, and a file already in the cache was
  trusted forever, so a truncated or substituted download that ended with HTTP
  200 stayed in use, and one of those files is an ONNX model VaultMind runs.
  The files now come from a pinned commit, and each download is checked
  against its size and sha256 before it takes the file's name; a mismatch is
  deleted and reported. An existing cache is checked once (the first run
  after upgrading hashes the 2.2 GB, about ten seconds), then only file
  sizes are compared on each load. This covers both models VaultMind uses:
  BGE-M3 and the MiniLM fallback, which hugot used to fetch with no check.
  A model with no pinned files is refused rather than downloaded.

- **`frontmatter validate --live` no longer follows symlinks** (#194). It
  read every `*.md` it walked, so in a vault you did not write, a link such as
  `secrets.md -> ~/.ssh/id_rsa` was read and parsed, and a parse error could
  echo what it read. Every other vault walk already refused links; this one
  was missed. A link is now reported as a `skipped_symlink` warning and not
  read.

### Fixed

- **`frontmatter validate --live` validates a vault named through a
  symlink.** A `--vault` path that was itself a link (a "current" pointer)
  was not walked at all, and reported "Checked 0 files" as clean. The path
  you name is now resolved; links found inside the vault are still never
  followed.

- **`import` no longer guesses between notes that differ only in case**
  (#189). On a case-sensitive filesystem (Linux), with two imported notes such
  as `Gamma.md` and `GAMMA.md` already present, a doc matching neither exactly
  was synced into whichever the lookup saw last. It is now skipped with a
  reason naming both. And a note whose doc is gone is reported as orphaned
  even when a note differing from it only in case is imported in the same
  run; before, the shared lower-case name hid it.

- **`XDG_STATE_HOME` is honored on macOS** (#176). It was ignored there, so
  state (episode capture cursors, the mesh signer socket) always went to
  `~/Library/Application Support/vaultmind`. When set, it now wins on every
  platform, as `XDG_DATA_HOME` already did. If you set it on a Mac, state
  moves there: episode capture starts from fresh cursors, and a running
  signer must be restarted so client and signer agree on the socket. Tests
  are now refused, as for data, if they would write real state.

## [0.9.17] - 2026-09-28

> A knowledge vault doesn't have to start empty. `vaultmind import <dir>`
> brings a project's existing docs in as notes, tied to their doc and kept in
> step on every re-run. No hook changes; nothing to migrate.

### Added

- **`vaultmind import <dir> --vault <vault>` imports a folder of Markdown
  docs as notes.** Every `*.md` under the folder becomes a note under
  `imported/<repo>/`, with its doc in `paths:` — so reading or editing the
  doc brings the note, and the staleness check flags it when the doc changes —
  and in `source:` + `source_hash:`, so a re-run knows what changed. The doc
  stays the source of truth: edit it, then re-run. A re-run adds new docs,
  rewrites changed ones and leaves the rest; it embeds what it wrote.
  `--dry-run` shows the plan, `--json` carries every entry.
  - **Nothing is lost without asking.** A note whose doc is gone is reported
    as orphaned and removed only with `--prune`. A note edited by hand whose
    doc also changed is reported as a conflict and kept; `--force`
    overwrites. A file the import did not write is never touched, `--force`
    or not. Frontmatter you add to an imported note (tags, links) survives.
  - **What it leaves out:** hidden folders, dependency folders
    (`node_modules`, `vendor`), symlinks on either side, a source inside the
    vault, and anything the vault's exclude list would hide from the index. A
    README imports as `readme.md`, since vaults exclude `README.md` as their
    own meta file. Note names match without regard to case, as they do on
    macOS.

### Changed

- **The vault's exclude rules have one implementation.** The matching that
  `index` uses to skip excluded folders and files is now a function the
  import asks as well, so a note is never written where the index won't read
  it. Behaviour of `index` is unchanged.

## [0.9.16] - 2026-09-27

> Retrieval you can measure. `vaultmind eval` scores a vault against labelled
> questions, and the first thing it judged ships with it: ColBERT scoring only
> what the other lanes found, no worse on 32 real queries and a second faster
> per `ask`. No hook changes.

### Added

- **`vaultmind eval <queries.yaml>` scores retrieval against labelled
  queries.** Hit@1, Hit@K (`--k`, default 5) and MRR over a YAML list of real
  questions, each naming the notes a good answer surfaces; the queries that did
  not put a relevant note first are listed with the rank they got, and `--json`
  carries every query. It runs the vault's own retriever — the one `ask` uses —
  so a ranking change can be judged better or worse, not merely different. The
  scoring is the golden-baseline harness the test suite already used, now
  reachable for any vault.

### Changed

- **ColBERT scores only what the other lanes found.** The hybrid search ran
  ColBERT's per-token MaxSim over every note in the vault; it now runs the
  other lanes first and has ColBERT score only their candidates, reading only
  those notes' vectors (ColBERT is nearly all of a BGE-M3 index). When the
  other lanes find nothing, ColBERT still searches everything. On a 416-note
  vault `ask` went 4.4s → 3.1s. Results move: judged on 32 labelled real
  queries it was no worse than scoring every note (Hit@1 27 → 28 of 32, Hit@5
  unchanged, MRR 0.888 → 0.903); the top-5 changes fell among notes the labels
  mark not relevant.

## [0.9.15] - 2026-09-26

> Faster recall. A three-vault `ask` — what the recall hook runs on every
> prompt — went from 12.2s to about 6.5s on a 416-note BGE-M3 vault, with the
> same results. No hook changes.

### Changed

- **A federated `ask` loads the embedding model once, not once per vault.**
  Each vault's search built its own retriever, and each build loaded the
  model (~1.1s): four loads for a three-vault ask, plus the vault that
  delivers. The model now stays loaded for the process — one slot, so a
  different model replaces it rather than a second ONNX session opening. A
  three-vault ask (what the recall hook runs) went 9.4s → 6.5s; with the
  faster MaxSim below, 12.2s → 6.5s. Rankings are unchanged.

- **`ask` is about a quarter faster on a BGE-M3 vault.** Profiled on a
  416-note vault: most of a warm hybrid search (1.6s of ~1.7s) was ColBERT
  scoring — every query token against every token of every note — in a dot
  product that checked bounds and waited on one accumulator per element. The
  kernel now uses four accumulators with bounds settled once: 3.5x faster in
  isolation, hybrid search 2.4s → 1.1s, `ask` 4.5s → 3.4s, a three-vault
  federated ask 12.2s → 8.6s. Rankings are unchanged (same products, only
  the order of the sum differs).

## [0.9.14] - 2026-09-26

> A project knowledge base that does not pretend to be an agent. `init
> --profile knowledge` scaffolds one, a knowledge project's compaction prompt
> asks only about the code, and hook wording no longer assumes an identity
> vault. Refresh hooks: `vaultmind hooks install <project> --merge --force`.

### Added

- **`init --profile knowledge` scaffolds a project knowledge base.** `init`
  only knew the agent-identity shape, so a docs vault started with
  `identity/`, `arcs/` and `principles/`. The knowledge scaffold has
  `decisions/` and `concepts/` with one example each (showing `paths:`,
  commented out so the examples cover no real code), a README on tying notes
  to code and searching before writing, and the same type registry. Next
  steps name a project question instead of "who am I". With `--wire-hooks`,
  the profile named on `init` is the hook profile installed.

### Changed

- **Hook and hint wording no longer assumes an agent-identity vault.** The
  reach hook said "notes written as arcs carry their rule in a Principle
  section"; it now says what the recall hook already did — a Principle
  section where a note has one, else its opening lines. The keyword-only
  hint's example was an agent's arc ("The Judgment Gap"); it is now a
  project question for a note titled "Rate Limiting".

### Fixed

- **A knowledge project's compaction prompt is about the code, not an agent.**
  With `hooks install --profile knowledge`, compaction delivered the persona
  speech ("what changed in you"), asked for a desk entry written into the
  project's docs vault and an identity re-read — and, because `init`'s
  scaffold has `arcs/`, skipped the code step entirely. It now asks only what
  the segment learned about the code, in the configured vault, with the
  commits as anchors. The full and persona profiles are unchanged.

## [0.9.13] - 2026-09-26

> A hook that fires in bursts stops repeating itself. Within ten minutes of a
> conversation, the reach hook sends a note it already delivered as its title.
> Refresh hooks: `vaultmind hooks install <project> --merge --force`.

### Added

- **A note already shown in a conversation comes back as its title.**
  `ask --dedup-window 10m` keeps a per-conversation ledger (keyed on
  `VAULTMIND_USER_SESSION_ID`, which the hooks pass) of the notes whose text
  it delivered; within the window a repeat is listed as `[type] title — shown
  earlier this session`, never dropped, so after compaction it can still be
  opened with `note get`. The header counts it apart from budget losses, and
  it is not recorded as a delivered read. A subagent gets a fresh id, so it
  is never deduplicated against its parent. The reach hook uses a 10-minute
  window (`VAULTMIND_REACH_DEDUP_WINDOW` overrides): it fires in bursts, and
  82% of its delivered bodies in a conversation were repeats, 68% within five
  minutes. Refresh hooks: `vaultmind hooks install <project> --merge --force`.

## [0.9.12] - 2026-09-26

> Notes that keep up with the code. A note about a file now says when that
> file changed after it, `note get --vaults` opens any id a federated hook
> shows, and frontmatter writes refuse a value of the wrong shape. Refresh
> hooks for the new footers and the code-map warning:
> `vaultmind hooks install <project> --merge --force`.

### Added

- **A note about code says when that code changed after it.** `tree --for
  <file>` — and so the hook that maps notes when a file is read or edited —
  now adds, under a note whose `paths:` cover the file: `code changed since
  this note: 2 commits, latest 2026-09-20 "fix: …" — check it still holds`.
  Commit times on both sides (a checkout rewrites file times); nothing is
  said without history on either side. It is a prompt, not a verdict: a
  broad glob changes for reasons that leave the note true. Committing the
  note after checking it clears the line. JSON carries it as `code_changed`.
  The hook now points notes from several vaults at `note get --vaults`.

- **`note get --vaults`.** Reads an id from whichever of the listed vaults
  holds it. A federated `ask` ranks ids from every vault but its footer named
  one, so an id copied from the ranking often answered "No note found". An id
  held by more than one vault is an error naming them (`ambiguous_vault`),
  not a silent pick; a miss names every vault searched.

### Changed

- **Federated hook footers read from every vault searched.** The recall and
  reach hooks now say `note get <id> --vaults <the same list>`, so every id
  they show can be opened. Refresh hooks:
  `vaultmind hooks install <project> --merge --force`.

### Fixed

- **A frontmatter value must fit its field.** `frontmatter set`, `frontmatter
  merge` and a plan's `note_create` checked that a field was allowed but not
  its value: a list could be written to `title`, and a number to `status`
  skipped the status check. The readers drop a value of the wrong shape
  without a word, so it was lost rather than rejected. Text fields now take
  text, list fields (`tags`, `aliases`, `related_ids`, `source_ids`, `paths`)
  take text or a list of text, and `created`/`updated` take a date; anything
  else is refused as `invalid_type`, naming what was given. Fields the schema
  does not shape take any value, as before.

## [0.9.11] - 2026-09-26

> Retrieval that finds what is there. `ask` packs every relevant hit, can be
> scoped by type and tag, and `search` spans vaults. Refresh hooks so the
> compaction prompt names the knowledge vault and the auto-RAG guard reads
> the new ranked hit lines: `vaultmind hooks install <project> --merge --force`.

### Added

- **`ask --type` and `ask --tag`.** Rank only notes of a type, or carrying a
  tag: `ask "why did we choose BGE-M3" --type decision` lists five decisions,
  where the unscoped query mixed in concepts and a neuroscience paper.
  Applies to every vault under `--vaults`, and to `--read`. The context pack
  still follows the top hit's links, so a neighbour of another type can
  appear there.

- **A federated vault with no hits says so.** It was reported as
  "unmeasured — no embedder", the same words as a vault that cannot be
  judged. With `--type` or `--tag` a vault holding no such notes is ordinary;
  it now reads "no notes match", and JSON marks it `no_hits`.

- **`search --vaults`.** Search several vaults, comma-separated, like `ask`
  does: one ranked section per vault (scores from different vaults are not on
  one scale), and one JSON envelope with a result per vault. A listed path
  that is not a vault is refused.

- **`note create` warns when a note by that name already exists.** Before
  writing, it resolves the new note's title the way `vaultmind resolve` does
  (title, alias, normalized name) and, on a match, names the existing note
  and suggests extending it: a duplicate splits what the vault knows about
  one thing in two. It warns and still creates the note. Warnings from
  `note create` now also reach the terminal, not only `--json`.

### Changed

- **`ask` packs every relevant hit, not only the first one's neighbours.**
  The context pack used to be built around the top hit alone, so a note that
  answered the question but ranked second or fourth lost its place to notes
  merely linked to the top hit. On the research vault, the founding paper for
  "spreading activation" ranked 4th and never reached the reader. A later hit
  whose own relevance clears the weak band (z > 1.0 against the noise floor)
  now leads the pack, in rank order, as `edge_type: "search_hit"` with its own
  band as `confidence`. Off-topic hits (z ≤ 0.7 in the probe set) stay out.
  Needs the noise floor, so keyword-only search is unchanged.

- **`ask` hit lines lead with the rank, not the fused score.** The RRF score
  printed as `0.02` for nearly every hit: it carries order only, and read as
  a relevance number it said everything was equally weak. Lines are now
  `  1.  <id>  <title>`; relevance stays in the header, the raw score in
  `--json` and `--explain`. Scripts that parse the old `  0.02  <id>` form
  should accept both (the auto-RAG guard now does).

### Fixed

- **`search --mode hybrid --tag` returns only notes with the tag.** Three of
  the hybrid retriever's lanes (sparse, ColBERT, activation) ignored the tag
  filter and fed untagged notes into the fusion: on the research vault,
  `--tag git` returned eight notes where one carries the tag. Every lane now
  applies one shared type-and-tag filter.

- **Compaction names the knowledge vault for lessons, not the desk.** A desk
  that is its own vault has no `arcs/` either, so it looked like a knowledge
  vault and, listed first, was named as the place to write what was learned
  about the code. The vault holding the desk is now passed over when another
  knowledge vault exists; a desk inside the knowledge vault keeps it.

## [0.9.10] - 2026-09-26

> A write path that keeps the vault current. Refresh hooks so the compaction
> prompt asks what was learned about the code:
> `vaultmind hooks install <project> --merge --force`.

### Added

- **A note is embedded as soon as it is written.** A changed note loses its
  vectors, so a note made by `note create` or edited by a frontmatter command
  was invisible to semantic search until the next `vaultmind index --embed`.
  Those commands now embed what they wrote, with the model the vault already
  uses. A write embeds what it wrote, not a backlog: with more than 10 notes
  waiting, it names them and the command instead. A vault never embedded is
  left alone; BGE-M3 on a build without the
  ORT backend is skipped with the command that finishes the job; a failure
  never fails the write. Turn it off for bulk edits with
  `VAULTMIND_APP_EMBED_ON_WRITE=false` (or `app.embed_on_write: false`) and
  embed once at the end.
- **At compaction, the hook asks what the segment taught about the code.**
  When the project has a knowledge vault (a vault without `arcs/`), the
  PreCompact prompt adds a step: for each lesson, search the vaults first,
  write only what is missing — with `paths:` naming the code it is about —
  and fix a stale note where it is found. Asked even when the desk entry
  exists. The PreCompact hook now receives `VAULTMIND_VAULTS` on install.

### Fixed

- **`frontmatter set` writes a JSON array as a list.** `tags '["a","b"]'`
  was written as the quoted string `'["a","b"]'`, turning a note's tags into
  one tag (#159). A value that parses as a JSON array is now a YAML list;
  anything else stays the text it is.
- **The frontmatter commands find a note by id, title or alias.** Only a
  file path worked; anything else failed with "entity resolution not yet
  available" (#160). They now resolve the target the way `vaultmind resolve`
  does, and say which notes an ambiguous name matches.

## [0.9.9] - 2026-09-26

> The knowledge vault becomes navigable and tied to code. Refresh hooks to get
> the session-start map and the code map:
> `vaultmind hooks install <project> --merge --force` (a knowledge project's
> remembered profile is kept). Then give your decisions and lessons a
> `paths:` list naming the code they are about.

### Added

- **`vaultmind tree` — the map of a vault.** Every folder with its note count,
  every note as `Title (id) — what it is about` (the first sentence of its
  Principle section or opening prose). `--depth 1` gives an overview of a large
  vault; `--path` and `--type` narrow it; `--brief` drops the lines; `--vaults`
  maps several; `--json` carries the whole map. Until now an agent could only
  search, which needs a question already formed.
- **The session starts with the map.** The health hook now shows
  `tree --depth 1` for the project's vault — or every vault in
  `VAULTMIND_VAULTS` — after the health line, capped at 30 lines
  (`VAULTMIND_MAP_MAX_LINES`), with how to open a note and list a folder.
  Refresh hooks to get it; a binary without `tree` skips the map.
- **Notes can say which code they are about.** A `paths:` frontmatter field
  holds globs relative to the repository root (`internal/hooks/**`,
  `cmd/*.go`, a trailing `/` for a folder), with `repo:` in front for code in
  another repository — named by its `origin` remote (`vaultmind` for
  github.com/peiman/vaultmind, whatever folder it is cloned into; the folder
  name when there is no remote). `vaultmind tree --for <file>` lists the notes
  that cover that file.
- **The knowledge about a file arrives when the file is opened.** A new hook,
  `vault-code-map.sh` (PreToolUse on Read, Edit, Write and MultiEdit), shows
  the notes that cover the file as a short map — title, id, one line — once
  per file per session, and stays silent when nothing covers it. It is part
  of the full and knowledge profiles; `vaultmind hooks install <project>
  --merge --force` wires it.

## [0.9.8] - 2026-09-25

> **Security release — upgrade and refresh your hooks:**
> `vaultmind hooks install <project> --merge --force` (a knowledge project's
> remembered profile is kept). Until you do, the reach hook in your project
> keeps approving the commands it annotates.

### Security

- **The reach hook no longer approves the commands it fires on.** It returned
  `permissionDecision: "allow"`, which in Claude Code lets a tool run without
  the permission prompt your settings would show — so every `git commit`,
  `git push`, `gh pr merge`, `gh pr review` and vault write it added notes to
  was auto-approved. It now adds its notes and leaves the decision to your
  settings. A drift-catalog entry with `"decision": "allow"` in
  `auto-rag-guard` had the same effect; it now suppresses the signature by
  staying silent. Upgrade and refresh your hooks.

### Changed

- **Before a commit, the reach hook asks about that commit.** It searches the
  vault with the commit's subject line (conventional prefix removed) instead
  of one fixed sentence, which returned the same notes before every commit.
  A commit whose message is not on the command line keeps the old query.

### Fixed

- **Only a real `git commit` brings up the commit notes.** The words "git
  commit" anywhere in a command — a grep, an echo — used to fire the hook.
- **A very long session id no longer loses the persona sidecar record.** The
  id in the file name is capped, so the name stays under the filesystem's
  255-byte limit; the write used to fail silently past about 200 characters.

## [0.9.7] - 2026-09-25

> Refresh hooks with `vaultmind hooks install <project> --merge --force`.
> `--dry-run` on that command now previews the scripts as well.

### Fixed

- **`hooks install --dry-run` writes nothing.** It previewed the settings
  merge but still wrote the scripts, so `--merge --force --dry-run`
  overwrote locally edited hooks while claiming to preview. Scripts, the
  scripts directory and the declared profile are now left alone, and the
  output says "Would write". The Codex path too.
- **The persona hook's sidecar keeps one record per session.** Records were
  named by the second alone, and every project shares the directory, so two
  sessions starting in the same second overwrote each other. The file name
  now carries the session id.

## [0.9.6] - 2026-09-25

> Opt-in; nothing changes unless you set the variable. To get the new hook,
> run `vaultmind hooks install <project> --merge --force` (a knowledge
> project's remembered profile is kept).

### Added

- **`VAULTMIND_PERSONA_MODE` on the SessionStart persona hook.** `served`
  (the default, unchanged) hands the identity over as text. `explore` hands
  nothing over: the agent is told where its vaults are and asked to look
  before it answers. `alternate` splits sessions between the two by session
  id, so the arms can be compared on real work; a session keeps its arm
  across compactions. The arm is recorded as `persona_mode` in the sidecar
  log (`~/.vaultmind/persona-eval/`). Set it inline in `settings.json`, like
  the hook's other variables.

## [0.9.5] - 2026-09-25

> Knowledge-vault projects: upgrade with this release, not 0.9.4, and name
> your profile once:
> `vaultmind hooks install <project> --vault <your-vault> --profile knowledge --merge --force`.
> After that, `--profile` can be left off; the project remembers it. If you
> already ran 0.9.4's command, the same command removes the persona hooks it
> added and says which.

### Changed

- **The knowledge profile includes PreCompact.** A knowledge vault loses
  findings at compaction too, and the hook prompts for an entry in the
  vault's `journal/`. focalc had wired it on purpose; the profile now agrees.

### Fixed

- **A knowledge-profile install no longer wires persona hooks, and removes
  ones already there.** `hooks install --profile knowledge --merge` wrote only
  the knowledge scripts but wired every hook into settings.json — persona
  loading and episode capture included. The merge now wires only the
  profile's hooks (as the Codex install already did), and takes out our own
  hooks the profile excludes, naming each one. A hook group that also runs the
  project's own command is left for a person. `hooks status` now names a hook
  wired outside the declared profile instead of reporting the project
  healthy.
- **Re-running `hooks install`, or `init --wire-hooks`, keeps the project's
  profile.** Without `--profile` they declared the project "full" and wired a
  persona into a knowledge vault — on the very upgrade command 0.9.4's notes
  gave. They now keep the profile the project declared.
- **A project with several vaults gets the right reminder for each.** The
  reach hook is given every vault in `VAULTMIND_VAULTS`, but it looked for
  writes only in the primary one, so writing to a second vault — a project's
  knowledge vault next to a persona, or an agent's desk next to its identity —
  brought up nothing. It now finds the vault being written, asks the question
  that fits that vault (arc discipline for an identity vault; what it already
  says about the topic for any other), and searches that vault alone. Shell
  writes are matched to a vault by path, resolved where the command runs, so
  `kb-archive/` is not taken for `kb`, two vaults may share a folder name, and
  `cp`/`mv` count for their destination. A leading date in a file name
  (`2026-09-25-…`) is no longer read as part of the topic.

## [0.9.4] - 2026-09-25

> Knowledge-vault projects: **do not use this release's upgrade command —
> use 0.9.5's.** Without `--profile knowledge` it wires persona hooks into
> a knowledge project.

### Fixed

- **In a project's knowledge vault, a write brings up what that vault already
  says.** The reach hook treated every vault as an identity vault: writing a
  note to a knowledge base brought up "arc discipline … never silently rewrite
  identity". Now an identity vault (one with `arcs/`) keeps that reminder, and
  a knowledge vault gets what it already says about the topic being written
  (taken from the file name) and its conventions — before writing
  `a0-ledger-store.md` in focalc's vault, the existing note and its four
  closest neighbours. A vault configured as a relative path
  (`VAULTMIND_VAULT=./vaultmind-vault`) is now resolved against the project,
  so Edit and Write inside it are recognised at all.

## [0.9.3] - 2026-09-25

> To pick up the hook fixes, refresh your hooks:
> `vaultmind hooks install <project> --merge --force` (Codex: add
> `--agent codex`), and approve the changed reach hook once in Codex.
> `vaultmind hooks status` names anything still out of date.

### Added

- **`vaultmind arc review`** lists the person's messages from a captured
  session, each with a one-line reminder of what the agent had just said, for
  the agent to judge which were turning points worth an arc. Measured on real
  sessions: the existing phrase rules (`arc candidates`) proposed 0 of 5
  moments that became arcs; an agent reading this list, with no other
  context, found 4 of 5. What makes a moment a turning point is what the agent
  had just done, which only a reader of meaning can see, so the tool makes
  that reading cheap instead of guessing. Machine messages, compaction
  summaries and one-word replies are left out. Turning points become desk
  entries; arcs are still written by hand.
- **Sessions wait in a review queue, and session start says so.** `arc
  review` opens the oldest session nobody has judged; `--mark-reviewed <id>`
  records the judgement as `reviewed: <date>` on the episode, and the queue
  moves on (`--episode` still opens any session). `vaultmind self` — which the
  session-start hook already runs — now ends with how many sessions await
  review and the command to start, so review no longer depends on anyone
  remembering it. Episodes with nothing to judge never enter the queue.

- **Session start says when this project's hook scripts are out of date.**
  Scripts are copied into a project, so they only change when someone reruns
  `hooks install`, and nothing said when they fell behind: two projects kept a
  recall script from before its noise guard for five weeks, searching on
  background-task notifications the whole time. The session-start notice now
  asks `hooks status`, which checks Claude Code and Codex layouts both, and
  names the refresh command for the one that is behind.

- **`vaultmind hooks uninstall --agent codex`** removes VaultMind's entries
  from `.codex/hooks.json`, keeping the project's own hooks, and with
  `--remove-scripts` deletes our scripts from `.vaultmind/scripts`. Uninstall
  used to know only Claude Code. It never removes the `.vaultmind` folder
  (it can also hold a vault's data) or Codex's own approval records.

### Fixed

- **The mesh watcher arms from any folder.** It asked `identity paths` who it
  was, and that falls back to the current folder for the project, so a watcher
  started while the shell sat in a subfolder resolved no identity and refused
  to arm. It now names the project it belongs to (unless the harness already
  did).
- **Recall no longer searches on messages relayed from other agents**
  (`<agent-message>`), which the noise guard did not yet cover. And a question
  a harness wraps in `<user_query>…</user_query>` (262 of 4,686 real recall
  queries) is now searched by its words, not with the wrapper.
- **Episodes keep what you type while the agent is working.** Claude Code
  records a message sent mid-turn differently from one sent at the prompt,
  and episode capture read only the second kind, so every mid-turn message was
  missing from its episode (96 across 32 real sessions, one of them the
  turning point of an arc). They are captured now, text included when an image
  was pasted with it. Messages relayed from other agents, background-task
  notices and re-sent goals are still left out. Already-captured episodes keep
  their gaps until the session is captured again.
- **The identity-vault reminder fires when you write, not when you read.** The
  reach hook reminded the agent of arc discipline before any shell command that
  merely named the identity vault — every `note get`, every index run — and
  never before Edit or Write, the tools arcs are actually written with. It now
  fires on a real write only: Edit, Write or MultiEdit on a file inside the
  vault, or a shell command that writes into it (a redirect into the vault,
  `rm`/`mv`/`cp`/`tee`, an in-place `sed`, `git add`, a `cd` into the vault
  followed by a write, a vaultmind command that changes notes). To pick it up,
  run `vaultmind hooks install <project> --merge --force`: the merge now
  upgrades the hook's matcher from `Bash` in place, keeping your own command
  and timeout, and `hooks status` names a hook still on the old matcher
  instead of reporting it healthy. Codex will ask you to approve the changed
  hook once.

## [0.9.2] - 2026-09-24

> Nothing to change for anyone. To have your hooks forward the conversation id
> (below), refresh them with `vaultmind hooks install <project> --force`
> (Codex: add `--agent codex --merge`); script updates need no re-approval in
> Codex.

### Fixed

- **An agent's own reads now land in the same session as the hooks'
  searches.** The recall hook logged its searches under the harness's session
  id, while the agent's `note get` calls and the read-tracking hook got a
  time-guessed id, and the two never matched (0 of 654 recall sessions on one
  machine). So the usage log could not show "recall surfaced this note, then
  the agent opened it", the one signal learning from use needs. VaultMind now
  takes the id the harness gives the agent's shell (`CLAUDE_CODE_SESSION_ID`,
  or `CODEX_SESSION_ID`) when no hook forwarded one, and every hook forwards
  the id from its payload; a test fails on any hook call that does not.
- **The README no longer says ranking learns from use.** It said notes you
  open "become more retrievable". Replayed against 1,139 real searches followed
  by a deliberate open, the usage-weighted ranking as built made recall worse
  when fed everything logged, and was not significantly better when fed only
  real choices, so it stays off. What recall does do is bring along the notes a
  hit links to; the README now says that instead.

## [0.9.1] - 2026-09-24

> **Upgrading, Codex users.** Your existing hooks keep working until you
> reinstall. Reinstalling changes every VaultMind hook (a new episode-capture
> hook, and the others now run from `.vaultmind/scripts/` with no Claude
> names), and Codex skips a changed hook until you approve it again. Run
> `vaultmind hooks install <project> --agent codex --merge --force`, then
> `/hooks` inside Codex and trust them (Codex may ask as it starts), then
> confirm with `vaultmind hooks status <project>`. The old `.claude/` folder in
> a Codex-only project can be deleted afterwards. Claude Code users: nothing to
> do.

### Added

- **Codex sessions are captured as episodes** (#152), when the session ends.
  Codex's `SessionEnd` hook names the session's own transcript, and the capture
  reads exactly that file. The parser handles Codex's session files, measured
  on 200 real ones from Codex 0.153–0.156:
  - **Kept:** what the person typed, including answers to the agent's
    questions, and the agent's replies.
  - **Dropped:** text Codex adds to the conversation itself (environment
    context, AGENTS.md, editor file lists, plugin lists).
  - **Recorded as well:** tools used, and files changed through `apply_patch`.
    Commits and PRs are marked "not recorded for Codex sessions" rather than
    "none", since the capture doesn't look for them.
  - **Skipped:** Codex's own sub-agent threads (reviewers, spawned helpers),
    which outnumbered real sessions about 20 to 1 on one machine.

  Codex episodes carry a `codex` tag. `episode capture` also accepts Codex
  session files directly.
- **`vaultmind hooks status` shows whether Codex will actually run each
  VaultMind hook.** Codex runs a project's hooks only after you approve them in
  `/hooks`, and skips the rest without a word, so the agent just starts with no
  memory. Status checks each hook the way Codex does, against the approval
  record and its hash: never approved, disabled, or **changed since you
  approved it** (the usual state right after an upgrade). It names each one and
  exits non-zero until Codex would run them all. The hash is Codex's own,
  reproduced exactly on all 10 real approvals on the machine it was built on.
  The first run found a project whose hooks had never been approved.
- **Every episode capture leaves a line in `~/.vaultmind/capture/capture.log`**:
  when, which project and session, and the outcome: the episode written,
  "nothing new to capture", or why it failed. A
  `SessionEnd` hook's output is shown nowhere, so a failed capture and a hook
  that never ran used to look the same: no episode.

### Changed

- **Codex hooks no longer mention Claude.** They run from
  `<project>/.vaultmind/scripts/` and set `VAULTMIND_PROJECT_DIR`; a Codex
  project gets no `.claude/` folder. Reinstalling updates older entries in place
  (same position in `hooks.json`, your own hooks untouched), and `hooks status`
  judges a Codex-only project on its Codex hooks, where it used to report seven
  "unwired" Claude Code events and fail forever. A `.claude/scripts/` left in a
  Codex-only project by an older install is named as safe to delete, not
  graded (and never deleted for you). Claude Code installs are
  unchanged; the scripts read `VAULTMIND_PROJECT_DIR` first, then
  `CLAUDE_PROJECT_DIR`.
- **Codex's episode capture gets 3 seconds**, Codex's maximum for a
  `SessionEnd` hook (its default is 1). A capture takes about 0.06 s; the rest
  is margin for a cold start.

### Fixed

- **The session-start notice said "index not built yet" for a vault whose
  index is built but has no embeddings.** It now says search is keyword-only
  and names `vaultmind index --embed`, matching what `doctor` reports.
- **Episode capture no longer records another session.** When the hook payload
  named a session whose transcript wasn't where the capture looked, it captured
  the newest transcript instead. That was a different session: always under
  Codex, and under Claude Code whenever two sessions shared a repo. A session
  the payload names is now captured from its own file or not at all, with a
  message saying which. Only a run with no payload still falls back to the
  newest transcript.

- **`doctor` now reads the same pinned root key as `identity fetch-registry`**
  (#151). A machine pinned through `app.identityfetchregistry.root_pubkey` —
  the route 0.9.0 gave members who joined before `identity enroll` existed —
  had its registry verified by the fetch, while `doctor` looked only at the
  enroll anchor and reported the same registry "NOT authenticated". Both now
  use one resolution: the command's own flag, then the config pin, then the
  enroll anchor. A malformed config pin is now an error naming the key, not a
  silent fall-back to a weaker source.
- The command tests no longer read the developer's own vaultmind config. A
  value set there could turn tests red on one machine and green on CI.

## [0.9.0] - 2026-09-23

> **Upgrading.** Prebuilt downloads need nothing extra. **Building from source
> with BGE-M3 now needs ONNX Runtime 1.29 or newer**; `setup-ort.sh` checks
> this. **Mesh members:** set `app.identityfetchregistry.root_pubkey` in your
> vaultmind config once if you joined before `identity enroll` existed, then
> run `vaultmind hooks install --force` for the new watcher. Without the
> pinned key, every wake line reports "registry fetch failed" and the wake
> still happens.

### Added

- **`vaultmind identity fetch-registry` keeps each machine's copy of the mesh's
  signed registry current.** Until now a member machine only had the registry
  if someone copied the file there, so on most machines `doctor` had nothing
  to check and the watcher had nothing to count down from. The command
  downloads what the hub serves, **verifies it against the pinned root key**
  (and refuses to run without one), refuses an older epoch than the copy
  already on disk, and replaces the file atomically; the same epoch writes
  nothing. Hub address and file location come from `agents.yaml`
  (`daemon_url`, `registry_path`), or from flags. The pin comes from
  `--root-pubkey`, its config key `app.identityfetchregistry.root_pubkey`, or
  the anchor `identity enroll` saved. Members who joined before enroll existed
  have no anchor, so set the config key once.

- **The mesh watcher fetches the registry at every wake**, before it prints
  the countdown, so a re-signed registry reaches each machine on its next
  wake, and the "N days left" figure is computed from the registry the hub is
  serving now. If the fetch fails, the wake line says so and why (for example,
  "no pinned root key"), and the wake still happens. Run `vaultmind hooks
  install --force` to pick up the new watcher.

### Changed

- **MiniLM now has a measured relevance baseline** (0.20 noise floor, 0.15
  dispersion), replacing a 0.0 placeholder. Measured the same way BGE-M3's 0.45
  was: four real vaults (13–409 notes), 36 genuine questions and the eight
  off-topic calibration probes each; the default is set so no genuine question
  is silenced (cut-off 0.14, weakest genuine hit 0.163) and garbage below it is
  rejected. On small MiniLM vaults — the `go install` first run — confident
  labels return where they are earned ("what is an arc" → strong) and an
  off-topic question is a no-match instead of "strong" or "not yet
  measurable". Vaults of 30+ notes still measure their own floor.

- **BGE-M3 downloads now bundle ONNX Runtime 1.29.1** (was 1.25.0), and the
  embedding libraries move to hugot 0.7.8 / onnxruntime_go 1.35 (#148). The
  new binding requests ONNX Runtime API 29, which 1.25.0 does not have — so the
  bundled runtime had to move with it, or every BGE-M3 download would have
  failed at startup ("The requested API version [29] is not available").
  **Building from source needs libonnxruntime 1.29 or newer**; `setup-ort.sh`
  now checks the version and says so. Verified before merging: the rebuilt
  download runs from a fresh home, and the same 16 questions across the
  identity and research vaults return identical results (top-1 and top-5, and
  similarity scores to five decimals) with embedding speed unchanged.

### Fixed

- **Reinstalling hooks could kill a running mesh watcher.** `hooks install
  --force` rewrote scripts in place; bash reads a running script from its file
  as it goes, so an armed `mesh-watch.sh` read into the new bytes mid-line and
  died ("syntax error near unexpected token `done'"). Upgrading with a watcher
  armed — which the 0.8.0 notes ask you to do — hit this. Scripts are now
  replaced by rename: a running script finishes as the version it started as.
- **When the embedding model will not load, VaultMind now says so.** A stale
  ONNX Runtime next to the binary (found live after the runtime bump above) made
  every model load fail. `ask` fell back to keyword search and printed "this
  vault has no embeddings — run index --embed" for a vault with full embeddings;
  `doctor` showed healthy counts; the session-start hook said "full BGE-M3
  hybrid recall". Now `ask` leads with "Semantic search is DOWN — keyword-only
  results" and the real error (also a JSON warning), `doctor` starts the
  runtime (no model load, once per process) and reports it under the
  embedding counts, and the hook leads with it. A healthy runtime changes
  nothing — verified both ways on a real vault.

- **A first-time model download failed on hugot 0.7.8** ("open …/config.json:
  no such file or directory"): the new version copies into a model directory
  it never creates. VaultMind creates it first. Caught by the real-model tests
  before release; no released version was affected.


## [0.8.0] - 2026-09-23

> **Upgrading.** This release changes behaviour in ways a configured adopter
> will notice. The short version: **re-run `vaultmind hooks install --force`**,
> and **declare a `daemon_url` if you use the mesh**. In detail:
>
> 1. **Re-run `vaultmind hooks install --force`.** A new script (`mesh-watch.sh`)
>    ships, and several fixes live inside scripts you already have. Plain
>    `hooks install` skips files that exist, so installed copies stay on the old
>    versions. Until you do, `vaultmind hooks status` reports `1 missing` and
>    **exits non-zero** — which will fail CI that gates on it.
> 2. **The built-in `http://127.0.0.1:7850` daemon address is gone.** Both
>    `doctor` and `identity paths` now resolve `AGENT_CHAT_DAEMON_URL`, else
>    `daemon_url` in `agents.yaml` (per-agent, else top-level), else they fail
>    rather than guess. Setups that worked on the default now error, and
>    `mesh-watch.sh` exits 2 instead of arming. A guessed address is how an
>    agent ends up talking confidently to the wrong daemon.
> 3. **macOS config moved to `${XDG_CONFIG_HOME:-~/.config}/vaultmind`** from
>    `~/Library/Application Support/vaultmind`, and `XDG_CONFIG_HOME` is now
>    honoured on darwin. Data, cache and state (experiments.db, model cache,
>    signer socket) are unchanged, and `--config-path-mode native` still
>    resolves to the Apple path.
> 4. **`doctor` warns where it used to be silent.** Several checks that
>    discarded their verdict now report it, so `doctor --json` can return
>    `status: warning` on a setup that was previously quiet. **The exit code is
>    still 0** — if you gate CI on `.status == "ok"`, gate on the exit code or
>    on specific warning text instead.
> 5. **Parsers of `doctor` and `hooks status` output will break.** The string
>    `not found (wake-on-idle not confirmed)` no longer exists; heartbeat lines
>    now carry an age and a path; and the `hooks status` header gained
>    `[profile: <name>]`.
> 6. **The watcher heartbeat file is per-agent**: `mesh-watch-<slug>.heartbeat`
>    rather than `mesh-watch.heartbeat`.
> 7. **Declare `registry_max_staleness_secs` in `agents.yaml`** if you run a
>    mesh. Undeclared, `doctor` no longer claims sends will be refused from its
>    own 24h default — it emits a softer "bound is NOT declared" warning
>    instead. If you alarm on the old text, match the new wording too.
> 8. **Mesh-registry warnings in `doctor` say something different now** — if
>    you match on their text, update the match:
>    - A valid registry older than a day is **no longer** reported as "did not
>      verify ... (bad signature, stale, or rolled back)". That wording now
>      means what it says. If you alarmed on it, you were alarming on age.
>    - A file that is not a signed registry at all (e.g. `agents.yaml` passed
>      as `--mesh-registry`, or a truncated copy) now reads "the registry file
>      is not a readable signed registry" instead of the signature wording.
>    - New: with `registry_max_staleness_secs` declared, `doctor` warns "the
>      registry has N day(s) left" once fewer than seven remain.
> 9. **The hook stanza no longer contains empty events.** `hooks install` used
>    to print (and `--merge` write) events with no hooks as `null`; they are now
>    left out. Existing settings files are not rewritten — this only changes
>    fresh output. If a script diffs the stanza against a saved copy, refresh
>    the copy.
> 10. **Dependency: `hugot` stays on 0.7.0.** 0.7.8 changed the API the BGE-M3
>    path relies on; the migration is tracked in #148. No action needed.

### Added

- **Note types can declare they are not citable as evidence (issue #137).**
  `source_ids` is documented as citations, and validation only checked that the
  cited note *exists* — so a curated arc could cite an unreviewed scratch
  journal as its source and the vault reported healthy. The citation looked
  rigorous and carried no weight.

  A type may now say `authoritative: false`. `doctor` then names every
  `source_ids` edge pointing at it — both notes, not a count. The scaffold marks
  `journal` non-authoritative: a desk entry is raw material, and the fix is to
  distil it into a reviewed note and cite that. Relating to a journal
  (`related_ids`) stays fine; only claiming it as evidence is flagged.

  **Opt-in by construction.** An undeclared type is citable, so existing vaults
  see no new warnings and do no extra work.

- **`doctor` warns in the last week before the mesh registry lapses.** With the
  hub's bound declared, doctor now says how many days are left once fewer than
  seven remain — before the hub starts dropping signed posts, not after. The
  30-day window stays deliberately short; the reminder is what makes that safe.

- **`hooks install --vaults a,b` — federated recall is now installable.** The
  scripts could always search several vaults (`VAULTMIND_VAULTS`), but no
  install path could turn it on; the one federated project had hand-edited its
  settings. `--vaults` wires the searching hooks (per-prompt recall and
  decision-time reach) to every listed vault, for Claude Code and Codex alike.
  The persona still loads one vault — `--vault`, else the first listed —
  because the self is not a federation. Verified under Codex: with
  `--vaults identity,desk` it recalled a desk entry that the single-vault
  install, asked the same question, correctly reported it did not have.

- **Codex CLI support: `vaultmind hooks install --agent codex`.** The same
  scripts, wired into `.codex/hooks.json`: identity at session start, the
  health check, recall on every prompt, and vault context before consequential
  commands. Verified end to end on Codex 0.156 against a real identity vault:
  a fresh project, one install command, and Codex answered as the agent the
  vault describes and quoted recalled notes. Codex sets no
  `CLAUDE_PROJECT_DIR`, so the project path is exported into every command.
  Codex skips hooks **silently** until you trust the project and approve the
  hooks once with `/hooks`; the install says so every time. Not wired for
  Codex yet: episode capture (it would read the wrong transcript and record
  another session as this one), read-tracking, and the pre-compaction prompt.

- **`vaultmind identity signer install` — the signer now survives logouts,
  reboots and crashes (macOS).** The signer was a foreground process nothing
  restarted: when it died, every signed send failed "signer unreachable" until
  someone noticed. This writes a LaunchAgent (start at login, restart on exit)
  that launches exactly the signer your flags and `--config-path-mode` describe,
  with every path pinned absolute. `--print` shows the job without installing
  anything, for review before it touches someone's machine. It refuses while a
  hand-started signer already holds the socket — otherwise launchd would
  crash-loop against it and look like a running service.

- **`vaultmind ask <query> --vaults a,b,c` — federated search across several vaults.**
  An agent's memory is usually not one vault: an identity vault, a working
  desk, and a reference corpus is the normal shape, and the note you need is
  often not in the one you happened to point at. Measured on a real three-vault
  setup, a pre-committed four-probe coverage set went from **1 of 4 to 3 of 4**,
  and two of the three original misses were notes that had been *written down* —
  reachable in the desk at z=+1.81 and z=+3.08, unreachable from where the work
  happened.

  Results merge by **cross-vault RRF — ranks, not scores.** Each vault
  calibrates its own noise floor against its own corpus, so a 0.02 in a 12-note
  desk and a 0.02 in a 415-note research vault are not the same number; ranks
  survive that comparison and scores do not. Each vault then gates on **its own**
  floor, so a vault whose calibration says "nothing here" contributes nothing —
  unless every vault says it, which is a finding rather than an empty result.
  Every hit is tagged with the vault it came from, and the header reports how
  many vaults were searched, which had nothing, and which one is delivering.

  Delivery stays single-vault by design: the merge picks an owner and that
  vault's own pipeline packs the body, applies its own floor, and records the
  access — so there is no merged pseudo-vault whose calibration belongs to
  nobody, and reinforcement lands in the vault the note actually lives in.

- **`VAULTMIND_VAULTS` in the recall and reach hooks.** Set it to a
  comma-separated list and the per-prompt hooks federate. Unset, both hooks make
  byte-identical calls to today's: additive by construction, so no adopter
  changes behaviour on upgrade.

- **`vaultmind hooks install --profile full|knowledge|persona` — capability profiles.**
  A knowledge vault has no persona to reconstruct, and `hooks status` used to
  tell it that `load-persona.sh` and `capture-episode.sh` were missing — grading
  every adopter against the full persona setup regardless of what they wanted.
  The profile is now declared (`.claude/vaultmind-profile`), never inferred, and
  both the script check and the wiring check grade against it. `knowledge`
  installs exactly four scripts. Also settable via `app.hooksinstall.profile` /
  `VAULTMIND_APP_HOOKSINSTALL_PROFILE`; an unrecognised value is rejected before
  anything is written. `hooks status --json` gains a `profile` field.

- **`vaultmind identity paths` — resolved mesh identity, emitted for shells.**
  `eval "$(vaultmind identity paths)"` exports the 13 `VM_MESH_*` values a
  watcher needs (slug, dir, heartbeat, pid, lastwake, lastarm, disarm, log,
  listen, registry, daemon). `--json` emits the same facts in the standard
  envelope. It fails loudly when no agent slug resolves, rather than deriving
  paths from an empty identity.

- **`mesh-watch.sh` — the canonical mesh wake-watcher, one script for any agent.**
  Installed by `hooks install` and tracked by `hooks status`. It is deliberately
  **not wired to a hook event** — you launch it yourself. It refuses to arm
  (exit 2) rather than arm against nothing: no resolvable identity, a failed
  self-test, no rooms, or an unreachable daemon at baseline all stop it.
  Transport failures back off 2s→60s and give up loudly after 10 consecutive
  failures. Tunable via `MESH_WAIT_SECS` (28) and `MESH_WATCH_MAX_WALL_SECS`
  (18000); kill switch by touching the disarm file.

- **Registry staleness countdown on every wake.** `identity paths` emits
  `VM_MESH_REGISTRY_FILE` and `VM_MESH_REGISTRY_DAYS_LEFT`, and the watcher
  appends the countdown to both WAKE and quiet RE-ARM lines: `[registry fresh
  for N more day(s)]`, escalating to `REGISTRY EXPIRES IN N DAY(S)` at 7 or
  fewer and `REGISTRY STALE … your signed SENDS are being REFUSED` past the
  bound. Requires `registry_max_staleness_secs` to be declared — undeclared
  means no countdown rather than a guessed one.

- **`doctor` checks registry freshness from the file, not from the daemon.**
  `agents.yaml` gains `registry_path` (per-agent, overriding top-level), and
  `doctor` reads it directly — no flag, no pin, no reachable daemon required,
  so the tier-2 authenticity checks now run offline.

- **`relevance_z` on ask events.** The experiment ledger records the top hit's
  band-normalised relevance when the noise floor was applied, and **omits the
  key entirely** when it was not — so `relevance_z: 0.0` unambiguously means
  "sat exactly on the floor" rather than "unknown".

- **`vaultmind arc recite` — the whole arc layer, as bodies, unranked (issue #47).**
  The identity vault's promise is that an agent reconstructs itself from its
  arcs before the first message. The SessionStart hook implemented that with
  `ask "who am I"` — retrieval. Measured on a real 27-arc vault it delivered
  **3 arcs, the same 3 on every run**: selection was semantic similarity to
  that literal string, which is uncorrelated with whatever the session is
  about, so 89% of the layer was not occasionally missed but *permanently*
  dark.

  `arc recite` enumerates instead of ranking: every note of a type, sorted by
  id so runs are comparable, excerpted to its Principle section (the rule)
  rather than its opening lines (the story setup). All 27 arcs cost **1,902
  tokens** against a 3,000 budget; whole bodies would be 29,231. Anything that
  does not fit is reported by count and by id — a bulk loader that silently
  drops its tail is the same defect wearing different clothes.

  The SessionStart hook now injects it, framed imperatively, and the arc pass
  is best-effort: if it fails the identity block still loads.

- **`doctor` now reports whether a vault exists anywhere but this disk.**
  A vault is the one artifact here that cannot be rebuilt — the index
  regenerates, the binary reinstalls, the arcs do not. This repo's own vault
  was found **42 commits and 28 days** from its remote, not because backup was
  never set up but because the local clone had no `origin` while carrying an
  unrelated remote from a scaffold. Everything looked normal.

  So the check asks the question that actually failed: does the current branch
  have an **upstream**, and how far ahead of it are we? "A remote exists" would
  have answered yes. Four states — `no_repo`, `no_upstream`, `behind`,
  `current` — reported on every run, including the healthy one, because a check
  that is silent when things are fine is indistinguishable from one that has
  stopped running. `behind` warns only past 3 days, so ordinary working state
  stays quiet, and the age comes from the **oldest** unpushed commit since a
  count alone hides how much is at risk.

### Changed

- **Dependencies updated:** goose 3.28.0, testify 1.12.1, x/sync 0.23.0,
  x/sys 0.48.0, x/text 0.42.0, modernc.org/sqlite 1.59.0, plus four CI action
  bumps. Verified against three real vaults (491 notes: migrations, full BGE-M3
  embeddings, federated search). `hugot` is held at 0.7.0 — see Upgrading #10.

- **No default chat-daemon address.** `doctor` and `identity paths` resolve
  `AGENT_CHAT_DAEMON_URL`, then `agents.yaml`, then fail. Previously both fell
  back to `http://127.0.0.1:7850`. A fossil daemon answering that port served
  weeks-stale data to a watcher that armed cleanly against it — a default that
  is usually right is worse than no default, because being wrong is silent.
  `doctor` also now renders its mesh section whenever a slug resolves, rather
  than only on a key/anchor/registry/reachable-daemon signal, so agents on a
  remote hub stop losing their heartbeat line entirely.

- **`VAULTMIND_USER_SESSION_ID` is honoured verbatim**, and the shipped hooks
  forward the harness's `session_id` into it. Hook-recorded sessions now group
  per conversation instead of per 30-minute activity burst. Plain CLI use is
  unchanged (the heuristic still applies when the variable is unset). Ledger
  analysis by `user_session_id` should treat data either side of this as
  incomparable.

- **`vault-recall.sh` queries the topic, not the phrasing.** Retrieval-meta
  wrappers (`can you find`, `our notes about`, `show me`, `please`, …) are
  stripped before the `ask` call, so "can you find our notes about spreading
  activation" is queried as "spreading activation". Interrogative frames
  ("why is…", "how do I…") are kept deliberately. Falls back to the raw prompt
  if the strip leaves fewer than two words or python3 is unavailable.

- **macOS config lives in `~/.config/vaultmind`** (see Upgrading, item 3).

- **Long notes lost half their tail before embedding (issue #69).** The
  character pre-cut ran at 2 chars/token — correct when it was the only thing
  stopping an oversized tensor from hanging the ONNX forward pass, and obsolete
  since `clampTokenizer` began bounding the tokenizer itself and
  `fitTextsWithinTokenLimit` began measuring real token counts. English prose
  runs 3-4 chars/token, so roughly half of every long note was discarded before
  anything counted a token — and invisibly, because keyword search still matched
  the full body while semantic search saw only the head.

  Measured on a real 67-note identity vault, curated notes only:

  | note | was searchable | now |
  |---|---|---|
  | `reference-current-context` | 32% | 65% |
  | `reference-keeper-of-the-realm` | 39% | 78% |
  | `reference-agent-network-org-pki` | 49% | **98%** |
  | `reference-onboarding-ax-design` | 59% | **100%** |
  | three more | 85-93% | **100%** |

  **Existing vaults need `vaultmind index --full --embed` to benefit** —
  embeddings are cached by note content, so a change to the embedding pipeline
  does not invalidate them.

- **A human-authored link could be reported — and ranked — as a machine guess
  (issue #145).** Edge `confidence` records *provenance*, not certainty: high
  means a person wrote the link, medium that VaultMind inferred it, low that an
  agent wrote it back unreviewed. Dedup kept whichever edge the database
  returned first, so a relationship typed into frontmatter could surface as
  `alias_mention/medium`.

  It was not only cosmetic. The same first-wins dedup set the context-pack
  priority that decides what survives a tight budget, so a note the target
  explicitly links to could be dropped in favour of one that merely mentions it
  — on the `ask` path the SessionStart hook uses. Both sites now keep the
  strongest edge, ranked by the existing `edgePriority` so "stronger" has one
  definition.

- **Embedding batches wasted ~8x compute on padding (issue #70).** The runtime
  pads every input in a batch out to the longest one, so one long note dragged
  its seven neighbours up to full length. Batches are now grouped by *padded
  cost* — sorted by length, capped by `batchLen x longest` — which solos an
  outlier automatically. Measured on a real 67-note vault: **1,254,610 ->
  574,249 char-slots, a 54% reduction**. The count cap is unchanged; it is the
  memory bound, not a throughput knob.

- **A fresh vault refused the `journal` type the docs tell you to use
  (issue #137, first half).** `journal` is "the desk" — raw entries
  `arc candidates` scans as material for arc distillation — but it was never in
  the scaffold, so `note create --type journal` was rejected and every
  hand-written entry validated as `unknown_type` forever. The tool contradicted
  its own README. Registered, with `distilled_to` among its optional fields so
  a finished entry can point at the arc it became.

- **Built with Go 1.27.1** (was 1.26.6). `.go-version` is the single source of
  truth — CI, the devcontainer image and the toolchain check all follow it.
  **The minimum Go for `go install` is deliberately unchanged** (`go.mod` still
  declares 1.26.6): the build toolchain moving up should not force every adopter
  to upgrade. golangci-lint moves to v2.13.2 with it, because v2.12.2 cannot
  analyse Go 1.27 at all — its typechecker rejects the newer export data and
  fails on `import "math"`.

### Fixed

- **First-run polish from a clean-machine test.** `vaultmind version` on a
  `go install` build printed `commit , built at` with both fields empty (module
  builds carry no VCS stamp; the commit is already in the version). Unknown
  parts are now left out. And `init` now shows how to wire Codex, with the
  vault's real path, next to the Claude Code hint.

- **A relative `--vault` wired hooks to a vault that isn't there.**
  `hooks install ./proj --vault ./my-vault` wrote `VAULTMIND_VAULT='./my-vault'`
  into the hooks — and hooks run from the *project*, so it resolved to
  `proj/my-vault`. The identity hook then printed nothing, with no error, for
  Claude Code and Codex alike. `--vault` is now made absolute at install time
  (as `--vaults` already was), and a named vault that doesn't exist is
  reported. If you installed with a relative `--vault`, re-run the install.

- **`hooks install`'s suggested next step wired the wrong directory.** After
  `vaultmind hooks install ./myproject` it suggested `vaultmind hooks install
  --merge` — without `./myproject`. Run where the user stood, that wired the
  current directory, and `hooks status ./myproject` read "0 wired, 7 unwired".
  The suggestion is now the command you ran plus `--merge` (project, `--vault`,
  `--vaults`, `--agent` and `--profile` kept). And with no `--vault` and no
  `<project>/vaultmind-identity`, the install now says the hooks would load
  nothing, before the wiring JSON rather than after it. The README's agent
  section now shows `--vault`, `--merge`, `--agent codex` and `--vaults`.

- **Long or citation-dense notes failed to embed on MiniLM builds**, and the
  failure was reported as success. A regression from the #69 fix earlier in
  this cycle: it relaxed the character pre-cut on the premise that an exact
  token count stood behind it — true for BGE-M3, not for MiniLM, where that
  estimate was the only guard. Dense notes (DOIs, arXiv ids, URLs) reached the
  512-token model at up to ~1100 tokens and failed their whole batch: 28 of 60
  research notes had no embedding on a `go install` build. MiniLM now counts
  real tokens and shrinks what is over, the same loop BGE-M3 uses. And a run in
  which notes fail to embed now says so — `index --json` reports
  `status: warning` with an `embed_errors` warning instead of `ok`, and the
  human output explains that those notes are invisible to semantic search.
  **If you ran `index --embed` on a MiniLM build of an unreleased commit, run it
  again** — notes that failed then are embedded now.

- **On a new MiniLM vault, every answer was labelled "strong".** Following the
  README Quickstart on a `go install` build, `ask "what did we decide about
  retries?"` on the six-note scaffold returned template notes labelled
  `relevance: strong (z=+7.90)` — and so did "banana bread recipe with
  walnuts". MiniLM's off-topic noise floor has never been measured; it ships
  as a 0.0 placeholder, so any positive similarity cleared it by several σ.
  Below the 30 notes a vault needs to measure its own floor, a model without a
  measured default now reads `relevance: not yet measurable — … this embedding
  model has no measured default floor …`. The answer is still shown; only the
  unfounded confidence is gone. BGE-M3, whose default was measured, is
  unchanged.

- **The wake line's registry countdown could be hours out of date.**
  `mesh-watch.sh` read the countdown when armed and printed it at wake — up to
  five hours later. Across a re-sign that read "registry fresh for 12 more
  day(s)" while a fresh 30-day registry had been live for hours. The countdown
  is now re-read at wake; if that fails, the old number is printed **labelled**
  "as of arm time" rather than passed off as current. Re-run
  `vaultmind hooks install --force` to pick it up.

- **`doctor` says so when the registry file is not a registry.** Passing
  `agents.yaml` (the roster) as `--mesh-registry` — an easy mix-up, since
  agents.yaml is where the registry's path is declared — was reported as "bad
  signature, stale, or rolled back", and without a pin as both
  "self-consistent" and "not even self-consistent" at once. Unparseable bytes
  (the roster, a truncated copy, a corrupt file) are now named as that, with
  where to find the real file.

- **`doctor` no longer reports a valid mesh registry as a bad signature because
  it is more than a day old.** The signature checks still used doctor's 24-hour
  early-warning bound, so a correctly signed registry 17 days into the hub's
  30-day window read as "did not verify ... (bad signature, stale, or rolled
  back)" — and, unpinned, as "signed SENDS will be refused" while sends were
  landing. Signature and age are now judged separately: the signature checks
  ask only whether the root signed it (and the registry's own `valid_until`),
  and age is reported once, against the declared hub bound.

- **`--vault A --vault B` silently searched only B.** `--vault` takes one path
  and pflag overwrites on repeat, so the command answered "nothing relevant"
  from B alone without ever opening A — a confident wrong answer, and the defect
  that motivated federation in the first place. Repeating `--vault` is now an
  error that names both paths and points at `--vaults`.

- **A hook whose query failed was indistinguishable from an empty vault.** A
  bounded query that got killed injected nothing and exited 0, so "your notes
  were consulted and had nothing" and "your notes were never consulted" looked
  identical from inside the turn. A non-zero status now prints one line saying
  so; a genuine no-match stays quiet. `vault-reach.sh` never captured the exit
  status at all and now does.

- **Hook query bound raised to 25s** (from 15s in recall, 10s in reach) and
  defined once per script instead of twice inline. Measured on BGE-M3/ORT: 3.1s
  for one vault, 5.6s for two, 10.5s for three — the old bounds left a federated
  query one slow machine away from being killed.

- **A mistyped path in `--vaults` silently created a vault there** and then
  reported the directory as searched. Naming a single vault may still create it;
  a list may not, because the other vaults answer and the typo disappears into a
  header claiming full coverage.

- **`ask --read N` under `--vaults` read a different note than the menu showed.**
  It indexed into the delivering vault's own hits while the agent had been shown
  the cross-vault ranking, so rank N named two different notes. The shown
  ranking is now the list `--read` indexes into, and bodies are fetched — and
  accesses recorded — in the vault that owns them.

- **`--vaults` with a single path** failed with `no vault found: "."` instead of
  searching that vault.

- **A federated query searched every vault twice**, once for hits and once for
  the relevance verdict, doubling the cost of every federated query.

- **`doctor` could not tell a dead wake-watcher from an absent one.** The
  heartbeat check now reports four explicit states — fresh, STALE
  (present-but-dead), absent, and UNRESOLVED (no slug ⇒ liveness is *unknown*,
  not OK) — always on exactly one line, always naming the path it read. A
  future mtime now reads STALE instead of being clamped to fresh, symlinks
  report the target's mtime, and a new warning fires when the watcher woke and
  was never re-armed: *you are not being woken for messages*.

- **`doctor` claimed sends would be refused from its own default.** When
  `registry_max_staleness_secs` is declared, that bound decides the verdict;
  when it is not, doctor says so instead of judging against a hardcoded 24h. A
  2-day-old registry under a declared 30-day bound is now silent, where it
  previously warned.

- **A registry-staleness verdict was computed and then discarded** on the
  unpinned path (the default, since pinning requires enroll), so a past-bound
  registry produced no warning at all.

- **Seven defects an independent review found in the same day's work**,
  including: freshness never checked when the daemon *was* reachable; a
  declared-but-unreadable registry swallowed; `registry_max_staleness_secs`
  parsed and ignored; a countdown that reported 29 days for a registry
  expiring in 48h; and a watcher guard that read `5-3` and 12-digit numbers as
  *fresh*.

- **The repair for a silence was itself silent** — second instance in one day.
  A declared-but-unreadable `registry_path` with no key and no daemon skipped
  the whole mesh section and discarded the warning with it; a valid envelope
  wrapping garbage failed freshness with no output; one second of clock skew
  printed as "31 day(s) past the hub bound".

- **`AGENT_CHAT_REGISTRY` unset meant refusing to work.** The registry path now
  defaults to `<mesh dir>/agents.yaml`, so `identity paths` and `doctor` work in
  a plain shell rather than only inside the MCP server's environment.

- **A session could open with "✓ VaultMind active" while recall served stale
  text.** The health hook now relays doctor's stale-index warning on every tier,
  with the refresh command.

### Security

- **The watcher's bootstrap was an injection surface.** `mesh-watch.sh` evaluated
  raw `vaultmind identity paths` output; a stray stdout line containing shell
  metacharacters would have executed in the watcher's context. It now filters to
  `^VM_MESH_` before `eval`, and refuses to arm if nothing survives the filter.

- **`golang.org/x/crypto` bumped to v0.56.0**, clearing GO-2026-6354 /
  GO-2026-6355 (x/crypto/ssh channel-deadlock DoS). No interface change.

## [0.7.1] - 2026-08-21

> **Upgrading.** Nothing to migrate. If `doctor` or session start felt slow, that is
> what this release fixes. One behaviour change to know about: `hooks status` now exits
> non-zero when a canonical event is unwired, so a project with matching scripts but
> missing wiring fails where it used to pass.

### Added

- **`vaultmind hooks record <event>` — evidence that a prompting hook fired.**
  The read-path hooks leave a trail; every recall writes a row. The PreCompact
  write-path prompt left nothing, so a week ending with no notes written could not
  distinguish "the prompt fired and was ignored" from "the prompt never fired" — a
  discipline problem and a wiring problem produced identical evidence, and only one
  of them is fixable by trying harder.

  The event name is an allowlist, not free text: everything written here is later
  read as evidence about agent behaviour, and a general recorder would let any
  script or typo mint rows under an existing event name. A denominator, not a
  score — firing is not success, writing notes is.

### Changed

- **`hooks status` reports event *wiring*, and exits non-zero when a canonical
  event is unwired.** It compared script contents only, so a project could hold
  every canonical script byte-identical and still run none of them. That is the
  same "an absence renders as nothing" failure this command was built to end,
  one layer up from where it ended it.

  Found by an adopter: three read-side hooks wired, `capture-episode.sh` present
  on disk and already responsible for 13 captured episodes, and `SessionEnd`
  absent from settings. Every content check passed while the write half was off.
  The same project ran `--pointers-only` for a whole release cycle behind this
  blind spot.

  Output now carries `N wired, M unwired` and names each unwired event with its
  script, because "the event is off" and "the script is missing" have different
  fixes. **This changes the exit code**: a project with matching scripts but
  missing wiring used to pass and now fails. That is the point — but if you gate
  CI on `hooks status`, expect it to start failing where it was silently wrong.

- **The agent-facing guide documents delivery.** `--excerpt N`, why it prefers a note's
  **Principle** section, and how to read the new context header (with the v0.7.0 format
  change called out for anything parsing that line) are now in `docs/AGENT_USAGE.md`;
  v0.7.0 shipped the feature with no mention of it in any document an adopter reads
  first. The upgrade note — migrations automatic, no re-index, no `--embed` — sits with
  the install instructions.

- **`docs/building-an-identity-vault.md` explains why the Principle section is
  load-bearing.** It is not only a readability convention: it is the passage `--excerpt`
  delivers when a note will not fit, so an arc written without one gets its story setup
  injected instead of its rule.

### Fixed

- **`doctor` no longer takes minutes.** It was quadratic in *usage* — and it runs in the
  SessionStart hook, so every adopter paid it every session, worsening as their log grew.

  | vault | notes | before | after |
  |---|---|---|---|
  | 7 notes | 7 | 224s | **0.57s** |
  | 64 notes | 64 | 207s | **1.47s** |
  | 415 notes | 415 | 296s | **1.01s** |

  The cost tracked the event log rather than the vault, which is why the smallest vault
  was the slowest: its run simply happened later, with more events behind it.

  Profiling named the caller — `collectMemoryUse` → `MemoryUseSince`. The `EXISTS` in
  that query is correlated on `inj.note_id`, and the CTE it tests against `json_extract`s
  over every `note_access` event in the window, so SQLite re-evaluated the whole JSON
  scan once per outer row: ~6,500 injections × the entire access log.
  `memoryUsePerCaller` carried the identical query and `doctor` calls both, so they
  compounded — fixing one alone would have halved a five-minute command and looked like
  a fix. Materialising the CTE takes the SQL from 188.73s to 0.068s on a live log, with
  an identical answer.

  Both queries are now named constants so the guard asserts the **query plan** rather
  than a stopwatch: a timing test that reddens under machine load is a test somebody
  deletes.

- **The update notice no longer tells BGE-M3 users to downgrade themselves.** cgo cannot
  travel through the Go module proxy, so `go install` can only ever produce the pure-Go
  MiniLM binary. The notice printed that command to everyone — including users whose
  retrieval tier `doctor` reports as `ort+cpu` two lines above. Running it raises the
  version number and silently drops the sparse and ColBERT lanes: same tool, worse recall,
  no error and no warning.

  An adopter caught it by reading the notice on a live ORT install and asking whether it
  was safe. It was not. The notice now branches on the embedding backend — exactly as the
  MiniLM remedy already did for the same reason — and offers the ORT archive or a source
  rebuild, saying plainly why `go install` is not on the list. A pure-Go build still gets
  `go install` first, which costs it nothing.

- **A cached "you are on the latest" no longer outlives the day it was taken.** The two
  answers do not age the same way: "v0.8.0 is available" stays true however long it sits,
  because nothing untags a release, while "you are current" stops being true the instant
  someone tags. Both shared one 24-hour TTL.

  Measured, not hypothesised: a cache written at 08:46:02 said `latest=v0.6.0`, and
  v0.7.0 was tagged at 08:49:34 — three and a half minutes later. `doctor` would have
  gone on reporting "current" until the next morning, a silent staleness window inside
  the feature whose only purpose is ending silent staleness. Negative answers now expire
  after an hour; the 24-hour bound still applies to both. The cost is at most one extra
  request per hour per machine, for a version number.

- **The configuration reference documented the wrong tool.** `docs/configuration.md`
  and `docs/config-template.yaml` were still the inherited ckeletin-go scaffold pages:
  they named the env-var prefix `CKELETIN_GO_` and the config path
  `~/.ckeletin-go.yaml`, neither of which VaultMind reads. Anyone configuring VaultMind
  from that page was setting variables nothing consumed.

  Both files are *generated* from the config registry, and the generator has existed
  and been wired into `task generate:docs` the whole time — it had simply not been run
  since the scaffold was replaced, and nothing checks. Regenerating them corrects 2,475
  lines. The missing gate, not the stale output, is the real defect; a generator nobody
  runs is worth what no generator is worth.

## [0.7.0] - 2026-08-21

> **Upgrading.** Index migrations apply automatically on first run; no re-index and no
> `--embed` are required (note bodies have been stored since the baseline schema).
> One thing to check by hand: **the context header format changed** — `N items` is now
> `9 notes, 9 delivered as excerpts (982 tok)`. Anything that parses that line needs
> updating.

### Added

- **`ask --excerpt N` — deliver the passage that matters when the whole note will
  not fit.** Body inclusion was all-or-nothing: a note one token over the
  remaining budget contributed *nothing*, while the pack still counted it. That
  is how output could read `3 items, 0 with bodies` — three notes named, none
  delivered — and it was the common case rather than the edge case: on a vault
  whose median note is larger than the hook budget, nothing ever fits. (That
  header wording is itself replaced later in this release; it is quoted here as
  the symptom, not as current output.)

  With `--excerpt N` such a note contributes at most N tokens instead of zero.
  The excerpt prefers the note's **Principle** section where one exists, because
  of how arcs are written — trigger, push, deeper sight, principle — which puts
  the story setup first and the decision rule several sections down. Injecting
  "the first paragraph" hands an agent the anecdote and withholds the lesson.
  Notes without that structure fall back to their opening prose (skipping
  frontmatter and headings), and truncation lands on a sentence rather than
  mid-word.

  Off by default (`0`), so existing callers see byte-identical output.

### Changed

- **A tight vault's weak hit now delivers its body.** Low contrast is a property
  of the *vault* — its notes are all about one subject — not evidence about the
  hit, and it holds more strongly the better curated the vault is. Suppressing on
  it withheld content from precisely the vaults VaultMind exists to serve: on a
  real 63-note identity vault every agent-integration trigger query measured
  inside that band, so no hook injection could ever carry content.

  The formatter had been printing *"a weak top hit here is often the best
  available correct match ... use --read 1 for the body"* and then withholding the
  body — telling the agent to fetch by hand what the pack had already assembled
  and paid for. Genuinely irrelevant hits are unaffected: they land at or below
  the noise floor as `no_match` and stay suppressed in every vault.

- **The context header states what arrived, in numbers you can recount from the
  output below it.** It reads `9 notes, 9 delivered as excerpts (982 tok)`, or
  `5 notes, 3 delivered in full, 2 titles only (95 tok)` when the budget dropped
  some. `notes` counts every block that renders — including the target, which the
  old `N items` left out even though it is the block an agent reads first.

  An excerpt counts as delivered *and* says it is an excerpt. An earlier form of
  this change made the two disjoint, so a pack of pure excerpts printed
  `0 with bodies, 9 excerpted`: nine bodies delivered, reported as none. Both
  facts belong on the line and neither substitutes for the other.

  The `used/budget` denominator is gone — it described the caller's knob rather
  than what was received, and it is what let `0 items, 900/900 tokens` read as a
  full budget of context. The footer names the budget instead, and only when the
  budget actually dropped a note.

  The relevance hint also stops claiming suppression while delivering: it is
  derived from the same `BodyDecision` the renderer uses rather than re-derived
  from the confidence label — a third derivation that drifted the moment the rule
  changed.

- **An excerpt renders in full rather than being truncated again for display.**
  The neighbour preview cut every body to 120 runes, which took an
  already-budgeted excerpt down to about a third of itself and landed mid-word.

- **The usage-log documentation now describes what is written, not what is exported.**
  The README said telemetry was "off by default" and stored "no query text". Both were
  false for the local database and true for `vaultmind export`: `experiments.telemetry`
  defaults to `anonymous`, and `anonymous` and `full` write **identical** rows —
  full query text, vault path, note ids, and caller metadata (`$USER`, hostname,
  `CLAUDE_PROJECT_DIR`). The tier governs what `export` emits; it is not a redaction at
  write time, and there is no uploader for it to gate.

  The default is unchanged: turning it off would leave activation-weighted reranking with
  no history to weight, and redacting at write time would gut `experiment trace`. What was
  wrong was the copy, so the copy is what changed. `experiments.telemetry: off` still writes
  nothing at all.

### Removed

- **The first-run telemetry consent prompt**, which asked the wrong question. It offered
  "[1] Anonymous usage statistics" and "[2] Full data sharing" for a feature that shares
  nothing — a consent dialog for a transmission that does not happen. The README documents
  the local log instead.

  It was gated on `experiments.telemetry` being empty and the registry defaults it to
  `anonymous`, so it never fired on a default install — but it was **not** dead code, and an
  earlier draft of this entry said it was. A config file can still produce an empty value:
  `telemetry: ""`, or a bare `experiments: off`, which viper reads as a non-map parent and
  resolves the child to `""`. The v0.4.1 review said "which the default prevents, so *most*
  installs never see it" and was right to say most.

### Fixed

- **`--vault .` works on every command.** `vaultmind doctor --vault .` failed with
  `path escapes vault` while omitting the flag — which names the same directory —
  succeeded; the same held for `frontmatter validate`, `index`, `search`, and
  `note get`, and for `--vault ./`. The confinement check compares paths as strings,
  and between two *relative* paths that comparison is wrong: `filepath.Join` collapses
  the leading `./` the prefix test depends on, so a path plainly inside the vault read
  as an escape. Resolving the vault root to absolute first makes the prefix test
  meaningful rather than accidental.

  This is not a loosening of containment, and the tests say so rather than the commit
  message: every escape case — `..` out of the root, a prefix-sharing sibling
  (`mine-backup` vs `mine`), dot-dot chains — is re-run through a relative root and
  still refused. Those cases passed before the fix as well, which is the point.
  Containment was never the broken part; the gap was that every existing test used an
  absolute root.

- **Frontmatter references that do not resolve are named, with the fix.** `doctor`
  reports the note, the reference that failed, and the form that would work —
  `arcs/the-falcon-watches-from-outside-the-mesh.md: [[reference-keeper-of-the-realm]]
  → [[keeper-of-the-realm|reference-keeper-of-the-realm]]` — and `frontmatter validate`
  raises `broken_reference` with the unresolved ids listed. A wikilink that resolves to
  nothing is a memory the graph cannot traverse, and it used to be invisible.

- **The usage log no longer credits a command that delivered nothing.** `ask` computed
  its own answer to "was a body delivered" from whether the assembled pack held text —
  but the pack is *built* under `--pointers-only` and withheld at render, so every
  access recorded a delivery for a command that handed over nothing. The two ledgers,
  whose shared comment claimed they answered from a single value "instead of two
  disagreeing heuristics", disagreed on the first command run against them.

  Not hypothetical: `load-persona.sh` deliberately keeps `--pointers-only` on its
  second query, so every session start credited that fan-out to `vaultmind self` as
  engagement — precisely the hook pollution migration 007 was built to exclude,
  readmitted through the branch migration 008 added. The output mode now travels with
  the request, because that is what decides whether text reached the caller.

- **`doctor` can report an index that has stopped describing the disk.** Three checks
  could not fail: `index_status` was the constant string `current`, assigned in two
  constructors and never revisited (`StatusResult.IndexStale` was declared and never
  written); content-drift detection `continue`d on any read error, so a deleted file
  was invisible — in a test named `DeletedFileSilent`; and the duplicate-id check ran
  `GROUP BY id HAVING COUNT(*) > 1` against a column declared `TEXT NOT NULL UNIQUE`,
  structurally zero forever. A constant success signal that automation branches on is
  worse than a missing check.

  Patching them separately would have produced three more checks whose failure modes
  nobody reasoned about together, so they are now one question — does the index still
  describe what is on disk? — asked once and answered in every way it can be false:
  drifted, orphaned, unindexed, duplicate-on-disk. Two files claiming one id is a disk
  question rather than a database one (the constraint forbids the second row), so the
  disk is walked once and each file read once, with the content hash and the
  frontmatter id both coming from that read. A duplicate *loser* is reported as a
  duplicate rather than as "unindexed", because the latter carries the remedy "run
  index", which would skip it again for the same reason.

- **`vaultmind self` asks whether an access DELIVERED, instead of guessing from
  who fired it** (migration 008 adds `note_accesses.body_delivered`).

  `self` excluded the `hook` and `agent-neighbor` callers because neither ever
  delivered note text — the caller name was a sound proxy for "was this a real
  read". The delivery work in this same release made both of them deliver, and
  the proxy inverted: `self` began hiding genuine reads, and hid more of them the
  better delivery worked. A hook could hand an agent several notes' worth of
  content while `self` reported that nothing had happened.

  Caller could not be repaired into a delivery signal. `resolveCaller` collapses
  anything containing "hook" to `CallerHook`, overriding the explicit
  target/neighbour labels the ask path passes, so for a majority of rows the
  ledger cannot even distinguish the deliberate target from the fan-out. The
  dimension was simply the wrong one for the question.

  Delivery is now recorded directly, from the same `AskResult.DeliveredTo` value
  the usage log writes — one source of truth for "did content reach the agent",
  consulted by both ledgers rather than two heuristics that can disagree.

  **Rows written before this carry NULL, which is not the same as false.** For
  them the caller heuristic was correct at the time — a `hook` row really did
  deliver nothing — so NULL falls back to that original meaning. Writing 0 would
  assert a measurement nobody took; writing 1 would fabricate deliveries. `caller`
  is kept and keeps its real meaning: who *initiated* the access, which is still
  the right axis for deliberate-vs-ambient.

  Explicitly not done: copying the old caller filter into the activation
  candidate list. That would have excluded exactly the rows this release turned
  into real deliveries.

- **Activation no longer reinforces notes that were never read.** A `note_access`
  event was written for a query's top hit whenever the hit cleared the relevance
  floor — a check on *relevance*, not on *delivery*. Under `--pointers-only` no
  body is handed over at all, so a note could rank first, record a read that never
  happened, gain activation weight, and rank first more reliably. Neither
  activation query filtered by source, so every one of those events counted.

  Measured on a live log: of **10,928** access events feeding the scorer, only
  **2,305 survive** the fix — 79% of the activation signal was phantom. The
  clearest single case is a note carrying **306 boosts and zero real reads**: never
  opened once, and steadily made more retrievable for having ranked first.

  This also explains a symptom that looked unrelated: a hook whose payload
  repeated 98% of the time. That was the loop closing on itself — so
  deduplicating the hook would have hidden the cause rather than fixed it.

  `note_access` events still record everything they did before; no telemetry is
  dropped. They now also carry `body_delivered`, and only events where content
  actually reached the agent feed activation. Unknown sources are denied by
  default, so a future logging site cannot quietly reopen the loop.

  A **missing** `body_delivered` — every event written before the field existed —
  is treated as *unknown*, not as false, and resolved per source from what that
  source did at the time. For `ask` and `recall` it means not delivered, because
  in that era no hook path delivered a body at all, so those phantoms drop out on
  their own; the scorer reads the whole history with no time window, so they could
  not otherwise age out. For `note get` it means delivered, because `note get`
  always rendered a body until `--frontmatter-only` tracking arrived alongside
  this field. Collapsing the two would have retired the strongest signal in the
  log.

- **`note get --frontmatter-only` no longer boosts activation.** It prints type,
  title and fields and no body; a miss prints nothing. Both recorded the same
  activation weight as a full read — naming an id is intent, and without text it
  is intent without content. The recorder was made honest about this in the same
  release; the reader kept ignoring it.

- **A bare URL no longer beats the content beneath it in an excerpt.** Citations
  were correctly rejected as prose and then reinstated by the fallback that keeps
  a note from excerpting to nothing, so a note opening with a link delivered the
  link and skipped the list below. A citation is now reached for only when the
  note has nothing else.

- **CJK prose containing a slash is no longer discarded as a file path.**
  `検索/取得は記憶の中心である` is a sentence; the "no whitespace plus a slash"
  test describes a path only in languages that put spaces between words.

- **The README says where the config file lives.** It told you to set
  `experiments.telemetry: off` without ever mentioning that a config file exists or where —
  advice you cannot follow. It now names the path and the environment variable.

- **Reading the usage log no longer creates it.** `experiment trace|summary|compare|report`
  and `export` called the same opener the write path uses, which creates the file and runs
  migrations — so asking "what is in the log?" under `experiments.telemetry: off` wrote a
  fresh database as a side effect of reporting that there was nothing to report. A read that
  creates its own subject also made the documented promise false. They now use
  `experiment.OpenExisting`, which refuses to create and returns `ErrNoUsageLog`. Reading an
  *existing* log under `off` is still allowed: turning telemetry off is a decision about new
  data, not a lock on what was already collected.

- **The experiment database and its WAL sidecars are `0600`.** The database holds the most
  identifying material VaultMind writes — query text, vault paths, note ids, `$USER`,
  hostname — and SQLite created it `0644`, readable by every account on the machine. The
  telemetry *fingerprint* file has been `0600` since it was added; the database that dwarfs
  it was not.

  The restriction is applied **before** SQLite opens the file, which is the whole fix.
  Tightening afterwards left `experiments.db-wal` and `experiments.db-shm` world-readable
  with the same query text inside them: SQLite derives sidecar permissions from the main
  file's mode as it observed it at open time, and the sidecars do not exist yet when a
  post-open `chmod` runs. Creating the file ourselves when absent also closes the window in
  which SQLite's own `0644` file is briefly readable. An existing `0644` database is
  restricted on the next command.

## [0.6.0] - 2026-08-17

The v0.4.1 review's two remaining security findings are closed here. Both are the same gap: **write**
targets were confined to the vault, **reads and opens** were not — so vault *content* and vault
*config*, which are inputs, could steer VaultMind at files outside the vault.

**This is a minor, not a patch.** Three behaviours change for setups that work today; see Changed
below before upgrading. A patch number would say "safe to auto-upgrade", and this cluster is not.

### Changed

- **BREAKING: an absolute or escaping `db_path` / `template:` is now refused at config load.**
  These are joined onto the vault root and then opened — the index DB with its parent directories
  created for it. `../` escaped; an absolute value did something arguably worse, because
  `filepath.Join` re-roots it: `db_path: /tmp/index.db` silently meant `<vault>/tmp/index.db`, and
  nothing said so. Both are now refused by name at load:

  ```
  Error: loading config: in …/.vaultmind/config.yaml:
    index.db_path: "/tmp/index.db" must be relative to the vault root, not absolute
  ```

  **To upgrade:** rewrite an absolute `db_path` as a path under the vault (the default is
  `.vaultmind/index.db`), or drop the key. Same for any `types.<name>.template`. A vault that
  already uses relative paths — every vault `init` scaffolds — needs no change.

- **BREAKING: `*.md` symlinks are no longer indexed, linted, healed, or backfilled.**
  `filepath.WalkDir` hands back file symlinks and `os.ReadFile` follows them, so a note
  `secrets.md -> ~/.ssh/id_rsa` in a cloned or shared vault was hashed, parsed, stored in FTS,
  embedded, and returned by `ask` — untrusted vault content as a read primitive, with the result
  persisted in `index.db`. `os.WriteFile` follows them too: `notes.md -> ~/.zshrc` was **rewritten
  in place** by the wikilink healer.

  Skipped whatever the target is, including a target inside the vault: resolving first and confining
  after needs `EvalSymlinks`, whose answer can change between the check and the call, and would let
  one file enter the index under two paths. Every skip is reported by path — a note that vanishes
  in silence is the failure this project keeps closing.

  **To upgrade:** replace a `*.md` symlink with the real file, or link to the target with a
  `[[wikilink]]` instead. `vaultmind index` names every one it skipped. An index built before this
  release drops the affected rows on the next run through the existing orphan sweep; no migration.

- **`dataview lint` gained a `symlink_skipped` issue rule.** A clean report that quietly covered
  fewer files than the vault holds is worse than a noisy one. Consumers parsing lint issues by rule
  name will see the new value.

- **The update check is documented rather than defaulted away.** `README.md` gained a "The one
  network call" section: `doctor` asks the Go module proxy once a day whether a newer VaultMind
  exists, sends nothing about you or your vault, caches for 24 hours, times out in 3 seconds, and
  is silenced by `VAULTMIND_NO_UPDATE_CHECK=1`. Making it opt-in instead would have left the notice
  reaching only the people who already knew to look for it — the gap it exists to close.
- **`docs/reviews/` keeps findings as written and stamps their outcome.** The v0.4.1 CLI review is
  published unedited, with a resolution block naming the PR and commit that closed each High.

### Fixed

- **Hook vault queries are bounded, and `timeout` is resolved rather than assumed.**
  `vault-recall.sh` had no bound: on a loaded machine the query ran past Claude Code's hook budget,
  and the harness killed it and discarded the output — the whole budget spent to inject nothing. It
  now gives up (15s default) and stays silent. `vault-reach.sh` had the opposite bug: a hardcoded
  `timeout`, which stock macOS does not ship, so every reach came back empty and logged
  `"injected":false` — the same line it writes when the vault genuinely had nothing to say. Both now
  use the `timeout` → `gtimeout` → unbounded chain `vault-track-read.sh` already had, and
  `VAULTMIND_HOOK_QUERY_TIMEOUT` tunes it for a large vault or a slow machine.

- **The reach hook's pointer named the default vault instead of the configured one.**
  `vault-reach.sh` queried `$VAULT_PATH` — which honours `VAULTMIND_VAULT` — and then told the
  agent to read the result with `--vault vaultmind-identity`, hardcoded. Anyone whose vault is
  named anything else got a pointer list *from* their vault and an instruction pointing *at* a
  tree that does not exist. Reinstall with `vaultmind hooks install --force <project-dir>` to pick
  this up; `vaultmind hooks status` reports the drift either way.

### Security

- **Confinement and "do not follow a link" are separate checks, and stay separate.** `notes.md ->
  ~/.zshrc` passes confinement — `notes.md` really is inside the vault — and writing to it still
  lands outside. The mutator confined every path it wrote and would have overwritten the target
  anyway. Merging the two predicates is how the second one disappears, so `vault.ResolveInside`
  (confinement) and `vault.SkipSymlink` (never follow) are one definition each, applied at every
  site, with the reasoning in their doc comments rather than in a review thread.
- **A note can no longer choose its own template path.** `LoadSectionTemplate` took `noteType` from
  the note's own frontmatter and `sectionKey` from its markers and joined both into
  `.vaultmind/sections/{type}/{key}.md`. Both are single path components now validated against
  `^[A-Za-z0-9_-]+$`: a type called `../../../etc` is not a legal type whatever it resolves to. The
  `.md` suffix bounded what could be read; it never bounded where.
- **`Indexer.IndexFile` confines its own argument** instead of asserting, in a lint suppression,
  that its callers pass a vault-relative path.

## [0.5.0] - 2026-08-16

An external review of v0.4.1 found four high-severity defects. All four are fixed here, and every
one of them was a silent failure: something the tool did wrong while reporting that it had
succeeded. Two were in code that earlier fixes had already touched without closing the class.

**Read the Changed section before upgrading** — the exit-code fix is breaking for scripts.

> **v0.4.2 was these same fixes released under a patch number, and is superseded by v0.5.0.**
> A patch number reads as "safe to auto-upgrade", which is wrong for a cluster that changes the
> exit contract, when `index` creates a vault, what counts as a vault, and where the model cache
> lives. In 0.x that is a minor. The v0.4.2 tag stays because the Go module proxy caches versions
> permanently and it cannot be unpublished — but v0.5.0 is the version to use, and the two are the
> same fixes.

> **Upgrading — the model cache moved.** If you run more than one version of the binary (a pinned hook, a second install), the **older** one
> does not know the cache moved and will start re-downloading BGE-M3 into `~/.vaultmind/models`. If
> you see an unexpected multi-GB download: upgrade the other binary, or point the old path at the new
> one (`ln -s ~/Library/Caches/vaultmind/models ~/.vaultmind/models`), or delete the leftover
> directory. Nothing is lost either way — the migrated weights are the ones in the platform cache.

### Changed

- **BREAKING (exit codes): a `--json` error envelope now exits non-zero, and so does a text-mode
  `note get` for a missing id.** Vault-open failures were fixed in v0.3.0; every *other* failure
  still wrote `"status": "error"` and exited **0**, so `vaultmind … --json || handle_failure` never
  fired for a missing id, an ambiguous title, an unreadable plan, a refused path traversal, a
  failed discovery. Text-mode `note get` printed `No note found for "x"` and exited 0 too — the
  half that looked like a judgement call and was still the wrong success, since
  `vaultmind note get "$id" || fallback` took the found path on every typo.

  The fix is structural rather than 19 careful edits: `WriteJSONError` and the new
  `envelope.WriteError` return the already-written sentinel themselves, so "wrote an error envelope"
  and "reported success" stop being a state a caller can express. The sentinel moved to
  `internal/envelope` because the command layer and the query layer both emit envelopes and cannot
  import each other — the query layer previously had no sentinel at all, which is why `note get`
  was affected.

  Output is unchanged: the envelope and the human-readable line are exactly as before, and success
  still exits 0. Only the exit status moves. **If you have scripts that treat these as success, they
  will now take the failure branch — which is the point.** Six existing tests asserted the old
  behaviour, several with comments explaining why it was correct; they now assert the contract.

- **The model cache moved to the platform cache directory** (`~/Library/Caches/vaultmind/models` on
  macOS, XDG elsewhere) from `~/.vaultmind/models`, by rename — never a re-download. See the
  upgrade note below if you run more than one version of the binary.

### Fixed

- **Incremental indexing no longer trades a duplicate id back and forth.** Two files claiming one
  id made `note get <id>` return a *different note* on every `vaultmind index` — B, then A, then B
  — while `doctor` reported `duplicate_ids: 0` throughout. `Rebuild` guarded this; `Incremental`
  upserted through `ON CONFLICT(id) DO UPDATE SET path=…`, and because stored hashes are keyed by
  path the dispossessed file looked new on the next run and took the id back, forever. Doctor
  cannot see it: `notes.id` is UNIQUE, so a row-duplicate query is structurally zero. For a memory
  system this is the worst failure available — what the agent recalls under a stable id silently
  changes, and the health check says the vault is clean. The guard distinguishes a collision from a
  MOVE (a rename's old path still owns the row at store time, because orphans are swept afterward),
  and the losing file is now named in the output instead of only counted in JSON.
- **`vaultmind index` no longer creates a vault where it was merely pointed.** Running it in a plain
  project directory left `.vaultmind/index.db` behind and exited 0, promoting that directory to a
  vault every later walk-up would find. The read commands were guarded in v0.3.0 and `arc
  candidates` in v0.4.0 — both times without reaching the command that actually mints the marker.
- **A bare `.vaultmind/` is a cache, not a vault.** The model cache used to live at
  `~/.vaultmind/models`, so on any machine that had downloaded BGE-M3 weights the home directory
  answered "yes" to the marker test — and the guessed-vault guard waved `$HOME` through and indexed
  it (walk-up skips `$HOME`; the fallback to `.` did not). The marker is now the type registry at
  `.vaultmind/config.yaml`, which `init` writes and a cache never has, and the error says which of
  the two you are looking at. `doctor --all` stops reporting cache directories as vaults.
- **`index --vault <dir>` on a plain directory writes the type registry** instead of a `.vaultmind/`
  holding only `index.db`. That half-vault satisfied the old marker while carrying no schema. It
  writes the config alone, not `init`'s scaffold — pointing at markdown you already have must not
  drop a README and four starter notes into your notes.
- **`Capture` returns no path when the write fails** — it previously handed back the filename it
  *would* have written.

## [0.4.1] - 2026-08-15

Every fix here came out of a review pass over v0.4.0, and all but one is a defect in code or
documentation v0.4.0 itself shipped. The decisive findings came from running the binary against
real session histories rather than reading the diff.

### Fixed

- **An unusable `--output-dir` is an error, not 179 junk transcripts.** Every write failure was
  recorded per-file as a skipped transcript, so pointing a bootstrap capture at a path blocked by a
  regular file (or read-only, or full) printed `Captured 0 … Skipped 179 file(s) (empty or not a
  Claude Code transcript)` and **exited 0** — telling the user their entire session history was
  garbage when the real cause was the destination. The identical condition already failed loudly in
  single-file mode; only the directory sweep lied. The output directory is the same for every
  transcript in a batch, so the first such failure is systemic: the run now aborts and names the
  cause.
- **Skip reasons are printed, so "unreadable" no longer reads as "empty".** A permissions error, a
  transcript whose first line exceeds the scan buffer, and a genuinely empty file were folded into
  one count whose parenthetical asserted the last of the three. Each skipped path is now listed with
  its reason (capped, with the total always exact).
- **`Capture` returns no path when the write fails.** It handed back the filename it *would* have
  written alongside the error — a path to a file that does not exist, waiting for a caller that
  checks the error second.
- **Colliding transcripts are named, not counted.** `episode capture <dir>` built a precise reason
  for each collision — which transcript won, and on which episode id — and then printed only
  "Skipped N file(s)", discarding it. A collision is the one outcome where something may have been
  lost, so it is now reported separately from malformed files, with the pair named. Found by
  tracing every `continue` in the new code to what a user actually sees; the reason string existed
  and reached nothing.
- **Desk entries dated with `created` no longer render blank.** `created` is the vault's canonical
  date field — it is in the schema registry, and every scaffolded and example note uses it — but
  the desk scanner read only `date`. The scanner had been written against a desk that uses `date`
  and the documentation against the convention that uses `created`, so each half was internally
  consistent and no one had run them against each other. Both are accepted now (`date` wins if
  both are present), including for sort order. The documented example has been corrected: followed
  verbatim, it produced an entry with no date, no title and no id.
- **The "Full Changelog" link in every release's notes 404'd.** The template appended `/compare/…`
  to a URL that already ends in `/releases/tag/<tag>`, producing a nested path that does not exist.
  It had been wrong for every release through v0.4.0 (whose notes were corrected by hand).

## [0.4.0] - 2026-08-15

### Added

- **`arc candidates` shows the existing arcs each proposal resembles, with cosine scores.** The
  2026-05-31 distillation review named de-duplication — not extraction — the biggest risk in this
  pipeline, having measured two independent miners mis-tagging the same candidate to two different
  existing arcs, both wrong. Every proposal now carries its top-3 nearest arcs. The tool finds the
  neighbours and deliberately refuses the covered/new verdict: a duplicate proposal costs seconds
  of reading, while a wrong "already covered" silently discards a transformation nobody will look
  for again. New `--arcs-vault` points the comparison at a different vault, for setups where raw
  entries and curated arcs live apart.
- **`arc candidates` now reads the desk, not just session episodes.** The scanner grepped
  transcripts for a handful of phrases while the notes a mind writes *specifically* to record its
  own transformations sat unread one directory over. Journal-type notes in the scanned vault are
  now surfaced as pending arc material, above the phrase-matched moments — a candidate is a guess
  ("a phrase fired, go look"), a desk entry is a judgement already made, and printing the guesses
  first buried the judgements. Mark one done with `distilled_to: <arc-id>` in its frontmatter; the
  state lives on the note rather than in a cross-vault link. Pointing at an identity vault reads
  its episodes, pointing at a desk vault reads its entries — no new flag.

### Fixed

- **Subagent transcripts no longer overwrite the session they came from.** Claude Code nests
  subagent and workflow transcripts under each session directory and stamps them with the *parent*
  session's id, so every one of them derived the same episode filename as the real session — one
  session had 154. Last writer won, and the winner was a sidechain: a cold-start capture of a real
  project history reported "Captured 179 episode(s)", left 32 files on disk, and the surviving
  episode held a subagent's prompt ("Review this change for security vulnerabilities…", 1 user
  message) in place of the 34-message session. That is the material an agent later reconstructs
  itself from, so the cost is not a lost file but a self furnished with tool-chatter — every arc
  candidate the flagship cold-start path then surfaced was that bot's prompt. Directory sweeps now
  pass sidechains over, counted and reported. The discriminator was measured before being relied
  on: across four project histories, 1,759 nested transcripts all carry `agentId` and 141
  top-level session transcripts carry none (`isSidechain` alone was weaker — workflow journals
  carry `agentId` without it — so either marker suffices). Passing a sidechain path directly still
  captures it: an explicit path is a choice, a directory sweep is not.
- **The capture count reports what the run actually wrote.** Two transcripts deriving one episode
  id now keep the first and report the rest, instead of silently overwriting and counting both.
  (The count covers this run's captures, not the total contents of an output directory that may
  already hold episodes from elsewhere.) The check has to run before the write; after it, "kept
  the first" is a claim the code has already falsified.
- **Degradations are no longer invisible.** Every "this didn't work but I continued" message — an
  unreadable desk, an unavailable de-duplication aid, a desk entry whose frontmatter won't parse —
  was rendered only *after* an early return taken whenever there were no phrase-matched candidates.
  A desk-only vault has none by definition, so in the exact configuration these features serve, a
  mistyped `--arcs-vault` silently disabled de-duplication and reported a clean run. Degradations
  now render on every path, in a `diagnostics` channel distinct from `parse_errors` (which is
  documented as *episodes* that failed to parse, and was announcing "parse error (episode skipped)"
  for failures involving no episode), and they set the envelope to `warning` so a caller gating on
  status can see the run was degraded — but only for things that are actually BROKEN. A vault
  without embeddings is a valid configuration rather than a fault: the report says the aid did not
  run, and the status stays `ok`. A warning that fires on an ordinary setup is noise, and noise is
  how a report teaches people to stop reading its warnings.
- **De-duplication fails loudly on a vault with no embeddings.** A nil embedder was accepted, so the
  finder answered "no similar arcs" to every question — indistinguishable from "nothing in your
  vault resembles this, go ahead and draft it", which is the single mistake the feature exists to
  prevent, in the most common configuration (`index` without `--embed`).
- **`arc candidates` no longer creates a vault where it was merely pointed.** It called the raw
  vault opener, which creates `.vaultmind/index.db` under whatever path it is handed — the
  self-propagating mistake fixed in v0.3.0, reintroduced on the `--arcs-vault` path, which had no
  validation at all. A propose-only reader must not write a database anywhere.
- **Desk entries that can't be read or parsed are reported instead of dropped.** An unquoted colon
  in a `title:` made an entry vanish while the report called the desk clear.
- **Mixed-model vaults don't get fabricated similarity scores.** An arc embedded by a different
  model scored exactly 0.00 against the query and was printed beside real scores, reading as "not
  similar" when the truth is "not comparable".
- **`arc candidates` fails closed on a vault path that does not exist.** It scans directories
  directly rather than opening the vault DB, so nothing validated `--vault`: a typo produced
  `Scanned 0 episodes → 0 candidate moments` and exit 0, indistinguishable from a real vault with
  nothing pending — two states calling for opposite responses (fix the path vs. go write
  something).
- **The empty-report line no longer contradicts the entries above it.** With desk entries pending
  but no phrase matches, the report printed "No candidate moments found" directly beneath the list
  it had just rendered.

## [0.3.0] - 2026-08-13

### Added

- **`episode capture --incremental` captures a session's transcript in bounded segments instead
  of re-rendering the whole thing on every call.** A long-lived session that never closes used to
  have its `SessionEnd` hook re-render the ENTIRE transcript into the same episode file every
  invocation, growing that file without bound. With `--incremental`, each capture resumes from a
  cursor (persisted per session and target vault under `--cursor-dir`, defaulting to the XDG state
  dir) and writes only the new content as its own small `-partNNNNNNNN` segment, so an
  ever-growing session produces several bounded files instead of one unbounded one. (#72)

### Changed

- Dependency bumps: `go-isatty`, `ckeletin-go`, `goose`, `golang.org/x/sync`, `golang.org/x/sys`,
  `golang.org/x/text`, `modernc.org/sqlite`, and CI actions (`actions/checkout`,
  `actions/setup-go`, `goreleaser/goreleaser-action`, `github/codeql-action`). (#75)

### Fixed

- **Vault auto-discovery no longer silently selects your home directory.** When no `--vault` was
  given, the walk-up looked for a `.vaultmind/` from the working directory all the way to the
  filesystem root. A stray `.vaultmind/` at `$HOME` — the debris one errant `vaultmind index` run
  from the home directory leaves behind — therefore captured *every* invocation made anywhere
  beneath `$HOME` that wasn't already inside another vault. `ask` answered from that wrong vault
  while reporting `status: "ok"`, and the remedy it printed for the resulting zero hits
  (`vaultmind index --embed`) aimed the indexer at the entire home directory. `$HOME` is now never
  auto-selected; the walk continues past it, so a real vault below (or deliberately above) it still
  resolves, and naming it explicitly via `--vault` or `VAULTMIND_VAULT` still works. This blocks
  the accident, not the choice.
- **A command that had to *guess* its vault now fails closed instead of answering from a
  non-vault directory.** `vault.LoadConfig` deliberately treats any directory as a usable vault, so
  when discovery fell back to `"."` a command would happily query whatever directory you were
  standing in and report `status: "ok"` with zero hits — which reads as "your vault has nothing on
  this topic" when the truth is "you have no vault", two answers that call for opposite next steps.
  Opening it also *created* `.vaultmind/index.db` there, promoting that directory to a vault every
  future walk-up would find, so the mistake propagated itself. A guessed path must now already be a
  vault; a named one (`--vault`, `VAULTMIND_VAULT`) keeps the permissive behaviour. The error names
  both ways out: point at an existing vault, or `vaultmind init` here.
- **`--json` failures now exit non-zero.** Every command that failed after deciding to speak JSON
  wrote an error envelope, returned an internal "already written" sentinel to avoid printing it
  twice — and then translated that sentinel into success, so the process exited **0** while the
  envelope it had just printed said `status: "error"`. `vaultmind ask --json … || handle_failure`
  therefore never fired, and any hook or script wrapping a `--json` call read success on every
  error. The sentinel now travels out to the exit code (still printing the envelope exactly once,
  on stdout, with stderr empty). Affects `ask`, `search`, `note get`/`mget`/`create`, `resolve`,
  `self`, `apply`, `doctor`, `doctor heal`, `memory links`/`neighbors`/`pack`/`related`/`summarize`,
  `frontmatter validate`, and `dataview lint`/`render`. **Scripts that (correctly) check exit
  status will start seeing failures they previously missed — that is the fix, not a regression.**
- **A brand-new vault no longer reports its own correct answer as noise.** `vaultmind init`
  scaffolds six notes and prints `ask "who am I"` as the next step; that query returned
  `identity-who-am-i` at rank 1 — exactly right — under the header
  `[relevance: weak (z=-0.11, 0.1σ below the off-topic noise floor) — body suppressed]`, so a
  user's first query on the vault we just built for them looked like a failure. Retrieval was
  correct; the *label* was wrong, because z is measured against a floor calibrated for a large
  corpus and six notes cannot clear it. The existing mitigation (the "tight vault" hint) is derived
  from a calibration snapshot needing ≥30 notes, so it was structurally unavailable to exactly the
  vaults that needed it. Below that same gate, `ask` now reports `relevance: not yet measurable —
  N notes is below the 30 needed to calibrate this vault; showing the top hit anyway` and renders
  the body instead of withholding it: a vault that small has no context budget worth protecting.
  Vaults at or above the gate are unchanged, as are confident hits and keyword-only results.
- **`capture-episode.sh` surfaces the real error when a capture fails** instead of reporting a
  generic failure, so a broken SessionEnd hook is diagnosable from its own output. (#72)

### Security

- Bump `github.com/go-git/go-git` to v5.19.2, clearing GHSA-hc8v-wwc9-vgxm. Reachable from the git
  policy checker and committer used by `note create --commit` and `apply`. (#73)

## [0.2.3] - 2026-07-28

### Fixed

- **BGE-M3 embedding no longer hangs on a note that exceeds the model's token limit.** hugot
  defaults the tokenizer's hard truncation to the model's `max_position_embeddings` (8194 for
  BGE-M3), but XLM-RoBERTa derives position IDs with a `padding_idx+1` offset, so a sequence of
  that full length indexes *past* the position-embedding table — the ONNX
  `position_embeddings/Gather` node then wedges the forward pass (an unbounded hang on some ONNX
  Runtime builds, an out-of-bounds error on others). A dense ~12k-token note therefore stalled
  indexing at the wedge point with no output. The BGE-M3 tokenizer's own limit is now clamped to
  the embedding token budget (`BGEM3MaxTokens`, 8190) — safely below the positional ceiling — at
  pipeline construction, so no note can reach the model oversized regardless of the code path; the
  char/token pre-truncation becomes an optimization rather than the sole safeguard. (#39)

## [0.2.2] - 2026-07-27

### Changed

- **`vaultmind index --full --embed` now purges and re-embeds every note.** Previously `--full`
  rebuilt the content index but preserved existing embeddings, so it could not switch models and
  left mixed vaults uncorrected. It now purges all embeddings and re-embeds the whole vault as the
  requested model — which also **heals** an already-mixed vault. The purge runs only after the
  embedder loads successfully, and a `--full` run that then fails to re-embed exits non-zero
  rather than reporting success with an emptied index. A habitual `--full --embed` now pays the
  full embedding cost each run; plain `--embed` remains the cheap incremental convergence path. (#67)

### Fixed

- **BGE-M3 embedding no longer deadlocks partway through a vault (the "24/42 wedge").** The
  Python inference sidecar's stderr was captured but never drained during the batch loop, so a
  note past BGE-M3's 8192-token limit flooded stderr with tokenizer warnings, filled the OS
  pipe, and blocked the sidecar — and the indexer — indefinitely. stderr is now drained
  continuously into a bounded buffer; the sidecar's `Close()` joins that drain and force-kills
  an overstaying process. (#66)
- **`vaultmind index --embed` no longer silently produces a mixed-dimension index.** Re-embedding
  a bge-m3 vault (dense 1024-dim) with `--model minilm` (384-dim), or vice-versa, used to skip the
  already-embedded notes and leave a mixed index whose minority-dimension notes silently vanish
  from semantic retrieval. An incremental embed whose model dimension differs from the vault's now
  **fails closed** with an actionable message pointing at `--full` and `doctor`, and an
  unrecognized `--model` token is rejected instead of silently coercing to minilm. (#67)

### Security

- Bump `golang.org/x/text` to v0.39.0 to clear GO-2026-5970 (infinite loop on invalid input),
  reachable via Unicode normalization in the embedding and identity/envelope paths.

## [0.2.1] - 2026-07-02

### Fixed

- **Release artifacts now cross-compile for Windows.** The Contract-B custody signer's
  peer-credential check (`peerUID`, unix-only via `SO_PEERCRED`/`LOCAL_PEERCRED`) had no
  non-unix build target, so goreleaser's Windows build failed and v0.2.0 published as a Go
  module (installable via `go install`) but *without* its GitHub Release artifacts — including
  the prebuilt **ORT/BGE-M3** archives. Added a fail-closed non-unix stub so the binary
  cross-compiles; the `identity signer` daemon itself remains unix-only. v0.2.1 carries all of
  v0.2.0 plus this fix, and is the release to pull the ORT archives from.

## [0.2.0] - 2026-07-02

### Added

- **Contract-B agent identity — a full ed25519 trust-root subsystem under `vaultmind identity`.** The
  headline addition: forgery-proof agent identity for a multi-agent mesh, built in reviewed slices.
  - **Signing core + custody** — the JCS-canonical (RFC 8785) ed25519 signing core (small-order pubkey
    rejection, ZIP-215-strict verify, schema-gated signing path) and a **keyless custody signer daemon**
    (`identity signer`) that holds the private key behind a 0600 Unix-domain socket; every CLI verb is
    keyless and reaches the key only over the socket.
  - **Trust-root registry** — a root-signed, epoched, freshness-bounded `slug→pubkey` binding with
    combined revocation (monotonic epoch + `revoked-at` + fail-closed staleness), a distribution
    envelope, and a frozen cross-language fixture proving Go↔Rust byte-exact agreement.
  - **Enrollment journey** — `identity invite` (token carrying root pubkey + network id + relay),
    `identity enroll` (member self-enroll), `identity enroll-add` (admin), `identity sign-registry` /
    `sign-enrollment` / `sign-envelope`, OOB trust-anchor pinning persisted at enroll, and
    `identity --print-instructions` self-serve onboarding.
  - **Message-envelope signing** and **strict cofactorless verification** closing the Go↔Rust seam;
    plus the S3 human-principal verify-side (fail-closed authority, canonicalize parity).
- **`doctor` mesh-section** — Contract-B identity health as part of the vault health hub
  (custody / binding-resolves / chat-reachability, green only when cryptographically proven).
- **`vaultmind arc guide`** — the self-serve arc-writing discipline (the seven hunt shapes, the 5-part
  bar, the diff test, a self-pressure checklist); `arc candidates` now owns its own low recall and
  points at the guide.

### Changed

- **ORT backend honesty.** On an ORT binary, a BGE-M3 load failure now **fails loud** (naming the
  remedy) instead of silently degrading to MiniLM; `version` and `doctor` report the active backend
  (`ort+cpu` / `ort+coreml` / `go-cpu`) and give backend-appropriate remedies; a symlink-on-PATH ORT
  install is now resolved instead of silently falling back.

### Fixed

- **Indexing robustness** — cap BGE-M3 input by real token count so embedding never hangs; surface
  dropped notes and skip empty-body notes on embed; migrate `_path:`-form ids to frontmatter `id` on
  re-index with no silent data loss.
- **`doctor` honesty** — `--all` rollup totals reconcile with the per-vault reports; broken references
  are surfaced and the JSON issue-count axes are distinctly labeled; the text rollup counts the
  surfaced issue set (not the raw validation aggregate).
- **`doctor heal`** rewrites id-form wikilinks that it flags as Obsidian-incompatible.

### Security

- `golang.org/x/image` bumped to v0.43.0 (GO-2026-5061); routine CI action + dependency bumps.
- Each Contract-B slice landed with red-team / PR-review hardening (signer socket-hijack + key-perms,
  registry re-attack suites, envelope int64 widening, custody coverage floor).

## [0.1.11] - 2026-06-07

### Added

- **`doctor heal` — repair lives under the health hub.** `vaultmind doctor heal` applies every
  auto-fixable repair `doctor` found (today: Obsidian-incompatible wikilinks); `doctor heal wikilinks`
  is the surgical form (the logic moved here from the removed `lint fix-links`). `heal` **applies by
  default**; `--dry-run` previews. Cobra alias `fix` works on both (`doctor fix`, `doctor fix wikilinks`).
  All `doctor heal *` paths share one mutation engine (`internal/mutation`).
- **`doctor --summary` — the cold-start view.** Counts, the per-type breakdown that `vault status`
  produced, and an errors/warnings rollup, in one read-only command.
- **`doctor --all` — health for every vault at once.** Walks `--root` (default `.`, bounded depth)
  for directories containing a `.vaultmind/` and runs the diagnosis on each, printing a combined
  rollup plus per-vault sections; `--json` emits one combined envelope; vaults that fail to open are
  surfaced (named with their error), not silently skipped. Explicit opt-in — bare `doctor` and
  `doctor --vault` are unchanged.
- **`vaultmind help` now lists every command, grouped by intent, each with a when-to-use line.** The
  catalog is generated from a single source (the cobra command tree) and also backs the new
  `vaultmind docs commands` (→ `COMMANDS.md`) and the agent onboarding (`init --print-instructions
  --full`). An enforcement test keeps every command catalogued; a drift test keeps the embedded
  `COMMANDS.md` in sync.

### Changed

- **Graph traversal is unified under `memory`.** `memory links <id> [--out|--in|--both]` (default
  `--both`; `--in` = backlinks) is a single direction-flagged command that absorbs the old
  `links out` / `links in`. `memory neighbors <id> [--depth N]` is the BFS neighborhood with full
  frontmatter (merging the old `links neighbors` and `memory recall`). `memory context-pack` is
  renamed to `memory pack` (identical behavior). `memory related` / `memory summarize` unchanged.
- **`doctor` is now the single vault-health hub.** Read-only `doctor` gained the per-type breakdown
  that `vault status` carried, and repair lives under it via `doctor heal`. The diagnosis remedy for
  broken links now points at `vaultmind doctor heal wikilinks` (previously an unshipped helper script).

### Deprecated

- The following invocations are now **hidden deprecated aliases** that print a one-line stderr notice
  and delegate to the new path. They will be removed in ~2 releases:
  - `links out` → `memory links --out`
  - `links in` → `memory links --in`
  - `links neighbors` → `memory neighbors`
  - `lint` (top-level, removed) and `lint fix-links` → `doctor heal wikilinks`
  - `vault status` → `doctor --summary` (the `vault` parent is deprecated; it only hosted `status`).
    Note: `vault status --json` now returns the **doctor envelope shape** (the `doctor` result —
    different from the old `StatusResult`), since the alias delegates to doctor's JSON path. Consumers
    that decoded the old `vault status --json` payload must update to the doctor result shape.
  - `memory recall` → `memory neighbors`
  - `memory context-pack` → `memory pack`
- The canonical repair verb is `heal`; `fix` is a permanent cobra alias (help shows "heal (fix)").
  `dataview lint` is a separate domain checker and is **not** affected.

## [0.1.10] - 2026-06-05

### Added

- **Concise quick-start for agent onboarding.** `vaultmind init --print-instructions` now prints a
  short, skimmable quick-start (install → `init` → `hooks install --vault` → the env-var routing
  table → `index --embed` → first `ask`) instead of the full 700-line guide an agent had to read in
  chunks. The complete guide is still one flag away: `vaultmind init --print-instructions --full`.
- **Per-concern vault routing for the hooks.** A single overloaded `VAULTMIND_VAULT` used to drive
  persona-load, per-turn recall, AND episode-writes — so a two-vault adopter (a personal identity
  vault + a shared knowledge vault) couldn't route them independently. New `VAULTMIND_RECALL_VAULT`
  (per-turn recall + read-tracking) and `VAULTMIND_EPISODE_VAULT` (episode writes) each **fall back to
  `VAULTMIND_VAULT`**, so existing single-var setups are unchanged.

### Changed

- **`vaultmind init --print-instructions` now defaults to the quick-start, not the full guide.** Use
  `--full` for the previous whole-guide output. (Behavior change for anyone scripting around the old
  full dump.)
- Onboarding docs clarified: the `LOAD_PERSONA_RESEARCH_VAULT` block runs only `vaultmind self` (a
  memory/activation-state surface — hot/recent note titles), not a content `ask`; and `index --embed`
  is content-hash incremental (only new/changed notes embed), so per-note live indexing is cheap.

## [0.1.9] - 2026-06-04

### Fixed

- **Hook-drift detection no longer false-positives on comment-only differences.**
  `doctor`'s hook-drift check compared each installed hook script to the embedded
  canonical byte-for-byte, so a script that kept richer annotations than the shipped
  (sanitized) canonical was reported as "drifted" even when its code was identical —
  training you to ignore a diagnostic that was crying wolf. It now compares the
  behavioral skeleton (full-line comments and blank lines stripped; heredoc bodies and
  quoted-string contents preserved), so only a real **code** change counts as drift.
  This matches the "only real edits are drift" doctrine already used for vault-note
  drift. Backed by a new heredoc- and quoting-aware `shellparse.StripCommentsAndBlanks`.

## [0.1.8] - 2026-06-04

### Fixed

- **`episodes/` is now excluded from indexing by default.** Captured session
  transcripts (the bootstrap target) are raw material for arc distillation, not
  retrieval targets — large (a transcript is ~30× the size of an arc) and redundant
  with the arcs distilled from them. The `init` template and `defaultExcludes` now
  exclude `episodes`, so a bootstrapped vault doesn't embed megabytes of transcripts.
  (Existing vaults: add `- "episodes"` to your `.vaultmind/config.yaml` exclude list.)

## [0.1.7] - 2026-06-04

Re-release of 0.1.6 with prebuilt binaries. 0.1.6's release job failed the coverage
gate before building artifacts, so 0.1.6 is `go install`-able but ships no prebuilt
ORT archives; 0.1.7 supersedes it (0.1.6 is retracted in `go.mod`). Same features.

### Changed

- README now surfaces the cold-start **bootstrap-from-transcripts** path and the
  example vault's concept cards, and notes the "Try it" commands assume a repo
  checkout (clarifying it for `go install` / prebuilt-archive users).

### Fixed

- Coverage floor: the `episode capture` command (single-file and directory paths)
  had no cmd-level test, which dropped project coverage below the gate. Added one.

## [0.1.6] - 2026-06-04

### Added

- **Bootstrap an identity vault from existing transcripts.** `vaultmind episode
  capture` now accepts a **directory** — it recursively captures every `*.jsonl`
  transcript under it into episodes (empty/non-transcript files skipped), so you can
  seed a vault from months of existing Claude Code sessions in one command, then run
  `vaultmind arc candidates`. The agent-onboarding guide gains a step that offers this
  during setup; the identity guide gains a "cold start" section. (`capture` now also
  gates on a real session id, so junk transcripts no longer produce degenerate episodes.)
- **Concept cards in the example vault** (`examples/ada-vault/concepts/`) — atomic
  notes defining the core vocabulary an adopter needs: **arc**, **episode**,
  **principle**, and **the-memory-pipeline** (how they link: episode → arc candidate
  → arc → principle; arcs anchor identity). The example vault now teaches the model it
  demonstrates. Complements [docs/building-an-identity-vault.md](docs/building-an-identity-vault.md).

### Fixed

- **`vault-track-read.sh` aborted with "unbound variable" under `set -u`.** The
  PreToolUse read-tracking hook referenced the *optional* `$VAULT_PATH_PATTERN` /
  `$VAULTMIND_VAULT` env vars bare; under `set -u` (which the script sets) an unset
  optional var aborts the hook on every vault Read (non-blocking, but noisy and the
  tracking silently didn't run). Guarded both with `${VAR:-}` defaults; added a
  regression test pinning it (field report 2026-06-04).

## [0.1.5] - 2026-06-04

### Added

- **New guide: [docs/building-an-identity-vault.md](docs/building-an-identity-vault.md).**
  How to *grow* an agent's identity vault — the arc method (identity is carried by
  transformation moments, not rules; you don't author it up front, it accretes from
  real sessions) — and a prominent boundary: **an identity vault is personal and
  should not be committed to a shared project repo** unless you deliberately want one
  shared identity across all developers. Linked from the README, the agent-onboarding
  guide (§4a), and the example vault; the onboarding now tells the agent to surface
  the personal-vs-shared choice during setup.

### Changed

- **`index --embed` now names the MiniLM lane gap at embed time.** A pure-Go
  (`go install`) build silently lands on MiniLM (dense-only, 2 lanes). The embed
  output now adds a one-line note — dense-only + the **no-compile** upgrade to the
  full BGE-M3 hybrid via the prebuilt ORT archive — so an adopter learns it at the
  moment of indexing, not only from a later `doctor` run (focalc/Patrik field report).
- **README install section clarifies the MiniLM vs BGE-M3 choice.** A "Which one?"
  callout: MiniLM is genuinely fine for small vaults / slow machines; BGE-M3 (the
  prebuilt ORT archive, no compiler) is for large/varied vaults wanting best recall;
  and `go install` is the only path that can't produce BGE-M3 — so a `go install`-based
  setup is on MiniLM by design.

## [0.1.4] - 2026-06-04

### Fixed

- **`vaultmind version` on `go install` builds** — a `go install …@version` binary printed `version dev, commit , built at ` (empty commit/date) because ldflags aren't injected on that path, even though Go embeds the module version and VCS stamps. Both `version` and `--version` now fall back to `debug.ReadBuildInfo()` (module version + VCS revision/time). Release binaries built with ldflags are unchanged.
- **Empty `vaultmind search` output on zero hits** — a text-mode search with no matches printed nothing and exited 0, indistinguishable from a broken command. It now names the empty result and points at `vaultmind ask` for paraphrase matching.
- **Embed remedy hints no longer suggest a refused command** — the "no embeddings yet" hints (`doctor`'s none-state, keyword-only `ask`) recommended `index --embed --model bge-m3`, which the pure-Go binary `go install` yields *refuses*. They now suggest plain `vaultmind index --embed`, letting the backend pick its default model (bge-m3 on ORT, minilm on pure-Go). The bge-m3-specific modality-imbalance hint is ORT-only and unchanged.
- **A vault's own `README.md` no longer pollutes retrieval** — vault scanning now excludes files by basename or vault-relative path (it previously filtered directories only), and `README.md` is excluded by default and in the `init` config template. The vault's meta README is no longer indexed as a blank-titled note surfacing in every query's results.

## [0.1.3] - 2026-06-04

First installable public release of the VaultMind CLI — a single-binary
associative-memory engine for AI agents over Git-backed Markdown vaults.
Supersedes the retracted 0.1.0–0.1.2 versions (see Removed); `go install
github.com/peiman/vaultmind@latest` resolves here.

### Added

- Vault indexing: full-text (FTS5) + BGE-M3 dense/sparse/ColBERT embeddings + a
  link/alias knowledge graph, built with `vaultmind index`.
- 4-way Reciprocal Rank Fusion hybrid retrieval with calibrated top-hit
  confidence and optional activation-weighted reranking.
- `vaultmind ask` — token-budgeted context packs; stable `--json` envelope on
  every command.
- `vaultmind init` — scaffolds a fresh vault (type registry, README, and starter
  identity / principle / arc notes), with optional one-command Claude Code wiring
  via `--wire-hooks` and an agent-led setup walkthrough via `--print-instructions`.
- Persona-reconstruction hooks for Claude Code via `vaultmind hooks install`, with
  their reference scripts shipped under `.claude/scripts/`.
- Pure-Go MiniLM build (`go install`) and prebuilt self-contained ONNX Runtime
  archives (BGE-M3) for `darwin-arm64` and `linux-amd64`.
- A fictional example vault at `examples/ada-vault`.
- Opt-in, sanitized usage telemetry (counts and identifiers only).
  > **Correction (2026-08-17):** this line was wrong when written. The usage log
  > is on by default, and it stores full query text, vault path, note ids and
  > caller metadata locally. "Sanitized" describes `vaultmind export` under the
  > `anonymous` tier, not what is written to disk. Nothing was ever transmitted —
  > there is no uploader — but the sentence described the export path as though
  > it were the write path. Left in place with this note rather than edited away:
  > the record of what users were told is the point of a changelog.

### Removed

- Retracted v0.1.0–v0.1.2 in `go.mod`: withdrawn versions on this module path that
  predate this release and are superseded by it.

## [0.1.2] - 2026-06-04 [YANKED]

The initial public tag, retracted in favor of [0.1.3]. It shipped without the
`.claude/scripts/` reference hook scripts its own onboarding references, and carried
maintainer-only CI steps — both corrected in 0.1.3. Kept here for the record; do
not install.


[Unreleased]: https://github.com/peiman/vaultmind/compare/v0.10.36...HEAD
[0.10.36]: https://github.com/peiman/vaultmind/compare/v0.10.35...v0.10.36
[0.10.35]: https://github.com/peiman/vaultmind/compare/v0.10.34...v0.10.35
[0.10.34]: https://github.com/peiman/vaultmind/compare/v0.10.33...v0.10.34
[0.10.33]: https://github.com/peiman/vaultmind/compare/v0.10.32...v0.10.33
[0.10.32]: https://github.com/peiman/vaultmind/compare/v0.10.31...v0.10.32
[0.10.31]: https://github.com/peiman/vaultmind/compare/v0.10.30...v0.10.31
[0.10.30]: https://github.com/peiman/vaultmind/compare/v0.10.29...v0.10.30
[0.10.29]: https://github.com/peiman/vaultmind/compare/v0.10.28...v0.10.29
[0.10.28]: https://github.com/peiman/vaultmind/compare/v0.10.27...v0.10.28
[0.10.27]: https://github.com/peiman/vaultmind/compare/v0.10.26...v0.10.27
[0.10.26]: https://github.com/peiman/vaultmind/compare/v0.10.25...v0.10.26
[0.10.25]: https://github.com/peiman/vaultmind/compare/v0.10.24...v0.10.25
[0.10.24]: https://github.com/peiman/vaultmind/compare/v0.10.23...v0.10.24
[0.10.23]: https://github.com/peiman/vaultmind/compare/v0.10.22...v0.10.23
[0.10.22]: https://github.com/peiman/vaultmind/compare/v0.10.21...v0.10.22
[0.10.21]: https://github.com/peiman/vaultmind/compare/v0.10.20...v0.10.21
[0.10.20]: https://github.com/peiman/vaultmind/compare/v0.10.19...v0.10.20
[0.10.19]: https://github.com/peiman/vaultmind/compare/v0.10.18...v0.10.19
[0.10.18]: https://github.com/peiman/vaultmind/compare/v0.10.17...v0.10.18
[0.10.17]: https://github.com/peiman/vaultmind/compare/v0.10.16...v0.10.17
[0.10.16]: https://github.com/peiman/vaultmind/compare/v0.10.15...v0.10.16
[0.10.15]: https://github.com/peiman/vaultmind/compare/v0.10.14...v0.10.15
[0.10.14]: https://github.com/peiman/vaultmind/compare/v0.10.13...v0.10.14
[0.10.13]: https://github.com/peiman/vaultmind/compare/v0.10.12...v0.10.13
[0.10.12]: https://github.com/peiman/vaultmind/compare/v0.10.11...v0.10.12
[0.10.11]: https://github.com/peiman/vaultmind/compare/v0.10.10...v0.10.11
[0.10.10]: https://github.com/peiman/vaultmind/compare/v0.10.9...v0.10.10
[0.10.9]: https://github.com/peiman/vaultmind/compare/v0.10.8...v0.10.9
[0.10.8]: https://github.com/peiman/vaultmind/compare/v0.10.7...v0.10.8
[0.10.7]: https://github.com/peiman/vaultmind/compare/v0.10.6...v0.10.7
[0.10.6]: https://github.com/peiman/vaultmind/compare/v0.10.5...v0.10.6
[0.10.5]: https://github.com/peiman/vaultmind/compare/v0.10.4...v0.10.5
[0.10.4]: https://github.com/peiman/vaultmind/compare/v0.10.3...v0.10.4
[0.10.3]: https://github.com/peiman/vaultmind/compare/v0.10.2...v0.10.3
[0.10.2]: https://github.com/peiman/vaultmind/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/peiman/vaultmind/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/peiman/vaultmind/compare/v0.9.18...v0.10.0
[0.9.18]: https://github.com/peiman/vaultmind/compare/v0.9.17...v0.9.18
[0.9.17]: https://github.com/peiman/vaultmind/compare/v0.9.16...v0.9.17
[0.9.16]: https://github.com/peiman/vaultmind/compare/v0.9.15...v0.9.16
[0.9.15]: https://github.com/peiman/vaultmind/compare/v0.9.14...v0.9.15
[0.9.14]: https://github.com/peiman/vaultmind/compare/v0.9.13...v0.9.14
[0.9.13]: https://github.com/peiman/vaultmind/compare/v0.9.12...v0.9.13
[0.9.12]: https://github.com/peiman/vaultmind/compare/v0.9.11...v0.9.12
[0.9.11]: https://github.com/peiman/vaultmind/compare/v0.9.10...v0.9.11
[0.9.10]: https://github.com/peiman/vaultmind/compare/v0.9.9...v0.9.10
[0.9.9]: https://github.com/peiman/vaultmind/compare/v0.9.8...v0.9.9
[0.9.8]: https://github.com/peiman/vaultmind/compare/v0.9.7...v0.9.8
[0.9.7]: https://github.com/peiman/vaultmind/compare/v0.9.6...v0.9.7
[0.9.6]: https://github.com/peiman/vaultmind/compare/v0.9.5...v0.9.6
[0.9.5]: https://github.com/peiman/vaultmind/compare/v0.9.4...v0.9.5
[0.9.4]: https://github.com/peiman/vaultmind/compare/v0.9.3...v0.9.4
[0.9.3]: https://github.com/peiman/vaultmind/compare/v0.9.2...v0.9.3
[0.9.2]: https://github.com/peiman/vaultmind/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/peiman/vaultmind/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/peiman/vaultmind/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/peiman/vaultmind/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/peiman/vaultmind/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/peiman/vaultmind/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/peiman/vaultmind/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/peiman/vaultmind/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/peiman/vaultmind/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/peiman/vaultmind/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/peiman/vaultmind/compare/v0.2.3...v0.3.0
[0.2.3]: https://github.com/peiman/vaultmind/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/peiman/vaultmind/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/peiman/vaultmind/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/peiman/vaultmind/compare/v0.1.11...v0.2.0
[0.1.11]: https://github.com/peiman/vaultmind/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/peiman/vaultmind/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/peiman/vaultmind/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/peiman/vaultmind/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/peiman/vaultmind/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/peiman/vaultmind/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/peiman/vaultmind/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/peiman/vaultmind/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/peiman/vaultmind/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/peiman/vaultmind/releases/tag/v0.1.2
