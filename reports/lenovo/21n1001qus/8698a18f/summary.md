# Hardware report: LENOVO 21N1001QUS

| | |
|---|---|
| Manufacturer | LENOVO |
| Product | 21N1001QUS |
| SKU | LENOVO_MT_21N1_BU_Think_FM_ThinkPad T14s Gen 6 |
| Family | ThinkPad T14s Gen 6 |
| Version | ThinkPad T14s Gen 6 |
| Baseboard | LENOVO 21N1001QUS |
| Firmware | LENOVO N42ET59W (1.33 ) (09/12/2024) |
| Processor | Snapdragon(R) X Elite - X1E78100 - Qualcomm(R) Oryon(TM) CPU |
| Panel | LEN403d |
| Windows | Windows 11 Professional 24H2 (build 26100.4946, Arm64) |
| Report | 8698a18f, 2026-12-09, tool 1.4.0 |

## Hardware IDs (CHIDs)

```
   0 MFPS--BvRr-- 8251bce8-9456-5a2d-8a71-89be000bdf92
   1 MFP---BvRr-- ae06b968-2836-5f5e-a372-54a18a2e898f
   2 M-P---BvRr-- 24f88efa-e4fc-59e0-a862-b01754a42f8f
   3 MFPSmp------ fd61f683-5188-5375-9cd6-08a11eceb217
   4 MFPS-------- 59f7c5d0-1f33-576e-a966-46343a91476b
   5 MFP--------- 7982487f-ca7c-5d8d-a3a3-e0e42d3de41f
   6 M--Smp------ 960344d7-6970-549b-b712-f612c098c33e
   7 M--S-------- 8c602147-5363-5374-859e-8b7fe2d4d3ce
   8 M-P-mp------ 6176031e-8020-5317-adc9-2d3fa1fa5b9e
   9 M-P--------- be36390b-c323-58b9-8974-9d4d77a002cd
  10 MF--mp------ 82eaa601-b528-50e1-92e9-f07ddc4557e4
  11 MF---------- 431ff9e9-cd92-51c1-8917-46b0a0ef147c
  12 M---------e- e093d715-70f7-51f4-b6c8-b4a7e31def85
  13 M---mp------ 9d55ce09-af4f-5b29-86eb-0a18968ab0d1
  14 M----------- 6de5d951-d755-576b-bd09-c5cf66b27234
ext0 MFP--------E b245e204-2038-5319-bb70-44be30318952
ext1 MF---------E cc02f348-941b-57ff-b1ca-22040e4a7e3b
ext2 M--S-------E f7b68347-d42f-5070-9aab-22d5aa3514e8
```

Fields: M manufacturer, F family, P product, S SKU, m/p baseboard manufacturer/product, B/v/R/r BIOS vendor/version/major/minor, e enclosure, E panel EDID. The same values `systemd-analyze chid` prints; `hwids.json` is ready for systemd's `src/boot/hwids` once the device tree's compatible is filled in.

## Contents

- `acpi/`: 17 ACPI tables (facp, dsdt, ssdt, apic, bgrt, csrt, dbg2, facs, fpdt, gtdt, iort, mcfg, pptt, sdev, spcr, tpm2, xsdt). Disassemble with `iasl -d acpi/dsdt.dat`.
- `smbios/dmi.bin`: the SMBIOS table; read it with `dmidecode --from-dump smbios/dmi.bin`.
- `edid/`: display EDIDs.
- `devices.json`: 294 devices with hardware IDs, ACPI paths, drivers and every property the configuration manager has for them. Binary values are base64.
- `firmware.json`: 542 firmware files in 193 driver packages (the devices' drivers and the extension packages applied to them, marked `extension`), by name, size and SHA-256, with a Microsoft Update Catalog search for each package, and the packages' other files the same way. The firmware itself is not included.
- `drivers/`: the 193 INF files of those packages, which say which device loads which firmware and what settings its driver gets.
- `registry/`: 3692 registry keys. `devices.json` holds each device's own key (Device Parameters, LogConf) and its driver's settings key under Control\Class; `services.json` the drivers' service keys; `system.json` HARDWARE\DESCRIPTION\System (processors, firmware, configuration data), DEVICEMAP, RESOURCEMAP (the memory, interrupts and bus connections each driver was given, decoded beside the raw value), SystemInformation (Windows' own CHIDs) and Secure Boot's state. Binaries over 64 KiB are in `blobs/`.
- `windows.json`: what Windows' tools report: the storage bus and disks, the battery, the power states the firmware offers (`powercfg /a`), the GPU and display modes, network adapters, thermal zones, the TPM, and every third-party package in the driver store.

## Left out for privacy

- Processor serial number
- System serial number
- System UUID
- Baseboard serial number
- Baseboard asset tag
- Chassis serial number
- Chassis asset tag
- SoC serial number in the ACPI tables (SOSN)
- Display serial numbers in EDID
- MSDM ACPI table (holds the Windows product key)
- 36 Bluetooth, printer, drive, network and audio-endpoint devices
- USB serial numbers and MAC addresses in device IDs
- Serial numbers and the system UUID, wherever else they appear
- 14 registry values and properties named as serial numbers, addresses or identifiers
