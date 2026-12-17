# Hardware report: SAMSUNG ELECTRONICS CO., LTD. Galaxy Book4 Edge

| | |
|---|---|
| Manufacturer | SAMSUNG ELECTRONICS CO., LTD. |
| Product | Galaxy Book4 Edge |
| SKU | GALAXY A5A5-PVQB |
| Family | Galaxy Book4 Edge |
| Version | 1.0 |
| Baseboard | SAMSUNG ELECTRONICS CO., LTD. NP750XQB-KA6DE |
| Firmware | SAMSUNG ELECTRONICS CO., LTD. P00VQB.062.260625.MP.0726 (06/25/2026) |
| Processor | Snapdragon(R) X - X126100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | BOE0bf0 |
| Windows | Windows 11 Core 26H2 (build 26300.10251, Arm64) |
| Report | b2c419e7, 2026-12-16, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- cbddfdaa-2991-50b7-b2e2-b1cf93f639fb
   1 MFP---BvRr-- a75892b1-8996-5be5-b042-188a5daf4ac0
   2 M-P---BvRr-- b44bb7d6-1a53-58fe-9574-9423ea5e8c94
   3 MFPSmp------ b7066317-a9bc-5b91-b3b4-2fe71b826665
   4 MFPS-------- 3d280ab8-5a2b-5a09-b4a7-2d5daa3090fb
   5 MFP--------- 613d0dcf-9d03-51a3-b87f-ce3fff939dd0
   6 M--Smp------ 448418f9-0b7f-5db6-b55e-56abe4489724
   7 M--S-------- 05147d98-025d-505f-bf80-e8dfff975faf
   8 M-P-mp------ 1025edae-3c5a-530c-9ec3-63edea3ea4cf
   9 M-P--------- 0339244b-ab5d-5c54-a901-344543f4e40c
  10 MF--mp------ 1025edae-3c5a-530c-9ec3-63edea3ea4cf
  11 MF---------- 0339244b-ab5d-5c54-a901-344543f4e40c
  12 M---------e- b5ba5e91-fdc7-52c1-85b5-9a0da49c298f
  13 M---mp------ 6a30fb18-65b8-59b1-aec6-b3c8a7fb418b
  14 M----------- ca0158e4-038b-5a84-8037-1b3cbf948d8a
ext0 MFP--------E d1e9fd57-54fd-599a-a916-c528654f8c5a
ext1 MF---------E 525674cc-d5a0-5610-82cc-ad02d1c588ca
ext2 M--S-------E 48164f95-7fc3-575d-b3af-27beb83bf1e5
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 14 ACPI tables (facp, dsdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 240 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 304 firmware files in 183 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 183 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3171 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 15 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 4 registry values and properties named as serial numbers, addresses or identifiers
