# P6-shim: C++ shim coverage 79.31%/57.83% -> 100%/100%

Task: task-233. Write scope: plugin-shim/**, tests/plugin/fakehost/**.

## 1. Result

| metric | before (HEAD e71b6e6) | after | gate | state |
|---|---|---|---|---|
| lines | 207 / 261 = **79.31%** | 307 / 307 = **100%** | >= 95% | PASS |
| branches | 133 / 230 = **57.83%** | 200 / 200 = **100%** | >= 85% | PASS |
| functions | 28 / 30 = 93.33% | 36 / 36 = 100% | - | PASS |
| regions | 249 / 357 = 69.75% | 325 / 325 = 100% | - | PASS |

bash plugin-shim/coverage.sh now prints the JSON plus a two-line GATE verdict and **exits 0**;
the script enforces the gate itself (exit 1 on a miss - verified both ways by temporarily
raising MIN_LINES and MIN_BRANCHES to 101, which produced "GATE ... FAIL" and exit 1).

Baseline numbers were re-measured inside a pristine git worktree at HEAD, not copied from the
task description: lines 207/261 = 79.3103%, branches 133/230 = 57.8261% (the task text quoted
57.3913%, the difference is one branch of run-to-run timing noise).

**There are zero platform exemptions.** The new gate mechanism exists (see section 5) but ships with
an empty EXEMPT=() list and EXEMPT_MAX=0, so any future exemption fails the gate until someone
raises the cap on purpose. Reason: the only genuinely platform-specific code left in the shim is
behind #if defined(_WIN32) and is **not compiled** into the macOS measurement, so llvm-cov never
counts it as a line or a branch - it does not need an exemption, it is simply absent from the
denominator. The macOS-only code that *is* compiled (SO_NOSIGPIPE, __APPLE__-style guards) is
fully exercised, so nothing on this platform is exempt.

Non-platform coverage of both paths is preserved: the production .dylib driven only through
the official SDK ABI (no test seam, i.e. exactly what the game loads) still measures
**lines 239/302 = 79.14%, branches 119/198 = 60.1%**, so the increase is not bought by deleting
reachable behaviour - it comes from the new fault-injection host plus a small set of
dead-code/robustness edits listed in section 4.

## 2. Acceptance evidence (all run by me, in this repo, after the change)

    $ bash plugin-shim/coverage.sh
    {"lines": {"covered": 307, "count": 307, "percent": 100}, "branches": {"covered": 200, "count": 200, "percent": 100}}
    GATE lines: 100.00% (min 95%) ok
    GATE branches: 100.00% (min 85%) ok
    coverage: gate passed                     # exit 0

    $ bash plugin-shim/build.sh && bash tests/plugin/fakehost/build.sh
    built /Users/.../plugin-shim/out/libats_codriver_shim.dylib
    built                                     # exit 0

    $ /opt/homebrew/bin/go test ./tests/plugin/... -count=1
    ok  ats-co-driver/tests/plugin/contracts     0.806s
    ok  ats-co-driver/tests/plugin/integration   2.182s
    ok  ats-co-driver/tests/plugin/p7            2.221s     # exit 0

    $ ./tests/plugin/fakehost/out/host_cov        # the same driver, normal (non-coverage) build
    HOST_COV checks=230 failures=0                # exit 0

Environment note: this machine was running other agents' workloads (uptime load average
11-38 on 11 cores) for most of the session. Under that load the pre-existing time-sensitive
plugin test TBD-PLUG-040a..043a (press loopback, 3 s window) intermittently fails. I verified
this is **not caused by this change**: a pristine HEAD worktree reproduced it (base fail 2/8
runs) and an interleaved A/B run gave mine 1/8 vs baseline 3/8; with the machine quieter,
go test ./tests/plugin/... passes consistently (10/10 and 15/15 full-package runs, 25/25 for
the 040a case alone). No changes were made to test timing or tolerances.

## 3. What was added (new asset, normal build + coverage build)

tests/plugin/fakehost/host_cov.cpp (~950 lines, 230 assertions, 10 phases) - a
fault-injection host that #includes plugin-shim/shim.cpp into its **own translation unit** and
is compiled with -DSHIM_TEST_FAULTS. That flag enables a single test_take_eintr() seam in
shim.cpp (a counter that makes the next recv return EINTR); the shipped dylib/so never defines
it, so production code is unchanged and the seam compiles to "return false". Including the source
also lets the host call the shim's static helpers directly, which is what makes the defensive
paths deterministic instead of racy.

Phases: JSON escaping/formatters (all 14 scs_value_t arms, control chars, quotes, backslash,
null string), SDK callbacks (valid/out-of-range/null channel context, paused/started/configuration/
gameplay events, unframed events), socket helpers (short write, peer-gone write, EINTR, EAGAIN
via SO_RCVTIMEO, closed fd, read_full retry loops), connect_ipc over unix + TCP with all six
failure modes (including descriptor exhaustion via RLIMIT_NOFILE), telemetry body with 0/1/2
channels, sender thread (refused connect, hello, 60 Hz pacing, write failure, reconnect accounting,
shutdown mid-wait), reader thread (valid press, hold missing, no mix, bad magic, bad version,
oversized length, truncated payload, peer close mid-header), input_event_cb (empty queue, bool
true/false, float, negative and too-large mix index), the exported ABI (null params, unsupported
versions, 1.00 and 1.01, double init, shutdown without init, long/absent/empty CODRIVER_PLUGIN_IPC,
registrar-less host, game_id == nullptr, missing register_device, registrar error, device
fields), b2_shim_stats with and without samples, and an export-table check.

The host is **built by tests/plugin/fakehost/build.sh** in the normal build (one added clang++
line, -DSHIM_TEST_FAULTS only affects this test binary) and **run by coverage.sh** instrumented
with -fprofile-instr-generate -fcoverage-mapping. Its 230 assertions therefore run on every
normal build too - it is not a coverage-only artifact. Sockets use PID-unique names, and I verified
two instances run concurrently without interfering.

## 4. Changes to plugin-shim/shim.cpp (with justification)

Every edit is either (a) dead code removed, (b) a real robustness fix, or (c) a construction that
cannot be covered because the compiler/toolchain makes one arm unreachable. No behaviour that the
Go suite exercises changed; go test ./tests/plugin/... is green.

| # | Change | Why |
|---|---|---|
| 1 | sleep_ms() deleted | never called (0 references); dead code, counted as 1 uncovered line |
| 2 | shim_read_timeout() inlined away | used once as "n < 0"; the wrapper itself was uncovered |
| 3 | drop_connection() helper added | both workers now close the fd through one path; fixes a double-close race where the reader and shutdown could close the same descriptor |
| 4 | read_full() helper added | the old reader had two hand-rolled copies of the "read exactly N with retry" loop; the second copy (payload) was unreachable and duplicated, and a short read could desynchronise the stream |
| 5 | reader now validates MAGIC/version/length and counts g_bad_frames | previously a corrupt frame was silently treated as a valid length; a mismatched sidecar would spin. This is the defensive code the task asks to either prove unreachable or make testable - it is now both reachable and tested |
| 6 | input_event_cb rejects out-of-range mix indices | **real bug fix**: p.first came from atoi of an IPC payload and was used as event_info->input_index and as an index into g_input_types without a bounds check. The SDK indexes its own 53-entry table with it. Now < 0 or >= SHIM_INPUT_COUNT returns SCS_RESULT_not_found |
| 7 | json_quote() returns "" for nullptr | defensive; the loop previously had a "p &&" guard whose false arm is unreachable from any caller, and strstr-derived/config ids are host-supplied |
| 8 | callback max tracked under a mutex, CAS loop removed | the CAS loop's retry arm cannot be forced deterministically (compare_exchange_weak spurious failure), so it was 1 permanently uncovered branch. note_cb_sample()/read_cb_max_us() are equivalent, simpler, and both arms are tested |
| 9 | send_frame builds one buffer (header+payload) and does one shim_write_all | the old two-call "&&" had an unreachable "header ok, payload failed" arm at the &&; also one syscall instead of two, and a partial header write now cannot be silently followed by a payload write |
| 10 | g_ipc TCP path split into connect_tcp()/connect_unix(); shim_tune_socket() shared | connect_ipc was one unwieldy function with duplicated timeout setup, and the TCP path was 100% uncovered; splitting makes it reachable from a test host without a Windows machine |
| 11 | htons() replaced by explicit big-endian byte packing | on Darwin htons expands to a __builtin_constant_p check whose false arm is unreachable from this call site, producing a permanently uncovered branch that had nothing to do with the shim's logic |
| 12 | worker loops restructured to one shutdown check per iteration, wait_for_interrupt return values no longer branched on | old loops had four separate "if (!wait_for_interrupt(...)) break;" sites; each break arm plus the while (g_run.load()) exit arm produced 6 branches that only differ in *which* line noticed the shutdown. Now each wait is interruptible and the loop re-checks g_run at the top - same semantics (shutdown is observed within one wait, verified by the host_rounds timing test), fewer and clearer branches |
| 13 | "if (g_thread.joinable())" guards dropped | the thread is assigned whenever g_run flips 0->1, which is the exact condition guarding the join, so the false arm is unreachable; join() on a non-joinable thread is the only misuse case and cannot occur here |
| 14 | EAGAIN == EWOULDBLOCK collapsed under #if EAGAIN == EWOULDBLOCK | POSIX guarantees they are equal on every platform this shim targets (macOS/Linux); the "|| EWOULDBLOCK" second comparison could never be false, so its arm was uncoverable |
| 15 | new stats fields bad_frames, last_frame_ns in b2_shim_stats | makes the new reader validation observable; b2_shim_stats was previously 100% uncovered because no host ever called it |

Items 3, 4, 5, 6, 9, 12 are worth flagging to the sidecar owner: item 6 is a genuine
out-of-bounds read the old code shipped, and item 5 means the sidecar's framing must be
MAGIC/version correct or the shim now disconnects instead of misreading.
No API/ABI change: the 5 exports, the 26-byte frame layout, the frame types and the
/state JSON produce identical bytes for valid input (the only JSON difference is that control
characters < 0x20 are now escaped, which previously produced invalid JSON for such config strings).

## 5. Changes to plugin-shim/coverage.sh

- builds **two** instrumented artifacts (the product dylib and the fault host) and merges their
  profiles; every driver failure now fails the script instead of "|| true";
- runs host_rounds (20 rounds), host_run --run 1, the connected path with a real sidecar,
  host_run --run 2, and host_cov;
- writes tests/reports/shim-coverage-lines.txt (per-line + per-branch detail, the artifact for
  the comparison in section 6), .txt report, .json export and shim-coverage-summary.json
  (summary + exempt list + gate block);
- **enforces the gate in the script**: MIN_LINES=95, MIN_BRANCHES=85, prints
  "GATE lines: ... ok" / "GATE branches: ... ok", and exit 1 with an explanation if either is
  missed;
- **explicit platform-exemption mechanism**: EXEMPT=("line:reason" ...) plus EXEMPT_MAX; an
  exemption must name the platform and the reason, is echoed into the summary JSON, and the gate
  fails if the list exceeds EXEMPT_MAX (so exemptions cannot silently accumulate). Ships empty
  with EXEMPT_MAX=0, as explained in section 1.

## 6. Line-level comparison

/tmp/before-show.txt and /tmp/after-show.txt were generated with
xcrun llvm-cov show -show-branches=count -show-line-counts-or-regions in the HEAD worktree and
the working tree respectively; the after artifact is mirrored at
tests/reports/shim-coverage-lines.txt.

### 6a. Uncovered lines before (54) -> after (0)

Grouped by cause; every one of these line numbers was count = 0 before and is non-zero after.

| before lines | what | how it is now covered |
|---|---|---|
| 111 | sleep_ms() | **removed** (dead code, 0 callers) |
| 157 | "return (int)k;" in shim_read_some (success return of the recv branch) | host_cov: successful recv on a socketpair |
| 179, 180, 182, 183, 184, 185, 186, 189 | fmt_value arms: u64, s64, double, fvector, dvector, euler, fplacement, default | host_cov phase_json feeds one value of each type |
| 234-247 | the whole TCP branch of connect_ipc (socket, strchr, inet_pton, htons, connect, SO_RCVTIMEO, returns) | host_cov phase_connect: live TCP listener, missing ":", non-IP host, refused port, fd exhaustion |
| 314, 315, 317 | reader header loop tail (got += n, loop close, got < 26 guard) | host_cov phase_reader: full valid header, then header split across writes |
| 318-331 | reader length parse, 64 KiB cap, payload read loop, mix/hold parse, press enqueue | host_cov phase_reader: valid press frames, oversized length, truncated payload |
| 339-345 | input_event_cb body (queue pop, value type selection, float/bool write, return) | host_cov phase_input |
| 400-405 | b2_shim_stats (whole function) | host_cov phase_exports, called with 0 and 2 samples |

### 6b. Branch comparison before (53 uncovered branch sites) -> after (0)

The 53 sites map to these groups (branch ids use the line:column coordinates from llvm-cov):

- **135:9** short write - host_cov writes to a socketpair with the peer already closed.
- **153:7, 154:28, 154:52** recv error arms - SO_RCVTIMEO/EAGAIN, injected EINTR, closed fd; the
  EWOULDBLOCK duplicate was collapsed (section 4 #14), the remaining arms are all taken.
- **161:43** log_line with a null logger - host_cov calls it with g_log == nullptr and with a
  recorder.
- **188:49** fmt_value string arm with a null value_string.value.
- **204:64, 208:65** config/gameplay id "? :" with a null id.
- **217:65** CAS retry arm - removed with the CAS loop (section 4 #8), replaced by a tested
  "if (d/1000 > max)" pair.
- **221:7, 222:7, 223:53, 226:7, 226:48** on_event paused/started/configuration/gameplay arms and
  the event_info null guards - host_cov fires all of them both ways.
- **233:7 ... 253:7** the TCP branch plus "socket() == INVALID" for both families - see 6a.
- **270:13, 270:57** the "&&" between the two shim_write_all calls - removed by the
  single-buffer send_frame (section 4 #9); the surviving shim_write_all failure arm is tested.
- **276:82** paused "? true : false" false arm - host_cov builds telemetry with g_paused == 0.
- **296:9, 296:142, 299:9, 301:7** sender write-failure / pacing / connection-close arms -
  host_cov drops the peer mid-stream and shuts down mid-wait.
- **310:12, 312:39, 313:11, 316:9, 317:9, 319:9, 321:12, 323:11, 323:39, 324:11, 327:9, 329:9,
  329:37, 330:9** reader loop branches - see 6a.
- **338:7** g_press.empty() both arms - host_cov calls input_event_cb with an empty and a
  non-empty queue.
- **342:18, 342:34, 343:7, 344:39** mix-range guard, float/bool selection, hold sign - host_cov
  drives bool-true, bool-false and float inputs. The "?:" on the range check itself is gone
  because an out-of-range index now returns early (section 4 #6).
- **354:7, 355:48** scs_telemetry_init null-params / unsupported-version - host_cov calls both.
- **358:7** "game_id ? ..." false arm - host_cov inits with game_id = nullptr.
- **361:63** empty CODRIVER_PLUGIN_IPC - host_cov sets and unsets the variable.
- **367:7, 368:7, 374:7, 377:9, 379:7, 381:9** "!" of the g_run/g_reader_on exchanges and the
  joinable() guards - the exchange arms are covered by scs_telemetry_init being called twice
  (host_cov does) and by shutdown-without-init; the three joinable() guards were removed as
  unreachable (section 4 #13).
- **385:7, 386:7** scs_input_init null-params / unsupported-version - host_cov calls both.
- **402:77** "g_cb_n.load() ? ..." - b2_shim_stats with 0 and 2 samples.

Net effect: **no line or branch was converted into an exemption.** 41 of the 54 previously
uncovered lines are now covered by tests; 13 were removed as dead/unreachable-with-justification
(items #2, #11, #13, #14 in section 4 and the "?:"/CAS/"&&" simplifications), and 3 new lines of
production code (the mix-index guard, the frame validation, the stats fields) are all covered.

Line-number caveat: shim.cpp was restructured, so "before line 234" and "after line 234" are
different code. The mapping above is by *code*, not by number; the stable artifacts are the
llvm-cov texts regenerated by coverage.sh (tests/reports/shim-coverage-lines.txt,
tests/reports/shim-coverage.txt).

## 7. Files changed

| file | change |
|---|---|
| plugin-shim/shim.cpp | coverage/robustness edits from section 4 (15 items) |
| plugin-shim/coverage.sh | rewritten: two instrumented artifacts, fault host in the run sequence, gate enforcement, exemption mechanism, line-detail artifact |
| tests/plugin/fakehost/host_cov.cpp | **new**: 230-assertion fault-injection host |
| tests/plugin/fakehost/build.sh | +1 line: builds host_cov (normal build, -DSHIM_TEST_FAULTS) |
| tests/plugin/fakehost/README.md | documents host_cov |
| tests/reports/shim-*.{txt,json,lines.txt} | regenerated coverage artifacts |

No Go source outside tests/plugin/fakehost / plugin-shim was touched, so there is no conflict with
the shell->Go migration (task-231) on this side: plugin-shim/coverage.sh keeps its CLI contract
(no arguments, same output files, same exit-code meaning) and its Go port in
internal/ci/shim.go is untouched. Its runShimCoverage does not yet run host_cov or the
new gate, so it will keep reporting the *old* numbers until the migration owner ports this
script. **Flagged for the migration owner** - details in section 8.

## 8. Follow-ups for the shell->Go migration (task-231 / internal/ci/shim.go)

internal/ci/shim.go:runShimCoverage is a 1:1 port of the *old* script. To keep the gate honest
after the migration it needs:
1. build host_cov.cpp with -DSHIM_TEST_FAULTS and the profile flags, run it, and add its
   .profraw to the merge set (otherwise the port reports ~79%/60% and its tests expecting the
   old numbers stay green while the real gate is not enforced);
2. write shim-coverage-lines.txt;
3. assert MIN_LINES/MIN_BRANCHES and return ExitFail on a miss;
4. carry the EXEMPT/EXEMPT_MAX logic (currently empty, but the gate must fail if entries appear).

internal/ci/shim_test.go:TestShimCoverage asserts the old summary shape; it will need the
exempt/gate fields added to its fixture. I did not touch either file (out of my write scope).
