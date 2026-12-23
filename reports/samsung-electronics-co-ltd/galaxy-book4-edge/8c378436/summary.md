# Hardware report: SAMSUNG ELECTRONICS CO., LTD. Galaxy Book4 Edge

| | |
|---|---|
| Manufacturer | SAMSUNG ELECTRONICS CO., LTD. |
| Product | Galaxy Book4 Edge |
| SKU | GALAXY A5A5-PAKX |
| Family | Galaxy Book4 Edge |
| Version | 2.1 |
| Baseboard | SAMSUNG ELECTRONICS CO., LTD. NP960XMB-KB1DE |
| Firmware | SAMSUNG ELECTRONICS CO., LTD. P00AKX.039.240521.WY.1958 (05/21/2024) |
| Processor | Snapdragon(R) X Elite - X1E84100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | SDC4188 |
| Windows | Windows 11 Core 25H2 (build 26200.9457, Arm64) |
| Report | 8c378436, 2026-12-23, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- fab920c7-906c-5c49-98d9-ca5874415e28
   1 MFP---BvRr-- 74cfa076-d3a9-5f0a-87e6-4e32db7c18d4
   2 M-P---BvRr-- 9cad4893-6d86-589e-84e3-b47d319f85d6
   3 MFPSmp------ 6491abb5-c74d-55e4-9177-3c5dc26d05e1
   4 MFPS-------- f0353726-3e21-5ec9-ab33-d95d485c7109
   5 MFP--------- 613d0dcf-9d03-51a3-b87f-ce3fff939dd0
   6 M--Smp------ 72bfc396-6ae7-5aee-ba42-6e8bd9fc26db
   7 M--S-------- e45a937a-853e-5c3b-aeb7-de037d453eab
   8 M-P-mp------ f008b072-3492-5a41-8638-2a60d0022ce4
   9 M-P--------- 0339244b-ab5d-5c54-a901-344543f4e40c
  10 MF--mp------ f008b072-3492-5a41-8638-2a60d0022ce4
  11 MF---------- 0339244b-ab5d-5c54-a901-344543f4e40c
  12 M---------e- b5ba5e91-fdc7-52c1-85b5-9a0da49c298f
  13 M---mp------ 2ea53688-f3ba-51e6-815b-b6f90389de6f
  14 M----------- ca0158e4-038b-5a84-8037-1b3cbf948d8a
ext0 MFP--------E 2d340d6e-a493-5dc0-9735-48a0d00dba48
ext1 MF---------E a2672a02-da1b-5d69-adfb-7eff43eed6f0
ext2 M--S-------E 380fa98c-b549-54d6-a774-cef10f572520
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 14 ACPI tables (facp, dsdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 271 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them; 1 without a working driver. Binary values are base64.
- `firmware.json`: 332 firmware files in 187 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 187 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3421 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- System serial number
- System UUID
- Memory serial numbers
- Memory asset tags
- Chassis serial number
- Chassis asset tag
- Processor serial number
- Baseboard serial number
- Baseboard asset tag
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 14 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 4 registry values and properties named as serial numbers, addresses or identifiers
