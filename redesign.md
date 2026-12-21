# Kalyria Web Interface Critique & Guided Single-Screen Redesign Plan

## 1. Executive Summary

The terminal edition of *Kalyria: Chronicles of the Long Descent* (`internal/cli/cli.go`) plays like a classic historical strategy game: it introduces one situation at a time, offers a short numbered menu of clear choices, hides inactive subsystems until you ask for them, and walks you cleanly through each year's council, campaigns, battles, and consequences.

The current web interface (`internal/web/static/app.js`, `styles.css`) lost that guided rhythm by **flattening an entire hierarchical menu tree into an enterprise analytics dashboard**. At a standard `1366×768` laptop resolution (and worse at `1100×768`), it bolts a dark header, a 6-card telemetry strip, and a 9-tab navigation sidebar onto the screen, then fills the remaining pane with dense multi-bar cards, 6-dropdown forms, and abbreviated stat strings that collide or run together without separators.

This document presents:
1. **An evidence-based visual and usability critique** from a 22-screen Playwright browser audit across `1366×768` and `1100×768` viewports.
2. **A single-screen, guided redesign inspired by 1980s and 1990s computer strategy games** (*Defender of the Crown*, *King of Dragon Pass*, *Lords of the Realm*, *Castles*, *Santa Paravia*, and *Civilization*'s advisor councils), where:
   - **Every screen fits inside one viewport (`100dvh`, zero page scrolling).**
   - **Status review is strictly separated from policy-setting**, living behind two clean top-bar reference buttons: **`[ Overview ]`** (rolled up into **Economic**, **Civic**, **Military**, and **Religion** top-line cards with optional drill-down detail) and **`[ Map ]`** (single-screen interactive province atlas).
   - **Gameplay proceeds exclusively through guided, progressive-disclosure menus** that walk beginners through setup, the annual council, mid-year battles, and year-end consequences one clear screen at a time.
3. **A concrete implementation plan** mapped directly to `internal/web/` with Playwright viewport-fit regression checks.

---

## 2. Critique of the Current Web Interface (Playwright Audit)

### 2.1 Quantitative Viewport Overflow & Visual Density

Running the live Go web server against headless Chromium at `1366×768` revealed that almost every major view overflows the screen vertically and bombards the player with dozens of simultaneous widgets:

| Screen / View (`1366×768`) | Page Height | Screens Tall | Cards / Boxes | Interactive Controls | Progress / Ratio Bars | Colored Pills & Badges |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| **New Chronicle Setup** | `2,465 px` | **3.21×** | 17 | 19 | 14 | 8 |
| **World Reports Tab** | `1,569 px` | **2.04×** | 14 | 15 | **30** | **35** |
| **Year Consequences Summary** | `1,417 px` | **1.85×** | 8 | 5 | 0 | 9 |
| **Main Page (`Realm Snapshot`)** | `1,267 px` | **1.65×** | 12 | 17 | 16 | 12 |
| **Map of Kalyria Tab** | `1,246 px` | **1.62×** | 6 | 21 | 0 | 18 |
| **Military & Campaigns Tab** | `1,182 px` | **1.54×** | 11 | **35** | 3 | 10 |
| **Battle Command (Tactic Choice)** | `1,072–1,188 px` | **1.40–1.55×** | 9 | 9 | 6 | 11 |
| **Diplomacy & Covert Ops Tab** | `1,118 px` | **1.46×** | 14 | **25** | 1 | **31** |
| **Domestic & Civic Policy Tab** | `1,004 px` | **1.31×** | 15 | **29** | 0 | 10 |

Even the **Map** (`1.62×` screen height) and **Battle Command** (`1.55×` screen height) require vertical scrolling on a normal laptop screen—during a tactical battle, the persistent domestic Vital Strip pushes the player's actual battlefield tactic buttons below the bottom edge of the window.

---

### 2.2 Status Repeated Twice (and Three Times) on the Main Page

On game start or load, the player lands on `Realm Snapshot` beneath a permanently pinned 6-card `Vital Strip`. Because `Vital Strip` stays visible while `Realm Snapshot` renders an expanded dashboard of the exact same state, **nearly every core number appears twice in the same viewport**:

1. **Treasury & Coinage**: Shown in Vital Card 1 (`701 Silver Drachms`, `+186/YR`, `Coin Purity 98%`) and repeated immediately below in the `Civic Output vs Maintenance` card (`Coin Purity ... 98%`, `Last Coin Net: +186/yr`).
2. **Grain Stores & Net Flow**: Shown in Vital Card 2 (`321 / 321k`, `+152.9K/YR`, green progress bar) and repeated directly underneath in `Food & Grain Balance` (`SURPLUS +152.9k/yr`, `Granary Reserve ... 321 / 321k`, identical green progress bar).
3. **Civic Output, Maintenance & Decline Stage**: Shown in Vital Card 3 (`72.2 vs 60.1`, `+12.1`, `Prosperous / Stable`) and repeated in `Civic Output vs Maintenance` (`SURPLUS +12.1`, `Output 72.2`, `Maint. 60.1`, `Stage: Prosperous / Stable`).
4. **Military & Provinces**: Shown in Vital Card 4 (`4 PROV`, `5,573`, `32 ships`, `Sust. ~10,552`) and repeated in the `Realm Snapshot` subtitle (`Controlled Provinces (4)`) and the `Military & Priesthood` card (`Army vs Sustainable ... 5,573 / 10,552`).
5. **Population, Stability & Slave Unrest**: Shown in Vital Card 5 (`21/100`, `Pop 136.8k`, `Slave Unrest 24`) and repeated in `Demographics & Order` (`136.8k total`, `Stability 21 / 100`, `Slave Unrest 24 / 100`).
6. **Priesthood & Temples**: Shown in Vital Card 6 (`SAT 70`, `Temples 54 | Wealth 58`) and repeated in `Military & Priesthood` (`Priesthood Satisfaction ... 70 / 100`, `Temple Network Wealth 58 ... 54 / 100`).
7. **Duplicate Navigation Buttons**: `Realm Snapshot` renders inline buttons (`Open Province Map`, `Compare All Realms`, `Full Chronicle & Ledger`) right next to the permanent left sidebar containing `Map of Kalyria`, `World Reports`, and `6. Chronicle & Ledger`.
8. **Triple Repetition Inside Ministry Tabs**: Switching to `1. Domestic & Civic`, `2. Technology`, or `4. Diplomacy` keeps the 6-card Vital Strip pinned at the top *and* repeats `Estimated Grain Net: +152.9k/yr (Stores 321/321k) • Treasury: 701 Silver Drachms` in the tab header.
9. **Narrow-Screen Collapse (`1100×768`)**: Below ~1,160px width, `.vital-strip`'s `minmax(175px, 1fr)` grid wraps into **two rows of cards**, consuming **over 260px (>34% of vertical screen height)** before any page content or battle prompt even begins.

---

### 2.3 Missing Spaces, Run-On Summaries, and Layout Collisions

Playwright DOM inspection and visual screenshots uncovered specific CSS and template bugs in `app.js` and `styles.css` that jam unrelated labels and summaries together:

1. **Run-On Meter Headers (`meterHTML` in `app.js:65-72`)**:
   `meterHTML` concatenates a bold primary metric label and a muted secondary stat inside the same `<span>` separated only by a single space—with no dash, bullet, or right-alignment:
   ```html
   <span><strong>${esc(label)}</strong>${sub ? ` <span class="section-sub">${esc(sub)}</span>` : ""}</span>
   ```
   In the rendered interface, beginners read these as single garbled phrases:
   - **`Army vs Sustainable Train 90`** (looks like a stat called *"Sustainable Train"* rather than Army Size vs. Sustainable Limit, alongside Army Training 90)
   - **`Fortifications Fleet: 32 ships (32 at home)`** (tacks Naval Fleet onto the Border Fortifications bar)
   - **`Granary Reserve War harvest hit -4%`**
   - **`Coin Purity Last Coin Net: +186/yr`**
   - **`Temple Network Wealth 58`** and **`Temple Network Temple Wealth: 58 (+0.0/yr offerings)`**
   - **`Priesthood Satisfaction College of Halyx Augurs`**
   - **`Priesthood Sat. Inf 38 | Temples 46`**
   - **`Training Doctrine: frontier`** (on the Battle Command screen—reads as *"Training Doctrine"* instead of `Training: 71` and `Doctrine: Frontier`)

2. **Zero-Pixel Flex Collisions in Vital Card Headers (`.vital-label` in `styles.css:163-171`)**:
   `.vital-label` sets `display: flex; justify-content: space-between;` with **no `gap` property**. Playwright bounding-box checks measured **`0px` horizontal gap** between `"MILITARY & TERRITORY"` and `"4 PROV"` at `1366×768`, and **`0px` gap** between `"PRIESTHOOD & FAITH"` and `"SAT 74"` (plus `3.4px` between `"STABILITY & UNREST"` and `"37/100"`) at `1100×768`.

3. **Unspaced Inline Summaries & Jammed Slash/Pipe Notation**:
   - `.stat-mini` (`styles.css:783-795`) places `<span>Label</span><strong>Value</strong>` back-to-back with zero whitespace in the DOM text (`"Pop / Slaves176k (22%)"`, `"Held Prisoners0 mil / 0.0k civ"`, `"Forts / Train53 / 70"`).
   - `.legend-row` packs 3–4 dense technical formulas onto one line with `10px` flex gaps and no visual dividers, producing inscrutable strips like:
     `Capital 66.2 (Waste 14.4)  Stab Mult x0.79  Depletion Overhead +0%`
   - Unit inconsistencies and missing spaces around slashes confuse first-time players:
     - `Stores 321/321k` (omits `k` on the numerator and spaces around `/`, reading like "321 out of 321,000")
     - `Upkeep: 7.5 coin & 2.1k/1,000/yr` (double-slash unit soup on the Military screen—2.1k of *what* per 1,000 of *what*?)
     - `Trade/Sea` and `GRAIN HARVEST / TRADE+SEA`

---

### 2.4 Beginner-Hostile Abbreviations, Internal Jargon, and Raw Enum IDs

Instead of plain historical English, the current UI exposes internal variable shorthand across cards and badges:

| Current UI Text | Why It Confuses Beginners |
| :--- | :--- |
| `SAT 70` / `Priesthood Sat.` / `+12 Sat` | Looks like "Saturday 70" or an unknown acronym instead of **Priesthood Satisfaction**. |
| `Inf 38` | Ambiguous between Infantry and **Priesthood Influence**. |
| `Stab 51` / `+4 Stab` / `Stab Mult x0.79` | Reads literally as the verb "stab" rather than **Public Stability** / **Stability Multiplier**. |
| `Sust. ~10,552` | Never explains what "Sust." means (**Economically Sustainable Army Size**). |
| `Prov max 4,145 / Cap max 6,217 (19% cap)` and `+2 Cap` / `Cap 25.6` | **Three completely different meanings of "Cap" in one UI**: (1) **Capital City** siege militia limit, (2) **Population mobilization cap** percentage, and (3) **Civic Capital** infrastructure! |
| `0 mil / 0.0k civ` | Looks like "0 million" rather than **0 captured soldiers and 0 captured civilians**. |
| `Agr 30.8 \| Craft 12.3 \| Cap 25.6`, `Complex 0.6`, `+0% depl.`, `Assim. Unrest` | Spreadsheet column shorthand for Agrarian Output, Complexity Drag, Resource Depletion Overhead, and Assimilation Unrest. |
| `Heavy / Light / Cav: 1.48 / 0.75 / 0.55` | Exposes raw floating-point combat multipliers on the New Game screen before the player knows how combat works. |
| `None Patronage` | Template concatenation bug (`"${label} Patronage"` -> `"None Patronage"` on the Technology screen). |
| `Playing as The Republic of Orestia with roman doctrine` | Leaks the raw lowercase internal enum ID (`roman`) instead of `"Manipular Citizen-Levy & Engineers (Roman)"`. |

---

### 2.5 Mixing Status Review With Policy Levers & Flattening Sub-Menus

In `internal/cli/cli.go`, complexity is tamed by **progressive disclosure**:
- Choosing `[3] Military` shows a clean 9-item numbered menu. You only see the 5-step campaign planner *after* you choose `[5] Launch Military Campaign`, and you only see officer hiring or doctrine reform *after* you choose `[6]` or `[7]`.
- Choosing `[4] Diplomacy` shows a clean list of the 6 rival realms. Only *after* picking a realm do you see treaty actions, and `Covert Operations` (`[7]`) and `Prisoner Exchange` (`[8]`) remain tucked inside dedicated sub-menus.
- Choosing `[1] Domestic` tucks `Captives & Prisoners` behind `[9]`, rather than displaying an empty prisoner-camp panel with three disabled buttons when you hold zero prisoners.

The current web UI flattened every nested branch of `cli.go` onto simultaneous cards (`35` controls on Military, `29` on Domestic, `25` on Diplomacy) while scattering status inspection across the persistent Vital Strip, `Realm Snapshot`, `World Reports`, and `Chronicle & Ledger`. New players have no guided path through a turn and cannot tell which screens are for **reading status** versus **issuing orders**.

---

## 3. Redesign Philosophy: The 1980s / 1990s Guided Strategy Frame

Classic strategy and ruler-council games of the 1980s and 1990s—such as *Defender of the Crown* (1986), *Sword of Aragon* (1989), *Castles* (1991), *Sid Meier's Civilization* advisor councils (1991/1996), *Lords of the Realm* (1994), *Santa Paravia*, and *King of Dragon Pass* (1999)—had to communicate deep simulations inside a fixed `320×200` or `640×480` screen with **no browser scrollbar**. That constraint produced five timeless design rules that fit *Kalyria* perfectly:

1. **Rule 1 — Fixed Single-Screen Stage (`100dvh`, Zero Page Scroll):**
   The outer game frame locks to `height: 100dvh; overflow: hidden` at target desktop/laptop viewports (`1280×720`, `1366×768`, and up; graceful compact stacking on mobile). If a screen cannot fit comfortably with generous whitespace, it is split into sequential guided steps—never a tall scrolling page.
2. **Rule 2 — Strict Separation of Status Inspection vs. Policy Decisions:**
   - **Reviewing Status** happens exclusively via two persistent top-bar buttons—**`[ Overview ]`** and **`[ Map ]`**—which open clean, **100% read-only** overlays that can be consulted at any moment (even mid-council or mid-battle) and dismissed with `Esc` or `[ Return ]` without losing your place.
   - **Setting Policy & Taking Actions** happens exclusively inside the **Guided Council Menus** on the main stage.
3. **Rule 3 — Rolled-Up Four-Pillar Overview With Optional Detail:**
   Opening **`[ Overview ]`** never dumps 30 meters on screen. It shows **four broad category cards**—**Economic**, **Civic**, **Military**, and **Religion**—each with a plain-English health verdict and 3 top-line status lines. Clicking **`[ View Details ▸ ]`** on any category drills into a well-spaced, plain-English breakdown for that pillar.
4. **Rule 4 — Guided Turn Progression & Progressive Disclosure ("Rule of 5"):**
   Each screen asks **one focused question** with **3 to 6 numbered menu choices** and a clear primary **"Next / Continue →"** button. Multi-parameter actions (like dispatching a campaign, negotiating prisoner ransoms, or launching covert sabotage) unfold as short 2–3 step wizard dialogs just like `cli.go`. Inactive subsystems (e.g., prisoner camps when you hold zero captives) stay out of the way.
5. **Rule 5 — Plain Classical English + Keyboard & Mouse Harmony:**
   Every abbreviation is eliminated. Numbers always carry human units (`321,000 bushels`, `5,573 soldiers`, `701 Silver Drachms`). Number keys `1`–`6` trigger menu choices, `Enter` advances the guided flow, and `Esc` closes overlays or steps back.

---

## 4. Redesigned Information Architecture & Screen-by-Screen Plan

### 4.1 Persistent Game Frame (Outer Shell)

The 6-card Vital Strip and the 235px 9-tab Left Sidebar are **removed completely**. In their place sits a single compact `52px` Top Bar above a centered, parchment-framed Stage (`max-width: 980px`, vertically and horizontally centered inside `calc(100dvh - 52px)`):

```
+--------------------------------------------------------------------------------------------------+
| [■] Republic of Orestia  •  Year 22 of 50 (Spring)     Treasury: 701 Drachms   [Overview] [Map] [≡] |
+--------------------------------------------------------------------------------------------------+
|                                                                                                  |
|           +--------------------------------------------------------------------------+           |
|           |  COUNCIL STEPPER:  1. Domestic ▸ 2. Scholarship ▸ 3. Military ▸ 4. Envoys ▸ 5. Faith |
|           |--------------------------------------------------------------------------|           |
|           |                                                                          |           |
|           |                    SINGLE-SCREEN GUIDED COUNCIL STAGE                    |           |
|           |                 (One advisor / one menu decision at a time)              |           |
|           |                     Fits 100% in 1366x768 & 1280x720                     |           |
|           |                                                                          |           |
|           |--------------------------------------------------------------------------|           |
|           |  [ ← Council Hall ]                            [ Next: Scholarship → ]   |           |
|           +--------------------------------------------------------------------------+           |
|                                                                                                  |
+--------------------------------------------------------------------------------------------------+
```

- **Why no duplicate status?** The Top Bar shows only your identity, the year/season, and your spendable purse (`Treasury`) so you know what you can afford while making menu choices. All realm health analysis lives cleanly inside **`[ Overview ]`**, and geography/foreign borders live inside **`[ Map ]`**.

---

### 4.2 Guided New-Chronicle Flow (4 Single-Screen Steps Instead of a 2,465px Wall)

Instead of rendering 14 dense nation and doctrine cards on one 3.2-screen page, starting a game mirrors `cli.go`'s narrative introduction across four crisp single-screen steps:

1. **Screen 1 — Title Hall**: Classical title banner, short premise line, and three centered menu buttons:
   - `[1] Begin New Chronicle`
   - `[2] Load Saved Chronicle`
   - `[3] Inspect Map of Kalyria`
2. **Screen 2 — Prologue: The Continent of Kalyria**: Brief 1-paragraph introduction to Civic Capital, Maintenance, and the Long Descent alongside a miniature continent preview, plus **`[ Choose Your Civilization → ]`**.
3. **Screen 3 — Choose Your Civilization (Master–Detail Split, Fits 1 Screen)**:
   - **Left column**: 7 compact realm buttons (`League of Thalassos — Merchant Republic`, `Republic of Orestia — Civic Republic`, etc.).
   - **Right panel**: Only the **currently highlighted realm's** dossier—Capital, Currency, Narrative background, and plain-English starting traits (*Population: 176,000 (22% enslaved)* • *Farmland Fertility: Rich* • *Civic Infrastructure: Moderate* • *State Faith: Saronian State Augury*). A discreet `[ Show Exact Starting Numbers ]` toggle satisfies veteran players without overwhelming newcomers.
   - **Footer**: `[ ← Back ]` and **`[ Rule the Republic of Orestia → ]`**.
4. **Screen 4 — Choose Military Tradition (Master–Detail Split, Fits 1 Screen)**:
   - Defaults automatically to the realm's **Native Military Tradition** (marked `Recommended Native Tradition`).
   - **Left column**: 7 doctrine names.
   - **Right panel**: Historical description, qualitative force ratings (*Heavy Infantry: Strong*, *Siegecraft: Exceptional*, *Cavalry: Modest*, *Naval Warfare: Moderate* — replacing raw `1.28 / 1.05 / 0.85` multipliers), clear `+ Strengths` and `− Weaknesses`, and a collapsed `Optional Seed` input.
   - **Footer**: `[ ← Change Civilization ]` and **`[ Begin Year 1 → ]`** (fixing the raw lowercase ID bug so it displays the full doctrine title).

---

### 4.3 The Read-Only `[ Overview ]` Overlay (Four Broad Categories + Detail Drill-Down)

Clicking **`[ Overview ]`** (or pressing `O`) from anywhere in the game opens a **strictly read-only** status screen. **There are zero dropdowns, inputs, or policy buttons anywhere in `Overview`.**

#### Top-Level Overview: Rolled Up Into Four Broad Pillars (2×2 Grid, Fits 1 Screen)

```
+------------------------------------------------------------------------------------------+
|  REALM STATUS OVERVIEW — The Republic of Orestia (Year 22)      [Chronicle Log] [Close ✕] |
|  Read-only status report. Set policies and orders in the Annual Council menus.           |
+--------------------------------------------+---------------------------------------------+
|  ECONOMIC                                  |  CIVIC                                      |
|  Status: [ Strong Food & Coin Surplus ]    |  Status: [ Low Stability — Unrest Risk! ]   |
|  • Treasury: 701 Silver Drachms (+186/yr)  |  • Population: 136,800 total subjects       |
|  • Food Flow: +152,900 bushels/yr surplus  |  • Public Stability: 21 / 100 (Critical)    |
|  • Granaries: 321,000 / 321,000 full       |  • Infrastructure: Prosperous (+12.1 margin)|
|  • Trade & Coin: 1 Trade Pact • 98% Purity |  • Land & Tech: Rich Soil • 4 Tech Levels   |
|                  [ View Economic Detail ▸ ]|                      [ View Civic Detail ▸ ]|
+--------------------------------------------+---------------------------------------------+
|  MILITARY                                  |  RELIGION                                   |
|  Status: [ At War with Ardasha ]           |  Status: [ Priesthood Content ]             |
|  • Standing Army: 5,573 soldiers           |  • State Faith: Saronian State Augury (74%) |
|    (Sustainable limit: ~10,550 soldiers)   |  • Priesthood Mood: Content (70 / 100)      |
|  • Fleet & Forts: 32 Warships • Forts 88   |  • Priestly Influence: Moderate (55 / 100)  |
|  • Readiness: Elite Training (90 / 100)    |  • Sacred Alerts: No pending appeals        |
|                  [ View Military Detail ▸ ]|                   [ View Religion Detail ▸ ]|
+--------------------------------------------+---------------------------------------------+
```

#### Category Detail Drill-Down (Still 100% Read-Only, Single Screen per Pillar)

Clicking **`[ View ... Detail ▸ ]`** switches the overlay to a spacious single-screen breakdown for that category (with `[ ← All 4 Categories ]` and quick pillar tabs `Economic | Civic | Military | Religion | Chronicle`):

- **Economic Detail**:
  - Plain-English **Annual Food Ledger** (Domestic Harvest `+260,300 bushels`, Trade & Fisheries `+24,700 bushels`, Civilian Food Need `-120,400 bushels`, Army Rations `-11,700 bushels`, Prisoner Rations, Net Annual Balance, Granary Capacity, and War Harvest Disruption if active).
  - **Treasury & Currency Health** (Current reserves, last year's coin net, Coinage Purity %, economy monetization %, current market grain import price, and active trade/tribute partners).
- **Civic Detail**:
  - **Civic Production vs. Annual Maintenance** (Agrarian, Craft, Infrastructure, and Trade output vs. Base Infrastructure, Complexity Drag, Military Upkeep, and Resource Depletion Overhead—written out in full words, plus current Decline Stage explanation).
  - **Population & Social Order** (Free Smallholder Farmers, Urban Citizens & Artisans, Enslaved Laborers, Large-Estate land share, Public Stability, Slave Unrest, Assimilation Unrest, and last year's births/deaths).
  - **Ecological Base & Scholarship** (Soil Fertility, Forests & Timber, Non-Renewable Mine Reserves, Frontier Virgin Land, and current levels in Agronomy, Mechanics, Civic Finance, and Philosophy/Medicine).
- **Military Detail**:
  - **Force Breakdown** (Home Garrison vs. Deployed Campaign Troops, Short-Term 4-Year Levies vs. 25-Year Career Veterans, Veteran Combat Bonus, Emergency Home Militia limits for Border Defense vs. Capital Siege, Warships, Border Fortifications, and current Military Doctrine / Reform progress).
  - **Commanders, Active Campaigns & Foreign Diplomatic Standing** (General & Deputy stats, active offensive/incoming marches, and a compact read-only diplomatic status table of rival realms and any held captives).
- **Religion Detail**:
  - **Priesthood & Temple Health** (Priesthood order name, Satisfaction, Influence, Temple Network, Temple Treasury & annual popular offerings, Scholar relationship, Battle Fervor & Seasonal Belief effects).
  - **Faith Composition & Mandates** (Full breakdown of faiths practiced across the population, active Sacred Mandate or Pending Appeal text, and any Priests held captive abroad).
- **Chronicle Log**:
  - Paginated or fixed-height scrollable historical chronicle inside the modal frame so players can read past years' events cleanly.

---

### 4.4 The Read-Only `[ Map ]` Overlay (Single-Screen Atlas & Realm Inspector)

Clicking **`[ Map ]`** (or pressing `M`) opens a single-screen Atlas view that replaces both the scrolling `Map of Kalyria` tab and the 1,569px `World Reports` tab:

- **Left (70% width)**: The parchment SVG map constrained via `max-height: calc(100dvh - 130px); width: 100%;` (`preserveAspectRatio="xMidYMid meet"`), guaranteeing the entire continent and legend chips fit on one screen without scrolling.
- **Right (30% width)**: **Read-Only Realm Intelligence Card**. Clicking any province on the map (or any of the 7 realm chips below it) populates this card with plain-English intelligence on that civilization:
  - Realm name, capital, province count, and stability/decline status (`Prosperous`, `Overextended`, `Maintenance Crisis`, `Collapsed`).
  - Diplomatic relationship with you (`Friendly +15`, `Trade Pact`, `At War`, `4-Year Truce`) and route reachability (`Direct coastal neighbor — 1-year march`).
  - Top-line strength summary (Population, Standing Army, Warships, State Faith, and any wars/alliances).
  - **No diplomatic action buttons live here**—keeping the Map purely informational, with a simple hint: *"Visit Envoys & Diplomacy in the Annual Council to negotiate with Thalassos."*

---

### 4.5 The Guided Gameplay Flow (Step-by-Step Menus)

With status moved cleanly to `[ Overview ]` and `[ Map ]`, gameplay proceeds through a calm, guided sequence of single-screen menus.

#### Phase A: Spring Council Greeting & Agenda (Start of Each Year)

When a new year begins in the capital, the player sees **the Spring Council Greeting**:

1. **Steward's Spring Briefing** (2–4 plain-English sentences at the top of the panel):
   - Reports the year, climate/weather, and **only actionable alerts** (e.g., *"Food stores are healthy, my Consul, but Public Stability has fallen to 21/100—a Civic Festival or lower taxes may avert unrest. We remain at war with the Golden Satrapy of Ardasha."*). If the realm is completely stable, it simply says: *"All ministries report calm and steady order across the provinces."*
2. **The Five Guided Council Doors** (clean numbered rows `[1]`–`[5]`, each displaying a one-line plain-English summary of current standing orders and an alert tag *only* when attention is needed):
   - `[1] Domestic & Economic Stewardship` — *"Moderate taxes • Balanced farms • Maintain infrastructure"*
   - `[2] Scholarship & Inventions` — *"Studying Agronomy (Level 2) • Generous patronage (38 Drachms/yr)"*
   - `[3] Marshal & War Council` — *"5,573 soldiers • 32 warships • Garrisoned at home"*
   - `[4] Envoys & Foreign Affairs` — *"At war with Ardasha • Trade pact with Thalassos"* `[1 Active War]`
   - `[5] High Priest & Temples` — *"Saronian State Augury • Balanced stewardship"*
3. **Guided Progression Footer**:
   - Primary Guided Button: **`[ Walk Through Council (Start at Step 1) → ]`** — steps the player sequentially `1 → 2 → 3 → 4 → 5 → End Year` so beginners never wonder what to check next.
   - Fast-Track Button (for quiet turns): **`[0] Keep Standing Orders & End Year 22 →`**.

*(If the Ruler marched personally with an army and is away from the capital, Spring opens directly in the **Field Camp Tent** instead: showing the Deputy's short letter from the capital and the 3 classic Field Camp orders: `[1] Stay with Army & Command Battles`, `[2] Hand Command to General & Ride Home`, `[3] Recall Entire Campaign Home`.)*

---

#### Phase B: Inside Each Guided Council Stop (Progressive Sub-Menus, Never Form Dumps)

Every Council Stop shares a subtle top stepper (`1. Domestic ▸ 2. Scholarship ▸ 3. Military ▸ 4. Envoys ▸ 5. Religion`) and a consistent bottom bar (`[ ← Previous ]`, `[ Council Hall ]`, **`[ Next Step → ]`**). Instead of rendering 30 controls simultaneously, each stop presents **4–5 clear menu doors** that open focused sub-cards in place:

1. **Stop 1 — Domestic & Economic Stewardship**:
   - Shows a 2-line plain-English summary of projected Food flow, Treasury flow, and Public Stability.
   - **Menu Choices**:
     - `[1] Taxes & Coinage Standard` *(opens focused 2-selector card with live plain-English explanations)*
     - `[2] Land, Infrastructure & Slavery Laws` *(opens focused 3-selector card explaining smallholder vs. estate trade-offs and Voluntary Retrenchment)*
     - `[3] Buy Grain, Improve Farmlands, or Hold Festival` *(opens action card with clear cost & effect buttons: e.g. "Buy 20,000 bushels for 33 Silver Drachms", "Invest in Farmlands & Irrigation — 50 Drachms", "Hold Civic Festival — 55 Drachms & 12,000 bushels")*
     - `[4] War Captives & Foreign Slaves` *(shows `"Capture Policy: Enslave on Capture (No captives currently held)"`; only expands camp/manumission actions when captives or foreign slaves actually exist!)*
   - Footer: `[ ← Council Hall ]` | **`[ Next: Scholarship (2 of 5) → ]`**

2. **Stop 2 — Scholarship & Inventions**:
   - Shows active study field, progress bar, patronage cost, and any slave-economy or priestly modifier in a complete sentence (*"Heavy reliance on enslaved labor slows practical invention by 18%."*).
   - **Menu Choices**:
     - `[1] Choose Field of Study` (`Agronomy`, `Mechanics & Craft`, `Civic & Finance`, `Philosophy & Medicine`, or `Pause State Scholarship`)
     - `[2] Set Annual Patronage` (`No State Funding — 0/yr`, `Modest Patronage — 16/yr`, `Generous Patronage — 38/yr`)
   - Footer: `[ ← Domestic ]` | `[ Council Hall ]` | **`[ Next: War Council (3 of 5) → ]`**

3. **Stop 3 — Marshal & War Council**:
   - Replaces the 35-control Military form with **5 guided doors**:
     - `[1] Muster or Disband Forces` — focused recruitment/shipbuilding card with preset buttons (`+500`, `+1,000`, `+2,000` soldiers; `+1`, `+3`, `+5` warships) and plain-English cost/upkeep preview (*"Recruiting 1,000 soldiers costs 33 Silver Drachms and 5,000 bushels of grain, and adds 7.5 Drachms and 2,100 bushels per year in upkeep."*).
     - `[2] Army Readiness, Forts & Service Terms` — Drill Army, Strengthen Border Fortifications, switch between `4-Year Citizen Levies` and `25-Year Career Soldiers`, or raise Emergency Home Militia when invaded.
     - `[3] Launch a Military Campaign` — **3-Step Campaign Wizard**:
       1. *Pick Target Realm* (lists living realms with march distance, route terrain, enemy army estimate, and truce/alliance warnings; prompts for neutral transit route only if non-adjacent).
       2. *Pick Campaign Objective* (`Border Raid`, `Conquer Border Province`, `Besiege Enemy Capital`, `Coastal Raid`).
       3. *Commit Forces & Commander* (troop slider/presets, warships if needed, and clear choice between sending your General vs. marching personally) → **`[ Dispatch Campaign ]`**.
     - `[4] Active & Incoming Campaigns` *(view march progress or recall an army; highlighted in red if an enemy is marching on you)*.
     - `[5] Commanders & Doctrine Reform` *(commission a new General, appoint a new Deputy, or begin a multi-year Military Doctrine Reform)*.
   - Footer: `[ ← Scholarship ]` | `[ Council Hall ]` | **`[ Next: Envoys (4 of 5) → ]`**

4. **Stop 4 — Envoys & Foreign Affairs**:
   - **Step 4a — Foreign Realms List (1 Screen)**: Clean 6-row table of rival civilizations showing full relation labels (`Friendly (+15)`, `Bitter Rivals (-100) — AT WAR`), active treaties, and captive priest alerts. Click any realm to grant an audience.
   - **Step 4b — Envoy Audience With `<Realm>` (1 Screen)**: Focused diplomatic chamber for that single realm, organized into **three clean sub-doors** rather than one scrolling wall:
     - **Primary Diplomatic Actions** (Send Diplomatic Gifts, Propose Trade Pact, Propose Defensive Alliance, Declare War — or, during war, White Peace outlook explained in plain prose with `Sue for White Peace`, `Offer Peace with Indemnity`, and `Demand Victor's Tribute`).
     - **`[ Prisoner & Priest Ransom ▸ ]`** *(opens dedicated exchange sub-screen; badged prominently whenever captives or priests are held)*.
     - **`[ Covert Operations & Sabotage ▸ ]`** *(opens dedicated 6-operation espionage sub-screen with clear cost, success chance, and exposure risk)*.
   - Footer: `[ ← All Foreign Realms ]` | `[ Council Hall ]` | **`[ Next: Religion (5 of 5) → ]`**

5. **Stop 5 — High Priest & Temples**:
   - Elevates any **Pending Priesthood Appeal** or **Captive Priests Warning** to a primary petition box at the top (`[ Accept Sacred Mandate ]` / `[ Decline Appeal ]`).
   - Below: State Religious Stance selector (`Patronize Temples`, `Balanced Stewardship`, `Restrain Priesthood`) and 4 clear one-per-year sacred actions (`Donate to Temples`, `Sponsor Grand Temple Project`, `Perform Sacred Rites`, `Sponsor Missionaries`, plus `Adopt New State Religion` only when a minority faith reaches ≥30%).
   - Footer: `[ ← Envoys ]` | `[ Council Hall ]` | **`[ End Year 22 & Play Out Consequences → ]`** (prominent gold action button).

---

#### Phase C: Mid-Year Events & Single-Screen Tactical Battles

Once **`End Year`** is pressed, the Year Simulation runs and pauses on focused, single-screen dramatic event cards—now with **100% of vertical screen space dedicated to the event** because the 6-card Vital Strip is gone:

- **Foreign Passage Petition**, **Emergency Militia Call-Up**, **Battlefield Ride-Out Decision**, and **Post-Battle Field Stay Decision** each appear as centered illustrated/bordered dispatch cards with 2–4 crystal-clear buttons.
- **Tactical Battle Command (Fits Comfortably Within `768px` Height)**:
  - **Header**: `Battle Command — Round 1 • Broken Hills` + concise 1–2 line summary of the previous round.
  - **Side-by-Side Force Banners**: `Your Host` vs. `Enemy Host` with properly separated stats (`Soldiers: 2,000` • `Morale: 70/100` • `Training: 71/100` • `Tradition: Frontier Militia` — fixing `"Training Doctrine: frontier"`).
  - **General's Counsel**: Highlighted quote box with your commander's advised tactic.
  - **Compact 2×2 / 2×3 Tactic Grid**: All available tactics visible simultaneously above the fold without scrolling, with `[1]`–`[6]` keyboard shortcuts and an `"Advised"` badge.

---

#### Phase D: Paginated Year-End Chronicle ("The Winter Reckoning")

Instead of dumping 20+ battle logs, domestic alerts, and foreign news items onto a `1,417px` scrolling page, the Year-End Summary walks the player through **up to 3 concise single-screen chapters** (automatically skipping any chapter that had no events):

1. **Chapter 1 — War & Campaign Outcomes** *(shown only if battles or marches touched your realm)*: Headline outcome banner (`Victory on the Plains of Orestia!`), casualties & captives summary, and an optional `[ Inspect Round-by-Round Battle Log ]` toggle so the screen never overflows.
2. **Chapter 2 — Harvest, Treasury & Realm Developments**:
   - **Year-Over-Year Delta Strip** at the top (`Treasury: 701 → 892 (+191)` • `Granaries: 321k → 323k` • `Stability: 21 → 27` • `Army: 5,573 → 4,010`).
   - The 2–6 key domestic/climate/religious developments of the year, color-coded by urgency.
   - Secondary button: `[ Read Foreign News Across Kalyria (5) ]` (in-card tab or Chapter 3) alongside the primary button **`[ Enter Spring Council of Year 23 → ]`**.

---

## 5. Copywriting & Terminology Cleanup ("Before vs. After")

Every stat label and summary must obey three formatting rules:
1. **Never abbreviate domain nouns** (`Satisfaction`, `Influence`, `Stability`, `Provinces`, `Maintenance`, `Sustainable Limit`, `Soldiers`, `Civilians`).
2. **Never place two separate metrics inside one span without an explicit separator (`•` or separate flex columns with `gap: 12px`)**.
3. **Always write clear units on numbers** (`321,000 / 321,000 bushels` or `321k / 321k bushels`, never `321/321k` or `2.1k/1,000/yr`).

| Where It Appears | Current Inscrutable / Cramped Text | Redesigned Plain-English Text |
| :--- | :--- | :--- |
| Overview / Military | `Army vs Sustainable Train 90` `5,573 / 10,552` | **Standing Army:** `5,573 soldiers` *(Sustainable limit: ~10,550)* • **Training:** `90 / 100` |
| Military Readiness | `Fortifications Fleet: 32 ships (32 at home)` `88 / 100` | Two separate lines: **Border Fortifications:** `88 / 100` and **Naval Fleet:** `32 warships (32 at home)` |
| Military Upkeep | `Upkeep: 7.5 coin & 2.1k/1,000/yr` | **Annual Upkeep per 1,000 Soldiers:** `7.5 Silver Drachms and 2,100 bushels of grain` |
| Overview / Religion | `PRIESTHOOD & FAITH` `SAT 70` (0px gap) | **Priesthood Mood:** `Content (70 / 100 Satisfaction)` |
| Religion / Reports | `Priesthood Sat. Inf 38 \| Temples 46` | **Priesthood Satisfaction:** `68 / 100` • **Influence:** `38 / 100` • **Temples:** `46 / 100` |
| Religion Detail | `Temple Network Temple Wealth: 58 (+0.0/yr offerings)` | **Temple Network:** `54 / 100` • **Temple Treasury:** `58 (+0.0/yr from offerings)` |
| Food & Granaries | `Stores 321/321k` and `Granary Reserve War harvest hit -4%` | **Granary Reserves:** `321,000 / 321,000 bushels` *(War disrupts harvest by -4%)* |
| Civic Maintenance | `Capital 66.2 (Waste 14.4) Stab Mult x0.79 Depletion Overhead +0%` | Separate labeled rows in Civic Detail: **Active Infrastructure:** `66.2` *(Ruined: 14.4)* • **Stability Output Modifier:** `×0.79` • **Resource Depletion Penalty:** `+0%` |
| Militia Capacity | `Prov max 4,145 / Cap max 6,217 (19% cap)` | **Emergency Militia Limit:** `Up to 4,145 citizens for province defense` *(6,217 if capital besieged; 19% of local free populace)* |
| Domestic Captives | `Held Prisoners` `0 mil / 0.0k civ` | **Held War Prisoners:** `None` *(or `1,200 soldiers and 3,400 civilians`)* |
| Battle Command | `Training Doctrine: frontier` `71` | **Training:** `71 / 100` • **Tradition:** `Frontier Militia` |
| Technology Setup | `None Patronage` | **No State Patronage** *(0 Silver Drachms/yr)* |
| New Game Footer | `Playing as The Republic of Orestia with roman doctrine` | **Ruling The Republic of Orestia** • **Tradition:** *Manipular Citizen-Levy & Engineers (Roman)* |

---

## 6. Concrete Implementation Plan

### Key Architectural Advantage: Zero Simulation Engine Changes Required

Inspection of `internal/web/server.go`, `internal/web/session.go`, and `internal/web/types.go` confirms that the Go backend **already computes and serves every single rolled-up and detailed field** needed for this redesign in `UIState` (`PlayerSnapshot`, `NationReport`, `PromptPayload`, `SummaryDTO`, `CatalogsDTO`), and already exposes granular REST endpoints for every Council action. Roughly **95% of this redesign lives cleanly in `internal/web/static/` (`index.html`, `styles.css`, `app.js`)**, with only optional minor helper fields in `internal/web/`.

### Phase 1: Single-Screen Layout Frame & Typography System (`styles.css`, `index.html`)
1. Convert `html, body, .app-shell` to a fixed-viewport grid (`height: 100dvh; overflow: hidden; display: grid; grid-template-rows: 52px minmax(0, 1fr);`) with a classic warm-parchment / bronze-bordered 1990s strategy aesthetic.
2. Delete `.vital-strip`, `.sidebar`, and `.workspace`'s 2-column dashboard layout.
3. Build reusable, fixed-fit stage primitives:
   - `.stage-frame` (centered `max-width: 980px`, `max-height: calc(100dvh - 76px)`, header + body + sticky navigation footer).
   - `.menu-choice-list` (tactile numbered menu buttons `[1]`–`[6]` with hover/focus highlights, clear right-hand status summaries, and explicit `gap: 12px` so labels and badges can never collide at `0px`).
   - `.overlay-drawer` (for full-stage read-only `[ Overview ]` and `[ Map ]` modals).
4. Fix `meterHTML` and stat-row templates so primary labels, secondary notes, and numeric values live in distinct flex/grid slots with explicit gaps and `•` dividers—eliminating every concatenated run-on string.

### Phase 2: Read-Only `[ Overview ]` and `[ Map ]` Overlays (`app.js`)
1. Add `state.overlay = null | "overview" | "map" | "system"` independent of `state.councilStep`, so opening `Overview` or `Map` never resets or interrupts the player's current step in the guided turn (or mid-year battle!).
2. Implement **`renderOverviewOverlay(ui)`**:
   - Default `overviewSection = "summary"` renders the 2×2 **Economic / Civic / Military / Religion** top-line status cards with qualitative health verdicts and 3–4 plain-English bullet metrics each.
   - Clicking `[ View ... Detail ▸ ]` switches `overviewSection` to `"economic" | "civic" | "military" | "religion" | "chronicle"`, rendering full-word, properly spaced read-only ledgers with `[ ← All 4 Categories ]`.
   - Enforce **zero form controls or policy mutations** anywhere inside `renderOverviewOverlay`.
3. Implement **`renderMapOverlay(ui)`**:
   - Constrain the SVG map inside a single-screen split pane (`70%` SVG with `max-height: calc(100dvh - 140px)`, `30%` read-only Selected Realm Intelligence Card).
   - Retire the standalone `Realm Snapshot`, `World Reports`, and `Chronicle & Ledger` sidebar tabs completely.

### Phase 3: Guided Setup Wizard & Guided Annual Council State Machine (`app.js`)
1. Refactor `renderTitleScreen` into a 4-step wizard (`title` → `prologue` → `pick_nation` → `pick_doctrine`), using master–detail panels so both Nation and Doctrine selection fit in a single `720px`/`768px` screen with zero scrolling.
2. Refactor `council` phase navigation into a **Guided Council State Machine**:
   - `councilStep`: `"briefing" | "domestic" | "tech" | "military" | "diplomacy" | "religion"`
   - `subMenu`: `null` (top-level numbered menu for that ministry) or focused sub-view (e.g., `"taxes"`, `"land"`, `"grain_actions"`, `"captives"` in Domestic; `"recruit"`, `"readiness"`, `"campaign_step1"`, `"campaign_step2"`, `"campaign_step3"`, `"officers"` in Military; `"audience"`, `"ransom"`, `"covert"` in Diplomacy).
3. Add global keyboard shortcuts (`1`–`6` for numbered menu items, `Enter` for primary `"Next / Continue"` action when not focused in an input, `O` for `Overview`, `M` for `Map`, `Esc` to close overlays or go up one sub-menu level).

### Phase 4: Single-Screen Battles & Paginated Year-End Reckoning (`app.js`, `session.go`)
1. Update `renderPromptView` and `renderBattleTacticPrompt` to fit comfortably within `720px`–`768px` vertical height (compact 2-column army header, separated `Training` and `Tradition` fields, compact 2×2/2×3 tactic buttons).
2. Snapshot start-of-year headline totals (`Treasury`, `GrainStores`, `Stability`, `StandingTroops`) in `GameSession.endYearLocked()` (or client-side before `/api/end-year`) so `renderSummaryView` can display clear `Before → After` annual deltas.
3. Paginate `renderSummaryView` into single-screen chapters (`Battles & Campaigns` → `Harvest & Realm Developments` → optional `World News` tab) so the end-of-year chronicle never overflows the screen.

### Phase 5: Automated Verification (`go test` + Playwright Viewport-Fit Suite)
1. Run `go test -v -race ./...` to verify all Go web session and simulation tests pass.
2. Run a Playwright verification script across **every setup step, council ministry, sub-wizard, overview pillar, map view, battle prompt, and year-end summary** at both `1366×768` and `1280×720`, asserting:
   - `document.documentElement.scrollHeight <= window.innerHeight` (**zero vertical page scrolling** on every screen).
   - Minimum `>= 8px` horizontal gap between all paired header labels and status badges (zero `0px` collisions).
   - Zero occurrences of banned abbreviations (`SAT `, `Stab `, `Sust.`, `Prov max`, `Cap max`, `None Patronage`, raw lowercase doctrine IDs) in visible UI text.
   - Zero policy `<select>` or mutation buttons inside the `[ Overview ]` and `[ Map ]` overlays.
