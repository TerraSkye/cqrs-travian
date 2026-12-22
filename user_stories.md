
# User Stories

## World / Server Admin

**`create_world`**
As a **server administrator**, I want to **create a new game world** with configurable settings (map size, speed multiplier, tribe availability, start date) so that **players can register and begin a new game round**.

*Installation steps (in order):*
1. **Configure server settings** — fill in all parameters below and submit; this writes the server config.
2. **Create database structure** — generates all required tables; takes a moment, wait for the next page.
3. **Generate world tile map** — populates every coordinate on the map with a village layout or oasis tile using the weighted random distribution (seeded); can take significant time for large maps.
4. **Create Multihunter account** — sets the password for the built-in game-master account used in the admin panel.
5. **Populate oasis animals** — spawns nature troops into every unoccupied oasis tile according to difficulty tier.
6. **Done** — install folder is renamed/removed; the server is live.

*Server settings:*

| Parameter | Default | Description |
|-----------|---------|-------------|
| `server_name` | `TravianZ` | Display name of the server shown to players |
| `timezone` | — | Server clock timezone (Africa, America, Antarctica, Arctic, Asia, Atlantic, Australia, Europe/Bucharest, Europe/London, Indian, Pacific) |
| `start_date` | today | Date registration opens and gameplay begins (`mm/dd/yyyy`) |
| `start_time` | now | Time the server starts (`HH:mm`) |
| `speed` | `1` | Overall server speed — scales resource production and all build/train timers (1 = normal, 3 = 3× speed, etc.) |
| `incspeed` | `1` | Troop movement speed multiplier, independent of production speed |
| `evasionspeed` | `1` | Evasion movement speed multiplier |
| `tradercap` | `1` | Merchant carry capacity multiplier (1 = standard capacity) |
| `crannycap` | `1` | Cranny resource protection multiplier |
| `trappercap` | `1` | Trapper capacity multiplier |
| `storage_multiplier` | `1` | Warehouse and granary base capacity multiplier |
| `wmax` | `100` | World radius in tiles; total tiles = `(2×wmax + 1)²`. Options: 10, 25, 50, 100, 150, 200, 250, 300, 350, 400 |
| `reg_open` | `True` | Whether new player registration is open (`True` / `False`) |
| `lang` | `en` | Server language (`en` = English, `es` = Spanish) |
| `beginner` | `43200` | Beginner protection duration in seconds (2 h = 7200 → 5 days = 432000; default 12 h) |
| `natars_units` | `100` | Natar NPC unit strength as a percentage of normal (100 = standard, 200 = twice as strong) |
| `nature_regtime` | `43200` | How often nature troops regenerate in unoccupied oases, in seconds (8 h – 24 h; default 12 h) |
| `village_expand` | `1` | Culture point cost curve for new villages: `1` = slow (more CP per village), `0` = fast |
| `demolish` | `10` | Main Building level required before a building can be demolished (5, 10, 15, or 20) |
| `ts_threshold` | `20` | Tournament square minimum distance threshold |
| `great_wks` | `False` | Enable the Great Workshop building (`True` / `False`) |
| `ww` | `False` | Enable Wonder of the World endgame and WW statistics (`True` / `False`) |
| `show_natars` | `False` | Include Natar villages in the statistics/ranking page (`True` / `False`) |
| `peace` | `0` | Special peace event: `0` = none, `1` = normal, `2` = Christmas, `3` = New Year, `4` = Easter |

*Plus / premium settings:*

| Parameter | Default | Description |
|-----------|---------|-------------|
| `plus_time` | 7 days | How long a purchased Plus account activation lasts (12 h – 7 days) |
| `plus_production` | 7 days | Duration of the +25% production bonus granted with Plus (12 h – 7 days) |
| `medalinterval` | 7 days | How often medals are recalculated and awarded (`none` or 1–7 days) |

*Quest / registration settings:*

| Parameter | Default | Description |
|-----------|---------|-------------|
| `quest` | `True` | Enable in-game quests (`True` / `False`) |
| `qtype` | `25` | Quest set: `25` = Official Travian quests, `37` = TravianZ Extended quests |
| `activate` | `False` | Require email verification before an account is active (`True` / `False`) |

*Admin account:*

| Parameter | Description |
|-----------|-------------|
| `aname` | Username of the administrator account |
| `aemail` | Admin email address |
| `admin_rank` | Whether the admin account appears in public statistics (`True` / `False`) |

*Logging (all default off):*

`log_build`, `log_tech`, `log_login`, `log_gold_fin`, `log_admin`, `log_war`, `log_market`, `log_illegal` — enable per category to record actions to the database log tables.

**`end_world`**
As a **server administrator**, I want to **reset and end the current game world** so that **all player data is wiped and the server is ready for a fresh round**.

**`spawn_world_npcs`**
As a **server administrator**, I want to **populate the world map with Natar NPC villages** at game start and at scheduled intervals so that **players have neutral targets to raid and regions of the map feel inhabited from the beginning**.

---

## User Account

**`create_user_account`**
As a **prospective player**, I want to **register an account** by providing a username, password, email address, tribe preference, and starting quadrant so that **I can participate in the game world**.

*UI parameters:*

| Field | HTML name | Type | Allowed values / constraints |
|-------|-----------|------|------------------------------|
| Username | `name` | text | max 30 chars; required |
| Email | `email` | text | required |
| Password | `pw` | password | max 100 chars; required |
| Tribe | `vid` | radio | `1` = Roman, `2` = Teuton, `3` = Gaul; required |
| Starting sector | `kid` | radio | `0` = Random (default), `1` = NW (−\|+), `2` = NE (+\|+), `3` = SW (−\|−), `4` = SE (+\|−) |
| Rules acceptance | `agb` | checkbox | value `1`; must be checked |
| Referral / invited-by | `invited` | hidden | optional; pre-filled from `?uid=` query param |
| Form token | `ft` | hidden | fixed value `a1` |

*Business rules:*

- **Username** must not be empty; minimum length is 3 characters (`USRNM_MIN_LENGTH`).
- **Username characters**: when `USRNM_SPECIAL` is `false`, only `[0-9A-Za-z]` are allowed; when `true` (default), any character is allowed except `:`, `,`, `.`, space, and control/whitespace characters.
- **Username uniqueness**: checked against both the active users table and the pending-activation table — the same name cannot exist in either.
- **Password** must not be empty; minimum length is 4 characters (`PW_MIN_LENGTH`); the password must not be identical to the username.
- **Email** must not be empty; must match the pattern `^[a-z0-9]+([_\.\-][a-z0-9]+)*@([a-z0-9]+([\.\-][a-z0-9]+)*)+\.[a-z]{2,}$` (case-insensitive); must be unique across both the active users table and the pending-activation table.
- **Tribe** must be supplied (`vid` present in POST).
- **Rules acceptance** (`agb`) must be present in POST (checkbox ticked).
- If any validation error is raised, all errors and the submitted values are stored in session and the player is redirected back to the registration form.
- **`AUTH_EMAIL` off (default)**: on successful validation, the account is created immediately in the `users` table with `act` cleared, `invited` recorded, and `access` set to `USER` (2); the player is redirected to the login page.
- **`AUTH_EMAIL` on**: a 10-char activation code and a 5-char URL token are generated; the record is inserted into the pending `activate` table; an activation email is dispatched; the player is redirected to `activate.php?id=<uid>&q=<token>`. The account is only promoted to the `users` table after the email link is confirmed and the world's start date/time has passed.
- **Starting sector**: if `kid = 0` (random), the sector is resolved to 1–4 at base-generation time. Placement respects a time-based radius: within the first 10 game-days tiles are chosen near the centre; radius expands in 10-day bands until day 30, after which the full map is eligible.
- Password is stored as an MD5 hash (legacy behaviour of the PHP source).
- Beginner protection expiry (`PROTECTION` seconds from now, configurable) is written to the account record at registration time.

*Side-effects on success:*

- A row is inserted into `users` with hashed password, tribe, access level `USER` (2), protection expiry, and registration/update timestamps.
- The `invited` field is set on the user record if a referral UID was supplied.
- An unoccupied world tile of `fieldtype = 3` in the chosen sector is selected at random and marked `occupied = 1` in `wdata`.
- A village record is inserted into `vdata` with name `<username>'s village`, `capital = 1`, population `2`, culture points `1`, and 750 of each resource (wood, clay, iron, crop) up to `STORAGE_BASE` capacity.
- Resource fields are inserted into `fdata` using the layout type assigned to the world tile (`addResourceFields`), covering 18 resource slots plus the main building slot (f26 = level 1, type 15).
- A unit-count row is inserted into `units` for the village (all counts zero).
- A technology-research row is inserted into `tdata` for the village.
- An alliance-building-technology row is inserted into `abdata` for the village.
- A welcome in-game message is sent from the system to the player (subject "Useful tips & information"), personalised with their username, server start date/time, current player count, alliance count, server name, and beginner protection hours.

*Events emitted:*

- **`UserAccountCreated`** — account record persisted in the `users` table (`AUTH_EMAIL` off path).
- **`UserAccountVerificationTokenCreated`** — pending registration inserted into the `activate` table with the two-part token (`AUTH_EMAIL` on path).
- **`VillageCreated`** — starting village placed on the map with initial resources, resource fields, units, and tech rows.
- **`HeroCreated`** — hero record initialised for the new account.

**`create_verification_token`**
As the **game system**, I want to **generate a two-part email verification token** when a player registers (when email auth is enabled) so that **the player's email address can be confirmed before the account is activated**.

*Two tokens generated: a 10-char code sent by email and a 5-char code embedded in the activation URL. Both must match to activate.*

**`verify_user_account`**
As a **newly registered player**, I want to **activate my account** using the link sent to my email so that **my account is created, my starting village is set up, and I can begin playing** — activation is only possible after the world's start date.

*UI parameters:*
The activation email contains a direct link of the form `activate.php?code=<act>` where `<act>` is the 10-character token stored in the `activate` table. The browser follows the link; the player provides nothing manually. A shorter 5-character `act2` token is embedded in the page URL shown immediately after registration (`activate.php?id=<uid>&q=<act2>`) and can be used to cancel the pending registration before it is activated.

*Business rules:*
- Activation is gated on server time: the request is silently ignored if the current date is before `START_DATE`, or if the date matches but the current time is before `START_TIME`.
- The submitted `act` token (10 chars, from the email link) is looked up in the `activate` table. No match → redirect to error page (`?e=3`).
- Only the `act` token is checked during activation; `act2` is used separately to let the player cancel the pending registration before the server opens.
- The pending row is consumed exactly once: `register()` creates the permanent user record and `unreg()` deletes the pending row, preventing double activation.
- If `AUTH_EMAIL` is disabled server-wide, the account is created immediately at signup and this step is skipped entirely.

*Side-effects on success:*
1. **User record created** — inserted into `users` with username, MD5 password, email, tribe, `access = USER`, and beginner-protection expiry `now + PROTECTION` seconds.
2. **Pending registration deleted** — row removed from the `activate` table.
3. **Spawn location selected** — `generateBase()` picks a random unoccupied `fieldtype = 3` tile in the chosen quadrant. Search radius grows with server age: days 0–10 → ring 1–20, days 10–20 → 20–40, days 20–30 → 40–80, days 30+ → 80–`WORLD_MAX`. If no tile is found the ring automatically widens to the next bracket.
4. **Tile marked occupied** — `occupied = 1` set on the world tile.
5. **Village record created** — `addVillage()` creates the starting village: name `"<username>'s village"`, 750 of each resource, `maxstore = maxcrop = STORAGE_BASE`, `capital = 1`, `pop = 2`.
6. **Resource fields seeded** — `addResourceFields()` writes the tile's field-type layout (wood/clay/iron/crop slots) into `fdata`.
7. **Units and tech initialised** — `addUnits()`, `addTech()`, `addABTech()` insert empty rows; all counts start at zero.
8. **Welcome message sent** — in-game welcome message delivered to the player.

*Events emitted:*
- `UserAccountVerifiedEvent` — pending registration confirmed, permanent user record created.
- `VillageCreatedEvent` — starting village placed, seeded, and marked on the map.
- `HeroCreatedEvent` — hero record initialised for the new account.

**`delete_player`**
As a **player**, I want to **request account deletion** by confirming with my password so that **my account and all associated data are permanently removed after a 72-hour grace period**, during which I can cancel the deletion.

**`change_password`**
As a **player**, I want to **change my account password** from my profile so that **I can maintain the security of my account**.

---

## World Entry

**`join_world`**
As a **newly activated player**, I want to **be placed on the game map** in a starting village when my account is activated so that **I can begin playing in the world**.

*The starting position is chosen based on the world's age: early servers place players near the center zones, older servers spread them across the full map. Falls back to a random unoccupied tile if the preferred sector is full.*

**`select_tribe`**
As a **registering player**, I want to **choose my tribe** (Roman, Gaul, or Teuton) during registration so that **my starting units, building characteristics, and play style are determined for the rest of the game** — this choice cannot be changed after account creation.

**`enable_sitting`**
As a **player**, I want to **grant another player sitting access to my account** by entering their username so that **they can manage my villages while I am away** — up to two sitters can be assigned at a time, and a sitter logs in using my username with their own password.

*UI parameters:* `v1` — the username of the player to assign as sitter (text input on the account settings page, `spieler.php?s=3`), submitted as part of the settings form (`ft=p3`).

*Business rules:*
- The submitted username must resolve to an existing, non-banned player account.
- The resolved player ID must not equal the account owner's own ID (cannot sit yourself).
- The resolved player ID must not already occupy either sitter slot (no duplicate assignment).
- If `sit1` is empty the sitter goes into `sit1`, otherwise `sit2` if empty; if both slots are full the request is silently skipped.
- A sitter authenticates by entering the **account owner's username** on the login screen together with the **sitter's own password** — `sitterLogin` looks up `sit1`/`sit2` and compares the sitter's stored password hash.
- Sitting sessions are recorded with `sit = 1` in the `online` table.

*Side-effects on success:* `users.sit1` or `users.sit2` on the owner's row is set to the sitter's numeric user ID.

*Events emitted:* `PlayerSittingEnabledEvent` — aggregate: account owner's player ID; payload: slot assigned (`1` or `2`), sitter's player ID.

**`disable_sitting`**
As a **player or sitter**, I want to **remove sitting access** — either the account owner removing a sitter, or a sitter removing themselves — so that **the trusted access is revoked and the slot is freed**.

*UI parameters:*
- **Owner removes sitter** — `spieler.php?e=3&type=<1|2>&id=<sitter_uid>&a=<checker>&s=<tab>` where `type` selects the slot and `id` is the sitter's user ID.
- **Sitter removes themselves** — `spieler.php?e=2&id=<owner_uid>&a=<checker>&s=<tab>` where `id` is the account owner's user ID.
- `a` is a CSRF checker token in both cases.

*Business rules:*
- For owner removal (`e=3`): the CSRF checker token must match the session checker and `sit<type>` must equal the supplied sitter ID before the update proceeds.
- For sitter self-removal (`e=2`): both `sit1` and `sit2` on the owner row are conditionally cleared if either equals the current session user's ID (`removeMeSit` issues two conditional UPDATEs).
- The checker token is regenerated after either operation.

*Side-effects on success:* `users.sit1` and/or `users.sit2` on the owner's row is set to `0` for the affected slot(s).

*Events emitted:* `PlayerSittingDisabledEvent` — aggregate: account owner's player ID; payload: slot cleared, sitter's player ID, initiator role (`owner` or `sitter`).

---

## Village Lifecycle

**`found_village`**
As a **player**, I want to **found a new village** by sending settlers to an unoccupied tile so that **I can expand my empire with a second (or further) settlement**, which starts with 750 of each resource and a set of empty resource fields matching the tile's layout.

**`rename_village`**
As a **player**, I want to **rename one of my villages** so that **I can give it a meaningful name for my own organisation**.

*UI parameters:*
- `dname{i}` — new name for the i-th village in the player's list (one text field per owned village, `maxlength="30"`); submitted via the player profile form (`POST spieler.php`, `ft=p1`).
- `uid` — the player's own user ID (hidden field, used to verify ownership).

*Business rules:*
- Only the player's own villages appear in the form (`getProfileVillages(uid)`); foreign villages are never editable.
- The new name is trimmed of whitespace before saving.
- Maximum 30 characters (enforced by the HTML `maxlength` attribute).
- Characters outside `[a-zA-Z0-9_\-\s]` are stripped by `preg_replace`; punctuation and non-ASCII are removed silently.
- An empty result after trimming skips the update (`empty()` guard in `setVillageName`).
- No resource or gold cost; no rate limit — a player may rename freely.
- The quest system identifies an unchanged village by comparing the name against the default pattern `"<username>'s village"`.

*Side-effects on success:* `vdata.name` updated for the row identified by the village's `wref`. Player redirected to their profile page.

*Events emitted:* `VillageRenamedEvent`.

**`change_capital`**
As a **player**, I want to **designate a different village as my capital** by building a Palace there so that **I can shift my strategic centre** — a Palace can only exist in one non-capital village at a time, and the old capital loses that status when the new one is confirmed.

**`abandon_village`**
As a **player**, I want to **abandon a village I no longer want** so that **the tile becomes unoccupied again** — abandoning is only possible if the village is not my capital and not my last remaining village.

**`conquer_village`**
As an **attacking player**, I want to **conquer an enemy village** by repeatedly sending chiefs/senators to reduce its loyalty to zero so that **ownership transfers to me** — conquest is blocked if the target is the enemy's capital or last village, and requires sufficient culture points and a Palace or Residence within my conquest limit.

**`destroy_village`**
As an **attacking player**, I want to **destroy an enemy village** by reducing its population to zero through catapult attacks so that **the village is permanently removed from the map** — a capital and a player's last village cannot be destroyed.

---

## Buildings

**`queue_building`**
As a **player**, I want to **queue a building upgrade** by selecting a building slot and paying the required resources so that **the building's level increases after the construction time elapses**.

*Concurrent slots are limited by Main Building level, tribe (Romans get an extra slot), Plus account, and Master Builder (gold). Resources and time are calculated at the point of queuing. Builds can be set to loop automatically.*

**`cancel_building`**
As a **player**, I want to **cancel a queued building job** so that **the slot is freed and my resources are refunded** — no refund is given if the job was started using a Master Builder (gold) slot.

**`complete_building`**
As the **game system**, I want to **automatically complete a building job** when its timer expires so that **the building's level increases and its effects take immediate hold** — this includes updating storage capacity, population, and alliance size limits where applicable.

**`demolish_building`**
As a **player**, I want to **demolish a building** to reduce it by one level so that **I can repurpose the slot for a different building type** — demolition takes half the normal upgrade time, uses a build slot, and gives no resource refund.

**`destroy_building`**
As the **game system**, I want to **damage or destroy a building** when a catapult attack succeeds so that **the target village suffers structural and capacity losses** — the attacker can specify a target building type; walls are targeted separately by rams. A village whose population reaches zero may be fully destroyed.

---

## Troops — Training

**`queue_troops`**
As a **player**, I want to **queue troop training** by selecting a unit type and quantity at the appropriate building (Barracks, Stable, or Workshop) so that **troops are added to my village once training completes** — resources are deducted immediately, training in Great facilities costs 3× resources but trains faster, and the queue is cumulative.

**`complete_troop_training`**
As the **game system**, I want to **automatically add trained troops to a village** as each unit's timer expires so that **the player's army grows without manual intervention** — units complete one by one based on individual training time, and a starvation check runs after each completion.

---

## Troops — Research & Upgrades

**`start_research`**
As a **player**, I want to **research a new troop type at the Academy** so that **I can train that unit in my village** — each troop type has specific Academy level and prerequisite building requirements, and resources are consumed immediately on queuing.

**`complete_research`**
As the **game system**, I want to **automatically unlock a researched troop type** when the research timer expires so that **the player can begin training that unit without any manual action**.

**`start_troop_upgrade`**
As a **player**, I want to **upgrade the weapons or armour of a troop type at the Smithy** so that **that unit's combat stats improve** — each upgrade level requires the troop to be researched first, and the current upgrade level cannot exceed the Smithy's building level.

**`complete_troop_upgrade`**
As the **game system**, I want to **automatically apply a completed troop upgrade** when the timer expires so that **all future and existing units of that type benefit from the improved stats** — weapon and armour upgrades stack incrementally per level.

---

## Troops — Deployment

**`send_troops`**
As a **player**, I want to **send troops to a target tile** with a chosen mission type (attack, raid, scout, reinforce, or settle) so that **the appropriate action is carried out when they arrive** — travel time is determined by the slowest unit in the group and the distance to the target, and can be modified by artefacts.

**`launch_attack`**
As a **player**, I want to **launch an attack or raid on an enemy village or oasis** so that **my troops fight the defenders and, if victorious, plunder resources** — attacks are blocked against players under beginner protection, vacation mode, or admin accounts.

**`resolve_battle`**
As the **game system**, I want to **automatically resolve combat** when attacking troops arrive so that **casualties are calculated for both sides, loot is determined, and the outcome (attacker or defender wins) is recorded** — the formula accounts for unit attack/defence values, wall bonus, morale (population ratio), residence/palace bonus, hero bonuses, and traps.

**`send_reinforcement`**
As a **player**, I want to **send troops to reinforce another village** (my own or an ally's) so that **those troops contribute to that village's defence** — reinforcements remain at the target village until recalled or killed.

**`recall_reinforcement`**
As a **player**, I want to **recall troops I have stationed as reinforcements** so that **they return to my home village** — partial recalls are supported, and return travel time is calculated by the slowest unit being recalled.

**`disband_troops`**
As a **player**, I want to **disband troops I no longer want** so that **their upkeep is freed** — there is no resource refund; troops are simply removed from the village.

---

## Combat Outcomes

**`wall_damaged`**
As the **game system**, I want to **reduce a wall's level when rams deal sufficient damage** during an attack so that **the defender's wall bonus is permanently weakened** — if ram damage exceeds the wall's defence the wall is destroyed outright; otherwise the new level is calculated from a damage formula. Walls are tracked as a separate building field.

**`change_loyalty`**
As the **game system**, I want to **reduce a village's loyalty when a chief or senator attacks** so that **repeated successful attacks can eventually trigger a conquest** — each chief reduces loyalty by a random amount (5–30 depending on tribe and Brewery level). Loyalty regenerates automatically over time based on the Palace or Residence level, capped at 100.

**`trigger_trap`**
As the **game system**, I want to **capture attacking units in traps** when a village with a Trapper building is attacked so that **those units are removed from the attacking force and held prisoner** — available traps are consumed sequentially per unit type until exhausted.

**`release_trap`**
As the **game system**, I want to **destroy the defender's traps when the attacker wins** so that **captured units are freed and the trap count is recalculated** from the surviving attacking and reinforcing troops — the new trap count is one third of the combined surviving forces.

---

## Oasis

**`raid_oasis`**
As a **player**, I want to **raid an oasis** by sending troops to attack it so that **I can plunder its resources** — lootable resources are reduced by the cranny protection of the oasis, and carry capacity depends on the tribe and Trade Office level.

**`conquer_oasis`**
As a **player**, I want to **conquer an oasis** adjacent to my village (within a 7×7 area) so that **my village gains its resource production bonus** — conquest requires a Hero Mansion at the appropriate level (level 10 = 1 oasis, 15 = 2, 20 = 3 max per village), all defending troops must be eliminated first.

**`lose_oasis`**
As the **game system**, I want to **transfer oasis ownership** when an enemy successfully conquers it so that **the previous owner loses the resource bonus and the conqueror gains it**.

**`abandon_oasis`**
As a **player**, I want to **voluntarily release an oasis** I no longer want so that **the slot is freed for a different oasis** — note: no explicit abandon mechanism exists in the current implementation; oases can only be lost through enemy conquest.

**`spawn_oasis_animals`**
As the **game system**, I want to **populate oases with neutral animals** at server start so that **players have targets to raid** — animal count and composition depend on the oasis difficulty level (low: 15–30 troops, medium: 50–70, high: 90–120), with a 25% chance of bonus elite troops.

---

## Resources & Production

**`produce_resources`**
As the **game system**, I want to **continuously produce resources in each village** based on time elapsed since the last update so that **players accumulate wood, clay, iron, and crop passively** — production rate is determined by resource field levels, boosted by production buildings (Sawmill, Brickyard, Foundry, Grain Mill, Bakery), oasis bonuses (+25% per matching oasis), and artefacts; crop is also consumed by population and troop upkeep.

*Trigger:* Lazy evaluation on every page load that instantiates the Village class (`Village.php` constructor). The elapsed time since `vdata.lastupdate` is computed at that moment; no dedicated cron tick drives production. A separate periodic task (`Automation.starvation()`) scans all villages for net-negative crop production on a ~50-second file-lock cycle and marks those villages in `vdata.starv` / `vdata.starvupdate`.

*Production formula:*
All rates are expressed per hour and multiplied by the server `SPEED` constant before being stored.

1. **Base rate** — sum of `bid[type][level]['prod']` for all resource fields of the matching type (field types: 1 = wood, 2 = clay, 3 = iron, 4 = crop). Illustrative `prod` values for a single field: level 0 → 2, level 1 → 5, level 5 → 33, level 10 → 200, level 15 → 800, level 20 → 2000, level 21 (max) → 2450 resources/hour.
2. **Oasis bonus** — each conquered oasis of a matching type contributes +25% of base rate (`base × 0.25 × oasisCount`). Oasis types: 1–2 = wood only, 3 = wood+crop, 4–5 = clay only, 6 = clay+crop, 7–8 = iron only, 9 = iron+crop, 10–11 = crop only, 12 = double-crop (+50%). A village may own up to 3 oases.
3. **Production building bonus** — applied additively on top of base rate as a percentage:
   - Sawmill (building type 5) → wood: +5/10/15/20/25% at levels 1–5.
   - Brickyard (building type 6) → clay: +5/10/15/20/25% at levels 1–5.
   - Iron Foundry (building type 7) → iron: +5/10/15/20/25% at levels 1–5.
   - Grain Mill (building type 8) → crop: +5/10/15/20/25% at levels 1–5.
   - Bakery (building type 9) → crop: +5/10/15/20/25% at levels 1–5; stacks additively with Grain Mill.
   Formula: `boosted = base + base / 100 × buildingBonus`; for crop, both Grain Mill and Bakery percentages are summed before applying.
4. **Plus production bonus** — if the player's per-resource Plus bonus (`users.b1`/`b2`/`b3`/`b4`) has not expired, multiply the full boosted rate by 1.25. Wood, clay, iron, and crop each have an independent bonus expiry.
5. **Net crop** — `netCrop = grossCropProduction - pop - troopUpkeep`. Population cost equals `vdata.pop`. Troop upkeep is the sum of `unitCount × unit['pop']` across all unit types present in the village (garrisoned and reinforcing), plus 6 crop per hero. Artefact type 4 (Unique = −50%, Large = −25%, Normal = −25%) reduces total upkeep before subtraction.
6. **Accumulation** — `delta = rate / 3600 × secondsElapsed`. Applied by `modifyResource()` with add-mode (`mode = 1`).

*Business rules:*
- Production and accumulation run in one atomic step on each page load; `timepast = time() - vdata.lastupdate`.
- Wood, clay, and iron are each capped independently at `vdata.maxstore` (warehouse capacity); crop is capped at `vdata.maxcrop` (granary capacity). Any surplus above the cap is silently discarded.
- Resources never drop below zero during accumulation; if any computed new value would be negative the entire `modifyResource` call is aborted and returns false.
- After accumulation `vdata.lastupdate` is stamped with the current Unix timestamp.
- A second `LoadTown` pass re-reads the updated values from the database so the session reflects the post-accumulation state.
- Starvation detection (run by `Automation`) is independent of accumulation: it checks whether gross crop production is less than `pop + upkeep` and writes `vdata.starv` / `vdata.starvupdate` to signal troop-death processing elsewhere.
- The server-level `SPEED` constant scales all rates linearly; at `SPEED = 3`, a level-10 wood field produces 600 wood/hour instead of 200.

*Side-effects:*
- `vdata.wood`, `vdata.clay`, `vdata.iron`, `vdata.crop` — incremented by the elapsed delta, each capped at the village's storage maximum.
- `vdata.lastupdate` — set to current Unix time after each accumulation.
- `vdata.starv`, `vdata.starvupdate` — written by the starvation automation task when net crop is negative; not touched during normal production accumulation.

*Events emitted:*
- *(none for the production itself)* — the port keeps no production event: `engine/economy.Village` settles the rate up to the tick of each balance-changing event or query, as `vdata.lastupdate` did.
- `ResourcesConsumed` — fired for the crop consumed by population and troop upkeep in the same cycle; payload: village ID, `Amount` delta consumed, `Reason = "upkeep"`.
- *(no overflow event)* — what the storage cap discards is derived: `economy.Village` caps the stock at the warehouse and granary capacity whenever it settles.

**`transfer_resources`**
As a **player**, I want to **send resources from one of my villages to another** using merchants so that **I can balance my economy across settlements** — the number of merchants required depends on the total payload and merchant carry capacity (modified by Trade Office level).

**`receive_resources`**
As the **game system**, I want to **add incoming resources to a village** when the merchant movement completes so that **the transfer is finalised** — resources are capped at the village's warehouse and granary capacity; any excess is silently discarded.

**`resources_overflow`**
As the **game system**, I want to **enforce hard storage caps** on all resource updates so that **a village never holds more than its warehouse and granary allow** — overflow is discarded immediately, whether from production, incoming transfers, or trade.

---

## Trade / Marketplace

**`send_merchants`**
As a **player**, I want to **dispatch merchants carrying resources to another village** so that **I can trade with other players or supply my own villages** — the number of merchants required is determined by the total payload divided by carry capacity (affected by tribe and Trade Office level).

**`merchants_arrive`**
As the **game system**, I want to **deliver incoming merchant resources to the destination village** when the movement timer expires so that **the trade is completed** — resources are capped at the destination's storage limits and any excess is discarded.

**`merchants_return`**
As the **game system**, I want to **return merchants to their home village** after a trade completes so that **they become available for future trades** — in this implementation merchant movements are one-way; merchants are freed on arrival rather than travelling back.

**`create_trade_offer`**
As a **player**, I want to **post a trade offer on the marketplace** specifying what I offer and what I want in return so that **other players can accept it** — the offered resources are locked immediately, the exchange ratio must be between 0.5× and 2×, and offers can be restricted to alliance members only.

**`accept_trade_offer`**
As a **player**, I want to **accept an existing marketplace offer** so that **both parties' resources are exchanged via two simultaneous merchant movements** — I must have sufficient merchants and the requested resources available.

**`cancel_trade_offer`**
As a **player**, I want to **cancel my own marketplace offer** so that **the locked resources are returned to my village and the merchants are freed**.

**`expire_trade_offer`**
As the **game system**, I want to **hide trade offers that a player's merchants cannot reach in time** so that **only reachable offers are shown in the marketplace** — offers with a maximum travel time set are invisible to players who are too far away; the offer remains in the database until cancelled or accepted.

**`npc_trade`**
As a **player**, I want to **instantly rebalance my resources using the NPC trader** for 3 gold so that **I can convert surplus resources into the type I need without waiting for merchants** — requires a Marketplace and is unavailable in Wonder of the World villages.

---

## Espionage

**`spy_mission`**
As a **player**, I want to **send scouts on a spy mission to an enemy village** so that **I can gather intelligence on their troops, buildings, or resources** — espionage is a distinct attack type from raiding or combat, scouts risk being detected and lost, and heroes cannot accompany spy missions.

---

## Hero

**`create_hero`**
As a **player**, I want to **create a hero** by selecting one existing troop type from my village so that **that unit becomes my hero** — each account has exactly one hero, it starts at level 0 with full health and 5 unspent attribute points, and the chosen troop type determines the hero's base combat characteristics.

**`assign_hero_attributes`**
As a **player**, I want to **spend attribute points earned from levelling up** to improve my hero's stats so that **I can specialise my hero for offence, defence, or sustainability** — the five attributes are attack, defence, attack bonus, defence bonus, and regeneration, each capped at 100; players can reset attributes while the hero is level 3 or below.

**`hero_levels_up`**
As the **game system**, I want to **increase my hero's level** when accumulated battle experience reaches the next threshold so that **the hero grows stronger over time** — experience is earned equal to the population value of enemies killed; the hero caps at level 99 and earns 5 attribute points per level-up.

**`hero_health_changed`**
As the **game system**, I want to **update the hero's health** after combat or during passive regeneration so that **the hero's condition is accurately tracked** — combat damage is a percentage of total health; regeneration restores health over time at a rate determined by the regeneration attribute, capped at 100%.

**`hero_dies`**
As the **game system**, I want to **mark a hero as dead** when health reaches zero or combat damage exceeds 90% so that **the hero is removed from the village's fighting force until revived** — a hero can also die from starvation if the village runs out of crop.

**`revive_hero`**
As a **player**, I want to **revive my dead hero** so that **they return to my village at full health after the revive timer expires** — the hero is unavailable for combat during the revival period.

---

## Artifacts

**`spawn_artifact`**
As the **game system**, I want to **place artifacts on the map in specific villages** at the start of a world so that **players have powerful objectives to compete for** — artifacts have a type (1–11), a size (small, great, or unique), and start unclaimed.

**`capture_artifact`**
As a **player**, I want to **capture an artifact** by attacking the village holding it and destroying its Treasury so that **the artifact is transferred to my village** — capture requires my own Treasury to be at the matching level (level 10 for small, level 20 for great/unique), and my account is limited to 3 artifacts total with at most 1 great or unique.

**`activate_artifact`**
As the **game system**, I want to **apply an artifact's effect** as soon as it is captured so that **the holding player benefits (or suffers) from its power** — the Artifact of the Fool changes its effect daily to a random outcome; great and unique fools always produce a beneficial effect.

---

## Alliance

**`create_alliance`**
As a **player**, I want to **found an alliance** by choosing a unique tag and name so that **I can organise cooperation with other players** — the maximum number of members is determined by the founder's Embassy level, and the creator automatically receives all permissions.

**`disband_alliance`**
As the **game system**, I want to **automatically disband an alliance** when its last member leaves so that **empty alliances are cleaned up** — there is no explicit disband command; the alliance is removed when it reaches zero members.

**`send_alliance_invitation`**
As an **alliance member with invite permission**, I want to **invite a player to join my alliance** so that **they can accept and become a member** — a player cannot be invited if they are already in an alliance, and flood protection limits invitations to 5 per minute.

**`accept_alliance_invitation`**
As a **player**, I want to **accept an alliance invitation** so that **I become a member of that alliance** — acceptance is blocked if the alliance is already at full capacity or if I am already in an alliance.

**`decline_alliance_invitation`**
As a **player**, I want to **decline an alliance invitation** so that **the invitation is removed and I remain without an alliance**.

**`kick_alliance_member`**
As an **alliance member with kick permission**, I want to **remove another member from the alliance** so that **they lose access to alliance features** — if the kicked member is the leader, leadership automatically transfers to the next member.

**`leave_alliance`**
As a **player**, I want to **leave my alliance** by confirming with my password so that **I return to being alliance-less** — if I am the leader, leadership transfers to the next member before I leave; if I am the last member the alliance is disbanded.

**`change_alliance_role`**
As an **alliance member with role-assignment permission**, I want to **set another member's rank title and permissions** so that **responsibilities within the alliance are clearly distributed** — the seven permission flags cover actions such as kicking, inviting, diplomacy, forum management, and sending alliance-wide messages.

**`change_alliance_diplomacy`**
As an **alliance member with diplomacy permission**, I want to **propose a diplomatic relation to another alliance** (Confederation, Non-Aggression Pact, or War declaration) so that **the relationship between the two alliances is formally established** — the offer must be accepted by the other alliance to take effect, except for war declarations.

**`update_alliance_description`**
As an **alliance member with description permission**, I want to **update the alliance's public description and internal notice** so that **members and visitors have up-to-date information about the alliance**.

---

## Messaging

**`read_report`**
As a **player**, I want **a report marked read once I open it** so that **the list shows "(new)" only on reports I haven't seen and the header's report icon tells me when one arrived** — each side of a battle reads its own copy; opening a report again changes nothing (`ReportRead`).

**`send_message`**
As a **player**, I want to **send a direct message to another player** so that **we can communicate in-game** — messages support special tags for linking coordinates, reports, players, and alliances; flood protection limits sending to 5 messages per minute.

*UI parameters:*

| Field | HTML name | Type | Constraints |
|-------|-----------|------|-------------|
| Recipient | `an` | text | Player username; `maxlength="20"`; required |
| Subject | `be` | text | `maxlength="35"`; defaults to `"No subject"` if blank |
| Body | `message` | textarea | BBCode editor with bold/italic/underline toolbar; special tag buttons for `[alliance0]`, `[player0]`, `[coor0]`, `[report0]`, resources, smilies, troops; `[message]` and `[/message]` literals are forbidden |
| Form type | `ft` | hidden | Fixed value `m2` |

*Business rules:*

- **Flood protection**: the sender's outbox (`mdata.owner`) is queried for rows within the last 60 seconds; if the count exceeds 5 the send is silently aborted.
- **Recipient resolution**: the recipient field (`an`) is looked up by username to obtain their numeric user ID; if the username does not resolve the message is silently dropped.
- **Empty subject**: a blank subject is coerced to `"No subject"`.
- **Word censor**: when `WORD_CENSOR` is enabled, both subject and body are scanned and matching words replaced with `****` before storage.
- **Special link tags**: the body is wrapped in `[message]…[/message]` internally; occurrences of `[alliance0]`, `[player0]`, `[coor0]`, and `[report0]` are sequentially renumbered (`alliance1`, `alliance2`, …) and the corresponding count columns (`mdata.alliance`, `mdata.player`, `mdata.coor`, `mdata.report`) are stored alongside the message body to support rendering clickable in-game links on read.
- **Alliance broadcast**: if `an` equals `[ally]` the message is dispatched to every member of the sender's alliance (requires `opt7` broadcast permission); this path routes through `sendAMessage` instead of `sendMessage`.
- **Reply prefix**: when replying, the subject is prefixed with `re1:` on the first reply; subsequent replies increment the counter (`re2:`, `re3:`, …).
- **HTML encoding**: subject and body are passed through `htmlspecialchars` and `addslashes` before storage.

*Side-effects on success:*

- One row is inserted into `mdata` with `target` = recipient ID, `owner` = sender ID, `topic`, `message` body, `viewed = 0`, `archived = 0`, `send = 0`, `time` = current Unix timestamp, `deltarget = 0`, `delowner = 0`, and the four link-tag counts (`alliance`, `player`, `coor`, `report`).
- The sender is redirected to their sent box (`nachrichten.php?t=2`).

*Events emitted:*

- `MessageSentEvent` — aggregate: sender player ID; payload: message ID, recipient player ID, subject, link-tag counts (`coor`, `report`, `player`, `alliance`).

**`read_message`**
As a **player**, I want to **open a message in my inbox** so that **I can read its contents** — reading marks the message as viewed.

*UI parameters:*

| Parameter | Source | Description |
|-----------|--------|-------------|
| Message ID | `GET id` | Numeric ID of the message row; no `t` parameter may be present — the combination `?id=<n>` (without `t`) triggers the read view |

*Business rules:*

- The message must exist in the current player's inbox, sent box, or (Plus accounts only) archive to be readable; messages belonging to other players are not loaded.
- The BBCode engine (`BBCode.php`) processes the stored body — it resolves the numbered `[coor]`, `[player]`, `[alliance]`, and `[report]` tags into clickable in-game links using the stored count columns.
- If `mdata.viewed` is `0` at load time, it is immediately set to `1` (`mdata` mode 4: `UPDATE … SET viewed = 1 WHERE id = $id AND target = $session->uid`). The update is scoped to the recipient only, so the sender's copy is unaffected.
- After reading, the reply button (`ft=m1`) re-opens the compose form pre-filled with the original sender as recipient and a `re1:` prefixed subject.

*Side-effects on success:*

- `mdata.viewed` is set to `1` for the matching row, scoped to the current player as recipient.

*Events emitted:*

- `MessageReadEvent` — aggregate: recipient player ID; payload: message ID, sender player ID, timestamp read.

**`delete_message`**
As a **player**, I want to **delete a message** from my inbox or sent box so that **my mailbox stays organised** — a message is only fully removed once both the sender and receiver have deleted it.

*UI parameters:*

| Field | HTML name | Type | Description |
|-------|-----------|------|-------------|
| Message checkboxes | `n1` … `n10` | checkbox | Each holds the `mdata.id` of one message; up to 10 per page |
| Delete button | `delmsg` | image submit | Triggers the delete path; `ft=m3` (inbox), `m4` (sent), or `m5` (archive) |
| Archive button (Plus) | `archive` | image submit | Moves checked messages to archive instead of deleting (`ft=m3`) |
| Restore button (Plus) | `start` | image submit | Moves checked messages out of archive back to inbox (`ft=m3`) |

*Business rules:*

- **Dual-delete requirement**: a message row in `mdata` is never physically deleted from the database. Instead two soft-delete flags are used: `deltarget` (set when the recipient deletes) and `delowner` (set when the sender deletes). The row remains visible to the other party until both flags are set.
- **Inbox deletion** (recipient deletes, `target = session.uid`): `deltarget` is set to `1` and `viewed` is set to `1` (mode 5).
- **Sent-box deletion** (sender deletes, `owner = session.uid`): `delowner` is set to `1` (mode 7).
- **Own-sent-to-self deletion** (sender and recipient are the same player): both `deltarget` and `delowner` are set to `1` and `viewed` is set to `1` in a single update (mode 8).
- **Archiving** (Plus accounts only): `mdata.archived` is set to `1` via `setArchived`; the message moves to the archive tab and is excluded from the normal inbox query (`send = 0 AND archived = 0`).
- **Unarchiving** (Plus accounts only): `mdata.archived` is reset to `0` via `setNorm`; the message returns to the inbox.
- Pagination shows up to 10 messages per page; only checked rows (those with the `n1`–`n10` checkboxes ticked) are processed.
- After deletion, the player is redirected to the inbox root (`nachrichten.php`).

*Side-effects on success:*

- `mdata.deltarget` set to `1` when the recipient deletes (inbox path).
- `mdata.delowner` set to `1` when the sender deletes (sent-box path).
- `mdata.viewed` set to `1` alongside `deltarget` to prevent unread-count inflation.
- When both `deltarget = 1` and `delowner = 1`, the row is effectively invisible to both parties (soft-deleted); it is not physically removed.

*Events emitted:*

- `MessageDeletedEvent` — aggregate: acting player ID; payload: message ID, role of actor (`sender` or `recipient`), whether both parties have now deleted (`fullyDeleted: bool`).

**`send_igm`**
As an **alliance member with broadcast permission**, I want to **send an in-game message to all alliance members at once** so that **I can communicate alliance-wide announcements efficiently** — requires the opt7 (send IGM) permission and alliance membership.

---

## Reports

**`create_report`**
As the **game system**, I want to **automatically generate a report** after a battle, trade, or spy mission so that **the involved players have a record of what happened** — reports are typed (battle, trade, espionage) and stored with all relevant outcome data.

**`read_report`**
As a **player**, I want to **open a report** so that **I can review the details of a past event** — reading marks the report as viewed; alliance members can also view battle and trade reports shared within the alliance.

**`delete_report`**
As a **player**, I want to **delete a report I no longer need** so that **my report list stays manageable** — deleted reports are hidden from the normal view but can be archived instead if a Plus account is active.

---

## Gold / Premium

**`purchase_gold`**
As a **player**, I want to **purchase gold via an external payment processor** so that **I can access premium features and convenience options** — gold is added to my account in packages ranging from 60 to 2000 gold depending on the amount paid.

**`spend_gold`**
As a **player**, I want to **spend gold on premium actions** so that **I can gain advantages in the game** — gold can be used to instantly complete a building (1 gold, requires Gold Club) or finish all constructions in a village at once (2 gold, requires Plus account).

**`activate_plus_account`**
As a **player**, I want to **activate a Plus account** so that **I unlock additional quality-of-life features** — Plus benefits include an extra concurrent building slot, message archiving, notes, and the ability to finish buildings with gold.

**`gold_completion`**
As a **player**, I want to **instantly complete a queued building or all queued buildings using gold** so that **I don't have to wait for construction timers** — single completion costs 1 gold (Gold Club required), finishing all costs 2 gold (Plus required); gold is deducted immediately.

---

## World Wonder

**`claim_world_wonder_village`**
As a **player**, I want to **take ownership of a World Wonder village** so that **I can begin building the Wonder of the World and compete to win the round** — Wonder villages are pre-placed on the map at server setup and must be conquered like any other village.

**`increase_world_wonder_level`**
As a **player**, I want to **upgrade the Wonder of the World building in my Wonder village** so that **I progress toward level 100 and victory** — each level requires resources following the standard building progression, and Natar attack waves are automatically triggered against the village at every 5th level.

**`complete_world_wonder`**
As the **game system**, I want to **declare the owner of the first Wonder of the World to reach level 100 the winner** so that **the round ends with a clear victor** — all active building jobs are cancelled upon completion and the winner page is displayed to all players.

**`destroy_world_wonder`**
As the **game system**, I want to **reduce the Wonder of the World's level by 1** when a Natar attack succeeds so that **the owning player is set back and the round remains competitive** — Natar attacks scale in strength with the Wonder's current level; player attacks cannot target the Wonder directly.