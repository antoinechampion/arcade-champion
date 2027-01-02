# How to setup the arcade in Kiosk mode

This guide assume we’re using Linux Bazzite with KDE, Wayland, and Plasma

## Launcher Scripts

Use three scripts: one outer script to export the user DBus session address, one compositor script to start KWin and XWayland, and one app-session script that KWin launches after the display environment is ready.

### `/var/home/arcade/session-launcher.sh`

```bash
#!/usr/bin/env bash
set -euo pipefail

export DBUS_SESSION_BUS_ADDRESS="unix:path=${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/bus"
exec /var/home/arcade/session-launcher-inner.sh
```

Holding **Start + Select on a gamepad for 5 seconds** stops the running game and restarts the kiosk apps without leaving the KWin session. **Ctrl+Shift+Delete** still exits to the Plasma login screen. To debug, switch to a TTY (`Ctrl+Alt+F3`), log in and run `startplasma-wayland`, or use SSH.

The back-end reads the gamepad from `/dev/input/event*` (the front-end gets no gamepad events while a game has focus), so the `arcade` user must be in the `input` group:

```bash
sudo usermod -aG input arcade
```

Log out and back in for the group to apply.

### `/var/home/arcade/session-launcher-inner.sh`

```bash
#!/usr/bin/env bash
set -euo pipefail

export XDG_SESSION_TYPE=wayland
export XDG_CURRENT_DESKTOP=KDE
export XDG_SESSION_DESKTOP=KDE
export DESKTOP_SESSION=arcade
export QT_QPA_PLATFORM=wayland
export GDK_BACKEND=wayland

exec kwin_wayland \
  --drm \
  --xwayland \
  --no-lockscreen \
  --exit-with-session=/var/home/arcade/app-session.sh
```

Steam still requires XWayland. The `--xwayland` option starts KWin's rootless XWayland server and adds its `DISPLAY` and `XAUTHORITY` values to the environment of the session command.

Do not start the back-end before `kwin_wayland`. Processes started before KWin cannot inherit the display environment created by the compositor, so Steam exits with `Unable to open X11 display`.

### `/var/home/arcade/app-session.sh`

Save the following script as `/var/home/arcade/app-session.sh`, replacing the existing file when upgrading:

```bash
#!/usr/bin/env bash
set -euo pipefail

BACKEND=/var/home/arcade/arcade-champion/back-end/back-end
FRONTEND=/var/home/arcade/arcade-champion/tauri/target/release/arcade-champion

if [[ ${1:-} == --run ]]; then
  steam -silent -noverifyfiles &
  "$BACKEND" &
  exec "$FRONTEND"
fi

export ARCADE_KIOSK_SUPERVISOR_PID=$$
stop_flatpaks() {
  local instances instance
  command -v flatpak >/dev/null || return 0
  instances=$(flatpak ps --columns=instance) || return 0
  while read -r instance; do
    [[ -n "$instance" ]] || continue
    flatpak kill "$instance" || true
  done <<< "$instances"
}

scope=arcade-kiosk-$$.scope
restart=0
trap 'restart=1' USR1
trap 'exit 0' INT TERM
trap 'systemctl --user stop "$scope" || true' EXIT

while true; do
  restart=0
  systemd-run --user --scope --unit="$scope" -- /bin/bash "$0" --run &
  runner=$!
  status=0
  wait "$runner" || status=$?
  if (( ! restart )); then
    exit "$status"
  fi

  systemctl --user stop "$scope"
  wait "$runner" 2>/dev/null || true
  stop_flatpaks
done
```

The launcher uses a systemd user scope to group Steam, the back-end, the front-end, and their game processes. A gamepad restart stops the scope and closes all running Flatpak apps for the current user, including apps unrelated to the kiosk, before starting a fresh kiosk. A normal front-end exit instead ends the launcher, allowing KWin to return to the login screen.

KWin starts this script only after the Wayland and XWayland displays are available. Both the back-end and front-end therefore inherit the same `WAYLAND_DISPLAY`, `DISPLAY`, `XAUTHORITY`, and DBus session values. Games launched by the back-end inherit them in turn.

Steam is started silently inside the same display environment. The back-end launches a Steam game on Linux with `steam -applaunch <appID>` instead of relying on `xdg-open` and the desktop's `steam://` URL handler, which is not reliably available in this minimal session.

Make all scripts executable:

```bash
chmod 0755 /var/home/arcade/session-launcher.sh
chmod 0755 /var/home/arcade/session-launcher-inner.sh
chmod 0755 /var/home/arcade/app-session.sh
```

This is intentionally a **minimal KWin kiosk session**, not a complete Plasma desktop.

## Desktop entry

Needs to be bundled into a RPM package because it should be added in /usr, which is immutable on Bazzite.

Create a Fedora development container:

```bash
toolbox create --container rpm-builder
toolbox enter --container rpm-builder
```

Inside the container, install the build tool:

```bash
sudo dnf install -y rpm-build
```

Still inside the toolbox container, run:

```bash
mkdir -p ~/rpmbuild/{BUILD,BUILDROOT,RPMS,SOURCES,SPECS,SRPMS}
```

Create the session file:

```bash
cat > ~/rpmbuild/SOURCES/arcade.desktop <<'EOF'

[Desktop Entry]
Type=Application
Name=Arcade Champion
Comment=Arcade Champion kiosk session
Exec=/var/home/arcade/session-launcher.sh
TryExec=/var/home/arcade/session-launcher.sh
DesktopNames=KDE
EOF
```

Create the package specification:

```bash
cat > ~/rpmbuild/SPECS/arcade-champion-session.spec <<'EOF'
Name:           arcade-champion-session
Version:        1.0
Release:        1%{?dist}
Summary:        Arcade Champion Wayland session
License:        MIT
BuildArch:      noarch
Source0:        arcade.desktop

%description
Plasma Login Wayland session entry for Arcade Champion.

%install
install -Dpm 0644 %{SOURCE0} \
%{buildroot}%{_datadir}/wayland-sessions/arcade.desktop

%files
%{_datadir}/wayland-sessions/arcade.desktop
EOF
```

Build it:

```bash
rpmbuild -bb ~/rpmbuild/SPECS/arcade-champion-session.spec
```

Exit the toolbox:

```bash
exit
```

Your home directory is shared with Toolbox, so the RPM created in `~/rpmbuild/` is visible from the Bazzite host as well.

Layer it into the Bazzite deployment:

```bash
sudo rpm-ostree install ~/rpmbuild/RPMS/noarch/arcade-champion-session*
```
Cleanup:

```bash
rm -rf ~/rpmbuild
```

Then reboot into the new deployment:

```bash
systemctl reboot
```

After the reboot:

```bash
ls -l /usr/share/wayland-sessions/
```

Expected:

```text
arcade.desktop
plasma.desktop
```

## Plasma Login configuration

Reboot, try to log in using the Arcade Champion session. If everything works well, go to System Settings \-> Connexion screen and enable autologin in this session, and also relogin (see the reset button above).

## Hide the mouse cursor

WebKit only applies the front-end's `cursor: none` on a mouse event, so an idle cursor stays visible. Let KWin hide it after 10 seconds of inactivity (same delay as the front-end), while the front-end keeps it hidden on small mouse movements:

```bash
kwriteconfig6 --file kwinrc --group Plugins --key hidecursorEnabled true
kwriteconfig6 --file kwinrc --group Effect-hidecursor --key InactivityDuration 10
```

This is the same as System Settings \-> Desktop Effects \-> Hide Cursor in a regular Plasma session. Log out and back in to apply.

## Let games open on top of the kiosk

The back-end starts Fightcade by running its command directly, which gives the game window no activation token. With KWin's default focus-stealing prevention, that window opens windowed behind the fullscreen kiosk. Nothing else competes for focus on the cabinet, so turn the prevention off:

```bash
kwriteconfig6 --file kwinrc --group Windows --key FocusStealingPreventionLevel 0
```

Log out and back in to apply.

## Custom loading screen

### 1. Build the theme RPM

```bash
cd boot
toolbox create --container rpm-builder # or toolbox enter rpm-builder
rpmbuild --define "_topdir $(pwd)/rpmbuild" -ba rpmbuild/SPECS/custom-plymouth-theme.spec
exit
```

### 2. Layer it into the ostree

```bash
sudo rpm-ostree install rpmbuild/RPMS/noarch/... # You need to pass the actual package name
```

### 3. Select the theme

```bash
sudo plymouth-set-default-theme arcade -R
```

### 4. Regenerate initramfs

```bash
sudo rpm-ostree initramfs --enable --reboot
```

## Speed up boot

In the BIOS, turning on Fast Boot and turning off network boot (PXE), CSM, and any boot devices you don't use usually saves several seconds.

Turn off network readiness wait:

```bash
sudo systemctl disable NetworkManager-wait-online.service
```

Auto hide the GRUB:

```bash
sudo grub2-editenv - set menu_auto_hide=1
```

GRUB will only show when you press Shift or Esc, or on a failed boot.

The initramfs is built to boot on any hardware. Most of it is drivers and firmware the cabinet doesn't use.
`dracut/99-zz-arcade.conf` shrinks the initramfs and stops force-loading the NVIDIA driver, so the theme shows right after GRUB instead of after a blank screen: 

```bash
sudo cp dracut/99-zz-arcade.conf /etc/dracut.conf.d/ && rpm-ostree initramfs --disable && rpm-ostree initramfs --enable --reboot
```

To revert, remove the file and run the same `--disable`/`--enable` pair.

/!\ Note: in case of a change in hardware, this needs to be disabled and a new corresponding file regenerated.

