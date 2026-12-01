This page lists what Ikemen GO adds to or changes in the lifebar file (`fight.def`), also called the fight screen. For everything inherited from M.U.G.E.N, see the [merged Ikemen GO and M.U.G.E.N documentation](https://potsmugen.github.io/ikemen-merged-docs/).

Every parameter, with its default value, is listed in `data/fight.base.def`. Working examples: `data/fight.def` (240p) and `data/mugen1/fight.def` (720p).

# <a name="common"></a><a name="existing_all">Common parameters</a>

These apply to every section.

## <a name="common_elements">Elements and text elements</a>

On this page, an *element* is a group of parameters that share a prefix, such as `p1.bg0.`. It takes `spr` or `anim`, plus the layout parameters `offset`, `facing`, `vfacing`, `layerno`, `scale`, `angle`, `window`, `xshear` and `palfx.*`.
A *text element* takes `font` and `text`, plus the same layout parameters. Some elements also take `snd`, where noted.

```ini
p1.shift.spr = 12, 0
p1.shift.offset = 2, 0
p1.shift.layerno = 1
```

## <a name="existing_all_prefix_opperators">Player and team prefixes</a>

`pX` means a player (`p1`, `p2` and so on) and `teamX` means a team side (`team1` or `team2`).
A prefix can list several players with `|`, or all of them with `*`.

```ini
; Same as setting p1, p3, p5 and p7 one by one
p1|p3|p5|p7.bg0.anim = 10

; Same as setting team1 and team2 one by one
team*.text.layerno = 2
```

## <a name="common_layerno"></a><a name="existing_all_top">Layers</a>

**layerno = *layer* (int)**
Layer 0 is in front of the background and behind the players. Layer 1 is in front of the players and behind the foreground. Layer 2 is in front of the foreground. Defaults to 0 for most elements.
Layer -1 is drawn like layer 0, but before it. Use it to reorder lifebar elements, for example to draw faces under the life bar, without changing how the lifebar sits relative to the players.

Sections that have background elements (`bg`, `bg0` and so on) also accept a `top` element, drawn above the other elements of the same layer.

## <a name="existing_all_window">window</a>

**window = *x1*, *y1*, *x2*, *y2* (int)**
Only the part of the element inside this box is drawn. (0, 0) is the top-left corner of the screen. Leave it out to draw the whole element.

## <a name="existing_all_text_angle"></a><a name="xshear">angle and xshear</a>

**angle = *degrees* (float)**
Rotates the element. Text elements accept it too.

**xshear = *amount* (float)**
Shears the element horizontally. Text elements accept it when they use a sprite font (SFF or FNT). Defaults to 0.

```ini
p1.name.angle = 30
p1.front.xshear = -.4
```

## <a name="existing_all_palfx"></a><a name="existing_all_palfx_text">PalFX</a>

`spr` and `anim` elements accept palette effects with the `palfx.` prefix: `time`, `add`, `mul`, `sinadd`, `sinmul`, `sincolor`, `sinhue`, `sinscroll`, `invertall`, `invertblend` and `color`. They work like the [PalFX](State-controllers-(changed).md#changed_palfx) state controller. `palfx.time` defaults to -1 (forever).
Text elements accept them too when they use a sprite font (SFF or FNT).
The main use is recoloring lifebar sprites without making copies of them.

```ini
p1.front90.palfx.mul = 250, 224, 120
round.default.palfx.mul = 256, 64, 64
```

## <a name="common_thresholds">Threshold variants</a>

Some elements accept a number after their name, such as `p1.front50.spr`. The variant replaces the base element while the tracked value is at or above that number. When several variants qualify, the one with the highest number is used. There is no limit on the number of variants.
Each section below says which elements accept this and what value they track.

```ini
p1.front.spr = 10, 0
; Used while life is at 50% or more
p1.front50.spr = 11, 0
; Used while life is at 90% or more
p1.front90.spr = 12, 0
```

## <a name="common_enabled">Game mode switches</a>

**enabled.*mode* = *bool* (int)**
Set to 1 to show the element in that game mode. *mode* is one of the strings returned by the [GameMode](Triggers-(new).md#new_gamemode) trigger. Defaults to 0.
Used by `[AILevel]`, `[Match]`, `[Score]`, `[Timer]` and `[WinCount]`. In `[AILevel]`, `[Score]` and `[WinCount]` it takes a player prefix: `pX.enabled.mode`.

# <a name="sections"></a><a name="existing"></a><a name="new">fight.def sections</a>

## <a name="new_action">[Action]</a> (new in Ikemen GO)

Shows messages sent by the [LifebarAction](State-controllers-(new).md#new_lifebaraction) state controller.

**teamX.pos = *x*, *y* (int)**
Position of the messages.

**teamX.max = *count* (int)**
Maximum number of messages shown at once. When a new message would go over it, the oldest one leaves early.

**teamX.spacing = *x*, *y* (int)**
Distance between messages.

**teamX.start.x = *x* (float)**
X position messages slide in from.

**teamX.bg** (element)
Background of each message.

**teamX.front** (element)
Layout for the sprite or animation sent by the controller. Its `spr` and `anim` come from the controller.

**teamX.text** (text element)
Text of each message.

**teamX.displaytime = *ticks* (int)**
How long each message stays.

**teamX.showspeed = *speed* (float)**
How fast messages appear. 1 is instant. Defaults to 8.

**teamX.hidespeed = *speed* (float)**
How fast messages disappear. Higher is faster. Defaults to 4.

## <a name="new_ailevel">[AILevel]</a> (new in Ikemen GO)

Shows the difficulty level of CPU-controlled players.

**pX.pos = *x*, *y* (int)**
Position.

**pX.bg** (element)
Background.

**pX.text** (text element)
`%s` in `pX.text.text` is replaced with the AI level (1 to 8), and `%p` with the level as a percentage of the maximum.

**format.decimal.places = *places* (int)**
Number of decimal places shown. 0 hides the decimal point.

**format.decimal.separator = "*symbol*" (string)**
Decimal separator.

**pX.enabled.*mode* = *bool* (int)**
See [Game mode switches](#common_enabled).

## <a name="existing_combo">[Combo]</a>

### <a name="existing_combo_value">Damage and percentage</a>

`teamX.text.text` accepts `%d` (total combo damage) and `%p` (combo damage as a percentage of maximum life), as well as `%i` (hit count).

**format.decimal.places = *places* (int)**
Number of decimal places shown for `%p`. 0 hides the decimal point.

**format.decimal.separator = "*symbol*" (string)**
Decimal separator for `%p`.

### <a name="existing_combo_shake_counter"></a><a name="existing_combo_shake_text">Counter and text shake</a>

The shake of the combo counter is configurable, and the combo text can shake too. The parameters work like [EnvShake](https://potsmugen.github.io/ikemen-merged-docs/sctrl#envshake). Each one exists as `teamX.counter.shake.*` and `teamX.text.shake.*`.

**counter.shake.time = *ticks* (int)**
Duration of the shake.

**counter.shake.freq = *degrees* (float)**
Oscillation speed, in degrees per tick. Defaults to 60.

**counter.shake.phase = *degrees* (float)**
Starting phase.

**counter.shake.ampl = *amount* (float)**
Strength of the position shake.

**counter.shake.scale = *scale* (float)**
Strength of the size shake. The size swings between `scale` and `1/scale`.

**counter.shake.dir = *degrees* (float)**
Starting direction of the position shake.

**counter.shake.diradd = *degrees* (float)**
Amount added to the direction each tick.

**counter.shake.decay = *exponent* (float)**
How the shake fades. 0 does not fade, 1 fades evenly, above 1 fades faster at first, below 1 fades slower at first.

The older `counter.shake`, `counter.time` and `counter.mult` parameters still work but are deprecated.

```ini
[Combo]
team*.counter.shake.time = 10
team*.counter.shake.freq = 90
team*.counter.shake.ampl = 2
team*.counter.shake.scale = 1.5
team*.counter.shake.decay = 2
team*.text.shake.time = 8
team*.text.shake.dir = 90
team*.text.shake.diradd = 15
```

### <a name="existing_combo_speed">Show and hide speed</a>

**teamX.showspeed = *speed* (float)**
How fast the combo display appears. 1 is instant. Defaults to 8.

**teamX.hidespeed = *speed* (float)**
How fast it disappears. Higher is faster. Defaults to 4.

### <a name="combo_autoalign">Auto alignment</a>

**teamX.autoalign = *bool* (int)**
Set to 0 to stop the counter and text spacing from adjusting automatically. Defaults to 1.

### <a name="existing_combo_fonts">Fonts by hit count</a>

`counter` and `text` accept [threshold variants](#common_thresholds) based on the hit count. For example, `counter10.font` is used from 10 hits.

**Nightly build only:**
`text` and its threshold variants also accept `anim` and `spr`, drawn instead of the text, as in Mugen.

## <a name="existing_face">[Face]</a> (all team variants)

### <a name="existing_face_palshare">Palette share</a>

**pX.face.palshare = *bool* (int)**
Set to 0 to stop the portrait from using the character's palette. Defaults to 1 (WinMUGEN and M.U.G.E.N 1.0 behavior).

### <a name="existing_face_palfxshare">PalFX share</a>

**pX.face.palfxshare = *bool* (int)**
Set to 1 to apply the character's PalFX to the portrait too. Defaults to 0 (M.U.G.E.N 1.1 behavior).

### <a name="existing_face_darkenshare">Darken share</a>

**pX.face.darkenshare = *bool* (int)**
Set to 1 so the portrait is darkened by a SuperPause `darken` only when its character is. With 0, the portrait is always darkened. Defaults to 0 (M.U.G.E.N 1.1 behavior).

### <a name="existing_face_ko">KO overlay</a>

**pX.ko** (element)
Drawn over the portrait of a defeated team member. Works like `pX.teammate.ko` in `[Turns Face]`.

### <a name="existing_face_leaderontop">leaderontop</a>

**leaderontop = *bool* (int)**
Set to 1 to draw players 1 and 2 on top of their partners. Defaults to 0.

## <a name="existing_files">[Files]</a>

### <a name="existing_files_commonfx">Common FX</a>

**fx1, fx2, fx3 = *file* (string)**
Common FX files, loaded like [CommonFX in config.json](Miscellaneous-info.md#common_fx).

## <a name="new_guardbar">[Guardbar]</a> (new in Ikemen GO)

Shows guard points when Guard Break is enabled in the options. Takes the same parameters as `[Lifebar]`, plus:

**pX.invertfill = *bool* (int)**
Set to 1 to reverse the fill: empty when guard points are full, full when they are 0. Defaults to 0.

```ini
[Guardbar]
p1.pos = 266, 61
p1.range.x = -6, -120
p1.bg0.anim = 90
p1.bg0.offset = -6, 5
p1.bg1.spr = 91, 0
p1.front.spr = 92, 0
p1.front.offset = -6, 5
p1.warn.range = 0, 0
p1.warn.spr = 95, 0
p1.warn.palfx.sinadd = 128, 128, 128, 10
p1.warn.offset = -63, 2
```

## <a name="existing_info">[Info]</a>

### <a name="existing_info_name"></a><a name="existing_info_author">name and author</a>

**name = "*name*" (string)**
**author = "*author*" (string)**
Name and author of the lifebar. Characters can read them with the [FightScreenVar](Triggers-(new).md#new_fightscreenvar) trigger.

### <a name="existing_info_localcoord">localcoord</a>

**localcoord = *width*, *height* (int)**
Coordinate space of the lifebar. Defaults to the screenpack's localcoord. In M.U.G.E.N, lifebars always use the screenpack's.

### <a name="existing_info_doubleres">doubleres</a>

**doubleres = *bool* (int)**
Set to 1 for "D4" lifebars made for MUGEN 2002, which needed `Doubleres = 4` in mugen.cfg. All fonts are scaled down by 50%. Defaults to 0.

### <a name="existing_info_ikemenversion"></a><a name="existing_info_mugenversion">ikemenversion and mugenversion</a>

**ikemenversion = *version* (string)**
Ikemen GO version the lifebar was made for. Setting any value removes the hardcoded delay on the KO, Double KO and Time Over screens.

**mugenversion = *version* (string)**
Read as well, for completeness.

## <a name="existing_lifebar">[Lifebar]</a> (all team variants)

### <a name="existing_lifebar_value">Life value</a>

**pX.value** (text element)
Shows the life value. `%d` in `pX.value.text` is replaced with life, and `%p` with life as a percentage.

### <a name="existing_lifebar_front"></a><a name="existing_lifebar_valueX">Thresholds by life</a>

`front` and `value` accept [threshold variants](#common_thresholds) based on life percentage. For example, `p1.front90.spr` is used while life is at 90% or more.
<a name="existing_lifebar_bgX"></a>**Nightly build only:** `bg0`, `bg1` and `bg2` accept them too, for example `p1.bg090.spr`.

### <a name="existing_lifebar_redlife">Red Life</a>

**pX.red** (element)
Shows [Red Life](Miscellaneous-info.md). Drawn under the `mid` and `front` elements.
Accepts [threshold variants](#common_thresholds) based on the Red Life value. For example, `p1.red100.spr` is used from 100 Red Life.

### <a name="existing_lifebar_red_value">Red Life value</a>

**pX.red.value** (text element)
Shows the Red Life value. `%d` in `pX.red.value.text` is replaced with Red Life, and `%p` with it as a percentage.
Accepts [threshold variants](#common_thresholds) based on the Red Life value, for example `p1.red.value100.font`.

### <a name="existing_lifebar_warn">Warning</a>

**pX.warn.range = *high*, *low* (int)**
Life range, in percent, in which `pX.warn` is shown.

**pX.warn** (element)
Shown while life is inside `pX.warn.range`.

```ini
; Show animation 6 while life is between 20% and 1%
p1.warn.range = 20, 1
p1.warn.anim = 6
```

### <a name="existing_lifebar_shift">Shift</a>

**pX.shift** (element)
Drawn over `front`, and fades in as life drops, so the bar gradually changes to this sprite or animation.

**mid.shift = *bool* (int)**
Set to 1 to draw the shift over `mid` too. Defaults to 0.

### <a name="existing_lifebar_depleting">Depletion</a>

**mid.freeze = *bool* (int)**
Set to 0 so `mid` keeps depleting during hits and combos. Defaults to 1.

**mid.delay = *ticks* (int)**
Wait before `mid` starts depleting. Defaults to 30.

**mid.mult = *mult* (float)**
Speed of `mid` relative to life. Defaults to 1.

**mid.steps = *steps* (float)**
Number of steps `mid` takes to deplete. Defaults to 8.

**pX.scalefill = *bool* (int)**
Set to 1 to deplete the bar by scaling the sprite instead of cropping it. Defaults to 0.

**pX.range.y = *y1*, *y2* (int)**
Vertical range of the bar. Use it instead of `range.x` for a bar that depletes vertically.

### <a name="existing_lifebar_leaderontop">leaderontop</a>

**leaderontop = *bool* (int)**
Set to 1 to draw players 1 and 2 on top of their partners. Defaults to 0.

## <a name="new_match">[Match]</a> (new in Ikemen GO)

Shows the match number, for example in Survival, VS 100 Kumite and Boss Rush.

**pos = *x*, *y* (int)**
Position.

**bg** (element)
Background.

**text** (text element)
`%s` in `text.text` is replaced with the match number.

**enabled.*mode* = *bool* (int)**
See [Game mode switches](#common_enabled).

## <a name="new_mode">[Mode]</a> (new in Ikemen GO)

Shows an element in one game mode only. *mode* is one of the strings returned by the [GameMode](Triggers-(new).md#new_gamemode) trigger.

**_mode_.pos = *x*, *y* (int)**
Position.

**_mode_.bg** (element)
Background.

**_mode_.text** (text element)
Text.

## <a name="existing_name">[Name]</a> (all team variants)

### <a name="existing_name_leaderontop">leaderontop</a>

**leaderontop = *bool* (int)**
Set to 1 to draw players 1 and 2 on top of their partners. Defaults to 0.

## <a name="existing_powerbar">[Powerbar]</a> (all team variants)

### <a name="existing_powerbar_value">Power value</a>

**pX.value** (text element)
Shows the power value. `%d` in `pX.value.text` is replaced with power, and `%p` with power as a percentage.

### <a name="existing_powerbar_counter">Counter text</a>

**pX.counter.text = "*text*" (string)**
Text of the power level counter. `%i` is replaced with the power level. M.U.G.E.N hardcodes this text.

### <a name="existing_powerbar_rounding">Rounding</a>

**pX.counter.format.rounding = *amount* (int)**
Power is divided by this for `%i` in `pX.counter.text`. Defaults to 1000.

**pX.value.format.power.rounding = *amount* (int)**
Power is divided by this for `%d` in `pX.value.text`. Defaults to 1.

### <a name="existing_powerbar_bg0"></a><a name="existing_powerbar_front"></a><a name="existing_powerbar_count">Thresholds by power</a>

`bg0`, `front`, `counter` and `value` accept [threshold variants](#common_thresholds) based on power. For example, `p1.front3000.spr` is used from power level 3 (3000), and `p1.counter3000.font` too.
<a name="existing_powerbar_bgX"></a>**Nightly build only:** `bg1` and `bg2` accept them too.

### <a name="existing_powerbar_frontmax">Max variants</a>

The same elements also accept `Max` in place of the number. The variant is used while power is full, for example `p1.frontMax.anim`.

### <a name="existing_powerbar_levelbars">Separate bars per level</a>

**pX.levelbars = *bool* (int)**
Set to 1 to show a separate bar for each power level instead of one bar. Defaults to 0.

### <a name="existing_powerbar_levelsnd">Level sounds per player</a>

`levelX.snd` and `levelmax.snd` accept a `pX.` prefix, to give each player different sounds. Assign a sound that doesn't exist to mute one player.

### <a name="existing_powerbar_shift">Shift</a>

**pX.shift** (element)
Drawn over `front`, and fades in as power changes, so the bar gradually changes to this sprite or animation.

**mid.shift = *bool* (int)**
Set to 1 to draw the shift over `mid` too. Defaults to 0.

### <a name="existing_powerbar_leaderontop">leaderontop</a>

**leaderontop = *bool* (int)**
Set to 1 to draw players 1 and 2 on top of their partners. Defaults to 0.

## <a name="existing_round">[Round]</a>

### <a name="existing_round_single"></a><a name="existing_round_final">Single and final round</a>

**round.single** (text element, with snd)
Used instead of `roundX` when the match has only one round.

**round.final** (text element, with snd)
Used instead of `roundX` in the final round. A round is final when even a draw would end the match, so it depends on the maximum draw games setting.

```ini
round.single.offset = 640, 480
round.single.font = 1, 0, 0
round.single.text = "Get ready!"
round.single.displaytime = 60
round.single.snd = 0, 11
```

### <a name="existing_round_defaultsound">Default round sound</a>

`round.default.snd` plays when no `roundX.snd` matches the current round. It has no effect in M.U.G.E.N.

### <a name="existing_bg_top_layers_roundanims">Background and top layers</a>

`round.default`, `round.final`, `fight`, `ko`, `dko`, `to`, `draw`, `win`, `win2`, `win3` and `win4` accept extra layers:

**_element_.bg0 to _element_.bg31** (element)
Drawn under the element. `layerno` works, so a layer can go behind or in front of the players.

**_element_.top** (element)
Drawn above the element.

These layers have no `displaytime`. They disappear with their element, or when the fight is called.
Drawing order, using `fight` as an example: `fight.bg0` ... `fight.bg31`, `fight`, `fight.top`. For `round.default`, `roundX` is drawn between `round.default` and `round.default.top`.

### <a name="existing_round_callfight">Time before the fight starts</a>

**callfight.time = *ticks* (int)**
Time between the round announcement and the fight call. Defaults to 60, which M.U.G.E.N hardcodes.

### <a name="existing_round_slowdown">KO slowdown</a>

**slow.speed = *speed* (float)**
Game speed during the KO slowdown. Defaults to 0.25.

**slow.fadetime = *ticks* (int)**
Time at the end of `slow.time` during which speed returns to normal. Defaults to 75% of `slow.time`.

```ini
; 15 ticks at 25% speed, then 45 ticks back to normal
slow.time = 60
slow.speed = 0.25
slow.fadetime = 45
```

### <a name="existing_round_fade"></a><a name="existing_round_fadeanim">Fades</a>

**fadein.time = *ticks* (int)**
Fade at round start. Defaults to 30.

**fadeout.time = *ticks* (int)**
Fade at round end. Defaults to 30. Extends `over.time` if longer.

**fadein.col, fadeout.col = *r*, *g*, *b* (int)**
Fade color. Defaults to 0, 0, 0.

**fadein.anim, fadeout.anim = *anim* (int)**
Animation played instead of the plain fade.

**fadein.snd, fadeout.snd = *group*, *index* (int)**
Sound played when the fade starts.

**shutter.time = *ticks* (int)**
Fade when the intro is skipped. Defaults to 15. The whole effect lasts twice as long.

**shutter.col = *r*, *g*, *b* (int)**
Color of that fade. Defaults to 0, 0, 0.

### <a name="existing_round_dko_time">Time Over and Double KO timing</a>

`DKO.time`, `DKO.sndtime`, `TO.time` and `TO.sndtime` set the timing of these announcements separately. Otherwise they use `KO.time` and `KO.sndtime`.

### <a name="existing_round_dko_showdraw">DKO.showdraw</a>

**DKO.showdraw = *bool* (int)**
Set to 1 to also show the draw announcement after a Double KO.

### <a name="existing_round_forcewintime">Win pose timeout</a>

**over.forcewintime = *ticks* (int)**
After a round ends, players are sent to their win or lose states after this time, even if they are stuck. Defaults to 900, which M.U.G.E.N hardcodes.

### <a name="existing_round_winsize"></a><a name="existing_round_winside"></a><a name="existing_round_winsound">Win announcements</a>

`win3` is used for teams of 3 players, and `win4` for 4 or more. Without them, `win2` is used.
`win`, `win2`, `win3` and `win4` accept a `p1.` or `p2.` prefix, to show something different for each team side.
`win`, `win2`, `win3`, `win4` and `draw` play `snd`, if set.

### <a name="ai.win"></a><a name="ai.lose">AI win and lose</a>

**ai.win** (text element, with snd)
Used instead of `win` when a CPU-controlled side wins.

**ai.lose** (text element, with snd)
Used instead of `win` when a player beats a CPU-controlled side.

Both accept the same `2`, `3` and `4` suffixes, `p1.`/`p2.` prefixes and extra layers as `win`.

```ini
ai.win.time = 60
ai.win.offset = 160, 70
ai.win.font = 4, 0
ai.win.text = "You Lose!"
ai.win.displaytime = 540
ai.win.snd = 3, 1
```

### <a name="existing_round_wintype">Win types</a>

Each win type can show its own announcement. Write `p1.` or `p2.` (the winning side), then the win type, then the parameter.

| Win type | When |
|---|---|
| `n` | Normal attack |
| `s` | Special attack |
| `h` | Hyper attack |
| `c` | Chip damage (defeated while guarding) |
| `t` | Time Over |
| `throw` | Normal throw |
| `suicide` | Suicide |
| `teammate` | Defeated by a teammate |
| `perfect` | Won without taking damage |
| `clutch` | Won with life below `clutch.threshold` |

`perfect` and `clutch` can happen together with another type. The other types are mutually exclusive.

Parameters for each win type:
- `pos`: position
- `bg`: element
- `text`: text element
- `time`: ticks after the KO before it is shown
- `displaytime`: how long it is shown
- `snd`, `sndtime`: sound, and ticks after the KO before it plays

```ini
p1.perfect.pos = 0, 0
p1.perfect.bg.offset = 60, 170
p1.perfect.bg.anim = 80
p1.perfect.text.offset = 60, 170
p1.perfect.text.font = 1, 0
p1.perfect.text.text = "Perfect!"
p1.perfect.time = 100
p1.perfect.displaytime = 200
p1.perfect.snd = 1, 0
p1.perfect.sndtime = 100
```

### <a name="new_clutch_threshold">clutch.threshold</a>

**clutch.threshold = *percent* (int)**
Life percentage below which a win counts as `clutch`. Defaults to 10.

## <a name="new_score">[Score]</a> (new in Ikemen GO)

Shows the score, for example in Arcade and Score Challenge.

**pX.pos = *x*, *y* (int)**
Position.

**pX.bg** (element)
Background.

**pX.text** (text element)
`%s` in `pX.text.text` is replaced with the score.

**format.integer.pad = *digits* (int)**
Pads the score with leading zeros to this many digits.

**format.integer.separator = "*symbol*" (string)**
Thousands separator. None by default.

**format.decimal.places = *places* (int)**
Number of decimal places shown. 0 hides the decimal point, even when the score has decimals.

**format.decimal.separator = "*symbol*" (string)**
Decimal separator.

**pX.enabled.*mode* = *bool* (int)**
See [Game mode switches](#common_enabled).

## <a name="new_stunbar">[Stunbar]</a> (new in Ikemen GO)

Shows stun (dizzy) points when Dizzy is enabled in the options. Takes the same parameters as `[Lifebar]`, plus:

**pX.invertfill = *bool* (int)**
Set to 1 to reverse the fill: empty when stun points are full, full when they are 0. Defaults to 0. Up to Ikemen GO 0.99, the bar always worked as if this were 1.

```ini
[Stunbar]
p1.pos = 390, 61
p1.range.x = -6, -120
p1.bg0.anim = 90
p1.bg0.offset = -6, 5
p1.bg1.spr = 91, 0
p1.front.spr = 93, 0
p1.front.offset = -6, 5
p1.warn.range = 0, 0
p1.warn.spr = 96, 0
p1.warn.palfx.sinadd = 128, 128, 128, 10
p1.warn.offset = -63, 2
```

## <a name="existing_time">[Time]</a>

### <a name="existing_time_fonts">Fonts by time</a>

`counter` accepts [threshold variants](#common_thresholds) based on the remaining round time in seconds. For example, `counter10.font` is used while 10 seconds or more remain.

## <a name="new_timer">[Timer]</a> (new in Ikemen GO)

Shows elapsed time, for example in Time Attack and Time Challenge.

**pos = *x*, *y* (int)**
Position.

**bg** (element)
Background.

**text** (text element)
In `text.text`, `%m` is replaced with minutes, `%s` with seconds and `%x` with milliseconds.

**enabled.*mode* = *bool* (int)**
See [Game mode switches](#common_enabled).

## <a name="new_wincount">[WinCount]</a> (new in Ikemen GO)

Shows the number of wins, for example in Versus modes.

**pX.pos = *x*, *y* (int)**
Position.

**pX.bg** (element)
Background.

**pX.text** (text element)
`%s` in `pX.text.text` is replaced with the win count.

**pX.enabled.*mode* = *bool* (int)**
See [Game mode switches](#common_enabled).

## <a name="existing_winicon">[WinIcon]</a>

### <a name="existing_winicon_counter">Counter text</a>

**pX.counter.text = "*text*" (string)**
Text shown once the win count goes over `useiconupto`. `%i` is replaced with the win count. M.U.G.E.N hardcodes this text.

### <a name="new_winicon_clutch">Clutch icon</a>

**pX.clutch** (element)
Icon drawn over the win icon of a `clutch` win.

```ini
p1.clutch.spr = 108, 0
p1.clutch.scale = 0.5, 0.5
```

# <a name="variants">Team mode variants</a>

Face, lifebar, name, powerbar, guardbar and stunbar layouts can differ by team mode and team size. Each section takes the same parameters as the base section in the first column.

| Base section | Simul | Simul, 3 players | Simul, 4+ players | Tag | Tag, 3 players | Tag, 4+ players | Turns |
|---|---|---|---|---|---|---|---|
| `[Face]` | `[Simul Face]` | <a name="new_simul3pface"></a>`[Simul_3P Face]` | <a name="new_simul4pface"></a>`[Simul_4P Face]` | <a name="new_tagface"></a>`[Tag Face]` | <a name="new_tag3pface"></a>`[Tag_3P Face]` | <a name="new_tag4pface"></a>`[Tag_4P Face]` | `[Turns Face]` |
| `[Lifebar]` | `[Simul Lifebar]` | <a name="new_simul3plifebar"></a>`[Simul_3P Lifebar]` | <a name="new_simul4plifebar"></a>`[Simul_4P Lifebar]` | <a name="new_taglifebar"></a>`[Tag Lifebar]` | <a name="new_tag3plifebar"></a>`[Tag_3P Lifebar]` | <a name="new_tag4plifebar"></a>`[Tag_4P Lifebar]` | `[Turns Lifebar]` |
| `[Name]` | `[Simul Name]` | <a name="new_simul3pname"></a>`[Simul_3P Name]` | <a name="new_simul4pname"></a>`[Simul_4P Name]` | <a name="new_tagname"></a>`[Tag Name]` | <a name="new_tag3pname"></a>`[Tag_3P Name]` | <a name="new_tag4pname"></a>`[Tag_4P Name]` | `[Turns Name]` |
| `[Powerbar]` | <a name="new_simulpowerbar"></a>`[Simul Powerbar]` | <a name="new_simul3ppowerbar"></a>`[Simul_3P Powerbar]` | <a name="new_simul4ppowerbar"></a>`[Simul_4P Powerbar]` | <a name="new_tagpowerbar"></a>`[Tag Powerbar]` | <a name="new_tag3ppowerbar"></a>`[Tag_3P Powerbar]` | <a name="new_tag4ppowerbar"></a>`[Tag_4P Powerbar]` | <a name="new_turnspowerbar"></a>`[Turns Powerbar]` |
| `[Guardbar]` | <a name="new_simulguardbar"></a>`[Simul Guardbar]` | <a name="new_simul3pguardbar"></a>`[Simul_3P Guardbar]` | <a name="new_simul4pguardbar"></a>`[Simul_4P Guardbar]` | <a name="new_tagguardbar"></a>`[Tag Guardbar]` | <a name="new_tag3pguardbar"></a>`[Tag_3P Guardbar]` | <a name="new_tag4pguardbar"></a>`[Tag_4P Guardbar]` | <a name="new_turnsguardbar"></a>`[Turns Guardbar]` |
| `[Stunbar]` | <a name="new_simulstunbar"></a>`[Simul Stunbar]` | <a name="new_simul3pstunbar"></a>`[Simul_3P Stunbar]` | <a name="new_simul4pstunbar"></a>`[Simul_4P Stunbar]` | <a name="new_tagstunbar"></a>`[Tag Stunbar]` | <a name="new_tag3pstunbar"></a>`[Tag_3P Stunbar]` | <a name="new_tag4pstunbar"></a>`[Tag_4P Stunbar]` | <a name="new_turnsstunbar"></a>`[Turns Stunbar]` |

When a section is missing, another one is used in its place:
- A 3-player or 4+-player section falls back to the section of the same mode, for example `[Tag_3P Name]` to `[Tag Name]`.
- `[Tag Face]`, `[Tag Lifebar]` and `[Tag Name]` fall back to the Simul section.
- Simul, Tag and Turns powerbar, guardbar and stunbar sections fall back to the base section.

## <a name="existing_simulface"></a><a name="existing_simulface_8"></a><a name="existing_simulname"></a><a name="existing_simulname_8">[Simul Face] and [Simul Name]</a>

Accept `p5` to `p8`, for up to 8 players.

## <a name="existing_turnsface">[Turns Face]</a>

### <a name="existing_turnsface_teammates">Teammate faces</a>

**pX.teammate.ko.hide = *bool* (int)**
Set to 1 to hide the portraits of defeated teammates. Defaults to 0.

### <a name="existing_turnsface_palshare">Teammate palette share</a>

**pX.teammate.face.palshare = *bool* (int)**
Set to 0 to stop teammate portraits from using their character's palette. Defaults to 1.

## <a name="existing_turnsname">[Turns Name]</a>

### <a name="existing_turnsname_teammates">Teammate names</a>

Names of defeated teammates are not shown.

**pX.teammate.pos = *x*, *y* (int)**
Position.

**pX.teammate.bg** (element)
Background.

**pX.teammate.name** (text element)
Teammate name.

**pX.teammate.spacing = *x*, *y* (int)**
Distance between teammate names.

**pX.teammate.ko.hide = *bool* (int)**
Set to 1 to hide the names of defeated teammates. Defaults to 0.
