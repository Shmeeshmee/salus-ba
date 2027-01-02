# 17. MKB-10 titles from the Serbian open data portal

Status: accepted, 2027-01-01 (the owner's decision, issue #156). Supersedes the part of ADR 0013 "ICD-10 source" that
takes no titles in any language. Use in production waits for the confirmation under "Consequences".

## Context

ADR 0013 found no legally usable source of MKB-10 titles in our languages and used codes alone, with the labels of the
terminology list. Doctors look for a diagnosis by its Latin or local name, and that list covers 2,000 diagnoses, 437
of them with a Bosnian label. A picker needs the whole classification.

ADR 0013 judged the Serbian edition (Institut za javno zdravlje Srbije "Dr Milan Jovanović Batut") by its copyright
notice: all rights reserved. It did not know that Batut also publishes the list on the Serbian open data portal
(https://data.gov.rs/sr/datasets/medjunarodna-klasifikatsija-bolesti-mkb-10/), whose terms
(https://data.gov.rs/sr/terms/) allow reuse for commercial purposes and adaptation when the source is named. Batut's
edition states that WHO gave it the right to translate for the Serbian edition.

## Decision

We take the codes, chapters and the Serbian and Latin titles from that file (`assets/mkb10/`), name the source in the
repository and where the list is shown, and change only what `assets/mkb10/README.md` lists. Everyday and Bosnian names
are added as our own synonyms, marked as such, never by rewriting a title. We take no other WHO or national text:
no inclusion or exclusion notes, no English titles. Diagnosis groups keep our own names, as ADR 0013 says.

## Consequences

- Still open, to be obtained before production: Batut's written confirmation that the open data terms cover a
  commercial product in Bosnia and Herzegovina, and whether WHO also has to agree. If either refuses, the titles go and
  the codes stay: nothing may depend on a title being there.
- The file was downloaded on 2027-01-01 (MKB-10 edition 2010, `assets/mkb10/README.md`).
- The list can check a code, but only favourites and imported synonyms are checked against it. A diagnosis in a visit
  report or a coded document field is still checked by form only, as in ADR 0013, so a well-formed code that does not
  exist is accepted.
- The picker names the source in a tooltip. The report's own list of diagnoses and the signed PDF do not name it.
- A diagnosis chosen in the picker keeps the code's name as its text, in the report, the `Condition` and the signed
  PDF. Removing the titles from the list would not remove them from what is already stored, and a signed report never
  changes. The question to Batut has to cover those copies.
- 4,466 codes have no Latin name in the source, nearly all of them external causes and factors influencing health. They
  are found by code and Serbian name.
