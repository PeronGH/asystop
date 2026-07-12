# asystop

A one-shot Linux/Android system information tool. CPU information is available without root on kernels with readable CPUFreq and CPUIdle sysfs attributes. Android commonly restricts other hardware sysfs data to root.

Run without a subcommand to print every section:

```sh
./asystop
# For all restricted hardware fields:
sudo ./asystop
```

Individual sections are also available as subcommands.

## CPU snapshot

```sh
go build -o asystop .
./asystop cpu
./asystop cpu --interval 1s
# Short form:
./asystop cpu -i 1s
```

Example output:

```text
CPU  FREQUENCY  MAX       BUSY
0    998 MHz    3629 MHz  12.4%
1    998 MHz    3629 MHz   7.1%
```

Frequency is the policy's `scaling_cur_freq`, and max is its hardware limit from `cpuinfo_max_freq`. When `/proc/stat` is readable, busy percentage comes directly from per-CPU scheduler counters. Otherwise, it falls back to cumulative CPUIdle state counters and `1 - Δidle / Δwall`. Availability depends on the kernel exposing readable CPUFreq data and either usage source.

## Battery snapshot

```sh
./asystop battery
# If Android denies access:
sudo ./asystop battery
```

The battery command reads the generic Qualcomm battery attributes at `/sys/class/power_supply/battery`. It reports available status, health, charge type and percentage, voltage, current, temperature, charge counters, cycle count, model, time estimates, and power. Missing attributes are omitted and permission errors are shown inline. On Android it will commonly need to be run as root:

## Charger snapshot

```sh
./asystop charger
```

The charger command reads fixed generic Qualcomm attributes at `/sys/class/power_supply/usb`. It reports online state, the selected USB or PD protocol, measured and maximum voltage and current, input current limit, connector temperature, power and data roles, PD and Type-C revisions, and accessory mode. Missing attributes are omitted and permission errors are shown inline. Qualcomm's generic interface does not expose charger identity. Android commonly requires root to read these attributes.

## UFS snapshot

```sh
./asystop ufs
# If Android denies access:
sudo ./asystop ufs
```

The UFS command reads the standard UFS descriptors and link information through `/sys/class/scsi_host/host0/device/..`. It reports device identity, UFS version, raw capacity, JEDEC pre-EOL and lifetime estimates, and current link configuration. Missing attributes are omitted and permission errors are shown inline.

## Panel snapshot

```sh
./asystop panel
# If Android denies access:
sudo ./asystop panel
```

The panel command reads fixed Qualcomm DRM and backlight sysfs attributes. It reports connector state, resolution, supported refresh rates, DSI mode, panel state, brightness, and measured frame activity. It does not read or interpret EDID. Missing attributes are omitted and permission errors are shown inline.

## Memory snapshot

```sh
./asystop memory
# Root may be needed for zram statistics:
sudo ./asystop memory
```

The memory command reports total usable memory without duplicating `/proc/meminfo`, plus Qualcomm DDR frequency, hardware range, bandwidth-monitor and CPU-cluster memory-latency votes, DMA heap pools, and high-value zram compression statistics. Missing attributes are omitted and permission errors are shown inline.
