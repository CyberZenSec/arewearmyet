# Hardware report: FUJITSU CLIENT COMPUTING LIMITED FMVUH09001

| | |
|---|---|
| Manufacturer | FUJITSU CLIENT COMPUTING LIMITED |
| Product | FMVUH09001 |
| SKU | SK00 |
| Family | FMV Note -JR |
| Baseboard | FUJITSU CLIENT COMPUTING LIMITED FJNB328 |
| Firmware | FUJITSU CLIENT COMPUTING LIMITED Version 2.13 (06/12/2026) |
| Processor | Snapdragon(R) X - X126100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | SHP15CF |
| Windows | Windows 11 Core 26H2 (build 26300.9974, Arm64) |
| Report | 5742c5b1, 2026-12-07, tool 1.3.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 15545326-cde4-5323-b365-588777577320
   1 MFP---BvRr-- 9f5c48d1-f36d-56d3-9bb8-37a76394f502
   2 M-P---BvRr-- 1073b17d-34f3-5904-847e-182013f82eff
   3 MFPSmp------ a7de9dcf-e00e-557e-bf1f-1547cbac9d79
   4 MFPS-------- 796f37e2-0d12-5cc8-a6e3-1488a34c9015
   5 MFP--------- 61bad8b2-9c27-5d8b-a164-88d50a4b95f0
   6 M--Smp------ 035d7322-c190-5996-b80e-4ee102a4b5b0
   7 M--S-------- 2a829f26-15a9-5c5f-9580-03caf5c64720
   8 M-P-mp------ c0bbecca-2ea0-5b91-b91a-ba89138ad772
   9 M-P--------- 55c5c81d-40f6-5130-936a-dad680ba37a4
  10 MF--mp------ 1025febc-2980-5a1e-bbdf-2947aee9d5ca
  11 MF---------- 4fe548d2-eb15-5845-a2db-3eab9e33ef76
  12 M---------e- 49bda1de-aac4-5259-a7ac-3a3500638726
  13 M---mp------ 42ea1683-fd82-51e8-91df-0ed67aa30e1d
  14 M----------- f1fa7656-ccd7-5454-874f-9f13e4da1ccc
ext0 MFP--------E 08caafc6-4c00-5743-b563-eaec91330ec7
ext1 MF---------E deceea11-62ff-5fc4-8291-13126ea2bf4f
ext2 M--S-------E f2440e98-a2e9-526b-902f-81d74a76d700
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 19 ACPI tables (facp, dsdt, ssdt1, ssdt2, ssdt3, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 239 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 270 firmware files in 173 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 173 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3336 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 18 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 14 registry values and properties named as serial numbers, addresses or identifiers
