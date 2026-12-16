# Hardware report: LENOVO 83HL

| | |
|---|---|
| Manufacturer | LENOVO |
| Product | 83HL |
| SKU | LENOVO_MT_83HL_BU_idea_FM_IdeaPad Slim 5 14Q8X9 |
| Family | IdeaPad Slim 5 14Q8X9 |
| Version | IdeaPad Slim 5 14Q8X9 |
| Baseboard | LENOVO LNVNB161216 |
| Firmware | LENOVO PUCN55WW (09/11/2026) |
| Processor | Snapdragon(R) X Plus - X1P42100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | LEN9120 |
| Windows | Windows 11 Core 26H2 (build 26300.10075, Arm64) |
| Report | f270f779, 2026-12-07, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 29375ace-a8f4-5686-819a-0f7d373c6382
   1 MFP---BvRr-- 66e5601d-c010-5481-807e-aa825d9f42db
   2 M-P---BvRr-- e81b459c-4922-5bdc-b895-ed2b956b14b6
   3 MFPSmp------ 28fc3712-01ae-5662-af6c-1d5eaed5f3db
   4 MFPS-------- eaa30ed1-62b1-51e2-9d1f-8308a1202657
   5 MFP--------- 8996d12b-d951-5792-92b5-4a8ac7593ec9
   6 M--Smp------ 035da45a-624c-54a8-871d-a26f23330491
   7 M--S-------- 9c8eb132-0805-5a67-acae-5e24dcf34fa3
   8 M-P-mp------ 0ee69b2b-77f1-5424-a81a-f0f47ddf5dce
   9 M-P--------- 9b4980e7-d4d9-5f2f-9462-11dce522e7d3
  10 MF--mp------ f4fb1cdf-5465-57ef-9328-e1dec46b22ee
  11 MF---------- 1e75a336-0d1a-5311-805c-3d5efe3a8abd
  12 M---------e- e093d715-70f7-51f4-b6c8-b4a7e31def85
  13 M---mp------ 71d86d4d-02f8-5566-a7a1-529cef184b7e
  14 M----------- 6de5d951-d755-576b-bd09-c5cf66b27234
ext0 MFP--------E cd9abdfd-a9dd-58fe-a069-8e3e35449eb4
ext1 MF---------E 78cd7170-8903-5acd-944c-a29bb8edf836
ext2 M--S-------E 1c53d620-0360-5328-9954-0188ddf749db
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 19 ACPI tables (facp, dsdt, ssdt, apic, bgrt, csrt, dbg2, facs, fft_, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 253 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 355 firmware files in 174 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 174 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3372 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 15 registry values and properties named as serial numbers, addresses or identifiers
