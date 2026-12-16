# Hardware report: ASUS Vivobook S16 S3607NA

| | |
|---|---|
| Manufacturer | ASUS |
| Product | Vivobook S16 S3607NA |
| Family | Vivobook S16 |
| Version | 1.0        |
| Baseboard | ASUSTeK COMPUTER INC. S3607NA |
| Firmware | Insyde S3607NA.313 (04/23/2026) |
| Processor | Snapdragon(R) X2 Elite - X2E88100 - Qualcomm Oryon(TM) CPU |
| Panel | SDC4211 |
| Windows | Windows 11 Professional 26H1 (build 28000.1, Arm64) |
| Report | 0bbe273e, 2026-12-15, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   1 MFP---BvRr-- 0f34b620-85fe-5ea1-a2cc-f335e0ffd3ef
   2 M-P---BvRr-- e460f80f-e997-5355-842f-ccb5e5e1fc9b
   5 MFP--------- 2b1324fd-ae4f-58e2-b496-f0e16c699f43
   8 M-P-mp------ be6c9db8-5407-551c-8a31-e6baf2be10fb
   9 M-P--------- 185f7553-ed73-5379-ab10-77cbe7f3a2f0
  10 MF--mp------ 846511b0-8cc9-502f-969c-4da75d718144
  11 MF---------- 389ee507-fbe8-523c-a485-bd667da17ee6
  12 M---------e- a29d04c1-686b-5861-9ff7-cadf33cbcb97
  13 M---mp------ 5bf0be2b-f4d0-5c41-8c56-894b9dc422a6
  14 M----------- c4e7b7b9-2520-5397-8040-8ac279f540d8
ext0 MFP--------E 9e9ea956-6b81-511f-a6d6-07adfbbdc7d8
ext1 MF---------E 235d00e3-01a6-551b-94ff-ce620f7d2cb2
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 18 ACPI tables (facp, dsdt, apic, bert, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 288 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 402 firmware files in 194 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 194 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3676 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 32 Bluetooth, printer, drive, network and audio-endpoint devices
- The computer and user names, wherever they appear
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 13 registry values and properties named as serial numbers, addresses or identifiers
