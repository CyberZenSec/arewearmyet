# Hardware report: Microsoft Corporation Surface Pro 13in 12th Ed Snapdragon

| | |
|---|---|
| Manufacturer | Microsoft Corporation |
| Product | Surface Pro 13in 12th Ed Snapdragon |
| SKU | Surface_Pro_13in_12th_Ed_Snapdragon_2076 |
| Family | Surface |
| Version | 124I:00138T:000M:0000000F:0B:04C:10M:02D:14U:01T:2R:10 |
| Baseboard | Microsoft Corporation Surface Pro 13in 12th Ed Snapdragon |
| Firmware | Microsoft Corporation 8.5140.155 (07/28/2026) |
| Processor | Snapdragon X2 Plus @ 4.03 GHz |
| Panel | LGD07cf |
| Windows | Windows 11 Core 26H1 (build 28000.3782, Arm64) |
| Report | 01f88b8d, 2026-12-21, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 77f6ebdb-c6af-5c8f-af31-d248b96d80bf
   1 MFP---BvRr-- 623f23c0-cf83-5ad5-8982-101182d7dc64
   2 M-P---BvRr-- d864dd0f-2c01-59f0-b6cf-f9813c2d8499
   3 MFPSmp------ 7dc9bd4f-05c7-5c14-a19a-fcf39e147fe0
   4 MFPS-------- d2c74220-dd0f-5bee-9eb6-17b7e4db6e13
   5 MFP--------- 9855103c-9033-551c-886c-fbc691b8eb1b
   6 M--Smp------ acabf3bf-2cbf-538e-bf59-d7082bcc27f8
   7 M--S-------- 977ddc72-2f26-5cd5-9b99-bb0cade87846
   8 M-P-mp------ 043210a4-af8a-5636-89eb-841d4831dc44
   9 M-P--------- 2cb60605-dd88-5cd1-be39-ffe0403fed02
  10 MF--mp------ 05c381ee-b46b-5d22-866e-9f0865133a8c
  11 MF---------- ca2e5189-1d32-509f-88a0-d4ebcc721899
  12 M---------e- aca387a9-183e-5da9-8f9d-f460c3f50f54
  13 M---mp------ a583c967-9639-5e90-8c84-5f3391651aab
  14 M----------- cc0aea32-ad2c-5013-8bed-cede6be8c9f4
ext0 MFP--------E 9ef8ea13-6649-571e-9a8d-c4974e5815be
ext1 MF---------E b0faeec2-9ba8-5a3a-8e5c-045ccdf40a6f
ext2 M--S-------E 0b444246-e146-5126-be30-516ff54c6f7d
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 19 ACPI tables (facp, dsdt, ssdt, apic, bert, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, rgrt, sdev, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 308 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 516 firmware files in 237 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 237 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3468 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- Processor serial number
- Battery serial number
- System serial number
- System UUID
- Chassis serial number
- Baseboard serial number
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 100 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 18 registry values and properties named as serial numbers, addresses or identifiers
