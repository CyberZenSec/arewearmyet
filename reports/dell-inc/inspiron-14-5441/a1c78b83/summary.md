# Hardware report: Dell Inc. Inspiron 14 5441

| | |
|---|---|
| Manufacturer | Dell Inc. |
| Product | Inspiron 14 5441 |
| SKU | 0C84 |
| Family | Inspiron |
| Baseboard | Dell Inc. 0DM3W1 |
| Firmware | Dell Inc. 2.17.0 (09/ 1/2026) |
| Processor | Snapdragon(R) X Plus - X1P42100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | LGD07a6 |
| Windows | Windows 11 Professional 26H2 (build 26300.10248, Arm64) |
| Report | a1c78b83, 2026-12-10, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 91c32e66-9d0e-57ab-8feb-9b1071e5b05f
   1 MFP---BvRr-- af59c7b4-86bb-532c-b983-bddf8b370947
   2 M-P---BvRr-- 2835655a-bda7-5448-868e-98acdc162067
   3 MFPSmp------ d8bc7a2f-05f0-5983-abb2-b0ffcbe47bf4
   4 MFPS-------- 2d64da22-4984-5a97-8d25-f27e4794e196
   5 MFP--------- 90eab468-ac3a-5857-bac2-606a088a539b
   6 M--Smp------ f2d7abf1-668c-5adf-94f8-5231d3f92e0f
   7 M--S-------- 8dd6ba4a-10ab-594e-95c5-aa78f81c0621
   8 M-P-mp------ be47367f-a666-5bc3-aa35-ef681c846099
   9 M-P--------- 924908db-a80b-5fff-8917-7e9b79e933eb
  10 MF--mp------ c97daef6-221d-5565-974a-9e14acc519bd
  11 MF---------- 717bca8b-c237-5776-9736-3922a63c6938
  12 M---------e- 5c163113-9296-5c8d-a92d-ae04eb59a0f7
  13 M---mp------ 1683f9ac-a3d1-557d-8890-affe263329da
  14 M----------- 85d38fda-fc0e-5c6f-808f-076984ae7978
ext0 MFP--------E d353e84c-b5f1-59f1-8474-965cc2c85049
ext1 MF---------E 38d94ebd-2634-5789-ba13-68531da756dd
ext2 M--S-------E af211230-85da-5ddb-bd57-caa2624c0506
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 16 ACPI tables (facp, dsdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 285 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them; 45 without a working driver. Binary values are base64.
- `firmware.json`: 322 firmware files in 179 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 179 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3462 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- Processor serial number
- Battery serial number
- System serial number
- System UUID
- Baseboard serial number
- Chassis serial number
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 58 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- The computer and user names, wherever they appear
- Serial numbers and the system UUID, wherever else they appear
- 8 registry values and properties named as serial numbers, addresses or identifiers
