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
        if n["text"] or n["desc"] or "EditText" in n["cls"]:
            print(f"  [{n['cls']}] text={n['text']!r} desc={n['desc']!r} @({n['cx']},{n['cy']})")

def check_alive(tag):
    pid = adb("shell", "pidof", "org.telegram.messenger.beta").stdout.strip()
    print(f"[{tag}] pid={pid!r}")
    return bool(pid)

# Step 1: open MargeleT Server switcher from Login/Intro
for step in range(1, 6):
    check_alive(f"step{step}")
    xml = dump_ui(f"step{step}")
    nodes = parse_nodes(xml)
    snap(f"step{step}")
    log_nodes(f"step{step}", nodes)
    srv = find_node(nodes, "MargeleT Server", "MargeleT")
    if srv:
        print("Tapping MargeleT Server button:", srv)
        tap(srv["cx"], srv["cy"])
        time.sleep(3)
        break
    btn = find_node(nodes, "Start Messaging")
    if btn:
        print("Tapping Start Messaging:", btn)
        tap(btn["cx"], btn["cy"])
        time.sleep(4)
        continue
    time.sleep(3)

# Step 2: enter http://10.0.2.2:8080/servers.json if dialog appears
xml = dump_ui("server_dialog")
nodes = parse_nodes(xml)
snap("server_dialog")
log_nodes("server_dialog", nodes)
edits = [n for n in nodes if "EditText" in n["cls"]]
if edits:
    e = edits[0]
    tap(e["cx"], e["cy"])
    time.sleep(1)
    adb("shell", "input", "keyevent", "KEYCODE_MOVE_END")
    for _ in range(60):
        adb("shell", "input", "keyevent", "KEYCODE_DEL")
    adb("shell", "input", "text", "http://10.0.2.2:8080/servers.json")
    time.sleep(1)
    ok = find_node(nodes, "Apply", "Fetch", "Connect", "Save", "OK")
    if ok:
        tap(ok["cx"], ok["cy"])
    time.sleep(5)
    xml2 = dump_ui("after_server_apply")
    nodes2 = parse_nodes(xml2)
    snap("after_server_apply")
    log_nodes("after_server_apply", nodes2)

# Step 3: tap Start Messaging if returned to intro
xml = dump_ui("pre_login")
nodes = parse_nodes(xml)
snap("pre_login")
log_nodes("pre_login", nodes)
btn = find_node(nodes, "Start Messaging")
if btn:
    tap(btn["cx"], btn["cy"])
    time.sleep(4)

# Step 4: enter phone number (+1 5550001234)
xml = dump_ui("phone_screen")
nodes = parse_nodes(xml)
snap("phone_screen")
log_nodes("phone_screen", nodes)
edits = [n for n in nodes if "EditText" in n["cls"]]
if len(edits) >= 2:
    tap(edits[0]["cx"], edits[0]["cy"])
    adb("shell", "input", "keyevent", "KEYCODE_DEL")
    adb("shell", "input", "keyevent", "KEYCODE_DEL")
    adb("shell", "input", "text", "1")
    time.sleep(0.5)
    tap(edits[1]["cx"], edits[1]["cy"])
    adb("shell", "input", "text", "5550001234")
elif len(edits) == 1:
    tap(edits[0]["cx"], edits[0]["cy"])
    adb("shell", "input", "text", "15550001234")
time.sleep(1)
nxt = find_node(nodes, "Done", "Next", "Continue")
if nxt:
    tap(nxt["cx"], nxt["cy"])
else:
    adb("shell", "input", "keyevent", "KEYCODE_ENTER")
time.sleep(4)

# Step 5: confirm phone dialog ("Yes")
xml = dump_ui("confirm_phone")
nodes = parse_nodes(xml)
snap("confirm_phone")
log_nodes("confirm_phone", nodes)
yes = find_node(nodes, "Yes", "OK", "Continue")
if yes:
    tap(yes["cx"], yes["cy"])
    time.sleep(5)

# Step 6: read OTP from server log and submit
srv_log = open("/tmp/smoke/server.log", "r", encoding="utf-8", errors="replace").read()
m = re.findall(r"code=(\d{5})", srv_log)
print("Found OTP codes in server.log:", m)
xml = dump_ui("otp_screen")
nodes = parse_nodes(xml)
snap("otp_screen")
log_nodes("otp_screen", nodes)
if m:
    otp = m[-1]
    edits = [n for n in nodes if "EditText" in n["cls"]]
    if edits:
        tap(edits[0]["cx"], edits[0]["cy"])
    adb("shell", "input", "text", otp)
    time.sleep(5)

# Step 7: sign up screen if shown
xml = dump_ui("post_otp")
nodes = parse_nodes(xml)
snap("post_otp")
log_nodes("post_otp", nodes)
edits = [n for n in nodes if "EditText" in n["cls"]]
if edits:
    tap(edits[0]["cx"], edits[0]["cy"])
    adb("shell", "input", "text", "Smoke")
    if len(edits) >= 2:
        tap(edits[1]["cx"], edits[1]["cy"])
        adb("shell", "input", "text", "Tester")
    nxt = find_node(nodes, "Done", "Next", "Continue", "Sign Up")
    if nxt:
        tap(nxt["cx"], nxt["cy"])
    else:
        adb("shell", "input", "keyevent", "KEYCODE_ENTER")
    time.sleep(8)

check_alive("after_login")
snap("main_screen")
dump_ui("main_screen")
PY

adb logcat -d -b crash > /tmp/smoke/logcat_crash.txt || true
adb logcat -d -v time > /tmp/smoke/logcat_all.txt || true
adb logcat -d -s AndroidRuntime:E libc:F DEBUG:F > /tmp/smoke/logcat_errors.txt || true

echo "=== CRASH BUFFER ==="
cat /tmp/smoke/logcat_crash.txt || true
echo "=== ERRORS ==="
tail -n 120 /tmp/smoke/logcat_errors.txt || true
echo "=== SERVER LOG TAIL ==="
tail -n 120 /tmp/smoke/server.log || true
