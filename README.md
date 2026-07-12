# asystop

A one-shot, rootless Linux/Android CPU frequency and utilization snapshot. It reads CPUFreq and CPUIdle counters under `/sys/devices/system/cpu`; it does not use `/proc/stat`.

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

Frequency is the policy's `scaling_cur_freq`, and max is its hardware limit from `cpuinfo_max_freq`. Busy percentage is sampled from every core's cumulative CPUIdle state counters and calculated as `1 - Δidle / Δwall`. Availability depends on the kernel exposing readable CPUFreq and CPUIdle sysfs attributes.

## Battery snapshot

```sh
./asystop battery
```

The battery command reads fixed attributes under `/sys/class/power_supply/battery`, including charge percentage, status, health, temperature, voltage, current, power, capacity or energy, cycle count, estimated time remaining, and identity. Missing attributes are omitted and permission errors are shown inline.

## Charger snapshot

```sh
./asystop charger
```

The charger command reads the generic Qualcomm USB power-supply attributes under `/sys/class/power_supply/usb`. It shows online state, USB or PD type, current and maximum voltage, current and maximum current, input current limit, and connector temperature when exposed by the driver. It does not enumerate sysfs or attempt to identify a charger, because Qualcomm's generic interface exposes no charger identity.
