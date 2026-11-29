# Hardware report: ASUS Zenbook A14 UX3407NA

| | |
|---|---|
| Manufacturer | ASUS |
| Product | Zenbook A14 UX3407NA |
| Family | Zenbook A14 |
| Version | 1.0        |
| Baseboard | ASUSTeK COMPUTER INC. UX3407NA |
| Firmware | Insyde UX3407NA.315 (07/23/2026) |
| Processor | Snapdragon(R) X2 Elite - X2E88100 - Qualcomm Oryon(TM) CPU |
| Panel | SDC420D |
| Windows | Windows 11 Core 26H1 (build 28000.3501, Arm64) |
| Report | 32666605, 2026-11-28, tool 1.3.0 |

## Hardware IDs (CHIDs)

```
   1 MFP---BvRr-- 41f6764b-4ac0-513e-95e0-e628afb76335
   2 M-P---BvRr-- 674ec741-b879-5d32-aff7-ec8d0c4f41eb
   5 MFP--------- b680d605-b115-5d67-b413-93f44ff3220a
   8 M-P-mp------ 16ae4df2-f7ce-59fb-82be-33464322d7ee
   9 M-P--------- 7a71569d-bdb8-5feb-bf86-3c17d3eece44
  10 MF--mp------ c0717bbf-62ca-5ab1-a76b-75f3fd1bc013
  11 MF---------- 5d0f45c0-12f0-52b8-ab63-de918ae8398b
  12 M---------e- a29d04c1-686b-5861-9ff7-cadf33cbcb97
  13 M---mp------ d5b220de-1d41-5864-b380-78b513e8d9cd
  14 M----------- c4e7b7b9-2520-5397-8040-8ac279f540d8
ext0 MFP--------E 104cf5dc-2b5c-53b6-8764-9b2624103508
ext1 MF---------E 2eb268d7-7b56-5d64-947f-439bfa3d7a7d
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 18 ACPI tables (facp, dsdt, apic, bert, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 272 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 430 firmware files in 189 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 189 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3592 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- System serial number
- System UUID
- Baseboard serial number
- Baseboard asset tag
- Chassis serial number
- Chassis asset tag
- Processor serial number
- Battery serial number
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 25 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 5 registry values and properties named as serial numbers, addresses or identifiers
