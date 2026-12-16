# Hardware report: SAMSUNG ELECTRONICS CO., LTD. Galaxy Book Go (LTE)

| | |
|---|---|
| Manufacturer | SAMSUNG ELECTRONICS CO., LTD. |
| Product | Galaxy Book Go (LTE) |
| SKU | GALAXY A5A5-PAJS |
| Family | Galaxy Book Series |
| Version | 1.1 |
| Baseboard | SAMSUNG ELECTRONICS CO., LTD. NP345XLA-KB1DE |
| Firmware | SAMSUNG ELECTRONICS CO., LTD. P00AJS.044.251111.WY.1325 (11/11/2025) |
| Processor | Snapdragon (TM) 7c Gen 2 @ 2.55 GHz |
| Panel | AUO203d |
| Windows | Windows 11 Core 25H2 (build 26200.10075, Arm64) |
| Report | 4338fec4, 2026-12-09, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 6e4af798-15c9-5946-ba23-8dbf4061d598
   1 MFP---BvRr-- bb0de41b-97a2-55f3-a198-8645119bf25a
   2 M-P---BvRr-- 6424c152-8985-5bef-b434-f25fb5184960
   3 MFPSmp------ 2ed9f547-57f6-5ccf-a7d5-f7e632255914
   4 MFPS-------- 82e2ebed-8ade-5aec-ad6f-d040ef549d29
   5 MFP--------- 1997af35-39cc-579f-be9a-85ccfe042324
   6 M--Smp------ b1cf5c22-39c9-555f-97ce-ac00d5f725e4
   7 M--S-------- c3625f39-2d65-5331-b55a-bed8b2eb7aa7
   8 M-P-mp------ 17954a1e-5797-5354-9dd6-f62beeb4b1f1
   9 M-P--------- 8b389e7e-b3c5-5f2d-8f9f-7e6b238a9407
  10 MF--mp------ ec066dc6-037d-53a4-89ba-94a8aa2d53d1
  11 MF---------- f139ecb6-912d-56a7-b140-9ba326833643
  12 M---------e- b5ba5e91-fdc7-52c1-85b5-9a0da49c298f
  13 M---mp------ 33cfb050-ac0b-5846-b24d-4a121fd8cad7
  14 M----------- ca0158e4-038b-5a84-8037-1b3cbf948d8a
ext0 MFP--------E 8cbe519f-049b-5a4a-a7fb-326c91e13f8d
ext1 MF---------E f9af0b10-be6d-589f-a51d-56f05e33237b
ext2 M--S-------E 22bfc7e6-3470-5978-a38e-f40f6f8a6250
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 15 ACPI tables (facp, dsdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 240 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 204 firmware files in 157 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 157 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 4272 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- System serial number
- System UUID
- Memory serial numbers
- Memory asset tags
- Chassis serial number
- Chassis asset tag
- Baseboard serial number
- Baseboard asset tag
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 132 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 20 registry values and properties named as serial numbers, addresses or identifiers
