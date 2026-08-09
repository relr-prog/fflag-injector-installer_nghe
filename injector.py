import os
import json
import sys
import subprocess

def apply_ping_fix():
    print("[PING FIX] Applying network optimizations...")
    cmds = [
        'reg add "HKLM\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion\\Multimedia\\SystemProfile" /v NetworkThrottlingIndex /t REG_DWORD /d 0xffffffff /f',
        'reg add "HKLM\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion\\Multimedia\\SystemProfile" /v SystemResponsiveness /t REG_DWORD /d 0 /f',
        'reg add "HKLM\\SYSTEM\\CurrentControlSet\\Services\\Tcpip\\Parameters" /v MaxUserPort /t REG_DWORD /d 65534 /f',
        'reg add "HKLM\\SYSTEM\\CurrentControlSet\\Services\\Tcpip\\Parameters" /v TcpTimedWaitDelay /t REG_DWORD /d 30 /f',
        'reg add "HKLM\\SYSTEM\\CurrentControlSet\\Services\\Tcpip\\Parameters" /v DefaultTTL /t REG_DWORD /d 64 /f',
        'netsh int tcp set global autotuninglevel=disabled',
        'netsh int tcp set global congestionprovider=ctcp',
        'netsh int tcp set global chimney=disabled',
        'netsh int tcp set global rss=enabled',
        'netsh int ipv4 set subinterface "Wi-Fi" mtu=1500 store=persistent',
    ]
    for cmd in cmds:
        try:
            subprocess.run(cmd, shell=True, check=True, capture_output=True)
            print(f"[PING FIX] {cmd}")
        except:
            print(f"[PING FIX] Failed: {cmd}")
    subprocess.run('ipconfig /flushdns', shell=True, capture_output=True)
    subprocess.run('netsh winsock reset', shell=True, capture_output=True)
    print("[PING FIX] ✅ Done! Restart PC for full effect.")

def get_roblox_folder():
    local = os.getenv("LOCALAPPDATA")
    if local:
        path = os.path.join(local, "Roblox")
        if os.path.exists(path):
            return path
    prog = os.getenv("ProgramFiles")
    if prog:
        path = os.path.join(prog, "Roblox")
        if os.path.exists(path):
            return path
    prog86 = os.getenv("ProgramFiles(x86)")
    if prog86:
        path = os.path.join(prog86, "Roblox")
        if os.path.exists(path):
            return path
    return None

def inject_fflag(json_str):
    try:
        flags = json.loads(json_str)
    except json.JSONDecodeError as e:
        print(f"❌ JSON error: {e}")
        return
    roblox_path = get_roblox_folder()
    if not roblox_path:
        print("❌ Roblox folder not found")
        return
    versions_path = os.path.join(roblox_path, "Versions")
    if not os.path.exists(versions_path):
        print("❌ Versions folder not found")
        return
    versions = [d for d in os.listdir(versions_path) if os.path.isdir(os.path.join(versions_path, d))]
    if not versions:
        print("❌ No Roblox version found")
        return
    versions.sort(key=lambda x: os.path.getmtime(os.path.join(versions_path, x)))
    latest = versions[-1]
    target = os.path.join(versions_path, latest, "ClientSettings")
    os.makedirs(target, exist_ok=True)
    file_path = os.path.join(target, "ClientAppSettings.json")
    with open(file_path, "w") as f:
        json.dump(flags, f, indent=4)
    print(f"✅ Injected to {file_path}")
    print("📌 Restart Roblox!")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("❌ No argument provided")
        sys.exit(1)
    if sys.argv[1] == "--pingfix":
        apply_ping_fix()
    else:
        inject_fflag(sys.argv[1])