# hp-omnibook-x14-fe0xxx

ACPI tables from aarch64-laptops/build at commit 28db8d48b5e3f98cd5d5aeb4cfc5e89dd001d2c7, folder misc/hp-omnibook-x14-fe0xxx (https://github.com/aarch64-laptops/build/tree/HEAD/misc/hp-omnibook-x14-fe0xxx).

- apic.dat (apic.dat)
- bgrt.dat (bgrt.dat)
- csrt.dat (csrt.dat)
- dbg2.dat (dbg2.dat)
- dsdt.dat (dsdt.dat)
- facp.dat (facp.dat)
- fpdt.dat (fpdt.dat)
- gtdt.dat (gtdt.dat)
- iort.dat (iort.dat)
- mcfg.dat (mcfg.dat)
- pptt.dat (pptt.dat)
- sdev.dat (sdev.dat)
- spcr.dat (spcr.dat)
- ssdt.dat (ssdt.dat)
- ssdt1.dat (ssdt1.dat)
- ssdt2.dat (ssdt2.dat)
- ssdt3.dat (ssdt3.dat)
- tpm2.dat (tpm2.dat)
- uefi.dat (uefi.dat)
- xsdt.dat (xsdt.dat)

Disassemble with `iasl -d dsdt.dat`.

The SOSN, the chip's serial number, is zeroed in 1 table, with each binary table's checksum fixed.

Copied by scripts/archive.ts.
