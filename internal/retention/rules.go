package retention

import (
	"slices"
	"time"
)

// day is a calendar day for retention periods; a period in days is rounded up so it is never short.
const day = 24 * time.Hour

// clinicalTables are the clinical record's tables: what happens to them is the policy's ClinicalData, kept (pending
// lawyer L1–L3).
var clinicalTables = []string{
	"encounter", "condition", "allergy_intolerance", "medication_statement", "allergy_intolerance_provenance",
	"medication_statement_provenance", "document_draft", "transcript_segment", "appointment", "appointment_change",
	"diagnostic_report", "diagnostic_report_result", "care_plan", "care_plan_activity",
}

// operationalLogTables are the operational logs (when each reminder was due, which channel a notification went
// through): deleted after the policy's OperationalLogs (pending lawyer L1–L3).
var operationalLogTables = []string{"appointment_reminder", "notification_delivery"}

// Rules returns the rule of every table with personal data, the clinical tables' and the operational logs' as the
// policy says. The periods are defaults that need a legal decision before production (docs/accounts/SPEC.md section
// 4).
func Rules(p Policy) []Rule {
	rules := tableRules()
	for i, r := range rules {
		switch {
		case slices.Contains(clinicalTables, r.Table):
			rules[i].Then, rules[i].Keep = p.ClinicalData, 0
		case slices.Contains(operationalLogTables, r.Table):
			rules[i].Keep = p.OperationalLogs
		}
	}
	return rules
}

// tableRules are the rules as written, before the policy.
func tableRules() []Rule {
	return append([]Rule{
		{
			Table: "audit_event",
			Basis: "Accountability and security of processing (GDPR Art. 5(2), 32; Art. 6(1)(c), (f))",
			Keep:  3653 * day, // ten years, leap days included
			Then:  ThenRemoveRange,
		},
		{
			Table: "account",
			Basis: "Performance of the contract (GDPR Art. 6(1)(b)) while open; a closed patient account is erased 21 days after " +
				"closure, its row kept blank (docs/clinic-cms/WAVE5.md S5, S6, the account_erasure job)",
			Then: ThenKeep,
		},
		{
			Table: "session",
			Basis: "Performance of the contract (GDPR Art. 6(1)(b)) while signed in; then security of processing (Art. 32) for 30 days",
			Keep:  30 * day, // after revoked_at or expires_at
			Then:  ThenDelete,
		},
		{
			Table: "invite",
			Basis: "The clinic's employment relationship and the contract with the clinic (GDPR Art. 6(1)(b), (f)) until the invite is accepted or expires; then accountability (Art. 5(2)) for 30 days",
			Keep:  30 * day, // after accepted_at or expires_at
			Then:  ThenDelete,
		},
		{
			Table: "practitioner",
			Basis: "The clinic's employment relationship and the contract with the clinic (GDPR Art. 6(1)(b), (f)); after leaving, the medical-record retention that references the practitioner",
			Then:  ThenRestrict,
		},
		{
			Table: "practitioner_role",
			Basis: "The clinic's employment relationship and the contract with the clinic (GDPR Art. 6(1)(b), (f)); after leaving, the medical-record retention that references the role",
			Then:  ThenRestrict,
		},
		{
			Table: "patient",
			Basis: "Provision of health care (GDPR Art. 9(2)(h)) and the contract with the patient (Art. 6(1)(b)) while the account exists or, for a profile a clinic registered without an account (docs/clinic-cms, W1), while the clinic keeps the patient's record; erasure comes with the subject-rights feature (docs/booking/SPEC.md section 4)",
			Then:  ThenKeep,
		},
		{
			Table: "consent",
			Basis: "Proof of the patient's decision (GDPR Art. 7(1)), kept with the clinical record (Art. 9(2)(h)); needs a legal decision before production (docs/booking/SPEC.md section 4)",
			Then:  ThenKeep,
		},
		{
			Table: "appointment",
			Basis: "The clinic's care record (GDPR Art. 9(2)(h)) and the contract with the patient (Art. 6(1)(b)); kept with the clinical record, needs a legal decision before production (docs/booking/SPEC.md sections 3 and 4)",
			Then:  ThenKeep,
		},
		{
			Table: "schedule",
			Basis: "The clinic's employment relationship and its legitimate interest in being booked (GDPR Art. 6(1)(b), (f)) while the role is active; after the practitioner leaves, restricted like practitioner_role (docs/booking/SPEC.md section 4)",
			Then:  ThenRestrict,
		},
		{
			Table: "slot",
			Basis: "Offering bookable times (GDPR Art. 6(1)(b), (f)); a free slot is deleted 30 days after its end, a busy one is kept with its appointment (docs/booking/SPEC.md section 4)",
			Keep:  30 * day, // after the end of a free slot
			Then:  ThenDelete,
		},
		{
			Table: "video_session",
			Basis: "Running the consultation (GDPR Art. 9(2)(h), with the consent for sharing before care) until it ends; then 30 days for operations and disputes; needs a legal decision before production (docs/consultation/SPEC.md sections 4 and 5)",
			Keep:  30 * day, // after ended_at, or after the join window's close for a session that never ended
			Then:  ThenDelete,
		},
		{
			Table: "encounter",
			Basis: "The clinic's care record that the consultation took place and when (GDPR Art. 9(2)(h)); kept with the clinical record, needs a legal decision before production (docs/consultation/SPEC.md sections 4 and 5)",
			Then:  ThenKeep,
		},
		{
			Table: "questionnaire_response",
			Basis: "Preparing the appointment (GDPR Art. 9(2)(h), with the consent for sharing before care) until it starts; an unsubmitted response is then deleted, a submitted one kept with the clinical record; needs a legal decision before production (docs/questionnaire/SPEC.md sections 4 and 5)",
			Then:  ThenDelete, // unsubmitted ones once due_at has passed; completed ones are kept
		},
		{
			Table: "binary",
			Basis: "The patient's files attached to a questionnaire answer (GDPR Art. 9(2)(h), with the consent for sharing before care): each row lives exactly as long as its questionnaire response and is deleted with it (foreign key) or with its answer. " +
				"The files of a chat message (SAL-30; care between visits, Art. 9(2)(h), with the care consent for the clinic's access) are part of the clinical record with their message and kept with it, never deleted while attached (a trigger refuses it, as for the message); a chat upload never attached to a message is deleted 24 h after its upload. " +
				"The PDF of a lab result (docs/clinic-cms/WAVE6.md U5; care, Art. 9(2)(h)) is part of the clinical record with its result and kept with it, frozen once the result is released (a trigger refuses its deletion); a PDF replaced before the release is deleted with the upload that replaces it. " +
				"A rejected row is deleted 24 h after its scan, and a stored object without a row (a deleted file's ciphertext or thumbnail, an upload that never reached its answer or message) 24 h after it was written; needs a legal decision before production (docs/attachments/SPEC.md sections 4 and 5, docs/plans/chat.md, migration 00084)",
			Keep: day, // after scanned_at of a rejected row; after created_at of a chat upload never attached; after an object's last write
			Then: ThenDelete,
		},
	}, slices.Concat(consultIntelligenceRules(), termReviewRules(), chatRules(), chatNotificationRules(), historyRules(), clinicStatsRules(), trendsRules(), appointmentRules(), clinicWave3Rules(), clinicWave4Rules(), dataRequestRules(), dataRequestExportRules(), clinicWave6Rules())...)
}

// clinicStatsRules are the rules of the clinic's own statistics (docs/plans/analytics.md §4, §7): counts with no
// patient identifier, but the practitioners' workload and diagnoses, recomputed from appointment and condition.
func clinicStatsRules() []Rule {
	basis := "The management of the clinic's health-care services, on its behalf (GDPR Art. 9(2)(h)): counts per day, hour, " +
		"practitioner role and code with no patient identifier, recomputed from appointment and condition and kept as long " +
		"as they are (with the clinical record); a refresh of a day replaces its rows; needs a legal decision before " +
		"production (docs/plans/analytics.md §7, L5)"
	return []Rule{
		{Table: "clinic_appointment_stat", Basis: basis, Then: ThenKeep},
		{Table: "clinic_diagnosis_stat", Basis: basis, Then: ThenKeep},
	}
}

// chatRules are the rules of the chat between the patient and their clinic's doctors (docs/plans/chat.md, SAL-27):
// the messages are part of the clinical record, never deleted by anyone (ADR 0012), and kept with it.
func chatRules() []Rule {
	basis := "Care between visits (GDPR Art. 9(2)(h), with the care consent for the clinic's access): the messages, their " +
		"earlier versions, who takes part and their read position are part of the clinical record and kept with it, like " +
		"the encounter and the transcript; never deleted by a user or the app; needs a legal decision before production " +
		"(docs/plans/chat.md \"Personal data\")"
	return []Rule{
		{Table: "conversation", Basis: basis, Then: ThenKeep},
		{Table: "conversation_participant", Basis: basis, Then: ThenKeep},
		{Table: "communication", Basis: basis, Then: ThenKeep},
		{Table: "communication_revision", Basis: basis, Then: ThenKeep},
		{
			Table: "chat_consent",
			Basis: "Proof of the patient's decision to let a doctor of another clinic into their conversation (GDPR Art. 7(1), Art. 9(2)(a)), kept with the clinical record like consent; needs a legal decision before production (docs/plans/chat.md, SAL-28)",
			Then:  ThenKeep,
		},
	}
}

// chatNotificationRules are the rules of the chat's notifications (docs/plans/chat.md, SAL-29).
func chatNotificationRules() []Rule {
	return []Rule{
		{
			Table: "push_device",
			Basis: "Telling the patient of a new message (GDPR Art. 6(1)(b), the contract with the patient) while the app is " +
				"registered on the device: deleted when the app unregisters, when the platform says the token is gone, and " +
				"with the account (foreign key; erasure comes with the subject-rights feature)",
			Then: ThenKeep,
		},
		{
			Table: "webhook_endpoint",
			Basis: "The clinic's integration (GDPR Art. 6(1)(b), (f), the contract with the clinic): who created it, as an " +
				"account id; kept while the clinic keeps the endpoint, deleted by its admin",
			Then: ThenKeep,
		},
		{
			Table: "webhook_dead_letter",
			Basis: "Operating the clinic's integration (GDPR Art. 6(1)(f)): the ids of an event its endpoint did not take, " +
				"for its admin and support to look into, for 30 days; deleted with the endpoint",
			Keep: 30 * day, // after created_at, the last attempt
			Then: ThenDelete,
		},
	}
}

// termReviewRules are the rules of the term list's reviews (docs/plans/v1-finish.md "Contract"): the reference
// data itself holds nothing personal; reviewed_by names the reviewer's account (owner, 2026-11-10).
func termReviewRules() []Rule {
	basis := "Accountability for the reviewed medical term list the clinics work with (GDPR Art. 5(2), Art. 6(1)(f)): " +
		"who approved or flagged an entry, as an account id; kept with the term while the account exists, the reference " +
		"cleared with the account's erasure (subject-rights feature); needs a legal decision before production"
	return []Rule{
		{Table: "term", Basis: basis, Then: ThenKeep},
		{Table: "term_translation", Basis: basis, Then: ThenKeep},
		{Table: "term_explanation", Basis: basis, Then: ThenKeep},
		{
			Table: "term_reviewer",
			Basis: "The operator's grant of the term list's review permission to a staff account (GDPR Art. 6(1)(b), (f)): kept while granted; revoking it deletes the row, and so does deleting the account (foreign key)",
			Then:  ThenKeep,
		},
		{
			Table: "diagnosis_favourite",
			Basis: "A practitioner's favourite diagnosis codes, their working preference in the clinic (GDPR Art. 6(1)(b), (f)): " +
				"kept while the role exists and deleted with it (foreign key); while the role is inactive, restricted like " +
				"practitioner_role (plan visit-record)",
			Then: ThenRestrict,
		},
	}
}

// consultIntelligenceRules are the rules of the consultation's transcript, suggestions and drafts
// (docs/plans/consult-intelligence.md), and of the patient's consent to them (SAL-12): all kept with the clinical
// record, like the encounter and the care consent.
func consultIntelligenceRules() []Rule {
	return []Rule{
		{
			Table: "transcription_consent",
			Basis: "Proof of the patient's decision on transcription, translation and AI assistance in their consultations (GDPR Art. 7(1)), kept with the clinical record like consent (Art. 9(2)(h)); needs a legal decision before production (docs/plans/v1-finish.md, SAL-12)",
			Then:  ThenKeep,
		},
		{
			Table: "transcript_segment",
			Basis: "The record of what was said in the consultation, with its translation (GDPR Art. 9(2)(h), with the consent for sharing before care); kept with the clinical record like the encounter, needs a legal decision before production (docs/plans/consult-intelligence.md, \"Personal data\")",
			Then:  ThenKeep,
		},
		{
			Table: "suggestion",
			Basis: "What was suggested to the practitioner during the consultation and what they did with it, for their accountability (GDPR Art. 9(2)(h), Art. 5(2)); kept with the clinical record, needs a legal decision before production (docs/plans/consult-intelligence.md, \"Personal data\")",
			Then:  ThenKeep,
		},
		{
			Table: "condition",
			Basis: "The diagnoses of the signed documents, part of the clinical record (GDPR Art. 9(2)(h)); kept with the record like document_draft, the source of the clinic's statistics; needs a legal decision before production (docs/plans/analytics.md §7)",
			Then:  ThenKeep,
		},
		{
			Table: "document_draft",
			Basis: "The document the practitioner writes about the patient during the consultation (GDPR Art. 9(2)(h)); kept with the clinical record, a discarded one as entered-in-error; needs a legal decision before production (docs/plans/consult-intelligence.md, \"Personal data\")",
			Then:  ThenKeep,
		},
	}
}

// historyRules are the rules of the patient history's tables (00043, docs/plans/patient-history.md, ADR 0014): the
// allergies and medications are part of the clinical record, the history consent and its selections the proof of
// what the patient shared with whom and when.
func historyRules() []Rule {
	return []Rule{
		{
			Table: "allergy_intolerance",
			Basis: "The patient's allergies, safety-critical for their care (GDPR Art. 9(2)(h)); kept with the clinical record, a mistaken entry as entered-in-error, and the patient's own entry that no clinic ever confirmed or wrote deleted when they remove it; needs a legal decision before production (docs/plans/patient-history.md, \"Personal data\")",
			Then:  ThenKeep,
		},
		{
			Table: "medication_statement",
			Basis: "The patient's current medications, for their care (GDPR Art. 9(2)(h)); kept as allergy_intolerance is; needs a legal decision before production (docs/plans/patient-history.md, \"Personal data\")",
			Then:  ThenKeep,
		},
		{
			Table: "allergy_intolerance_provenance",
			Basis: "Who (a clinic, or the patient on a clinic's entry) recorded, changed, confirmed or removed an allergy and when (FHIR Provenance, GDPR Art. 9(2)(h)); kept with its entry as allergy_intolerance is and never deleted with it (an entry with a Provenance is removed as entered-in-error); needs a legal decision before production (docs/plans/patient-history.md, \"Personal data\")",
			Then:  ThenKeep,
		},
		{
			Table: "medication_statement_provenance",
			Basis: "Who recorded, changed, confirmed or removed a medication and when (FHIR Provenance, GDPR Art. 9(2)(h)); kept as allergy_intolerance_provenance is; needs a legal decision before production (docs/plans/patient-history.md, \"Personal data\")",
			Then:  ThenKeep,
		},
		{
			Table: "history_consent",
			Basis: "Proof of the patient's decision to share visits from other clinics with a clinic (GDPR Art. 7(1)), kept with the clinical record like consent (Art. 9(2)(h)); needs a legal decision before production (docs/plans/patient-history.md)",
			Then:  ThenKeep,
		},
		{
			Table: "history_consent_encounter",
			Basis: "Proof of which visits the patient shared with the clinic and when (GDPR Art. 7(1)), kept with its history consent; needs a legal decision before production (docs/plans/patient-history.md)",
			Then:  ThenKeep,
		},
	}
}

// trendsRules are the rules of the platform figures (docs/plans/analytics.md §5 to §7, SAL-21): frozen counts and rise
// flags with no identifier, kept five years after their build, then deleted.
func trendsRules() []Rule {
	basis := "Platform-wide figures built from the clinics' diagnoses and appointments under rules A1 to A12, with no " +
		"clinic, practitioner or patient identifier; the lawful basis is open (docs/plans/analytics.md L1 to L3); kept " +
		"five years after the build (§7), then deleted; needs a legal decision before production"
	return []Rule{
		{Table: "trends_cell", Basis: basis, Keep: 1827 * day, Then: ThenDelete}, // five years, leap days included
		{Table: "trends_rise", Basis: basis, Keep: 1827 * day, Then: ThenDelete},
	}
}

// appointmentRules are the rules of the appointments epic (docs/plans/appointments.md, SAL-32, ADR 0015); the periods
// are placeholders that need a legal decision before production (the plan's Q9).
func appointmentRules() []Rule {
	return []Rule{
		{
			Table: "appointment_change",
			Basis: "The clinic's care record and its accountability (GDPR Art. 9(2)(h), Art. 5(2)): who confirmed, rescheduled, " +
				"marked or corrected an appointment, from what to what; append-only and kept with the appointment; needs a legal " +
				"decision before production (docs/plans/appointments.md \"Personal data\")",
			Then: ThenKeep,
		},
		{
			Table: "appointment_action_token",
			Basis: "The contract with the patient (GDPR Art. 6(1)(b)): a reminder's one-time link to confirm or cancel, stored as " +
				"its hash; deleted 30 days after it expires (the appointment's start), and with the account; needs a legal " +
				"decision before production (docs/plans/appointments.md \"Personal data\")",
			Keep: 30 * day, // after expires_at
			Then: ThenDelete,
		},
		{
			Table: "waitlist_entry",
			Basis: "The contract with the patient (GDPR Art. 6(1)(b)) and, as that a patient waits for a practitioner or a " +
				"specialty is health data, the provision of care (Art. 9(2)(h)) under the patient's care consent: to offer them a " +
				"freed slot; deleted 30 days after it was booked or withdrawn, or after its last day, with its offers; needs a " +
				"legal decision before production (docs/plans/appointments.md \"Personal data\")",
			Keep: 30 * day, // after closed_at, or ends_at while active
			Then: ThenDelete,
		},
		{
			Table: "waitlist_offer",
			Basis: "Who was offered which freed slot and what they did, for the offer order and the hold (GDPR Art. 6(1)(b), " +
				"Art. 9(2)(h)); deleted with its entry; needs a legal decision before production (docs/plans/appointments.md " +
				"\"Personal data\")",
			Keep: 30 * day, // after its entry's closed_at, or ends_at while active
			Then: ThenDelete,
		},
		{
			Table: "appointment_reminder",
			Basis: "The contract with the patient (GDPR Art. 6(1)(b)): when each reminder of an appointment is due and whether " +
				"it went, so it is sent once; an operational log, deleted after the policy's period (90 days by default) from its due time; needs a legal decision before production " +
				"(docs/plans/appointments.md \"Personal data\")",
			Keep: 90 * day, // after due_at
			Then: ThenDelete,
		},
		{
			Table: "notification_delivery",
			Basis: "The contract with the patient (GDPR Art. 6(1)(b)) and the clinic's SMS billing (Art. 6(1)(f)): which channel " +
				"a reminder or a waitlist offer went through and when, no address or text; an operational log, deleted after the policy's period (90 days by default) from when it was sent " +
				"(or created, when it never was), and with the account, or with the profile of a patient without one (an SMS reminder, " +
				"docs/clinic-cms R3); needs a legal decision before production",
			Keep: 90 * day, // after sent_at, else created_at
			Then: ThenDelete,
		},
		{
			Table: "invoice",
			Basis: "The clinic's legal obligation to issue and keep receipts (GDPR Art. 6(1)(c), Art. 9(2)(h) for a receipt to a " +
				"patient, which shows they paid for a service at a clinic): kept as the accounting and fiscal law requires, a " +
				"placeholder of ten years after issue that needs a legal decision before production (docs/plans/clinic-cms.md " +
				"\"Personal data\"); until then nothing removes a receipt, and the rule that does comes with its applier",
			Then: ThenKeep,
		},
		{
			Table: "invoice_line",
			Basis: "The lines of a receipt (GDPR Art. 6(1)(c), Art. 9(2)(h)): kept with their receipt, as long as the accounting " +
				"and fiscal law requires (placeholder ten years, needs a legal decision before production)",
			Then: ThenKeep,
		},
		{
			Table: "notification_preference",
			Basis: "The patient's own choice (GDPR Art. 6(1)(b), the contract with the patient): their reminder channels, quiet " +
				"hours and device time zone, replaced on each change and deleted with the account (foreign key; erasure " +
				"comes with the subject-rights feature)",
			Then: ThenKeep,
		},
	}
}

// clinicWave3Rules are the rules of the clinic system's wave 3 tables (docs/clinic-cms, 3.0).
func clinicWave3Rules() []Rule {
	return []Rule{
		{
			Table: "quote",
			Basis: "A treatment quote the clinic gives its patient (GDPR Art. 6(1)(b), Art. 9(2)(h): which care at what price is " +
				"health data): kept as the clinic's pre-contractual record. No period without a legal decision (docs/clinic-cms, " +
				"X1, waiting on a person): until it is taken nothing removes a quote, and the rule that does comes with its applier " +
				"and the DELETE grant in its own migration",
			Then: ThenKeep,
		},
		{
			Table: "quote_line",
			Basis: "The lines of a quote (GDPR Art. 6(1)(b), Art. 9(2)(h)): kept with their quote",
			Then:  ThenKeep,
		},
		{
			Table: "clinic_signup",
			Basis: "The request of a clinic to sign up (GDPR Art. 6(1)(b), steps before a contract): the admin's e-mail and the " +
				"clinic's name. An unverified signup is deleted 30 days after it was made (its link works for 72 hours); a " +
				"verified one is the record of the clinic's own request and stays with the clinic (docs/clinic-cms, O1)",
			Keep: 30 * day, // after created_at, unverified signups only
			Then: ThenDelete,
		},
	}
}

// clinicWave4Rules are the rules of the clinic system's wave 4 tables (docs/clinic-cms/WAVE4.md).
func clinicWave4Rules() []Rule {
	return []Rule{
		{
			Table: "clinic_export",
			Basis: "A clinic's data export (GDPR Art. 6(1)(c) and Art. 20 in spirit: the clinic, as controller, takes its own " +
				"records with it; Art. 9(2)(h) for the patient data in the archive): who asked and the key of the encrypted " +
				"archive. Downloadable for 7 days after it was asked for; then the row and its archive are deleted " +
				"(docs/clinic-cms, M2)",
			Keep: 7 * day, // after requested_at
			Then: ThenDelete,
		},
	}
}

// dataRequestExportRules are the rules of the patient's own export (docs/clinic-cms/WAVE5.md D2, S4).
func dataRequestExportRules() []Rule {
	return []Rule{{
		Table: "data_request_export",
		Basis: "The patient's export for their access or portability request (GDPR Art. 15, Art. 20): the key of the " +
			"encrypted archive of what they can read in the app. Downloadable for 7 days after it was ready; then the row " +
			"and its archive are deleted, as is a failed one 7 days after it was asked for (docs/clinic-cms, D2)",
		Keep: 7 * day, // after ready_at, or requested_at of a failed one
		Then: ThenDelete,
	}}
}

// dataRequestRules are the rules of the data subject's requests (docs/clinic-cms/WAVE5.md, 5.0). The periods need the
// lawyer's decision before production.
func dataRequestRules() []Rule {
	request := "The data subject's request and how it was answered (GDPR Art. 12 to 21, the proof of compliance under " +
		"Art. 5(2); Art. 6(1)(c)): who it is for, its target, kind, deadlines and answer code, and the history of its " +
		"status. Never deleted, kept after the account's erasure as the record of what was erased and kept; needs a " +
		"legal decision before production (docs/clinic-cms/WAVE5.md)"
	return []Rule{
		{Table: "data_request", Basis: request, Then: ThenKeep},
		{Table: "data_request_change", Basis: request, Then: ThenKeep},
		{
			Table: "patient_restriction",
			Basis: "The restriction of a patient's record at one clinic (GDPR Art. 18; Art. 17(3) for the record the " +
				"medical-record retention keeps after erasure): kept as long as the record it restricts, deleted when " +
				"the clinic lifts it (docs/clinic-cms/WAVE5.md, S6, S7)",
			Then: ThenKeep,
		},
	}
}

// clinicWave6Rules are the rules of the clinic system's wave 6 tables with personal data (docs/clinic-cms/WAVE6.md,
// 6.0): lab results and treatment plans, part of the clinical record and kept as its policy says.
func clinicWave6Rules() []Rule {
	report := "A lab result the clinic attached to a visit, with its values (GDPR Art. 9(2)(h), the clinic's care record): " +
		"kept with the clinical record, needs a legal decision before production (docs/clinic-cms/WAVE6.md, U5)"
	plan := "A treatment plan the clinic laid out for its patient, its steps and their visits (GDPR Art. 9(2)(h), " +
		"Art. 6(1)(b)): kept with the clinical record, needs a legal decision before production (docs/clinic-cms/WAVE6.md, U6)"
	return []Rule{
		{Table: "diagnostic_report", Basis: report, Then: ThenKeep},
		{Table: "diagnostic_report_result", Basis: report, Then: ThenKeep},
		{Table: "care_plan", Basis: plan, Then: ThenKeep},
		{Table: "care_plan_activity", Basis: plan, Then: ThenKeep},
	}
}
