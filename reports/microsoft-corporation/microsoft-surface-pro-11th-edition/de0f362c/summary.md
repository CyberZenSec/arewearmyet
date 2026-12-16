# Hardware report: Microsoft Corporation Microsoft Surface Pro, 11th Edition

| | |
|---|---|
| Manufacturer | Microsoft Corporation |
| Product | Microsoft Surface Pro, 11th Edition |
| SKU | Surface_Pro_11th_Edition_For_Business_2085 |
| Family | Surface |
| Version | 124I:00117T:000M:0000000F:0B:08C:10M:01D:11U:08T:1R:21 |
| Baseboard | Microsoft Corporation Microsoft Surface Pro, 11th Edition |
| Firmware | Microsoft Corporation 175.449.235 (08/05/2026) |
| Processor | Snapdragon(R) X 10-core X1P64100 @ 3.40 GHz |
| Panel | LGD077b |
| Windows | Windows 11 Professional 26H2 (build 26300.10075, Arm64) |
| Report | de0f362c, 2026-12-09, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 1cd8cad2-6974-531e-b164-b8ceaa3d96ed
   1 MFP---BvRr-- 68be5d65-c360-5c82-9416-a3c39775aab0
   2 M-P---BvRr-- 9bef7ab8-b62a-5610-94b7-4095808b544c
   3 MFPSmp------ 64fbb7cb-3c5b-5fd7-a361-41d1d0ef2ff2
   4 MFPS-------- fa26249f-6748-5ff3-8f78-b9cf9ab4ed2f
   5 MFP--------- c9c14db9-2b61-597a-a4ba-84397fe75f63
   6 M--Smp------ a362faea-8d41-5642-a48e-c0349d96ad60
   7 M--S-------- fdc060ef-c134-5735-8b51-bfb157640a5c
   8 M-P-mp------ 06128fee-87dc-50f6-8a3f-97cd9a6d8bf6
   9 M-P--------- 84b2e1d1-e695-5f41-8c41-cf1f059c616a
  10 MF--mp------ 16a47337-1f8b-5bd3-b3bd-8e50b31cb1c9
  11 MF---------- ca2e5189-1d32-509f-88a0-d4ebcc721899
  12 M---------e- aca387a9-183e-5da9-8f9d-f460c3f50f54
  13 M---mp------ fdef4ae0-6bfb-5706-8aae-a565639505f5
  14 M----------- cc0aea32-ad2c-5013-8bed-cede6be8c9f4
ext0 MFP--------E 26f0f85f-48fb-5d0b-b671-9e70dc8e83d5
ext1 MF---------E dac465e6-ddc3-5777-a3f7-a0ce47d41e1d
ext2 M--S-------E 9e2252a1-0d64-533f-af4e-537ac8036544
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 17 ACPI tables (facp, dsdt, ssdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 316 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 420 firmware files in 218 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 218 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3747 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 28 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 6 registry values and properties named as serial numbers, addresses or identifiers
