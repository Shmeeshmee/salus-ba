# 18. A visit is finished with a signed report, or closed with a reason

Status: accepted, 2027-01-02 (the owner's decision, issue #168). Replaces the part of decision 3 of plan visit-record
that let an in-person visit finish without a report. Two defaults still wait for the owner's confirmation (below).

## Context

An in-person visit could be finished, or marked fulfilled by hand, with no visit report. The clinic then held an
attended visit with nothing in its record, and no way to tell a forgotten report from a patient who walked out.

## Decision

- Finishing an in-person visit needs its signed visit report; without one the answer is 409 `report_required` and
  nothing changes.
- A visit that cannot have a report is closed with a reason instead: `patient_left`, or `other` with a note of 1 to 200
  characters, stored on the encounter (`closed_reason`, `closed_note`). The appointment is fulfilled, as by a finish.
  The report can still be signed after; the reason stays.
- The reason is part of the clinical record. The visit's practitioner gets it with the encounter; the clinic's
  administrator reads it through `GET /clinic/appointments/{id}/visit`, which gives the state, the reason and whether
  the report is signed, nothing of the report, and is audited as a read. Reception, the patient, other clinics and the
  shared history never get it; it is never logged and never a job argument.
- A patient who never came stays a no-show. A visit already started never becomes one, also by a correction; it is
  closed with a reason (409 `visit_started`).
- Marking an in-person visit fulfilled by hand (`POST /appointments/{id}/status`) also needs the signed report. The
  correction of a wrong no-show into fulfilled stays as it was.
- A video visit ends with its call, as before.

## Consequences

- To confirm by the owner: that a started visit can never be corrected into a no-show, and that the hand-marked
  `fulfilled` follows the report rule. Both are built as the defaults.
- The administrator's read asks no consent: it follows who sees the appointment (`access.Appointment`), so after a
  revocation it still works for a visit that has passed, as the appointment itself does.
- The reason has the encounter's legal basis and retention; no new table or retention rule.
