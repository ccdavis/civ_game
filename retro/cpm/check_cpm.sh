#!/usr/bin/env bash
# Automated headless playthrough & QA check for Full-Featured Kalyria CP/M-80 (Z80, TP 3.01A)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RETRO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
CPM_OUT="$RETRO_DIR/build/cpm"
RUNCPM="$RETRO_DIR/build/cpm-tools/RunCPM-master/RunCPM/RunCPM"

if [[ ! -x "$RUNCPM" ]]; then
  echo "ERROR: RunCPM not found at $RUNCPM" >&2
  exit 1
fi

if [[ ! -f "$CPM_OUT/KALYRIA.COM" || ! -f "$CPM_OUT/KALYRIA.000" || ! -f "$CPM_OUT/KALYRIA.STR" ]]; then
  uv run --no-project python "$SCRIPT_DIR/build_cpm.py"
fi

uv run --no-project python - "$CPM_OUT" "$RUNCPM" <<'PYEOF'
import os, pty, re, select, shutil, subprocess, sys, time

cpm_out, runcpm = sys.argv[1], sys.argv[2]
com_sz = os.path.getsize(os.path.join(cpm_out, "KALYRIA.COM"))
ovr_sz = os.path.getsize(os.path.join(cpm_out, "KALYRIA.000"))
str_sz = os.path.getsize(os.path.join(cpm_out, "KALYRIA.STR"))
tot_sz = com_sz + ovr_sz + str_sz
print(f"[INFO] KALYRIA.COM={com_sz} B, KALYRIA.000={ovr_sz} B, KALYRIA.STR={str_sz} B, Total={tot_sz} B ({tot_sz/1024:.1f} KB)")
assert tot_sz <= 165 * 1024, f"Total size {tot_sz} exceeds single 180K floppy budget!"

work = os.path.join(cpm_out, "check_work")
if os.path.exists(work):
    shutil.rmtree(work)
a0 = os.path.join(work, "A", "0")
os.makedirs(a0, exist_ok=True)
for fn in ("KALYRIA.COM", "KALYRIA.000", "KALYRIA.STR"):
    shutil.copy2(os.path.join(cpm_out, fn), os.path.join(a0, fn))


class CpmSession:
    def __init__(self):
        self.master, slave = pty.openpty()
        self.proc = subprocess.Popen(
            [runcpm], cwd=work, stdin=slave, stdout=slave, stderr=slave, close_fds=True
        )
        os.close(slave)
        self.log = ""
        self.pos = 0

    def _pump(self, timeout=0.05):
        r, _, _ = select.select([self.master], [], [], timeout)
        if r:
            try:
                d = os.read(self.master, 4096)
                if d:
                    self.log += d.decode("latin1", errors="replace")
                    return True
            except OSError:
                return False
        return False

    def expect(self, patterns, timeout=8.0):
        if isinstance(patterns, str):
            patterns = [patterns]
        t0 = time.time()
        while time.time() - t0 < timeout:
            chunk = self.log[self.pos:]
            for idx, pat in enumerate(patterns):
                m = chunk.find(pat)
                if m != -1:
                    self.pos += m + len(pat)
                    return idx, chunk[: m + len(pat)]
            self._pump(0.05)
        tail = self.log[max(0, len(self.log) - 900):]
        raise RuntimeError(f"Timeout waiting for {patterns!r}\n--- TAIL ---\n{tail}\n------------")

    def send(self, s):
        os.write(self.master, s.encode("ascii"))
        time.sleep(0.04)

    def close(self):
        try:
            self.send("EXIT\r")
            time.sleep(0.2)
            while self._pump(0.05):
                pass
        except OSError:
            pass
        try:
            self.proc.wait(timeout=3)
        except subprocess.TimeoutExpired:
            self.proc.kill()
        os.close(self.master)


def advance_year(s, expect_yr):
    """Drive one full year simulation, handling envoys, transit prompts, militia & tactical battles."""
    saw_battle = False
    saw_chariot = False
    saw_deputy = False
    saw_subjugate = False
    while True:
        idx, chunk = s.expect([
            "Accept this Trade Pact?",
            "Accept peace with",
            "Grant military transit",
            "citizen militia?",
            "Choose tactic",
            "Militia tactic",
            "[Enter] Next Round",
            "[Enter] Continue Campaign Season",
            "[Enter] Enter Spring of Year",
        ], timeout=10.0)
        if idx == 0:
            s.send("Y\r")
        elif idx == 1:
            s.send("N\r")
        elif idx == 2:
            s.send("Y\r")
        elif idx == 3:
            s.send("Y\r")
        elif idx == 4:
            saw_battle = True
            if "Chariot Shock" in chunk:
                saw_chariot = True
                s.send("7\r")
            else:
                s.send("\r")
        elif idx == 5:
            saw_battle = True
            s.send("2\r")
        elif idx == 6:
            s.send("\r")
        elif idx == 7:
            if "tributary" in chunk or "repulsed" in chunk or "shattered" in chunk:
                saw_subjugate = True
            s.send("\r")
        elif idx == 8:
            assert f"YEAR {expect_yr} CHRONICLE" in chunk, f"Missing YEAR {expect_yr} CHRONICLE"
            if "DEPUTY REGENCY:" in chunk:
                saw_deputy = True
            s.send("\r")
            break
    return saw_battle, saw_chariot, saw_deputy, saw_subjugate


# --- TEST 1: Full multi-year playthrough covering all expanded mechanics ---
s = CpmSession()
try:
    s.expect("A0>")
    s.send("KALYRIA 42 NOPAGE\r")

    # Loading banner + Title (verify KALYRIA.STR loaded!)
    _, chunk = s.expect("Select option [1-3/T/P/Q]:")
    assert "UNROLLING THE CHRONICLE FROM DISK" in chunk
    assert "Disk Prose (KALYRIA.STR): On" in chunk

    # Verify nonexistent & corrupt save rejection (zero gW corruption!)
    with open(os.path.join(a0, "BAD.SAV"), "wb") as bf:
        bf.write(b"NOT A VALID KALYRIA SAVE FILE!" + bytes(128))
    s.send("2\r")
    s.expect("Load save name")
    s.send("NOEXIST\r")
    _, chunk = s.expect("[Enter] Continue")
    assert "Could not load valid Kalyria save NOEXIST.SAV" in chunk
    s.send("\r")
    s.expect("Select option [1-3/T/P/Q]:")
    s.send("2\r")
    s.expect("Load save name")
    s.send("BAD\r")
    _, chunk = s.expect("[Enter] Continue")
    assert "Could not load valid Kalyria save BAD.SAV" in chunk
    s.send("\r")
    s.expect("Select option [1-3/T/P/Q]:")

    # Title: ASCII Map preview & terminal mode cycling
    s.send("3\r")
    _, chunk = s.expect("[Enter] Return to Title")
    assert "THE CONTINENT OF KALYRIA" in chunk
    assert "[ARDASHA]" in chunk
    s.send("\r")
    s.expect("Select option [1-3/T/P/Q]:")

    s.send("T\r")
    _, chunk = s.expect("Select option [1-3/T/P/Q]:")
    assert "ANSI/VT100" in chunk
    for _ in range(3):
        s.send("T\r")
        s.expect("Select option [1-3/T/P/Q]:")

    # Setup: Ardasha (#4) -> verify external disk prose & doctrine specs
    s.send("1\r")
    s.expect("[1-7] Preview Realm")
    s.send("4\r")
    _, chunk = s.expect("[1-7] Preview Realm")
    assert "GOLDEN SATRAPY OF ARDASHA" in chunk
    assert "Endowments: Gold, Grain, Royal Roads" in chunk
    s.send("\r")
    _, chunk = s.expect("[1-7] Doctrine")
    assert "PERSIAN IMPERIAL HOST" in chunk
    assert "Hvy:" in chunk and "Cav:" in chunk
    s.send("\r")

    # Live ASCII Map -> Spring Briefing -> Council Hall
    _, chunk = s.expect("[Enter/H] Council")
    assert "[YOU] Ardasha" in chunk
    s.send("B\r")
    _, chunk = s.expect("[Enter/H] Council")
    assert "YEAR 1 SPRING BRIEFING" in chunk
    s.send("\r")
    s.expect("Council choice")

    # Door 1: Steward (dynamic grain market, works sub-overlay, captives sub-overlay)
    s.send("1\r")
    _, chunk = s.expect("Steward [1-9/C/0]:")
    assert "Smallhold" in chunk and "depth" in chunk
    s.send("1\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("6\r")
    s.expect("Grain Market:")
    s.send("1\r")
    s.expect("Buy how many")
    s.send("10\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("3\r")  # Public Works sub-overlay
    _, chunk = s.expect("Public Works [1-4/0]:")
    assert "Aqueducts:" in chunk
    s.send("1\r")
    s.expect("Public Works [1-4/0]:")
    s.send("3\r")
    s.expect("Commission which work")
    s.send("1\r")
    s.expect("Public Works [1-4/0]:")
    s.send("0\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("8\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("C\r")  # Captives sub-overlay
    s.expect("Captives [1-4/0]:")
    s.send("0\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("0\r")
    s.expect("Council choice")

    # Door 2: Scholars (verify Temple Mod shown)
    s.send("2\r")
    _, chunk = s.expect("Scholars [1-2/0]:")
    assert "Temple Mod:" in chunk
    s.send("1\r")
    s.expect("Scholars [1-2/0]:")
    s.send("2\r")
    s.expect("Scholars [1-2/0]:")
    s.send("0\r")
    s.expect("Council choice")

    # Door 5: Temple (verify Faiths %, Missionary Effort)
    s.send("5\r")
    _, chunk = s.expect("Temple [1-7/0]:")
    assert "Faiths:" in chunk
    s.send("1\r")
    s.expect("Temple [1-7/0]:")
    s.send("2\r")
    s.expect("Temple [1-7/0]:")
    s.send("5\r")  # Missionary Effort -> spread faith to Solyma (#7)
    s.expect("Mission destination")
    s.send("7\r")
    s.expect("Temple [1-7/0]:")
    s.send("0\r")
    s.expect("Council choice")

    # Door 4: Envoys + Covert Ops (odds/detect) + Prisoners sub-overlay
    s.send("4\r")
    s.expect("Choose realm")
    s.send("1\r")
    _, chunk = s.expect("Envoys [1-8/0]:")
    assert "Exports:" in chunk
    s.send("1\r")  # Gift
    s.expect("Envoys [1-8/0]:")
    s.send("2\r")  # Trade pact
    s.expect("Envoys [1-8/0]:")
    s.send("7\r")  # Covert ops sub-overlay
    _, chunk = s.expect("Covert op")
    assert "Est. Success" in chunk and "Detect Risk" in chunk
    s.send("1\r")
    s.expect("Envoys [1-8/0]:")
    s.send("8\r")  # Prisoners sub-overlay
    s.expect("Cancel:")
    s.send("0\r")
    s.expect("Envoys [1-8/0]:")
    s.send("0\r")
    s.expect("Choose realm")
    s.send("0\r")
    s.expect("Council choice")

    # Door 3: Marshal + Officers + Mounted + Campaign Launch (Raid by Sea vs Solyma, 1y)
    s.send("3\r")
    s.expect("Marshal [1-9/M/B/0]:")
    s.send("1\r")
    s.expect("Recruit how many")
    s.send("500\r")
    s.expect("Marshal [1-9/M/B/0]:")
    s.send("3\r")
    s.expect("Build how many")
    s.send("2\r")
    s.expect("Marshal [1-9/M/B/0]:")
    s.send("M\r")
    s.expect("Mounted Arms")
    s.send("3\r")
    s.expect("Enter count:")
    s.send("500\r")  # > 100 chariot cap guard!
    _, chunk = s.expect("Marshal [1-9/M/B/0]:")
    assert "Maximum 100 war chariots" in chunk
    s.send("7\r")
    s.expect("Officers")
    s.send("0\r")
    s.expect("Marshal [1-9/M/B/0]:")

    # Launch Raid by Sea vs Solyma (target #6 for Ardasha) -> Counsel + Supply Mode + Ruler leads
    s.send("5\r")
    _, chunk = s.expect("Campaign target")
    assert "Solyma" in chunk and "Dist:1y" in chunk
    s.send("6\r")
    _, chunk = s.expect("Choose objective")
    assert "Subjugate Realm" in chunk and "Raid by Sea" in chunk
    s.send("5\r")  # Raid by Sea
    s.expect("Commit troops")
    s.send("4000\r")
    s.expect("Commit warships")
    s.send("15\r")
    s.expect("Supply mode")
    s.send("1\r")  # Depot Wagons
    _, chunk = s.expect("Confirm launch")
    assert "CAMPAIGN COUNSEL:" in chunk
    s.send("Y\r")
    s.expect("Lead in person?")
    s.send("Y\r")  # Ruler leads -> triggers Deputy Regency in Year 1!
    s.expect("[Enter] Return to Marshal")
    s.send("\r")
    s.expect("Marshal [1-9/M/B/0]:")

    # Armies Abroad: verify ETA & Supply Mode
    s.send("8\r")
    _, chunk = s.expect("Select host")
    assert "Raid by Sea" in chunk and "ETA 1y" in chunk
    s.send("0\r")
    s.expect("Marshal [1-9/M/B/0]:")
    s.send("0\r")
    s.expect("Council choice")

    # Reports: Ledger (verify Classes & WarDis), Chronicle, City View (verify KALYRIA.STR prose!)
    s.send("L\r")
    _, chunk = s.expect("[Enter] Return to Council Hall")
    assert "REALM & ECONOMIC LEDGER" in chunk
    assert "Smallhold" in chunk and "Aqueducts" in chunk
    s.send("\r")
    s.expect("Council choice")

    s.send("C\r")
    _, chunk = s.expect("[Enter] Return to Council Hall")
    assert "CHRONICLE OF KALYRIA" in chunk
    s.send("\r")
    s.expect("Council choice")

    s.send("V\r")
    _, chunk = s.expect("[Enter] Return to Council Hall")
    assert "SUSA-KALYR" in chunk
    assert "White-limed colonnades" in chunk
    s.send("\r")
    s.expect("Council choice")

    # Save game as QA1.SAV
    s.send("S\r")
    s.expect("[1] Save Chronicle")
    s.send("1\r")
    s.expect("Save name")
    s.send("QA1\r")
    _, chunk = s.expect("[Enter] Continue")
    assert "Chronicle saved to QA1.SAV" in chunk
    s.send("\r")
    s.expect("Council choice")

    # End Year 1 -> Deputy Regency + Raid by Sea battle (Chariot Shock!) -> Year 2
    s.send("0\r")
    bat1, char1, dep1, _ = advance_year(s, 1)
    assert bat1, "Expected interactive battle in Year 1!"
    assert char1, "Expected Chariot Shock option for Ardasha!"
    assert dep1, "Expected Deputy Regency report while Ruler led campaign!"

    _, chunk = s.expect("[Enter/H] Council")
    assert "YEAR 2 SPRING BRIEFING" in chunk
    assert "DEPUTY REGENCY DISPATCH" in chunk
    s.send("\r")
    s.expect("Council choice")

    # Verify CaptPol & HeldSlaves populated from Year 1 battle & can be ransomed!
    s.send("1\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("C\r")
    _, chunk = s.expect("Captives [1-4/0]:")
    assert "Held:0" not in chunk, f"Expected Held captives after victory!\n{chunk}"
    s.send("3\r")  # Ransom held captives!
    _, chunk = s.expect("Captives [1-4/0]:")
    assert "Ransomed captives for +" in chunk, f"Expected ransom success!\n{chunk}"
    s.send("0\r")
    s.expect("Steward [1-9/C/0]:")
    s.send("0\r")
    s.expect("Council choice")

    # Year 2: Launch 2-YEAR cross-continent Subjugate campaign vs Kratos (via Orestia!)
    s.send("3\r")
    s.expect("Marshal [1-9/M/B/0]:")
    s.send("5\r")
    _, chunk = s.expect("Campaign target")
    assert "Kratos" in chunk and "Dist:2y via Orestia" in chunk
    s.send("3\r")  # Kratos (2-yr march via Orestia!)
    s.expect("Choose objective")
    s.send("4\r")  # Subjugate Realm
    idx, chunk = s.expect(["Force passage anyway", "Commit troops"])
    if idx == 0:
        s.send("Y\r")
        s.expect("Commit troops")
    s.send("5000\r")
    s.expect("Supply mode")
    s.send("1\r")
    _, chunk = s.expect("Confirm launch")
    assert "March: 2 yr(s)" in chunk
    s.send("Y\r")
    s.expect("Lead in person?")
    s.send("N\r")
    s.expect("[Enter] Return to Marshal")
    s.send("\r")
    s.expect("Marshal [1-9/M/B/0]:")
    s.send("0\r")
    s.expect("Council choice")

    # End Year 2 -> Host marches en route (ETA 2->1y), arrives in Year 3!
    s.send("0\r")
    advance_year(s, 2)
    _, chunk = s.expect("[Enter/H] Council")
    assert "YEAR 3 SPRING BRIEFING" in chunk
    s.send("\r")
    s.expect("Council choice")

    # End Year 3 -> 2-year Subjugate host arrives & fights Kratos!
    s.send("0\r")
    bat3, _, _, sub3 = advance_year(s, 3)
    assert bat3 and sub3, "Expected 2-year Subjugate campaign vs Kratos to arrive & battle in Year 3!"
    _, chunk = s.expect("[Enter/H] Council")
    assert "YEAR 4 SPRING BRIEFING" in chunk
    s.send("\r")
    s.expect("Council choice")

    # Quit to Title, then Load QA1.SAV (verifies zero-stack-bloat 2-byte magic peek!)
    s.send("Q\r")
    s.expect("Save chronicle before leaving?")
    s.send("N\r")
    s.expect("Return to Title Screen?")
    s.send("Y\r")
    s.expect("Select option [1-3/T/P/Q]:")

    s.send("2\r")
    _, chunk = s.expect("Load save name")
    assert "Disk *.SAV:" in chunk and "QA1.SAV" in chunk, f"Expected BDOS *.SAV listing!\n{chunk}"
    s.send("QA1\r")
    _, chunk = s.expect("[Enter] Continue")
    assert "Loaded chronicle QA1.SAV (Year 1, Ardasha)" in chunk
    s.send("\r")
    _, chunk = s.expect("[Enter/H] Council")
    assert "YR 1 | Ardasha" in chunk
    s.send("\r")
    s.expect("Council choice")

    # Clean exit to CP/M
    s.send("Q\r")
    s.expect("Save chronicle before leaving?")
    s.send("N\r")
    s.expect("Return to Title Screen?")
    s.send("N\r")
    s.expect("A0>")

    # --- TEST 2: 22-Line Pager Mode (default without NOPAGE) ---
    s.send("KALYRIA 42\r")
    s.expect("Select option [1-3/T/P/Q]:")
    s.send("3\r")
    s.expect("-- More (Enter) --")
    s.send("\r")
    s.expect("[Enter] Return to Title")
    s.send("\r")
    s.expect("Select option [1-3/T/P/Q]:")
    s.send("Q\r")
    s.expect("A0>")

    log = s.log
finally:
    s.close()

dump_path = os.environ.get("CPM_DUMP_LOG", "")
if dump_path:
    with open(dump_path, "w", encoding="utf-8") as df:
        df.write(log)

for bad in ["Run-time error", "I/O error", "Overlay file", "Fatal"]:
    assert bad not in log, f"Found error marker {bad!r} in CP/M transcript!"

ansi_re = re.compile(r"\x1b\[[0-9;]*[A-Za-z]|\x1b[A-Za-z]|\x1a")
wide_lines = []
for line in log.splitlines():
    clean = ansi_re.sub("", line).replace("\r", "")
    if len(clean) > 80 and "Select option" not in clean and "Council choice" not in clean:
        wide_lines.append((len(clean), clean))

if wide_lines:
    print("[WARN] Lines > 80 cols:")
    for ln, txt in wide_lines[:10]:
        print(f"  ({ln}): {txt}")
    raise AssertionError(f"Found {len(wide_lines)} lines exceeding 80 columns!")

assert os.path.exists(os.path.join(a0, "QA1.SAV")), "QA1.SAV not created!"
sav_sz = os.path.getsize(os.path.join(a0, "QA1.SAV"))
print(f"[PASS] Full CP/M-80 playthrough + Disk Prose + Deputy Regency + 2-Yr Transit/Subjugate + Raid by Sea + Chariot Shock + Save/Load ({sav_sz} B) + Pager + 80-col PASSED!")
PYEOF
