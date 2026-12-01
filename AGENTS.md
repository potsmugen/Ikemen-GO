# Ikemen GO — Agent Briefing

## What This Is

Ikemen GO is an open-source fighting game engine written in Go. It's a rewrite of the original Ikemen engine and aims for backwards-compatibility with M.U.G.E.N 1.1 Beta while expanding its features. It supports M.U.G.E.N characters, stages, and screenpacks.

**Do not try to build this project.** It requires FFmpeg, libxmp, SDL2, Go 1.27+ with the `arenas` experiment, and GPU drivers. Building is handled by CI and platform-specific scripts. Just read and edit code.

## Architecture

There are two separate scripting systems that serve different purposes:

**Character states (CNS/ZSS bytecode):**
```
compiler.go + compiler_functions.go → bytecode.go → char.go (per-frame execution)
```
- `compiler.go` (`CharCompiler`) tokenizes and parses `.cns`/`.zss` state files into bytecode (`BytecodeExp`, `StateBlock`, `BytecodeFunction`).
- `compiler_functions.go` contains the `scFunc` implementations that parse individual state controllers.
- `bytecode.go` is the VM. It contains `BytecodeExp` (trigger evaluation), `StateController` implementations (one per sctrl), and `StateBlock` (control flow). All the `run`/`Run` methods live here.
- `char.go` (`Char`) drives the VM per-frame via `actionPrepare()` → `actionRun()` → `actionFinish()` → `update()` → `tick()`.

**UI / menus / screenpacks (Lua):**
```
script.go (Go API) ↔ external/script/*.lua
```
- `script.go` registers Go functions into a gopher-lua `LState` via `systemScriptInit`. It also handles INI→Lua and JSON→Lua conversion.
- The Lua scripts in `external/script/` call those functions to drive menus, character select, and screenpack behavior.

**Game loop:** `system.go` (`System`) orchestrates everything. `System.action()` calls `CharList.action()` which iterates all characters.

**Rollback netcode:** `state.go` (`GameState`) serializes the full game state (chars, projectiles, explods, PalFX). `state_clone.go` provides generic deep-copy helpers (`Copyable[T]`, `CopySlice`, `CopyMap`). `netplay.go` and `rollback.go` handle networking and prediction.

**Rendering:** `render.go` is the abstraction. `render_gl33.go`, `render_gles32.go`, `render_vk.go` are the backends. Fonts (`font.go` → `font_gl33.go` etc.) follow the same pattern.

## Where to Make Changes

| What you want to do | Start here |
|---|---|
| Add or fix a state controller (sctrl) | `compiler_functions.go` (parsing) + `bytecode.go` (execution) |
| Add or fix a trigger | `compiler.go` (parsing) + `bytecode.go` (execution) + `script.go` (Lua equivalent) |
| Change character physics/hitboxes/movement | `char.go` |
| Change animation | `anim.go`, `char.go` |
| Change stage rendering or camera | `stage.go`, `camera.go`, `bgdef.go` |
| Change the fight screen layout/logic | `fightscreen.go` |
| Change the menu / screenpack system | `motif.go` + `external/script/*.lua` |
| Change the Lua API exposed to screenpacks | `script.go` |
| Change input handling | `input.go`, `input_sdl.go` |
| Change rendering (blending, shaders) | `render.go`, then the backend files |
| Change sound/music | `sound.go`, `music.go`, `audio_sdl.go` |
| Change video playback | `video_ffmpeg.go` |
| Change netplay / rollback | `netplay.go`, `rollback.go`, `state.go`, `state_clone.go` |
| Change config / options | `config.go`, `src/resources/defaultConfig.ini` |
| Change the default game logic (zss) | `data/*.zss` |

## Gotchas

- **Adding a sctrl or trigger requires two files.** Parsing goes in `compiler.go` or `compiler_functions.go`; execution goes in `bytecode.go`. Missing one side causes silent failures.
- **Trigger additions must also go in `script.go`.** Most triggers have a Lua counterpart registered via `luaRegister` (e.g. `StageVar` → `stageVar`) used by the debug display and Lua scripts. Keep both in sync.
- **`bytecode.go` is huge (~13k lines)** and contains both the VM core and every state controller implementation. Use `grep` to find the specific sctrl type you need.
- **Three render backends must stay in sync.** If you change `render.go`'s interface, update `render_gl33.go`, `render_gles32.go`, and `render_vk.go` (and their `font_*` counterparts).
- **PalFX `scroll` imitates a palette index shift.** The font, sprite and model shaders shift HSL lightness `(max + min) / 2` with wraparound and scale the color difference so saturation is kept, like moving along a palette ramp. Boosting faint tints in dark pixels is intended. Rejected: adding the offset to RGB (clips, shifts hue), a midtone warp, capping the boost, a hue step on wrap. Renamed from `roll` before release.
- **PalFX `hue` keeps brightness.** The font, sprite and model shaders rotate around the gray axis (Rodrigues' rotation formula) and then restore Rec.601 luma. The sprite shader divides out premultiplied alpha first, like `scroll`. Rejected: HSV (yellow to blue goes dark), YIQ and the CSS `hue-rotate()` matrix (same results, more code), OKLab (exact but about 45 lines).
- **`.zss` files in `data/` are the engine's own game logic**, written in the same CNS/ZSS language the engine compiles for user content. They're not Go code — they're compiled at load time.
- **`kfm.zss` and `kfm_big.zss` at the repo root** are test/preview files, not part of the engine.
- **`state.go` is rollback serialization**, not character state. The name is confusing — it's about saving/restoring game state for netplay prediction.
- **Keep state cloning simple.** `Clone` functions in `state_clone.go` should make full, faithful copies. Don't skip or special-case data based on how it happens to be used, since that breaks silently when the code changes. If a state is expensive to copy, make the data itself smaller where it's created instead.

## Working on Changes

- **Ask instead of guessing.** If a request is ambiguous (what to change, where, naming, wording), ask before acting. Don't pick an interpretation and fix it afterwards.
- **Only make the requested change.** Don't rename, reword, restructure or "fix" nearby code on the side. Mention other findings instead, so the real change stays easy to review.
- **Ask when there's a design choice.** If there are several reasonable approaches, present them and let the maintainer pick rather than implementing one and revising it repeatedly.
- **Check why something exists before removing it.** Look at callers and threads first (e.g. mutexes, reset lines, grace periods). Code that looks redundant is often covering a less obvious path such as Turns preloading or character reloading.
- **Check Mugen's behavior in its source when needed.** [mugen-unleashed](https://github.com/zxmarcos/mugen-unleashed) (local copy: `D:\GitHub\mugen-unleashed`) is a C reconstruction of Mugen 1.1 Beta 1 (e.g. binding is in `src/playerstate.c`).
- **Use `LogMessage()` for temporary debug prints.** It prints to the command line, so the output is easy to copy.
- **Use `git --no-optional-locks` for read-only git commands** (`status`, `diff`). Tools that can't delete files may otherwise leave a stale `.git/index.lock` that blocks commits.
- **Set the git identity per command when committing from a Linux shell.** It can't see the Windows git config, so pass `GIT_AUTHOR_NAME=PotS GIT_AUTHOR_EMAIL=potsmugen@users.noreply.github.com GIT_COMMITTER_NAME=PotS GIT_COMMITTER_EMAIL=potsmugen@users.noreply.github.com` as environment variables. Don't change the git config.
- **Suggest a commit title and description when a task is fully done.** Not after each step, only once the change is finished. Keep both short and plain.

## Conventions

- **PR titles** use Conventional Commits: `<type>(<scope>): <summary>`
  - Types: `build`, `chore`, `docs`, `feat`, `fix`, `other`, `perf`, `refactor`, `style`, `test`
  - Scope is optional (e.g. `input`, `sctrl`, `trigger`)
  - Summary is imperative, lowercase, no trailing period
- **Place new functions** at the end of their group, or right after the most similar function.
- **Code comments** in English. Explain intent, not just what the code does.
- **Keep comments short and to the point.** Plain language, 1–2 lines. State what the code prevents or why it's there (e.g. "Copy the sprite to prevent aliasing"), not a step-by-step story.
- **Don't translate code into English.** If the names or the code already say it, skip the comment.
- **Describe Mugen's behavior, not its internal names.** Write "Mugen does X", not "like Mugen's Targets_Release". Those names come from a reconstruction, and readers can't look them up.
- **Comment on what the code at that spot does or why**, not on the meaning of values defined elsewhere.
- **Use the codebase's own terms** (e.g. attr, hitflag, Mugen syntax). Avoid vague words when a precise one exists.
- **Prefer a literal with a short comment** over a named constant for one-off sentinel values.
- **Don't remove or reword existing comments** unless the code they describe changed and they're no longer accurate.
- **PR and commit descriptions** follow the same rules as comments: short, plain, to the point. Use a few bullets that state the result and why. Don't tell the story of how you got there or list every edit.
- **PRs** need an associated issue. Major features need a discussion first.
- **Docs** live in `docs/` and are published to the wiki. Update them in the same commit as new features (watch for the `docs-needed` label). See `docs/EDITING.md` for the format.

## Branching

- `develop` is the default branch. All new work goes here first.
- `release/X.Y` branches handle patch releases. Backport fixes with `git cherry-pick -x`.
- Tags: `vX.Y.0-rc.N` (RCs), `vX.Y.0` (stable), `vX.Y.N` (patches).

## Future Work

- **HitDefAttr vs Mugen's swapped SCA.** Mugen keeps the SCA it swaps in before HitBy, so from the first Clsn contact on, HitDefAttr compares the attacker's statetype. Ikemen compares the declared SCA (see `hitAttrSCA`). Might be related to https://github.com/ikemen-engine/Ikemen-GO/issues/3018.
- **Stricter NotHitBy for Ikemen chars.** Like Mugen, NotHitBy blocks a hit if any defined parameter matches, so `NotHitBy = S, NA` blocks all S attacks and all NA attacks. Ikemen chars could instead block only if all defined parameters match (only standing NA attacks). This would also apply to `playerno`/`playerid`, which Mugen doesn't have. Only worth it if a real need comes up, since the current rule works and matches Mugen.
- **Palette menu hitch on first ACT read (SFFv1 chars).** After a PC reboot, the first palette menu for some SFFv1 chars freezes the game. `animLoadPalettes` → `Sff.loadActPalettes` reads each ACT file on the main thread, and the first open of each file is slow in Windows itself (SSD; repeat opens are 0 ms). Measured: Bishamon ~120 ms per file (966 ms total), Hol 8-224 ms (579 ms), EvilRyu ~8 ms (104 ms). Ruled out: path case, ACT subfolder, folder location, file attributes and alternate streams, missing files, Defender exclusions. Next step: Process Monitor after a reboot (Duration column and Stack tab on the `CreateFile` of a slow `.act`) to see which driver holds it. Temporary `// TEMP timing` logs may still be in `image.go`, `script.go` and `system.go`.
- **Storyboard space.** Rename `none` to `motif`, since "no space" isn't a real coordinate space. It draws where motif content draws: the fight area during play, and the whole motif area while an overlay is open with KeepAspect (`renderFrame` switches to motif size), while `screen` stays aligned to the fight viewport. Also accept `auto`, which means the default (`motif`). Then `Space_none` and `paramSpace`'s `allowNone` can go. Don't add `motif` to Explod: explods have no motif drawing path and Mugen doesn't have it. Reported upstream.
- **PalFX waveforms and phase (in progress).** Goal: wave shapes other than sine (e.g. continuous hue rotation, or palette cycling with `saw` on `sinscroll`) without reapplying PalFX with `time = 1` every frame. `waveform` with `sine`, `saw`, `triangle` and `square` is done. `phase` is still to do. Decided so far:
  - Two new PalFX params shared by all `sin*` waves of that PalFX. To mix shapes, stack another PalFX.
  - `waveform`: keyword `sine` (default), `saw`, `triangle` or `square`. Every shape goes from -1 to 1 and, like sine, is positive in the first half of the cycle and negative in the second, so the amplitude means the same for all of them. `saw` and `triangle` also start at 0 like sine. Same name as ForceFeedback's param. Unknown values warn and fall back to `sine`, like ForceFeedback.
  - `phase`: degrees, default 0, like BG `sin.x` and EnvShake. Converted to the starting `sintime` when the PalFX is applied, like BG `sin.x`. Not the BGCtrl SinX time offset, which is a Mugen quirk.
  - CPU only, in `image.go` (`palFXWave`, `palFXWaveform`). No shader changes, since hue (`mod`) and scroll (`fract`) already wrap.
  - A negative period already reverses the wave (`side = -1`), so a reversed `saw` comes for free.
  - New fields go after `sinscroll`. PalFX params use their own `palFX_*` enum, not the ex2 opcode list.
  - Wired through PalFX-family sctrls (shared `palFXSub`/`runSub`), ModifyBGCtrl, stage BGCtrl, `ReadPalFX`, motif ini and Lua `animSetPalFX`. Not in `palfxvar`, which exposes no `sin*` values and has few ex2 slots left.
  - Open: whether a given `phase` replaces the +90° shift used for period 2 (suggested: keep the shift only when `phase` isn't given).
- **Projectile anim stepping after #4212** (https://github.com/ikemen-engine/Ikemen-GO/pull/4212). That PR moved projectile `UpdateSprite()`/`Action()` from `cueDraw()` into a new `stepAnim()` loop in `action()`, so rollback stays in sync. It works, but projectiles are now the only type with their own anim-step loop. Chars step in `c.tick()`, explods in `e.update()`.
  - Only `Action()` matters for sync. It calls `UpdateSprite()` first (`anim.go`), then advances `curelem`, so after `Action()` the loaded sprite is still the old element. The separate `UpdateSprite()` on `tickFrame` loads the sprite for the element `Action()` moved to, so drawing doesn't lag a frame.
  - `UpdateSprite()` can't simply go back to `cueDraw()`. At normal speed `Action()` would then run before it, and the sprite would show the next element one frame early.
  - Proper fix:
    1. Remove `stepAnim()` and its loop in `action()`.
    2. Call `p.anim.Action()` at the end of `p.tick()`, after the whole `if !p.pauseBool {…}` block, if `p.anim != nil && !p.pauseBool && p.hitpause <= 0`. This keeps the current timing. Don't put it inside the `hitpause <= 0` branch: that check runs before `p.hitpause--`, so the anim would resume 1 frame later than now. `tick()` already returns on `SCF_disabled`.
    3. Call `p.anim.UpdateSprite()` on `tickFrame` in `p.update()`, gated like the old code (`!p.pauseBool && p.hitpause <= 0`). Place it after the remove/anim-change block, with a `p.anim != nil` check, since that block can set `p.anim = nil`. It now runs before hit detection instead of after. Hit timing is unchanged, except for loops that wrap onto a zero-time element and negative `prelooptime`, where the hit check now matches the drawn sprite. Visible change: a projectile that hits on the first tick of a new element now shows that element during hitpause. Before, it kept the previous one while the hit used the new boxes (the TODO in `cueDraw()`). Mention it in the PR.
    4. Clsn display regression: `getClsn()` reads `CurrentFrame()`, which is already advanced at draw time, so when frame stepping the boxes can be one element ahead of the hit check and the sprite. Give `getClsn()` a frame parameter. Hit detection passes `CurrentFrame()`, the display passes `drawFrame()`. Or keep `getClsn(group)` and add a separate function only the display calls. Trading and the hit against chars must keep `CurrentFrame()`.

## Default AI (ai.zss, in progress)

Goal: replace the engine's random AI inputs with a common state file, `data/ai.zss`, that plays like someone who knows fighting games but has never used the character. Keep it simple, make difficulty scaling matter, and let modders tweak it.

**Engine side**
- The engine's own AI is gone: button jamming (`AiInput`), the command cheat (`cpucmd`) and the `aiHardcoded` switch were removed. `data/ai.zss` is the only AI now.
- `data/ai.zss` is appended after the `Common.States` files, so its `+1` code runs last, and it loads even when a `config.ini` from an older install doesn't list it.
- Old characters detect AI through commands no human can enter. A blank `AssertCommand` from `ai.zss` still triggers those, just less often. `ai.zss` also sends blank commands while lying down, where few moves can start, so those characters get a steady chance.
- `Default.Enable.AI` in `data/common.const` turns the file off per character, like the other `Default.Enable.*` toggles.
- `Rollback.DesyncTestAI` still presses buttons in the offline sync test, now generated from the frame counter instead of the removed AI.

**Engine facts the design relies on**
- Negative states run in the order -4, -3, -2, -1, current state, then +1 (stored as -10). +1 still runs in custom states; -1 doesn't.
- Common states compile after the character's own states and are appended to its negative states, so common code runs after the character's code in the same statedef.
- AssertSpecial flags and AssertInput flags are cleared in `actionPrepare`, before states run. The command update reads them first, so asserted input takes effect on the next tick. `ai.zss` runs in `+1` so it sees every flag the character asserted that tick.
- AssertInput is ORed with the other input. F/B are resolved with `facing` when the sctrl runs, not when the input is read.
- A blank `AssertCommand` name asserts a random command from the character's own list. Use `buffer.time: 2` when asserting after the character's -1, or it expires before being checked.
- Helpers that share the root's command list don't read their own AssertInput.
- Maps can be indexed: `map(name, index)` reads and `map(name, index) := value` writes.
- `helperVar(keyctrl)` returns `keyctrl[0]`. `random` is 0-999. `aiLevelF` is the float AI level.

**ai.zss design**
- Runs on the root only. Inputs and the command chosen each tick are kept in maps and sent at the end to the root and to helpers with keyctrl.
- `NoAIButtonJam` blocks its inputs and `NoAICheat` blocks its commands, same meaning they had for the engine AI.
- Maps use the `_ikemenAi_` prefix. Chances are written directly on the 0-999 range (e.g. `random < aiLevelF * 30`).
- Guarding has its own reaction time, slower than other reactions and faster when already crouched. The AI can't hold down-back all the time because some characters crouch walk.
- Plans (wait, walk, jump, attack, crouch attack, throw, dash, fake command; numbered by input complexity) last `planTime` ticks, counted down after the plan runs; guarding and a few events cut them to 0. Walking plans are stretched to 20-45 ticks. Some random movement is kept on purpose, since some characters rely on unpredictable AI movement.
- Random commands only where they look intentional: cancels after a hit, block or reversal (`moveContact || moveReversed`), wake-up, lying down, fall recovery, and the fake command plan. A random command straight out of neutral looks wrong, so the fake command plan holds random directions (B, DB, D, DF, F) for 2-4 ticks first, so it looks like a motion, then tries the command on its last 3 ticks. With commands blocked it presses a random button instead; with inputs blocked it only asserts the command. No meter checks: supers come out like any other command.
- Attack and throw plans press again every other tick until an attack comes out, since a held button counts as one press and a press during recovery is lost. Retries stop once `moveType = A` is seen after the plan starts, so the AI doesn't mash during its own attack.
- Dashes (plan 7) use AssertInput: tap, release, tap. Some walks become dashes (`aiLevelF * 50` chance), only standing with control, not walks to a target band. A forward dash holds forward to run until close; a back dash is never picked near the wall. Crouch holding skips dashes, since down would spoil the taps.
- One distance scale: 6 bands (20/35/75/100/170). Bands 0-1 are close, 2-3 mid, 4-5 far. Walks stop on band membership: the target band when the plan has one (the best-scoring band), otherwise point blank going forward and the wall going back. Move-specific reaches (anti-air, throw) stay as raw distances.
- Crouching is a timed commitment. It holds the stick down only while waiting, so it can't turn walks into crouches, spoil other plans' inputs or override the high/low guard guess. It comes from low guards and crouching attacks (50% each, 30-90 ticks); raise those if the AI crouches too rarely.
- Learning within a match: high/low guard bias, and a score per distance band (first hit of an exchange raises it, getting hit lowers it). The distance scores made the biggest difference: the AI drifts to where it has been winning.
- Jumps are mostly forward. Back jumps depend on life lead and are blocked within about a quarter screen of the wall.
- Not for tag partners waiting off screen (`!standby`): they still run states and commands. No training check: the training menu sets the dummy's AI level to 0 unless it's set to AI.
- Tried and dropped: playing real motion inputs (too much), projectile reach, avoiding repeated plans, learned attack reach from `MoveContact` (replaced by distance scores), favourite button (locked onto one button, and a button only becomes a move together with stance and range).

**Next steps, in order**
1. Playtest the distance model, press retries, dashes, lying-down commands, the fake command plan and the `bestBand` local together. Check: walks in and stops where it lands hits; no "walks up and does nothing"; throws come out up close; no extra cancels while attacking; dashes come out both ways; an old character with its own AI turns it on after a knockdown.
   Open: one character walked back while already cornered. Cause not found yet.
2. Tuning from playtests: crouch re-arm (50% after a crouch attack), guard delay, plan lengths.
3. Build and commit the engine strip plus the doc changes. Nothing here has been compiled yet.
4. One two-CPU rollback match with `DesyncTest` and `DesyncTestFrames` set. The AI is part of the simulation now, so the test covers it for the first time.

**Mugen's `.ai` files (checked in mugen-unleashed)**
- They work. With an `ai` key in the `.def`, Mugen records each character's own moves (timing, reach, high/low, damage) and its built-in AI uses them to guard and counter. Saved when Mugen exits, in a format tied to one Mugen build. The effect in play is small.
- Not ported: they're a black box, would need disabling in netplay, and no character content can read them.

## TODOs to Verify in Mugen's Source

These TODO comments ask how Mugen behaves. Check each one in mugen-unleashed, then update or remove the TODO. Remove an item from this list once it's resolved.

- `compiler.go` HitDef statetype flags: Ikemen keeps only the last flag. Mugen seems not to.
- `char.go` NoChainID check: in Mugen, if chainID and nochainID are the same, the attack hits. Confirm the exact rule.
- `compiler.go` `findTopLevelEqual`: Mugen accepts `trigger1 (= 1`. How does its parser handle it?
- `input.go` `CK_N`: what exactly is Mugen's bugged `$N`?
- `system.go` win pose changestates: they happen 1 frame too early compared to Mugen.

## Key Files

| File | What's there |
|---|---|
| `README.md` | Project overview, install, run instructions |
| `BUILDING.md` | Full build instructions (you won't need this — don't build) |
| `CONTRIBUTING.md` | PR process, code style, commit format |
| `go.mod` | Dependencies |

## Directory Map

| Path | What's in it |
|---|---|
| `src/` | All Go source (~50 files) |
| `src/resources/` | Default config/motif/storyboard INI files |
| `src/shaders/` | GLSL shaders + compiled `.spv` |
| `data/` | Default game logic (`.zss`, `.air`, `.cmd`, `.const`) |
| `external/script/` | Lua scripts for menus/screenpacks |
| `external/shaders/` | Post-processing shaders (HQ2x, HQ4x, Scanline) |
| `external/icons/` | App icons |
| `font/` | Default fonts and definitions |
| `build/` | Build scripts (don't run these) |
| `docs/` | Wiki pages (`docs/pages/`), published to the GitHub wiki |
| `.github/` | CI workflows, issue templates |
