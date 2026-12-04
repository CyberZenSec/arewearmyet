# hp-envy-x2

ACPI tables from aarch64-laptops/build at commit 28db8d48b5e3f98cd5d5aeb4cfc5e89dd001d2c7, folder misc/hp-envy-x2 (https://github.com/aarch64-laptops/build/tree/HEAD/misc/hp-envy-x2).

- acpi-hp-envy-x2-dsdt.dat (acpi-hp-envy-x2-dsdt.dat)
- acpi-hp-envy-x2-facp.dat (acpi-hp-envy-x2-facp.dat)
- acpi-hp-envy-x2-facs.dat (acpi-hp-envy-x2-facs.dat)
- acpi-hp-envy-x2-ssdt.dat (acpi-hp-envy-x2-ssdt.dat)
- acpi-hp-envy-x2-ssdt1.dat (acpi-hp-envy-x2-ssdt1.dat)
- acpi-hp-envy-x2-ssdt2.dat (acpi-hp-envy-x2-ssdt2.dat)
- acpi-hp-envy-x2-ssdt3.dat (acpi-hp-envy-x2-ssdt3.dat)
- acpi-hp-envy-x2-xsdt.dat (acpi-hp-envy-x2-xsdt.dat)

Disassemble with `iasl -d dsdt.dat`.

The SOSN, the chip's serial number, is zeroed in 1 table, with each binary table's checksum fixed.

Copied by scripts/archive.ts.
