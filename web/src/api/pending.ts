// The nine routes of the visit-record plan that are not in api/openapi.yaml yet (docs/visit-record/pending-paths.yaml):
// their types in the shape openapi-typescript generates, generated from that file and copied here, and one client
// typed with them, on the same base URL and fetch as client.ts. 1.5, 1.6 and 1.9 call the new routes only through
// this file, with no casts and no hand-written fetch. 2.1 moves the paths into the contract, moves the callers to
// newApiClient and deletes this file.
import createClient from 'openapi-fetch'
import type { Fetch } from './client'
import type { components } from './schema'

export interface paths {
    "/clinic/appointments/{id}/visit": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Start an in-person visit
         * @description Starts the in-person visit of the appointment once the patient has arrived: an Encounter of class AMB, its subject and participant the appointment's. Repeating it returns the same encounter. A video visit starts when its practitioner joins the call, not here. For the appointment's practitioner with the patient's active care consent. Built in package 1.1 of plan visit-record. Audited, also when refused.
         */
        post: operations["startVisit"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/clinic/appointments/{id}/visit/finish": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Finish an in-person visit
         * @description Finishes the in-person visit's encounter and marks the appointment fulfilled. Repeating it returns the finished encounter. For the appointment's practitioner. Built in package 1.1 of plan visit-record. Audited, also when refused.
         */
        post: operations["finishVisit"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/encounters/{id}/visit-report": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The encounter's id (FHIR Encounter.id). */
                id: components["parameters"]["EncounterID"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Open the visit report
         * @description Opens the blank visit report of the encounter from the clinic's visit report template (created with the clinic's first report), or returns the open one. Its fields are fixed: anamnesis, status, tests, diagnoses, therapy, follow_up, note. Works for in-person and video visits, with the care consent only (no transcript is read). For the encounter's practitioner with the patient's active consent. Built in package 1.2 of plan visit-record. Audited, also when refused.
         */
        post: operations["openVisitReport"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/drafts/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description The draft's id (FHIR Composition.id). */
                id: string;
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /**
         * Save a draft while typing
         * @description Saves the values of the fields given, as the draft was read (If-Match); the others keep theirs. A typed value has no sources; an empty one is missing. A diagnoses field takes its diagnoses in order, the main one first, each with a code or, without one, a text of its own. Answers with the draft as its next version. Nothing is checked for completeness until the sign. For the encounter's practitioner with the patient's active consent. Built in package 1.2 of plan visit-record. Audited, also when refused.
         */
        patch: operations["saveDraft"];
        trace?: never;
    };
    "/terminology/diagnoses": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Search the MKB-10 list
         * @description One box for a code, a Latin name, a local name or a synonym, case and accents aside and tolerant of spelling mistakes: matches ranked by similarity, best first, weak ones dropped. Each hit carries its chapter and its labels. The list is Batut's open data (`source`). For staff. Not audited: it reads no patient data. The search text is never logged or stored, and no error repeats it. Built in package 1.8 of plan visit-record.
         */
        get: operations["searchDiagnoses"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/terminology/diagnoses/browse": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Browse the MKB-10 list
         * @description Without parameters the 22 chapters; with `chapter` its three-place codes; with `parent` a three-place code's four-place codes; each in the source's order. For staff. Not audited: it reads no patient data. Built in package 1.8 of plan visit-record.
         */
        get: operations["browseDiagnoses"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/diagnoses": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * The practitioner's diagnoses before anything is typed
         * @description The caller's favourite codes, the codes they recently used in their signed documents, and, with `patient` a patient they may see, that patient's earlier diagnoses at the clinic. For practitioners. Audited when a patient is given, also when refused. Built in package 1.8 of plan visit-record.
         */
        get: operations["getMyDiagnoses"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/diagnoses/favourites/{code}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description An MKB-10 code, e.g. L72.0. */
                code: string;
            };
            cookie?: never;
        };
        get?: never;
        /**
         * Add a favourite diagnosis
         * @description Adds the code to the caller's favourites; adding one already there changes nothing. For practitioners. Built in package 1.8 of plan visit-record.
         */
        put: operations["addFavouriteDiagnosis"];
        post?: never;
        /**
         * Remove a favourite diagnosis
         * @description Removes the code from the caller's favourites; removing one not there changes nothing. For practitioners. Built in package 1.8 of plan visit-record.
         */
        delete: operations["removeFavouriteDiagnosis"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}

export interface operations {
    startVisit: {
        parameters: {
            query?: never;
            header?: {
                /** @description Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body. */
                "X-Salus-CSRF"?: components["parameters"]["CSRF"];
            };
            path: {
                id: components["parameters"]["AppointmentID"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["VisitEncounter"];
            401: components["responses"]["Unauthenticated"];
            /** @description `consent_required`: the patient has no active care consent with the clinic; `forbidden`: anyone but the appointment's practitioner. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_found`: no such appointment the caller may see. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_in_person`: a video visit; `not_arrived`: the patient has not arrived yet; `appointment_closed`: the appointment is cancelled, a no-show or fulfilled without an encounter. */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    finishVisit: {
        parameters: {
            query?: never;
            header?: {
                /** @description Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body. */
                "X-Salus-CSRF"?: components["parameters"]["CSRF"];
            };
            path: {
                id: components["parameters"]["AppointmentID"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["VisitEncounter"];
            401: components["responses"]["Unauthenticated"];
            /** @description `forbidden`: anyone but the appointment's practitioner. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_found`: no such appointment the caller may see. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_in_person`: a video visit; `not_started`: the visit has not been started. */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    openVisitReport: {
        parameters: {
            query?: never;
            header?: {
                /** @description Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body. */
                "X-Salus-CSRF"?: components["parameters"]["CSRF"];
            };
            path: {
                /** @description The encounter's id (FHIR Encounter.id). */
                id: components["parameters"]["EncounterID"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: components["responses"]["Draft"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["DocumentRecordForbidden"];
            /** @description `not_found`: no such encounter the caller may see. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    saveDraft: {
        parameters: {
            query?: never;
            header: {
                /** @description Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body. */
                "X-Salus-CSRF"?: components["parameters"]["CSRF"];
                /** @description The version read, as a weak ETag, `W/"<versionId>"`. */
                "If-Match": components["parameters"]["IfMatch"];
            };
            path: {
                /** @description The draft's id (FHIR Composition.id). */
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SaveDraftRequest"];
            };
        };
        responses: {
            200: components["responses"]["Draft"];
            400: components["responses"]["DocumentInvalidRequest"];
            401: components["responses"]["Unauthenticated"];
            403: components["responses"]["DocumentRecordForbidden"];
            /** @description `not_found`: no such draft the caller may see. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_preliminary`: the draft is already signed or discarded; a signed report never changes. */
            409: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `version_mismatch`: the draft changed since it was read. */
            412: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `invalid_values`: a value of no field, a field given twice, a value not of its field's type, or a diagnosis with neither a code of the list nor a text. `keys` names the fields. */
            422: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["KeyedError"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    searchDiagnoses: {
        parameters: {
            query: {
                /** @description The search text, 1 to 100 characters. */
                q: string;
                /** @description How many codes at most. */
                limit?: number;
                /** @description Only codes of this chapter; any when absent. */
                chapter?: number;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The matching codes, best first; an empty list when none match. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MKB10DiagnosisList"];
                };
            };
            /** @description `invalid_request`: q missing, blank or longer than 100 characters, or an unknown limit or chapter. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            /** @description `forbidden`: a patient. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    browseDiagnoses: {
        parameters: {
            query?: {
                chapter?: number;
                /** @description A three-place code, e.g. L72. */
                parent?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The chapters, or the codes asked for. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MKB10Browse"];
                };
            };
            /** @description `invalid_request`: both chapter and parent, or an unknown chapter or code. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            /** @description `forbidden`: a patient. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    getMyDiagnoses: {
        parameters: {
            query?: {
                /** @description The patient's id (FHIR Patient.id). */
                patient?: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The lists. */
            200: {
                headers: {
                    "Cache-Control"?: "no-store";
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MyDiagnoses"];
                };
            };
            /** @description `invalid_request`: a patient that is not an id. */
            400: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            401: components["responses"]["Unauthenticated"];
            /** @description `forbidden`: not a practitioner; `consent_required`: the patient has no active care consent with the clinic. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_found`: no such patient the caller may see. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    addFavouriteDiagnosis: {
        parameters: {
            query?: never;
            header?: {
                /** @description Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body. */
                "X-Salus-CSRF"?: components["parameters"]["CSRF"];
            };
            path: {
                /** @description An MKB-10 code, e.g. L72.0. */
                code: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The code is a favourite. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Unauthenticated"];
            /** @description `forbidden`: not a practitioner. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            /** @description `not_found`: no such code in the list. */
            404: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
    removeFavouriteDiagnosis: {
        parameters: {
            query?: never;
            header?: {
                /** @description Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body. */
                "X-Salus-CSRF"?: components["parameters"]["CSRF"];
            };
            path: {
                /** @description An MKB-10 code, e.g. L72.0. */
                code: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description The code is not a favourite. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            401: components["responses"]["Unauthenticated"];
            /** @description `forbidden`: not a practitioner. */
            403: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Error"];
                };
            };
            500: components["responses"]["InternalError"];
        };
    };
}

export type PendingApiClient = ReturnType<typeof createClient<paths>>

// newPendingApiClient is newApiClient for the pending routes: the page's own origin, the session cookie, and
// X-Salus-CSRF: 1 on every write. Tests pass a fetch.
export function newPendingApiClient(fetchImpl?: Fetch): PendingApiClient {
  const client = createClient<paths>({ baseUrl: globalThis.location.origin, fetch: fetchImpl })
  client.use({
    onRequest({ request }) {
      if (request.method !== 'GET' && request.method !== 'HEAD') request.headers.set('X-Salus-CSRF', '1')
      return request
    },
  })
  return client
}
