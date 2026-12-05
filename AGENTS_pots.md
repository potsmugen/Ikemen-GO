# AGENTS_pots.md

Fork-specific notes. Read [AGENTS.md](AGENTS.md) first; this file only adds to it.

The user is PotS (GitHub: potsmugen). Commits by PotS are the user's own work.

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

## Gotchas

- **`bytecode.go` is huge (~13k lines)** and contains both the VM core and every state controller implementation. Use `grep` to find the specific sctrl type you need.
- **PalFX `scroll` imitates a palette index shift.** The font, sprite and model shaders shift HSL lightness `(max + min) / 2` with wraparound and scale the color difference so saturation is kept, like moving along a palette ramp. Boosting faint tints in dark pixels is intended. Rejected: adding the offset to RGB (clips, shifts hue), a midtone warp, capping the boost, a hue step on wrap. Renamed from `roll` before release.
- **PalFX `hue` keeps brightness.** The font, sprite and model shaders rotate around the gray axis (Rodrigues' rotation formula) and then restore Rec.601 luma. The sprite shader divides out premultiplied alpha first, like `scroll`. Rejected: HSV (yellow to blue goes dark), YIQ and the CSS `hue-rotate()` matrix (same results, more code), OKLab (exact but about 45 lines).
- **`kfm.zss` and `kfm_big.zss` at the repo root** are test/preview files, not part of the engine.

## Working on Changes

- **Check Mugen's behavior in its source when needed.** [mugen-unleashed](https://github.com/zxmarcos/mugen-unleashed) (local copy: `D:\GitHub\mugen-unleashed`) is a C reconstruction of Mugen 1.1 Beta 1 (e.g. binding is in `src/playerstate.c`).
- **Compatibility gates have exceptions.** A harmless or clearly beneficial engine improvement doesn't need an `ikemenversion` gate, even if it changes how M.U.G.E.N content behaves. Mention that choice in the PR.
- **Use `LogMessage()` for temporary debug prints.** It prints to the command line, so the output is easy to copy.
- **Use `git --no-optional-locks` for read-only git commands** (`status`, `diff`). Tools that can't delete files may otherwise leave a stale `.git/index.lock` that blocks commits.
- **Set the git identity per command when committing from a Linux shell.** It can't see the Windows git config, so pass `GIT_AUTHOR_NAME=PotS GIT_AUTHOR_EMAIL=potsmugen@users.noreply.github.com GIT_COMMITTER_NAME=PotS GIT_COMMITTER_EMAIL=potsmugen@users.noreply.github.com` as environment variables. Don't change the git config.
- **Suggest a commit title and description when a task is fully done.** Not after each step, only once the change is finished. Keep both short and plain.

## Conventions

- **Place new functions** at the end of their group, or right after the most similar function.
- **One sentence per comment line.** Split a long comment at sentence boundaries instead of joining sentences on one line, and don't break a sentence across lines.
- **Describe Mugen's behavior, not its internal names.** Write "Mugen does X", not "like Mugen's Targets_Release". Those names come from a reconstruction, and readers can't look them up.
- **Comment on what the code at that spot does or why**, not on the meaning of values defined elsewhere.
- **Use the codebase's own terms** (e.g. attr, hitflag, Mugen syntax). Avoid vague words when a precise one exists.
- **Prefer a literal with a short comment** over a named constant for one-off sentinel values.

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
- **To consider: P2 prefers combo targets while attacking (Mugen parity).** In Mugen, while a character's movetype is A, P2 is the nearest of its current targets that is still a valid enemy, otherwise the nearest enemy overall. Ikemen's P2 is distance only (see the comment in `enemyNear`). No effect in 1v1; in team modes it keeps P2 on the combo victim. Cost: P2 would also depend on movetype and the target list, so the P2 cache would need clearing on those changes too, unless P2 is computed on demand from a cached list of player type chars.
- **Logic that still depends on the render frame rate.** Found in a sweep of `System.action()` while fixing the camera. Logic should run once per tick and never read interpolated data. At 60 fps `tickFrame` and `tickNextFrame` share a frame, so these only show above 60 fps (or at slow game speed).
  1. Round state steps on the tick's last frame during the round. `round.act()` (`fightscreen.go`) returns false except on `tickNextFrame` while `0 <= intro <= ctrl_time`, then returns `fightDisplayPhase > 0`. Chars then see `intro`, `curRoundTime` and the round/fight display phases one tick late: ctrl at round start, RoundState 2, time over and `FightScreenState(RoundDisplay/FightDisplay)` come 1 tick later. Test: log GameTime on the first tick of RoundState = 2 at 60 and 144 fps.
  2. Round outro steps per rendered frame. `handleRoundOutro()` runs from `outroFrameAcc += logicSpeed/renderSpeed` and ignores KO slowdown on purpose. It sets `koDisplayPhase` and `winDisplayPhase`, which `FightScreenState(KODisplay/WinDisplay)` reads, so they change on different ticks per frame rate. Design question: per tick stepping vs staying independent of slowdown.
  3. Projectile pause lags 1 tick. `p.pauseBool` is set on `tickNextFrame` at the top of `p.update()`, but the removal check, movement and `stepAnim`'s `UpdateSprite()` use it on `tickFrame`. Above 60 fps a projectile moves one extra tick when a SuperPause or Pause starts and resumes one tick late. Explods are fine, since their `tickNextFrame` work follows `pauseBool` in the same call.
  4. KO echo timer counts rendered frames. `koEchoTimer++` in `Char.update()` is ungated, so the echoes play early above 60 fps.
- **Zoom scale isn't written back at a bound.** `ZoomEffect.update()` writes the position clamped by camerabound/stagebound back into `curPos`, so the smoothing continues from what's on screen, but not the clamped scale into `curScale`. So `ZoomVar(scale)` reports the requested scale while a bound holds it back, and when the bound lets go the scale jumps to wherever the smoothing got to. Fix: write the bounded scale back too, like position. It changes how a zoom behaves at a bound.
- **Camera logic view and render view.** `renderFrame` draws by calling `cam.Update(interPos)` and restoring the game camera with a defer, so anything that reads `sys.cam` while drawing gets drawn values and anything worked out before gets game values. That's why Z perspective and left/right explod offsets use the game camera. Plan:
  1. `Camera` keeps only logic state: what it updates once per tick and what rollback saves.
  2. A small view struct holds what drawing needs: position, scale, `ScreenPos`, `Offset` (scales with the camera) and ground level (`zoomanchorcorrection`). `Camera.view(x, y, scl)` builds it and applies the zoom through `ZoomEffect.modifyCamera`.
  3. `logicView()` builds it from `Pos` (ScreenPos, xmin/xmax). `renderView()` builds it from `interPos` once per rendered frame.
  4. Drawing reads the render view instead of `sys.cam`: about 25 sites in `anim.go` (windows, shadows, reflections), `stage.go`, `model.go`, `storyboard.go`, char and explod drawing in `char.go`, and `drawposXYfromZ` in `system.go`. List them all first. `renderFrame` then stops mutating the camera.
  5. Logic doesn't change, so the 60 vs 144 fps test still applies. Check drawing in-game: zoom, zoomanchor stages, Z stages, shadows and reflections, 3D stages.
- **Rework `Char.zScreenBound()`.** It needs a cleaner design, ideally as plain as `xScreenBound()`. Right now it works out the Z limits from the slope between Z and Z + 1, uses `Min(Max())` instead of `Clamp` so a box that can't fit doesn't alternate, then lets `clampDepth` override the result, and returns early when nothing changed so `setPosZ` doesn't reset interpolation.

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
