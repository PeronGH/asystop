# asystop

A one-shot system information tool for Qualcomm Snapdragon Android devices (and, where paths overlap, mainline Linux).

Only the CPU and generic memory readings target vanilla Linux kernels. Everything else reads sysfs paths that are specific to Qualcomm's downstream Android kernel — battery/USB `power_supply` attributes, the `bus_dcvs` DDR governor, SDE/DPU DRM connectors, and the UFS descriptor sysfs. On other hardware those sections will simply print nothing or an error per attribute.

## Build

```sh
go build -o asystop .
```

Common tasks are wired up in the `Makefile`:

```sh
make fmt    # gofmt -w .
make lint   # gofmt check + go vet
make test   # go test ./...
make check  # lint + test
```

## Usage

Run without a subcommand to print every section, each under a `[SECTION]` header:

```sh
./asystop
# On Android, most non-CPU sysfs is root-only:
sudo ./asystop
```

A section that fails prints `Error: ...` under its header and the tool moves on.

Each section is also available as its own subcommand: `cpu`, `memory`, `battery`, `charger`, `ufs`, `panel`.

## CPU

```sh
./asystop cpu               # default 500ms sampling interval
./asystop cpu --interval 1s
./asystop cpu -i 1s
```

Example output:

```text
CPU  FREQUENCY  MAX       BUSY
0    998 MHz    3629 MHz  12.4%
1    998 MHz    3629 MHz   7.1%
```

Frequency comes from each cpufreq policy's `scaling_cur_freq` and `cpuinfo_max_freq`, expanded through `affected_cpus` to every CPU the policy covers. Utilization is sampled twice `interval` apart:

- Preferred source: per-CPU counters from `/proc/stat` (`busy = 1 − Δidle/Δtotal`).
- Fallback when `/proc/stat` is missing or unreadable: cumulative `cpuidle/state*/time` counters (`busy = 1 − Δidle/Δwall`).

CPUs offline at sample time or without a readable cpufreq policy are skipped. The command errors out if no CPU has both a usable frequency and utilization source.

## Memory

```sh
./asystop memory
sudo ./asystop memory   # zram stats are often root-only on Android
```

Reads a fixed list of paths and prints whichever ones exist:

- `MemTotal` from `/proc/meminfo`.
- DDR governor state from `/sys/devices/system/cpu/bus_dcvs/DDR/` — current, `hw_min_freq`, `hw_max_freq`.
- DDR client votes (bandwidth monitor and memlat for gold / prime / gold-compute clusters). These paths embed a device-tree address (`31091000.qcom,bwmon-ddr`) and cluster names, so they are specific to particular Qualcomm SoCs.
- DMA heap pool total from `/sys/kernel/dma_heap/total_pools_kb`.
- zram0 capacity, algorithm, and derived stats from `mm_stat`: data stored, compressed size, physical memory, compression ratio, and memory saved.

## Battery

```sh
./asystop battery
sudo ./asystop battery
```

Reads `/sys/class/power_supply/battery` (only that one node — other supplies are not scanned). Prints whichever of the following are present, in this order: type, present, status, health, charge type, charge (%), open-circuit voltage, voltage, maximum voltage, current, charge control limit and its maximum, temperature, technology, charge counter, cycles, design and full charge, model, average and instantaneous time-to-full, average time-to-empty, and instantaneous and average power.

Missing files are silently omitted. Permission errors are rendered inline as `permission denied` next to the label.

## Charger

```sh
./asystop charger
sudo ./asystop charger
```

Reads two sources and prints attributes in this order:

- `/sys/class/power_supply/usb`: online, USB type (selected `[...]` from the list), voltage, maximum voltage, current, maximum current, input current limit, temperature.
- `/sys/class/typec/port0` and `port0/port0-partner`: power role, data role, PD operation mode, PD revision, Type-C revision, and partner accessory mode.

Qualcomm's `power_supply/usb` interface does not expose charger identity, so only negotiated electrical and protocol state is shown. Missing files are omitted; permission errors are inline.

## UFS

```sh
./asystop ufs
sudo ./asystop ufs
```

Reads UFS descriptor sysfs relative to `/sys/class/scsi_host/host0/device/..`. Fields, in order: manufacturer, product, revision, UFS version (from `specification_version`), manufacturer ID, manufacturing date, raw capacity (blocks × 512 B, printed in GB), pre-EOL status with normal/warning/urgent label, lifetime estimates A and B annotated with the 10% JEDEC bucket, and current link power info (gear, lanes, mode, rate, link state).

## Panel

```sh
./asystop panel
sudo ./asystop panel
```

Reads fixed Qualcomm SDE/DPU DRM sysfs paths — `card0-DSI-1`, `sde-conn-2-DSI-1`, `panel0-backlight`, and `card0-sde-crtc-0` — so this section is tightly coupled to a single-DSI Snapdragon panel layout. Reports vendor identity fields from `/proc/devinfo/lcd`, the monitor text descriptor from the connector EDID, and the Oplus hardware panel ID when available. It also reports connector status, enabled, DPMS, connector ID; supported resolutions, refresh rates, and mode types (command/video) parsed from the connector `modes` file; panel power state and TWM flag; backlight brightness (current / max with percentage), actual brightness, backlight power, backlight type, brightness scale; and measured FPS with its sample period.
