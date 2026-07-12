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

The battery command reads available values from `/sys/class/power_supply`, including charge percentage, status, health, temperature, voltage, current, power, capacity or energy, cycle count, estimated time remaining, and identity. The exact fields depend on the power-supply driver. Some Android SELinux policies deny apps access to this directory even without traditional Unix permission errors; on those devices the command reports that access error and cannot operate without an additional privilege mechanism.
