# Hardware report: LENOVO 83ED

| | |
|---|---|
| Manufacturer | LENOVO |
| Product | 83ED |
| SKU | LENOVO_MT_83ED_BU_idea_FM_Yoga Slim 7 14Q8X9 |
| Family | Yoga Slim 7 14Q8X9 |
| Version | Yoga Slim 7 14Q8X9 |
| Baseboard | LENOVO LNVNB161216 |
| Firmware | LENOVO NHCN62WW (12/02/2025) |
| Processor | Snapdragon(R) X Elite - X1E78100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | LEN8ac2 |
| Windows | Windows 11 Core 26H2 (build 26300.10075, Arm64) |
| Report | a6d8d41f, 2026-12-07, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 5315f3e1-1fa9-5592-bf05-75e8124d1f8a
   1 MFP---BvRr-- 26ebc60f-fa11-5acf-9185-50220b9edac6
   2 M-P---BvRr-- a12f39eb-cb0a-5d64-a08f-d651d30787dd
   3 MFPSmp------ 8073dbed-501f-5f5e-a619-4cdd9c00e865
   4 MFPS-------- d27cf20e-e185-578e-bd46-f4cc3a718bb2
   5 MFP--------- 8477f828-512b-56cf-af55-c711a6831551
   6 M--Smp------ f7f92b85-ff01-5e93-a453-c7f91029aa55
   7 M--S-------- 0700776d-0de7-5ea7-b9bf-77e0454d35e1
   8 M-P-mp------ ee39b629-4187-5ff7-84c0-e354555562cd
   9 M-P--------- fdb12a4f-1e8b-524e-97b5-feef23a8a8da
  10 MF--mp------ 63429d43-c970-570d-aaa7-54300924e0c5
  11 MF---------- 8f143f12-40dc-5801-8e61-08a88cd68c1e
  12 M---------e- e093d715-70f7-51f4-b6c8-b4a7e31def85
  13 M---mp------ 71d86d4d-02f8-5566-a7a1-529cef184b7e
  14 M----------- 6de5d951-d755-576b-bd09-c5cf66b27234
ext0 MFP--------E c7ab5288-d834-5104-8325-16efd6500da6
ext1 MF---------E 27623c4d-0f25-57e7-822e-d843e5aad001
ext2 M--S-------E aaf04c90-bce6-5690-95ce-78ebc00c586d
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 18 ACPI tables (facp, dsdt, apic, bgrt, csrt, dbg2, facs, fft_, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, uefi, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 270 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 432 firmware files in 187 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 187 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3356 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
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
- 24 Bluetooth, printer, drive, network and audio-endpoint devices
- The computer and user names, wherever they appear
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 13 registry values and properties named as serial numbers, addresses or identifiers
