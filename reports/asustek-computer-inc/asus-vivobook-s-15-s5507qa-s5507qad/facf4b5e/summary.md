# Hardware report: ASUSTeK COMPUTER INC. ASUS Vivobook S 15 S5507QA_S5507QAD

| | |
|---|---|
| Manufacturer | ASUSTeK COMPUTER INC. |
| Product | ASUS Vivobook S 15 S5507QA_S5507QAD |
| SKU | (null) |
| Family | ASUS Vivobook S 15 |
| Version | 1.0 |
| Baseboard | ASUSTeK COMPUTER INC. S5507QAD |
| Firmware | Insyde S5507QAD.368 (03/04/2026) |
| Processor | Snapdragon(R) X Elite - X1E78100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | SDC41b1 |
| Windows | Windows 11 Core 26H2 (build 26300.10253, Arm64) |
| Report | facf4b5e, 2026-12-18, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 1fe5f675-f56b-5565-bde5-ca6960dff3c6
   1 MFP---BvRr-- 661c412f-202f-5b71-b2aa-180a46979fc4
   2 M-P---BvRr-- 91becdc5-1e86-52bd-a37a-a57e926500d3
   3 MFPSmp------ fa342b0a-9e22-541f-8e95-93106778f97d
   4 MFPS-------- 137a5f94-8fcf-5581-8ac6-70d50fdba4a6
   5 MFP--------- 3a3ef092-d5f1-5d4d-acea-70b38ef56e53
   6 M--Smp------ a6debedb-f954-5aa1-8260-4dc3b567c95f
   7 M--S-------- f3a6ca3e-4791-5bb0-915e-0b31856ec19c
   8 M-P-mp------ 4262e277-58d3-5ac4-9858-c0751ad06f5c
   9 M-P--------- f54cd4e6-3666-5b56-abd3-a5f2df50c534
  10 MF--mp------ 807fe49f-cfd2-537d-b635-47bec9e36baf
  11 MF---------- 51df1ece-cd39-547a-8f9f-8f036fcfe752
  12 M---------e- 665276be-80c5-5e5d-929f-fa85d18e2d50
  13 M---mp------ 05cd2c3f-53cc-5239-94db-f7a00903ac1d
  14 M----------- 65605ed1-09e2-57aa-bd0f-a26c1d35433f
ext0 MFP--------E 9092eb0a-83e9-5f2d-9fa2-62fc694ed7a1
ext1 MF---------E 38d53265-3e9e-5288-8dca-a2d9d37f33ee
ext2 M--S-------E 16541e1d-93bc-511c-94b3-3a3f5fd65b93
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 17 ACPI tables (facp, dsdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 270 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them; 2 without a working driver. Binary values are base64.
- `firmware.json`: 409 firmware files in 187 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 187 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3703 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 28 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 13 registry values and properties named as serial numbers, addresses or identifiers
