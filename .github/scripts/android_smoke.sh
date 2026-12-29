#!/usr/bin/env bash
set -euo pipefail

mkdir -p /tmp/smoke /tmp/margelet-data
export MARGELET_ADVERTISE_HOST=127.0.0.1
export MARGELET_DATA_DIR=/tmp/margelet-data
export MARGELET_RSA_KEY=/tmp/margelet-data/server_rsa.pem
export MARGELET_MTPROTO_ADDR=:4430
export MARGELET_BOOTSTRAP_ADDR=:8080

# Forward emulator localhost ports straight to host margeleT_Server
adb reverse tcp:8080 tcp:8080
adb reverse tcp:4430 tcp:4430

nohup /tmp/margelet-server > /tmp/smoke/server.log 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" >/dev/null 2>&1 || true' EXIT

for i in $(seq 1 60); do
  if curl -fsS http://127.0.0.1:8080/servers.json > /tmp/smoke/servers.json; then
    echo "Server ready on attempt $i"
    break
  fi
  sleep 2
done
cat /tmp/smoke/servers.json
echo

echo "Checking emulator reachability to 127.0.0.1:8080:"
adb shell 'curl -sS -m 5 http://127.0.0.1:8080/servers.json || toybox wget -qO- http://127.0.0.1:8080/servers.json || true'
echo

APK="$(find /tmp/apk -name '*.apk' | head -n 1)"
echo "Installing $APK"
adb install -r -g "$APK"
adb logcat -c

adb shell monkey -p org.telegram.messenger.beta -c android.intent.category.LAUNCHER 1
sleep 12

python3 - <<'PY'
import re, subprocess, time, xml.etree.ElementTree as ET

def adb(*args, check=False):
    return subprocess.run(["adb", *args], capture_output=True, text=True, check=check)

def dump_ui(name="ui"):
    adb("shell", "uiautomator", "dump", "/sdcard/ui.xml")
    res = adb("shell", "cat", "/sdcard/ui.xml")
    with open(f"/tmp/smoke/{name}.xml", "w", encoding="utf-8") as f:
        f.write(res.stdout)
    return res.stdout

def parse_nodes(xml_text):
    nodes = []
    start = xml_text.find("<?xml")
    if start < 0:
        start = xml_text.find("<hierarchy")
    if start < 0:
        return nodes
    try:
        root = ET.fromstring(xml_text[start:])
    except Exception as e:
        print("XML parse error:", e)
        return nodes
    for el in root.iter("node"):
        b = el.attrib.get("bounds", "")
        m = re.match(r"\[(\d+),(\d+)\]\[(\d+),(\d+)\]", b)
        if not m:
            continue
        x1, y1, x2, y2 = map(int, m.groups())
        nodes.append({
            "text": el.attrib.get("text", ""),
            "desc": el.attrib.get("content-desc", ""),
            "cls": el.attrib.get("class", ""),
            "rid": el.attrib.get("resource-id", ""),
            "cx": (x1 + x2) // 2,
            "cy": (y1 + y2) // 2,
        })
    return nodes

def tap(x, y):
    print(f"TAP ({x}, {y})")
    adb("shell", "input", "tap", str(x), str(y))

def snap(name):
    subprocess.run(f"adb exec-out screencap -p > /tmp/smoke/{name}.png", shell=True)

def find_node(nodes, *needles):
    for n in nodes:
        hay = (n["text"] + " " + n["desc"]).lower()
        if any(k.lower() in hay for k in needles):
            return n
    return None

def log_nodes(tag, nodes):
    print(f"=== {tag} ({len(nodes)} nodes) ===")
    for n in nodes:
        if n["text"] or n["desc"] or "EditText" in n["cls"] or "Button" in n["cls"]:
            print(f"  [{n['cls']}] text={n['text']!r} desc={n['desc']!r} @({n['cx']},{n['cy']})")

def check_alive(tag):
    pid = adb("shell", "pidof", "org.telegram.messenger.beta").stdout.strip()
    print(f"[{tag}] pid={pid!r}")
    return bool(pid)

# 1. Open MargeleT Server switcher (auto-fetches default http://127.0.0.1:8080/servers.json)
for step in range(1, 6):
    check_alive(f"open_step{step}")
    nodes = parse_nodes(dump_ui(f"step{step}"))
    snap(f"step{step}")
    log_nodes(f"step{step}", nodes)
    srv = find_node(nodes, "MargeleT Server")
    if srv:
        tap(srv["cx"], srv["cy"])
        time.sleep(5)
        break
    btn = find_node(nodes, "Start Messaging")
    if btn:
        tap(btn["cx"], btn["cy"])
        time.sleep(3)
        continue
    time.sleep(2)

# 2. Tap discovered server item (or REFRESH then select)
nodes = parse_nodes(dump_ui("server_dialog"))
snap("server_dialog")
log_nodes("server_dialog", nodes)

def pick_server(ns):
    for n in ns:
        if n["cls"] == "android.widget.TextView" and not n["text"].startswith("Active:") and (
            "(dc " in n["text"].lower() or " — " in n["text"]
        ):
            return n
    return None

picked = pick_server(nodes)
if not picked:
    refresh = find_node(nodes, "REFRESH")
    if refresh:
        tap(refresh["cx"], refresh["cy"])
        time.sleep(5)
    nodes = parse_nodes(dump_ui("after_refresh"))
    snap("after_refresh")
    log_nodes("after_refresh", nodes)
    picked = pick_server(nodes)

if picked:
    print("Selecting discovered server:", picked)
    tap(picked["cx"], picked["cy"])
    time.sleep(3)
else:
    print("WARNING: server item not found, tapping CLOSE")
    close = find_node(nodes, "CLOSE")
    if close:
        tap(close["cx"], close["cy"])
        time.sleep(2)

# 3. Enter phone number directly into Phone number field (Country code is already 1)
nodes = parse_nodes(dump_ui("phone_screen"))
snap("phone_screen")
log_nodes("phone_screen", nodes)
phone_field = find_node(nodes, "Phone number")
if phone_field and "EditText" in phone_field["cls"]:
    tap(phone_field["cx"], phone_field["cy"])
    time.sleep(0.5)
    # Delete exact digit count of existing text so backspace never jumps into Country code
    ndigits = sum(ch.isdigit() for ch in phone_field["text"])
    adb("shell", "input", "keyevent", "KEYCODE_MOVE_END")
    for _ in range(ndigits):
        adb("shell", "input", "keyevent", "KEYCODE_DEL")
    time.sleep(0.3)
    adb("shell", "input", "text", "5550001234")
else:
    edits = [n for n in nodes if "EditText" in n["cls"]]
    if len(edits) >= 2:
        tap(edits[1]["cx"], edits[1]["cy"])
        time.sleep(0.5)
        ndigits = sum(ch.isdigit() for ch in edits[1]["text"])
        adb("shell", "input", "keyevent", "KEYCODE_MOVE_END")
        for _ in range(ndigits):
            adb("shell", "input", "keyevent", "KEYCODE_DEL")
        time.sleep(0.3)
        adb("shell", "input", "text", "5550001234")

time.sleep(1)
nodes = parse_nodes(dump_ui("phone_filled"))
log_nodes("phone_filled", nodes)
nxt = find_node(nodes, "Done", "Next", "Continue")
if nxt:
    tap(nxt["cx"], nxt["cy"])
else:
    adb("shell", "input", "keyevent", "KEYCODE_ENTER")
time.sleep(5)

# 4. Confirm phone dialog ("Yes")
nodes = parse_nodes(dump_ui("confirm_phone"))
snap("confirm_phone")
log_nodes("confirm_phone", nodes)
yes = find_node(nodes, "Yes", "OK", "Continue")
if yes:
    tap(yes["cx"], yes["cy"])
    time.sleep(6)

# 5. Read OTP from server log and submit
srv_log = open("/tmp/smoke/server.log", "r", encoding="utf-8", errors="replace").read()
codes = re.findall(r"code=(\d{5})", srv_log)
print("Found OTP codes in server.log:", codes)
nodes = parse_nodes(dump_ui("otp_screen"))
snap("otp_screen")
log_nodes("otp_screen", nodes)
if codes:
    otp = codes[-1]
    edits = [n for n in nodes if "EditText" in n["cls"]]
    if edits:
        tap(edits[0]["cx"], edits[0]["cy"])
        time.sleep(0.5)
    adb("shell", "input", "text", otp)
    time.sleep(8)

# 6. Sign up screen if shown
check_alive("post_otp")
nodes = parse_nodes(dump_ui("post_otp"))
snap("post_otp")
log_nodes("post_otp", nodes)
edits = [n for n in nodes if "EditText" in n["cls"]]
if edits:
    tap(edits[0]["cx"], edits[0]["cy"])
    time.sleep(0.5)
    adb("shell", "input", "text", "Smoke")
    if len(edits) >= 2:
        tap(edits[1]["cx"], edits[1]["cy"])
        time.sleep(0.5)
        adb("shell", "input", "text", "Tester")
    nodes = parse_nodes(dump_ui("signup_filled"))
    log_nodes("signup_filled", nodes)
    nxt = find_node(nodes, "Done", "Next", "Continue", "Sign Up")
    if nxt:
        tap(nxt["cx"], nxt["cy"])
    else:
        adb("shell", "input", "keyevent", "KEYCODE_ENTER")
    time.sleep(10)

check_alive("main_screen_first")
snap("main_screen_first")
nodes = parse_nodes(dump_ui("main_screen_first"))
log_nodes("main_screen_first", nodes)

# 7. Force-stop and relaunch to catch relaunch crashes
print("=== Force-stopping and relaunching ===")
adb("shell", "am", "force-stop", "org.telegram.messenger.beta")
time.sleep(2)
adb("shell", "monkey", "-p", "org.telegram.messenger.beta", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(10)
check_alive("after_relaunch")
snap("after_relaunch")
nodes = parse_nodes(dump_ui("after_relaunch"))
log_nodes("after_relaunch", nodes)
PY

adb logcat -d -b crash > /tmp/smoke/logcat_crash.txt || true
adb logcat -d -v time > /tmp/smoke/logcat_all.txt || true
adb logcat -d -s AndroidRuntime:E libc:F DEBUG:F > /tmp/smoke/logcat_errors.txt || true

echo "=== CRASH BUFFER ==="
cat /tmp/smoke/logcat_crash.txt || true
echo "=== ERRORS ==="
tail -n 160 /tmp/smoke/logcat_errors.txt || true
echo "=== SERVER LOG TAIL ==="
tail -n 160 /tmp/smoke/server.log || true
