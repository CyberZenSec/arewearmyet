# Hardware report: HP HP OmniBook Ultra Laptop 14-kg0xxx

| | |
|---|---|
| Manufacturer | HP |
| Product | HP OmniBook Ultra Laptop 14-kg0xxx |
| SKU | D87GQEA#UUZ |
| Family | 103C_5335M8 HP OmniBook Ultra |
| Version | ConfigID |
| Baseboard | HP 8F03 |
| Firmware | Qualcomm Technologies Inc., Insyde Inc. F.04 (02/04/2026) |
| Processor | Snapdragon(R) X2 Elite - X2E90100 - Qualcomm Oryon(TM) CPU |
| Panel | SDC4215 |
| Windows | Windows 11 Core 26H1 (build 28000.1, Arm64) |
| Report | 37bd9560, 2026-03-15, tool 1.3.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- add6b39b-e7a1-5212-89f4-77f1128f0e81
   1 MFP---BvRr-- ddbb1e2c-62d2-5f94-b680-7d44fc06656b
   2 M-P---BvRr-- 657dc59a-d5b8-5426-93f8-c5bc5a858e4d
   3 MFPSmp------ fcf103f2-7886-57a7-8a65-06ba7544c3a7
   4 MFPS-------- dce329df-d53a-5f08-a20c-855f29a7aa58
   5 MFP--------- 04474818-7f0d-58f9-8515-742938b2dd92
   6 M--Smp------ 7255e8fb-7243-5eb5-a588-0e52e6d85394
   7 M--S-------- 81cb3f10-84a6-50b6-9cd9-dfc64a2f64a5
   8 M-P-mp------ fa0d3d50-7864-5cf1-a59b-4a45669589eb
   9 M-P--------- 6b74fd8c-72a1-540d-9b66-eda57558ce01
  10 MF--mp------ 40c8966a-ec70-5366-99a3-d3a37e7c0a82
  11 MF---------- 4aea90c5-16bd-5c59-944d-4a555d0cc504
  12 M---------e- f999e8e2-2bed-5ee7-85be-a69096b9544d
  13 M---mp------ 1b6881ce-bd58-5e94-8a05-befcef787912
  14 M----------- 93f84748-c854-5d6b-b78a-13c2361e0758
ext0 MFP--------E eb12a79c-569b-5b7c-9abe-61990b0bacea
ext1 MF---------E 78e58aa3-9f2d-575e-b6b6-fdf4ab7a30f0
ext2 M--S-------E c66cffb0-d1dd-50d7-878f-a7b68cbf00f4
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 22 ACPI tables (facp, dsdt, ssdt1, ssdt2, ssdt3, apic, bert, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, oem1, pptt, sdev, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 290 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 302 firmware files in 182 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 182 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3586 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- System serial number
- System UUID
- Baseboard serial number
- Baseboard asset tag
- Chassis serial number
- Chassis asset tag
- Processor serial number
- Memory serial numbers
- Memory asset tags
- Battery serial number
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 13 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 13 registry values and properties named as serial numbers, addresses or identifiers
