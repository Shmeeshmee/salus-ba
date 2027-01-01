# MKB-10 diagnosis list

`mkb10.csv` is the full MKB-10 (ICD-10) list: 14,291 codes in 22 chapters, each with a Serbian name, and 9,825 of them
with a Latin name. It is reference data and holds nothing about patients. `salusctl mkb10 import` loads it into `mkb10_code` and
`mkb10_label` (issue #156), and `salusctl mkb10 import-synonyms` the everyday names of `synonyms.csv`.

## Source and terms

- Publisher: Institut za javno zdravlje Srbije "Dr Milan Jovanović Batut", MKB-10 edition 2010, file
  `MKB102010Knjiga1errata2017.xls`, sheet "MKB10 2010".
- Published as open data: https://data.gov.rs/sr/datasets/medjunarodna-klasifikatsija-bolesti-mkb-10/
- Downloaded: 2027-01-01.
- Terms: https://data.gov.rs/sr/terms/ (reuse for commercial purposes and adaptation allowed, the source must be named).
- Before production: Batut's written confirmation for a commercial product in Bosnia and Herzegovina, and whether WHO
  also has to agree. The decision to use the titles is ADR 0017.

## Columns

| Column | Source column |
| --- | --- |
| `position` | Broj |
| `chapter` | MKB grupa |
| `chapter_name` | MKB grupa - naziv |
| `level` | Broj šifarskih mesta (3 or 4) |
| `code` | MKB - šifra |
| `name_sr` | MKB - dijagnoza, srpski (Latin script, ekavian) |
| `name_la` | MKB - dijagnoza, latinski; empty when the source has none |

UTF-8, comma separated, in the source's order.

## What was changed

- The dot is written in four-place codes: `L720` is `L72.0`.
- `level` is 3 instead of the source's 4 for Y66, Y69, Y86 and Y95 to Y98, which have three places.
- `name_la` is empty for 4,466 codes where the source has no Latin name and repeats the Serbian one after a `#`: all of
  the external causes (V to Y), the factors influencing health (Z) and the special codes (U), 40 of pregnancy and
  childbirth (O) and 24 of mental disorders (F).
- Repeated and non-breaking spaces became one space.

## Import

```
salusctl mkb10 import \
  -source 'Institut za javno zdravlje Srbije "Dr Milan Jovanović Batut", MKB-10 2010 (MKB102010Knjiga1errata2017.xls), data.gov.rs' \
  -licence 'data.gov.rs open data terms, https://data.gov.rs/sr/terms/' \
  assets/mkb10/mkb10.csv
salusctl mkb10 import-synonyms assets/mkb10/synonyms.csv
```

- The source and the licence are required and stored with every code.
- The list is imported all or nothing: a malformed row (a code out of its form, a level that does not fit it, a
  four-place code without its three-place code before it, an empty or `#` name) refuses the whole file and names
  its lines. Codes are inserted or updated, never deleted, so a favourite or a recorded diagnosis keeps its code.
  The Serbian name is the `sr-Latn` label and the Latin name the `la` label, both preferred and reviewed; an empty
  `name_la` stores no label. Running it again with the same file changes nothing.
- Synonyms are applied row by row; a row naming a code that is not in the list is refused, the rest applied.

## Synonyms

`synonyms.csv` holds everyday names of codes that patients and doctors use and the source does not (aterom for L72,
upala pluća for J18, visok pritisak for I10). Written by us, not by the source.

| Column | What it is |
| --- | --- |
| `code` | An MKB-10 code of `mkb10.csv` |
| `language` | A `term_language` tag, `bs` for all of them so far |
| `label` | The everyday name |
| `status` | `draft` until a doctor reviews it, then `reviewed` |

Every synonym is `draft`: a doctor has to review them before they are presented as reviewed.
