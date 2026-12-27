# Boot sequence debug: agent handoff

You are running **on the arcade cabinet** (Bazzite, Fedora Atomic, user `arcade`). Your job is to collect facts about the boot, confirm or reject the hypotheses below, and, only with the user's OK, try the fixes one at a time. Follow the steps in order and don't improvise beyond them.

## Context

A video of a cold boot shows 33 s from power button to the home screen. Times are from the video (t=0 is the power button):

| Video time | On screen |
|---|---|
| 0–7 s | Monitor off (firmware) |
| 7–11.5 s | MSI text POST screen ("Press DEL…", USB/SATA device list) |
| 11.5–12.5 s | **GRUB menu visible** with a 1 s countdown, although `menu_auto_hide=1` was set |
| 13–17.5 s | Text `Booting 'Bazzite (ostree:0)'` |
| 18–24 s | Blank, **no splash** |
| 24–25.5 s | Monitor loses signal (NVIDIA modeset) |
| 26–26.5 s | **Arcade Plymouth theme, visible only ~1 s** |
| 27–30.5 s | Black KWin desktop, cursor in the middle |
| 31 s | Front-end home screen |

The kernel starts around video 13–17 s, so kernel time (`journalctl -o short-monotonic`) ≈ video time minus ~15 s. For example, the NVIDIA modeset should appear around monotonic 7–10 s.

Relevant setup: `boot/dracut/99-zz-arcade.conf` (in this repo) omits the NVIDIA driver from the initramfs. NVIDIA then loads from the root filesystem, and Plymouth is *supposed* to draw on `simpledrm` until then. The Plymouth theme is `arcade` (`boot/themes/`). The kiosk session is described in `KIOSK_SETUP.md`.

### Hypotheses to confirm or reject

- **H1**: Plymouth ignores `simpledrm` unless `plymouth.use-simpledrm` is on the kernel command line, so nothing is drawn until NVIDIA loads. That would explain the 18–24 s blank.
- **H2**: The `arcade` theme might be missing from the initramfs, so the splash can only start after switch-root.
- **H3**: GRUB shows the menu because `boot_success` was not 1 (it is set by a user timer 2 min after login), or because the GRUB config ignores `menu_auto_hide` altogether.
- **H4**: Firmware Fast Boot / Full Screen Logo are off (the text POST screen suggests it). Only the human can change this.
- **H5**: The initramfs is still large, which makes GRUB slow to load it.

## Rules

- **Read-only by default.** Change nothing until the user approves a specific Phase 2 step. Make one change per reboot.
- **Never reboot yourself.** Ask the user to reboot, and to watch or film the screen. Your session dies on reboot. Before asking, write your progress to the report.
- **Never**: edit anything under `/boot` by hand, run `grub2-install`, `grub2-mkconfig`, `bootupctl update`, `efibootmgr`, `dracut`, `rpm-ostree upgrade/rebase/reset/cleanup/install/uninstall`, change BIOS settings, edit KWin config, kill KWin/Steam/back-end/the session, or edit files in this repo.
- If `rpm-ostree status` shows a **staged/pending** deployment (more than the booted one plus an older rollback), stop and ask the user before any `rpm-ostree` change.
- **sudo**: run `sudo -n true`. If that fails (password needed), don't try to work around it. Print the exact command for the user to run in a terminal, and read its output file afterwards.
- `/tmp` is wiped on reboot. Keep everything in `/var/tmp/boot-debug/`.
- Report facts with command output, not guesses. If a command fails or prints something unexpected, record it and move on.

## State and report

- Work directory: `/var/tmp/boot-debug/` (`mkdir -p` it).
- Report: `/var/tmp/boot-debug/report.md`. Append to it after every step. When you start, if it already exists, read it and continue from the last completed step.
- When the user restarts you after a reboot, they will say "continue BOOT_DEBUG.md". Read the report and resume.

## Phase 1: Collect (read-only, no reboot)

### 1a. Without sudo

```bash
mkdir -p /var/tmp/boot-debug
{
set -x
rpm-ostree status
uname -r
cat /proc/cmdline
rpm -q plymouth grub2-efi-x64 kernel
plymouth-set-default-theme
ls /usr/share/plymouth/themes/
cat /etc/plymouth/plymouthd.conf
cat /usr/share/plymouth/plymouthd.defaults
rpm-ostree initramfs
cat /etc/dracut.conf.d/*.conf
cat /etc/default/grub
ujust --show configure-grub
systemd-analyze
systemd-analyze blame | head -25
systemd-analyze critical-chain
systemctl is-enabled NetworkManager-wait-online.service
systemctl --user list-timers --all | grep -i grub
systemctl status display-manager --no-pager | head -5
grep -rniE "autologin|relogin|^Session|^User" /etc/plasmalogin.conf /etc/plasmalogin.conf.d /etc/sddm.conf /etc/sddm.conf.d
lspci -nnk | grep -A3 -E "VGA|3D"
lsblk -d -o NAME,MODEL,ROTA,TRAN,SIZE
cat /var/home/arcade/session-launcher.sh /var/home/arcade/session-launcher-inner.sh /var/home/arcade/app-session.sh
head -3 ~/.config/arcade-champion/arcade-champion.log
uptime -s
} > /var/tmp/boot-debug/collect.txt 2>&1
systemd-analyze plot > /var/tmp/boot-debug/boot-1.svg
```

If `ujust --show configure-grub` fails, use `grep -rn -A40 'configure-grub' /usr/share/ublue-os/just/` instead.

### 1b. With sudo

Run this yourself if `sudo -n true` works. Otherwise ask the user to paste it into a terminal on the cabinet.

```bash
sudo bash -c '
set -x
journalctl -b -o short-monotonic --no-pager | grep -iE "simpledrm|nvidia|plymouth|fbcon|efifb|\[drm\]" | head -80
journalctl -b -o short-monotonic --no-pager | grep -iE "plymouth-quit|plasmalogin|sddm|New session|kwin_wayland|Xwayland|steam" | head -60
grub2-editenv list
grep -nE "timeout|menu_auto_hide|boot_success|blscfg|user\.cfg|configs\.d|BEGIN|bootupd" /boot/grub2/grub.cfg | head -60
ls -la /boot/grub2/
bootupctl status
find /boot/ostree -name "initramfs-*.img" -exec ls -lh {} \;
DIR=$(grep -o "BOOT_IMAGE=[^ ]*" /proc/cmdline | sed -E "s/^BOOT_IMAGE=(\([^)]*\))?//; s|/vmlinuz.*||; s|^/boot||")
IMG=/boot$DIR/initramfs-$(uname -r).img
ls -lh "$IMG"
lsinitrd -f etc/plymouth/plymouthd.conf "$IMG"
lsinitrd "$IMG" | grep -iE "plymouth/themes/|nvidia" | head -40
dmidecode -t bios -t baseboard | grep -E "Manufacturer|Product Name|Version|Release Date"
' > /var/tmp/boot-debug/sudo-collect.txt 2>&1
```

If `IMG` doesn't exist, run the two `lsinitrd` lines on each file printed by `find`, and note which one matches `BOOT_IMAGE` in `/proc/cmdline`.

### 1c. Interpret and write the report

Fill in this table in `report.md`. Quote the line that proves each answer.

| Check | Healthy | Meaning if not |
|---|---|---|
| `/proc/cmdline` has `rhgb` and `quiet` | yes | Plymouth may run in text mode. Report it |
| `/proc/cmdline` has `plymouth.use-simpledrm` | (expected: no) | No → supports H1 |
| `plymouth-set-default-theme` prints | `arcade` | Wrong theme selected |
| initramfs `plymouthd.conf` has `Theme=arcade` and the image lists `usr/share/plymouth/themes/arcade/` | yes | No → **H2 confirmed** |
| initramfs contains nvidia files | no | Yes → the dracut conf wasn't applied |
| initramfs size | note it (< 50 MB is good) | Large → H5 |
| Journal: monotonic time of `simpledrm` init, `nvidia-drm` init, Plymouth start/quit, display manager start, `kwin_wayland`, back-end start | note each | Build a timeline and map it to the video table above |
| `grub2-editenv list`: `menu_auto_hide`, `boot_success`, `boot_indeterminate` | `menu_auto_hide=1`, `boot_success=1` | `boot_success=0` → H3 (previous boot not marked good) |
| `grub.cfg` contains `menu_auto_hide` handling | yes | No → the config ignores it (H3, static config). Note any `timeout=` lines |
| `grub-boot-success.timer` exists for the user | yes | No → `boot_success` never gets set (H3) |
| `systemd-analyze` kernel / initrd / userspace | note each | Firmware/loader times may be missing with GRUB, which is normal |
| `blame`: units over 1 s | note them | Candidates to look at; don't disable anything |
| `NetworkManager-wait-online` | `disabled` | Report it |
| `ujust --show configure-grub` | note what the "hide" option does | Needed for step 2B |
| BIOS vendor/board/version | note it | The human needs it for the BIOS checklist |

Then **stop**. Give the user a short summary: which hypotheses are confirmed or rejected, the timeline, and which Phase 2 steps you suggest. Wait for their approval.

## Phase 2: Experiments (one per reboot, user approval each time)

For each step: record the change in the report, ask the user to reboot and to note what the screen shows (ideally a new video), then after the reboot run the **after-boot check** and append the results.

**After-boot check** (N = boot number):

```bash
cat /proc/cmdline
systemd-analyze
systemd-analyze plot > /var/tmp/boot-debug/boot-N.svg
sudo journalctl -b -o short-monotonic --no-pager | grep -iE "simpledrm|nvidia-drm|plymouth|kwin_wayland" | head -40
```

### 2.0 Only if H2 is confirmed: put the theme into the initramfs

```bash
sudo plymouth-set-default-theme arcade
sudo rpm-ostree initramfs --disable && sudo rpm-ostree initramfs --enable
```

Verify after reboot: re-run the two `lsinitrd` lines from 1b. Expected: the splash appears earlier.

### 2A. Let Plymouth draw on simpledrm (H1)

```bash
sudo rpm-ostree kargs --append-if-missing=plymouth.use-simpledrm --append-if-missing=plymouth.debug
```

Verify after reboot:
- `/proc/cmdline` contains both arguments.
- `sudo grep -iE "simpledrm|renderer|device" /var/log/plymouth-debug.log | head -40` shows Plymouth opening the simpledrm device, then the NVIDIA one.
- The user sees the splash right after the GRUB/BIOS screen (around video 18 s instead of 26 s). One short blink when NVIDIA takes over is expected.

Afterwards, remove the debug flag (keep `use-simpledrm` if it helped):

```bash
sudo rpm-ostree kargs --delete=plymouth.debug
```

Rollback: `sudo rpm-ostree kargs --delete=plymouth.use-simpledrm`

### 2B. Hide GRUB (H3)

Only use the Bazzite recipe. First show the user what `ujust --show configure-grub` does (from 1a) and get an OK. If the recipe takes the option as an argument (e.g. `ujust configure-grub hide`), run that. If it only works interactively, ask the user to run `ujust configure-grub` and pick **hide**. If the recipe doesn't exist, stop and report.

Verify after reboot: no GRUB menu, and ideally no `Booting…` text. Ask the user to test once that holding **Esc** (or Shift) during boot still shows the menu, so they can recover.

Rollback: `ujust configure-grub`, then pick unhide/show.

### 2C. Optional: Steam's effect on app start-up

The goal is to see whether `steam -silent` slows the front-end's first paint.

```bash
cp /var/home/arcade/app-session.sh /var/tmp/boot-debug/app-session.sh.bak
sed -i 's/^steam -silent &/# steam -silent \&/' /var/home/arcade/app-session.sh
grep -n steam /var/home/arcade/app-session.sh
```

Ask the user to reboot and time how long it takes from the splash disappearing to the home screen. Then restore and verify:

```bash
cp /var/tmp/boot-debug/app-session.sh.bak /var/home/arcade/app-session.sh
diff /var/tmp/boot-debug/app-session.sh.bak /var/home/arcade/app-session.sh && echo restored
```

Always restore, even if the test was inconclusive.

## Human-only: BIOS checklist (H4)

Give this list to the user, together with the board model from 1b. MSI option names vary by board; look under Settings › Boot and Settings › Advanced › Windows OS Configuration.

- **Full Screen Logo Display**: Enabled. Shows a logo instead of the text POST, and Fedora keeps it on screen until the splash.
- **Windows 10 WHQL Support**: Enabled, then **MSI Fast Boot** (or Fast Boot): Enabled.
- **Memory Fast Boot**: Enabled.
- With MSI Fast Boot on, DEL no longer works at power-on. To enter the BIOS, run `systemctl reboot --firmware-setup` from a terminal or SSH (the human types it, not you).

## Final report

Finish `report.md` with:

1. **Hypotheses**: H1–H5, each confirmed/rejected/unknown, with the evidence line.
2. **Boots table**: boot #, change applied, `systemd-analyze` totals, what the user saw.
3. **What was kept and what was rolled back**, with the current `/proc/cmdline`.
4. **Open questions** for the developer.

Tell the user the report is ready. They will bring it back to the dev machine, where `KIOSK_SETUP.md` gets updated.
