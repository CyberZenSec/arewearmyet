# microsoft-devkit-2023

ACPI tables from aarch64-laptops/build at commit 28db8d48b5e3f98cd5d5aeb4cfc5e89dd001d2c7, folder misc/microsoft-devkit-2023 (https://github.com/aarch64-laptops/build/tree/HEAD/misc/microsoft-devkit-2023).

- apic.dat (APIC.dat)
- bgrt.dat (BGRT.dat)
- csrt.dat (CSRT.dat)
- dbg2.dat (DBG2.dat)
- dsdt.dat (DSDT.dat)
- facp.dat (FACP.dat)
- facs.dat (FACS.dat)
- fpdt.dat (FPDT.dat)
- gtdt.dat (GTDT.dat)
- iort.dat (IORT.dat)
- mcfg.dat (MCFG.dat)
- pptt.dat (PPTT.dat)
- spcr.dat (SPCR.dat)
- tpm2.dat (TPM2.dat)
- xsdt.dat (XSDT.dat)

Disassemble with `iasl -d dsdt.dat`.

The SOSN, the chip's serial number, is zeroed in 1 table, with each binary table's checksum fixed.

Copied by scripts/archive.ts.
