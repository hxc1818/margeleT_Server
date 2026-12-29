#!/usr/bin/env bash
set -euo pipefail

mkdir -p /tmp/smoke /tmp/margelet-data
export MARGELET_ADVERTISE_HOST=10.0.2.2
export MARGELET_DATA_DIR=/tmp/margelet-data
export MARGELET_RSA_KEY=/tmp/margelet-data/server_rsa.pem
export MARGELET_MTPROTO_ADDR=:4430
export MARGELET_BOOTSTRAP_ADDR=:8080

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

APK="$(find /tmp/apk -name '*.apk' | head -n 1)"
echo "Installing $APK"
adb install -r -g "$APK"
adb logcat -c

adb shell monkey -p org.telegram.messenger.beta -c android.intent.category.LAUNCHER 1
sleep 10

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

def clear_and_type(node, text):
    tap(node["cx"], node["cy"])
    time.sleep(0.5)
    adb("shell", "input", "keyevent", "KEYCODE_MOVE_END")
    for _ in range(max(len(node["text"]) + 5, 10)):
        adb("shell", "input", "keyevent", "KEYCODE_DEL")
    adb("shell", "input", "text", text)
    time.sleep(0.5)

# 1. Open MargeleT Server switcher
for step in range(1, 6):
    check_alive(f"open_step{step}")
    nodes = parse_nodes(dump_ui(f"step{step}"))
    snap(f"step{step}")
    log_nodes(f"step{step}", nodes)
    srv = find_node(nodes, "MargeleT Server")
    if srv:
        tap(srv["cx"], srv["cy"])
        time.sleep(2)
        break
    btn = find_node(nodes, "Start Messaging")
    if btn:
        tap(btn["cx"], btn["cy"])
        time.sleep(3)
        continue
    time.sleep(2)

# 2. Configure bootstrap URL and tap REFRESH
nodes = parse_nodes(dump_ui("server_dialog"))
snap("server_dialog")
log_nodes("server_dialog", nodes)
edits = [n for n in nodes if "EditText" in n["cls"]]
if edits:
    clear_and_type(edits[0], "http://10.0.2.2:8080/servers.json")
    adb("shell", "input", "keyevent", "KEYCODE_BACK")
    time.sleep(1)
nodes = parse_nodes(dump_ui("server_dialog_after_url"))
refresh = find_node(nodes, "REFRESH")
if refresh:
    tap(refresh["cx"], refresh["cy"])
    time.sleep(5)

nodes = parse_nodes(dump_ui("after_refresh"))
snap("after_refresh")
log_nodes("after_refresh", nodes)
# Tap discovered server item if listed
picked = None
for n in nodes:
    if n["cls"] == "android.widget.TextView" and ("10.0.2.2" in n["text"] or "local server" in n["text"].lower() or "dc 2" in n["text"].lower()):
        picked = n
        break
if picked:
    print("Selecting discovered server:", picked)
    tap(picked["cx"], picked["cy"])
    time.sleep(3)
else:
    close = find_node(nodes, "CLOSE")
    if close:
        tap(close["cx"], close["cy"])
        time.sleep(2)

# 3. Ensure we are on phone screen & enter +1 5550001234
nodes = parse_nodes(dump_ui("phone_screen"))
snap("phone_screen")
log_nodes("phone_screen", nodes)
if find_node(nodes, "CLOSE") and find_node(nodes, "REFRESH"):
    tap(find_node(nodes, "CLOSE")["cx"], find_node(nodes, "CLOSE")["cy"])
    time.sleep(2)
    nodes = parse_nodes(dump_ui("phone_screen2"))
    snap("phone_screen2")
    log_nodes("phone_screen2", nodes)

edits = [n for n in nodes if "EditText" in n["cls"]]
if len(edits) >= 2:
    clear_and_type(edits[0], "1")
    clear_and_type(edits[1], "5550001234")
elif len(edits) == 1:
    clear_and_type(edits[0], "15550001234")

nodes = parse_nodes(dump_ui("phone_filled"))
nxt = find_node(nodes, "Done", "Next", "Continue")
if nxt:
    tap(nxt["cx"], nxt["cy"])
else:
    adb("shell", "input", "keyevent", "KEYCODE_ENTER")
time.sleep(4)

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
    time.sleep(6)

# 6. Sign up screen if shown
check_alive("post_otp")
nodes = parse_nodes(dump_ui("post_otp"))
snap("post_otp")
log_nodes("post_otp", nodes)
edits = [n for n in nodes if "EditText" in n["cls"]]
if edits:
    clear_and_type(edits[0], "Smoke")
    if len(edits) >= 2:
        clear_and_type(edits[1], "Tester")
    nodes = parse_nodes(dump_ui("signup_filled"))
    nxt = find_node(nodes, "Done", "Next", "Continue", "Sign Up")
    if nxt:
        tap(nxt["cx"], nxt["cy"])
    else:
        adb("shell", "input", "keyevent", "KEYCODE_ENTER")
    time.sleep(10)

check_alive("main_screen_first")
snap("main_screen_first")
dump_ui("main_screen_first")

# 7. Force-stop and relaunch to catch relaunch crashes
print("=== Force-stopping and relaunching ===")
adb("shell", "am", "force-stop", "org.telegram.messenger.beta")
time.sleep(2)
adb("shell", "monkey", "-p", "org.telegram.messenger.beta", "-c", "android.intent.category.LAUNCHER", "1")
time.sleep(10)
check_alive("after_relaunch")
snap("after_relaunch")
dump_ui("after_relaunch")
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
