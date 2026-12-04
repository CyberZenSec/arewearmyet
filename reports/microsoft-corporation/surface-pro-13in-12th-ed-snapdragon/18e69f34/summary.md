# Hardware report: Microsoft Corporation Surface Pro 13in 12th Ed Snapdragon

| | |
|---|---|
| Manufacturer | Microsoft Corporation |
| Product | Surface Pro 13in 12th Ed Snapdragon |
| SKU | Surface_Pro_13in_12th_Ed_Snapdragon_2076 |
| Family | Surface |
| Version | 124I:00138T:000M:0000000F:0B:04C:10M:03D:14U:01T:2R:10 |
| Baseboard | Microsoft Corporation Surface Pro 13in 12th Ed Snapdragon |
| Firmware | Microsoft Corporation 7.4560.155 (04/27/2026) |
| Processor | Snapdragon X2 Plus @ 4.03 GHz |
| Panel | LGD07CF |
| Windows | Windows 11 Core 26H1 (build 28000.3501, Arm64) |
| Report | 18e69f34, 2026-12-03, tool 1.3.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 1ca12ad8-7a2f-5529-aa0d-d826d3d6417f
   1 MFP---BvRr-- b5be7889-afac-586e-98d6-0d80277a80f0
   2 M-P---BvRr-- b3fc4148-64f7-5f6e-9f47-590aa613a3d6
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
ext0 MFP--------E 86fa2062-e805-5257-959b-db5d8ef9144e
ext1 MF---------E b7310c25-673a-52ae-85b0-a324b930fe9f
ext2 M--S-------E 99adb400-2fd9-5fe7-b82e-d8013c5414f5
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 19 ACPI tables (facp, dsdt, ssdt, apic, bert, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, rgrt, sdev, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 278 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 495 firmware files in 218 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 218 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3095 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- Processor serial number
- System serial number
- System UUID
- Chassis serial number
- Baseboard serial number
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 24 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 6 registry values and properties named as serial numbers, addresses or identifiers
