Some features changed in Ikemen GO 1.1, making some content made for 1.0 incompatible. This page explains how to update it.

# <a name="char">Character Changes</a>

## <a name="char_constants">Constants</a>

Custom constants, stage constants and maps defined in DEF files keep the type they're written in, instead of always being floats. Dividing two ints drops the decimals, so write the value as a float where that matters:

```ini
[Constants]
;my.value = 5    ; Const(my.value) / 2 was 2.5 in 1.0, and is 2 in 1.1
my.value = 5.0   ; Const(my.value) / 2 is 2.5
```

These `data/common.const` constants were renamed. The old names have no effect:
* `Default.LegacyGameDistanceSpec` → `Legacy.GameDistanceSpec`
* `Default.LegacyFallYVelYAccel` → `Legacy.FallYVelYAccel`

## <a name="char_push">Player Push</a>

Characters now push each other when their size boxes overlap, as long as both have a Clsn2. Before, their Clsn2 boxes had to overlap too.

If they're not set in [[Size]](Character-features.md#cns_size), `crouch.sizebox` and `down.sizebox` are now shorter, and `air.sizebox` is higher up. To restore the 1.0 boxes, set all three with `-height` as the top and 0 as the bottom.

## <a name="char_shaders">Custom Shaders</a>

### <a name="char_shaders_sctrl">State controller parameters</a>

The shader parameters were renamed. The old names no longer work, and cause an error in ZSS.

| 1.0 | ShaderSet in 1.1 | Explod, Projectile and their Modify versions in 1.1 |
|---|---|---|
| `shader` | `name` | `shader.name` |
| `shadertime` | `time` (same as 1.0) | `shader.time` |
| `shaderparam.pX` | `paramX` | `shader.paramX` |
| `shadertexX.spr` | `texX.spr` | `shader.texX.spr` |
| `shadertexX.anim` | `texX.anim` | `shader.texX.anim` |

For example:
```go
# 1.0
shaderSet{shader: "myShader"; time: -1; shaderparam.p0: 0.5; shadertex1.spr: 0, 0}
explod{anim: 10; shader: "myShader"; shadertime: 30; shaderparam.p0: 0.5}

# 1.1
shaderSet{name: "myShader"; time: -1; param0: 0.5; tex1.spr: 0, 0}
explod{anim: 10; shader.name: "myShader"; shader.time: 30; shader.param0: 0.5}
```

### <a name="char_shaders_glsl">Shader files</a>

* The uniforms `p0` to `p15` are replaced by the array `param[16]`, so `p0` becomes `param[0]`.
* Sprites and palettes can now share a texture with others (a texture atlas). A shader that reads `tex`, `pal`, `tex1` or `tex2` directly must use `spriteUV`, `palUV`, `tex1UV` and `tex2UV` to find its own area.
* On Vulkan, the uniform layouts changed. Update them and compile the `.spv` file again.

The easiest way to update a shader is to replace its declarations and its copy of the engine's sprite code with the new shader library. It works on every renderer:

```glsl
#include "sprite_lib.frag.glsl"

void main() {
	vec2 uv = ikemenSpriteUV(); // 0 to 1 across the sprite
	uv.x += sin(uv.y * 20.0 + sTime * 0.1) * param[0];
	FragColor = ikemenSpriteColor(uv); // Normal sprite color, with palette and PalFX
}
```

Use `ikemenSampleTex1(uv)` and `ikemenSampleTex2(uv)` to read `tex1` and `tex2`. A shader that uses `bgl_RenderedTexture` still has to declare it. For Vulkan, compile with the folder of [sprite_lib.frag.glsl](https://github.com/ikemen-engine/Ikemen-GO/blob/develop/src/shaders/sprite_lib.frag.glsl) as an include folder:
```
glslc -fshader-stage=frag -std=450core -I <folder> shader.frag -o shader.frag.spv
```

## <a name="char_sctrl">State Controllers</a>

### <a name="char_sctrl_dialogue">Dialogue</a>

Text tokens use `:` instead of `=`, and the tokens that acted on players or took redirections were removed. Players taking part are set once with the new `speakerX` parameters, and a text starting with `<speaker:X>` is said by that player. Joining strings and [cues](State-controllers-(new).md#new_dialogue) replace the rest.

| 1.0 | 1.1 |
|---|---|
| `<pX>` | `<side:X>` at the start of the text. Without it, the side follows the speaker's team |
| `<pXname=name>` | `<pX.name:name>` |
| `<pXname=redirection>` | `speakerX = redirection, ID` and `<speaker:X>`, since a side shows its speaker's name |
| `<pXface=redirection,group,sprite>` | `<pX.face.spr:group,sprite>`, from the side's speaker |
| `<pXface=redirection,anim>` | `<pX.face.anim:anim>` |
| `<wait=ticks>` | `<wait:ticks>` |
| `<displayname=redirection>`, `<name=redirection>` | Joined text: `"Hello, " + (redirection, DisplayName)` |
| `<sound=…>`, `<anim=…>`, `<state=…>`, `<map=…>` | `<cue:name>`, with PlaySnd, ChangeAnim, ChangeState, SelfState or MapSet triggered by `DialogueVar(cue) = "name"` |

For example:
```ini
; 1.0
text1 = "<p1><p1face=self,9100,0><sound=self,9100,0>Die monster.<wait=60> <displayname=enemy>!"
text2 = "<p2>It was not by my hand..."

; 1.1
speaker1 = enemy,ID
text1 = "<p1.face.spr:9100,0><cue:voice>Die monster.<wait:60> " + (enemy,DisplayName) + "!"
text2 = "<speaker:1>It was not by my hand..."

[State 191, Voice]
type = PlaySnd
trigger1 = DialogueVar(cue) = "voice"
value = 9100,0
```

### <a name="char_sctrl_helper">Helper</a>

`inheritjuggle` no longer adds the enemies hit by the helper to the parent's or root's target list. Use [TargetAdd](State-controllers-(new).md#new_targetadd) for that.

### <a name="char_sctrl_hitdef">HitDef</a>

A HitDef whose `attr` has no S, C or A flag never hits. Before, it only missed targets without HitBy.

For characters with `ikemenversion`, `guard.ctrltime` defaults to `guard.hittime` instead of `guard.slidetime`.

### <a name="char_sctrl_hitoverride">HitOverride</a>

A HitDef with `p1stateno` or `p2stateno` no longer misses when the enemy has a matching HitOverride. The hit connects and the enemy enters the override state. Grab reversals still miss, and `missonoverride` still applies.

### <a name="char_sctrl_modifybgm">ModifyBGM</a>

`volume` uses the same scale as `PlayBGM`. Before, it was a percentage of `MaxBGMVolume`.

### <a name="char_sctrl_screenbound">ScreenBound</a>

`stagebound` is deprecated and has no effect. ScreenBound now always includes its behavior, as in Mugen 1.1 with `mugenversion = 1.1`.

## <a name="char_triggers">Triggers</a>

### <a name="char_triggers_map">Map</a>

Maps keep the type of the value they're given, instead of always being floats. A map that was never set reads as int 0. Dividing two ints drops the decimals, so use a float where that matters:

```go
map(x) := 5;
let half = map(x) / 2;   # 2.5 in 1.0, 2 in 1.1
let half = map(x) / 2.0; # 2.5
```

## <a name="char_zss_assignments">ZSS Assignments</a>

Fixed an old bug where standalone assignments like `map(x) := a || b;` only stored `a`. They now store the result of `a || b`. This applies to all logical and bitwise operators. Assignments inside larger expressions, like `if map(x) := a || b {`, haven't changed.

# <a name="focallength">Focal Length</a>

The default `focallength` is now 512 scaled to the localcoord, instead of always 2048. With a perspective `projection`, characters, explods, projectiles and stage backgrounds look the same as before at a 1280 wide localcoord, but the perspective gets stronger at smaller ones. To restore the 1.0 look, set `focallength = 2048`.

# <a name="xshear">Xshear</a>

* In stage backgrounds and lifebar animations, `xshear` no longer depends on the localcoord. To keep the 1.0 look, multiply it by about 240 / localcoord height. For example, `xshear = 0.6` in a 1280x720 stage becomes `0.2`.
* Rotated elements, except tiled backgrounds and shadows with `angle`, leaned the opposite way in 1.0. Change the sign of their `xshear`.

# <a name="screenpack">Screenpack Changes</a>

Screenpacks made for 1.0 can be converted with the [screenpack updater](https://github.com/ikemen-engine/screenpack-updater/releases).

* `[Select Info]` `p1.swap.snd` and `p2.swap.snd` are renamed to `p1.slot.snd` and `p2.slot.snd`.
* `[Option Info]` `menu.valuename.yes`, `menu.valuename.no`, `menu.valuename.enabled` and `menu.valuename.disabled` are replaced by `menu.valuename.on` and `menu.valuename.off`.
* The default values no longer use the Elecbyte fonts. `[Files]` only declares `font0` (Open_Sans.def) and `font1` (default-3x5.def) by default, so a screenpack that used the default `font2` to `font9` has to declare them.
* The boot loading screen and the loading portraits are removed, together with the `BootLoadingMode` option in `config.ini`, since characters and stages now preload quickly at boot. These parameters no longer exist: `[Title Info]` `loading.wait.*` and `loading.storyboard`, `[Select Info]` `p1.face.loading.*`, `p1.face2.loading.*`, `portrait.loading.*` and `stage.portrait.loading.*`, and `[VS Screen]` `p1.loading.*`, `p1.face2.loading.*` and `stage.portrait.loading.*`, with the same `p2` parameters.
* The Attract Mode start screen is the new `[Start Screen]` section. Its `[Attract Mode]` `start.*` parameters move there without the prefix. `start.storyboard` stays in `[Attract Mode]` as `storyboard`.

# <a name="select">Select.def Changes</a>

Slots are now written as `slot { ... }`. Remove the `=` from the old `slot = { ... }` form, or its characters won't share a slot.

Characters sharing a slot are no longer cycled with the slot's `next` and `previous` parameters. They use the `[Select Info]` `cell.slot.next.key` and `cell.slot.previous.key` buttons.

# <a name="lua">Lua Changes</a>

Some `start.lua` functions were renamed to follow the `f_` naming used by the other functions:
* `start.loadPalettes` → `start.f_loadPalettes`
* `start.stageShuffleBag` → `start.f_stageShuffleBag`
* `start.updateDrawList` → `start.f_updateDrawList`

Removed functions:
* `main.f_attractStart`: use `main.f_startScreen`.
* `getCharPreloadStatus`, `getStagePreloadStatus`, `preloading`, `queueCharPreload`, `queueStagePreload`: removed with background preloading. Characters and stages are fully preloaded at boot.
* `main.f_materializeCharByRef`, `main.f_preloadBoostChar`, `main.f_preloadBoostStage`, `main.f_preloadSetCharHighlight`, `main.f_preloadTick`, `main.f_queueAllPreloadsLow`, `main.f_syncCharPaletteData`, `main.f_waitForPreloads`: removed with background preloading.
