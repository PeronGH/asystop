# asystop

A one-shot, rootless Linux/Android CPU frequency and utilization snapshot. It reads CPUFreq and CPUIdle counters under `/sys/devices/system/cpu`; it does not use `/proc/stat`.

```sh
go build -o asystop .
./asystop
./asystop -interval 1s
```

Example output:

```text
CPU  FREQUENCY  BUSY
0       998 MHz   12.4%
1       998 MHz    7.1%
```

Frequency is the policy's `scaling_cur_freq`. Busy percentage is sampled from every core's cumulative CPUIdle state counters and calculated as `1 - Δidle / Δwall`. Availability depends on the kernel exposing readable CPUFreq and CPUIdle sysfs attributes.
