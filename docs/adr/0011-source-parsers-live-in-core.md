# Birthplace source parsers live in the core's `sources` package, standard library only; only downloading is in the adapter

In PHP every importer is Laravel-only. In the Go port, turning ANPR, MAECI and ISTAT source bytes into `BirthPlace` records is a core concern, in the `codicefiscale/sources` subpackage. This covers source priority between ANPR and ISTAT suppressed comuni (ADR-0007) and between MAECI and ISTAT historical countries (ADR-0006), plus the fixed list of retired codes (ADR-0004). Source priority and the retired list are domain rules, not framework glue, and users who don't use Laravel need the same dataset. Network I/O stays out of the core: the adapter's update command downloads the sources with the framework's HTTP client and passes the bytes to the core.

The subpackage uses only the standard library, so importing the core adds no dependency (ADR-0008). That includes MAECI's XLSX, read by a minimal reader built on `archive/zip` and `encoding/xml`. The reader handles shared-string, inline-string and number cells and returns an error for any other cell type, so a changed file fails loudly instead of importing wrong data. Rows with unparseable codes are skipped.

## Considered Options

- **Parsers in the adapter, as in PHP**: users without Laravel would have to re-implement source priority and the retired list, and the two would drift.
- **An XLSX library such as `excelize`**: reads far more of the format than the one MAECI sheet needs, and would be the core's first third-party requirement.
- **Convert the MAECI file to CSV outside the package**: pushes a manual step onto every user and breaks the update command's single download-and-rebuild flow.
