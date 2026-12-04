# dell-inspiron-14-7441-x1e-80-100

ACPI tables from aarch64-laptops/build at commit 28db8d48b5e3f98cd5d5aeb4cfc5e89dd001d2c7, folder misc/dell-inspiron-14-7441-x1e-80-100 (https://github.com/aarch64-laptops/build/tree/HEAD/misc/dell-inspiron-14-7441-x1e-80-100).

- apic.dat (APIC.aml)
- bgrt.dat (BGRT.aml)
- csrt.dat (CSRT.aml)
- dbg2.dat (DBG2.aml)
- dsdt.dat (DSDT.aml)
- facp.dat (FACP.aml)
- fpdt.dat (FPDT.aml)
- gtdt.dat (GTDT.aml)
- iort.dat (IORT.aml)
- mcfg.dat (MCFG.aml)
- pptt.dat (PPTT.aml)
- sdev.dat (SDEV.aml)
- spcr.dat (SPCR.aml)
- tpm2.dat (TPM2.aml)
- xsdt.dat (XSDT.aml)

Disassemble with `iasl -d dsdt.dat`.

The SOSN, the chip's serial number, is zeroed in 1 table, with each binary table's checksum fixed.

Copied by scripts/archive.ts.
