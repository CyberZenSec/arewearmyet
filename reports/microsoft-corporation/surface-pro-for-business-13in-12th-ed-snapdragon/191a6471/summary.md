# Hardware report: Microsoft Corporation Surface Pro for Business 13in 12th Ed Snapdragon

| | |
|---|---|
| Manufacturer | Microsoft Corporation |
| Product | Surface Pro for Business 13in 12th Ed Snapdragon |
| SKU | Surface_Pro_for_Business_13in_12th_Ed_Snapdragon_2085 |
| Family | Surface |
| Version | 124I:00138T:000M:0000000F:0B:04C:12M:02D:04U:02T:2R:10 |
| Baseboard | Microsoft Corporation Surface Pro for Business 13in 12th Ed Snapdragon |
| Firmware | Microsoft Corporation 8.5140.155 (07/28/2026) |
| Processor | Snapdragon X2 Elite @ 4.03 GHz |
| Panel | SDC423a |
| Windows | Windows 11 Professional 26H1 (build 28000.3782, Arm64) |
| Report | 191a6471, 2026-12-15, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- ba993c49-8536-5b67-8ef3-c2a488aa0c7f
   1 MFP---BvRr-- 81613773-3f1a-599f-adab-713aea8678ae
   2 M-P---BvRr-- 9c691a7c-de5c-5ef1-b7e7-4a49a53c67ec
   3 MFPSmp------ 816e591f-0165-590c-bff0-d47589f6fc7b
   4 MFPS-------- 9203aa68-c78d-5a17-a1f5-78c69a6b8bbd
   5 MFP--------- f0f9083a-913e-56f1-ae0b-7af46affe50e
   6 M--Smp------ 9c65534f-e447-5dfb-9e71-878067dd55a3
   7 M--S-------- acfec04d-274f-589e-ac72-c3defc92ee0c
   8 M-P-mp------ 3540889b-9268-50c0-8851-419acb0ed941
   9 M-P--------- e28782dd-88ea-50c5-be98-c2e359138487
  10 MF--mp------ 43d8dd52-64d8-548b-8f75-da80ef52e029
  11 MF---------- ca2e5189-1d32-509f-88a0-d4ebcc721899
  12 M---------e- aca387a9-183e-5da9-8f9d-f460c3f50f54
  13 M---mp------ 65c1bc6b-63e0-58ac-8410-e1b2e9a961a2
  14 M----------- cc0aea32-ad2c-5013-8bed-cede6be8c9f4
ext0 MFP--------E dc6102f3-031c-57c4-bb1a-2e204bd279ba
ext1 MF---------E 03f909f8-45ca-5e17-8277-e99b266fd5da
ext2 M--S-------E ba919eaf-4bd6-5ec8-b132-a99fe0950b68
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 19 ACPI tables (facp, dsdt, ssdt, apic, bert, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, rgrt, sdev, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 287 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 506 firmware files in 220 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 220 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3160 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 13 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 6 registry values and properties named as serial numbers, addresses or identifiers
