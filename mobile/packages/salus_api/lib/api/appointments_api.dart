//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class AppointmentsApi {
  AppointmentsApi([ApiClient? apiClient])
      : apiClient = apiClient ?? defaultApiClient;

  final ApiClient apiClient;

  /// Book a free slot
  ///
  /// The signed-in patient books a free slot of a listed clinic (FHIR Appointment, docs/booking/SPEC.md \"Booking rules\"): booked at once, the slot held in the same transaction. Needs a profile and an active consent with the clinic. A confirmation is e-mailed, and a reminder 24 hours before the start when that is ahead. Patients only. Not cached. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [BookAppointmentRequest] bookAppointmentRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> bookAppointmentWithHttpInfo(
    BookAppointmentRequest bookAppointmentRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments';

    // ignore: prefer_final_locals
    Object? postBody = bookAppointmentRequest;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Book a free slot
  ///
  /// The signed-in patient books a free slot of a listed clinic (FHIR Appointment, docs/booking/SPEC.md \"Booking rules\"): booked at once, the slot held in the same transaction. Needs a profile and an active consent with the clinic. A confirmation is e-mailed, and a reminder 24 hours before the start when that is ahead. Patients only. Not cached. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [BookAppointmentRequest] bookAppointmentRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> bookAppointment(
    BookAppointmentRequest bookAppointmentRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await bookAppointmentWithHttpInfo(
      bookAppointmentRequest,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Book a visit for a patient
  ///
  /// Staff book any free slot of the clinic for a patient with the clinic's care consent, optionally with a service of its own price list (active, offered in the slot's mode); the appointment records who booked it. The slot is read in the clinic's own scope, listed or not; a clinic whose membership is suspended or cancelled books nothing (`slot_unavailable`). For the clinic's admin, its receptionists and a practitioner for their own patients. Built in package F2. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [StaffBookingRequest] staffBookingRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> bookForPatientWithHttpInfo(
    StaffBookingRequest staffBookingRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointments';

    // ignore: prefer_final_locals
    Object? postBody = staffBookingRequest;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Book a visit for a patient
  ///
  /// Staff book any free slot of the clinic for a patient with the clinic's care consent, optionally with a service of its own price list (active, offered in the slot's mode); the appointment records who booked it. The slot is read in the clinic's own scope, listed or not; a clinic whose membership is suspended or cancelled books nothing (`slot_unavailable`). For the clinic's admin, its receptionists and a practitioner for their own patients. Built in package F2. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [StaffBookingRequest] staffBookingRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> bookForPatient(
    StaffBookingRequest staffBookingRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await bookForPatientWithHttpInfo(
      staffBookingRequest,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Cancel an appointment
  ///
  /// Cancels a booked appointment: the patient their own up to 24 hours before the start (reason `pat`), the appointment's practitioner and the clinic's admin at any time (reason `prov`). The slot is freed while its start is ahead, and the patient is e-mailed. Not cached. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> cancelAppointmentWithHttpInfo(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments/{id}/cancel'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Cancel an appointment
  ///
  /// Cancels a booked appointment: the patient their own up to 24 hours before the start (reason `pat`), the appointment's practitioner and the clinic's admin at any time (reason `prov`). The slot is freed while its start is ahead, and the patient is e-mailed. Not cached. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> cancelAppointment(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await cancelAppointmentWithHttpInfo(
      id,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Cancel a patient's visit
  ///
  /// Cancelled by staff (`prov`), as a cancellation from the calendar. Built in package F2. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] ifMatch (required):
  ///   The version read, as a weak ETag, `W/\"<versionId>\"`.
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> cancelForPatientWithHttpInfo(
    String id,
    String ifMatch, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointments/{id}/cancel'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }
    headerParams[r'If-Match'] = parameterToString(ifMatch);

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Cancel a patient's visit
  ///
  /// Cancelled by staff (`prov`), as a cancellation from the calendar. Built in package F2. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] ifMatch (required):
  ///   The version read, as a weak ETag, `W/\"<versionId>\"`.
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> cancelForPatient(
    String id,
    String ifMatch, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await cancelForPatientWithHttpInfo(
      id,
      ifMatch,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Close an in-person visit without a report
  ///
  /// Finishes the in-person visit's encounter without a signed visit report, with a reason: `patient_left`, or `other` with a note of 1 to 200 characters (trimmed). The appointment is marked fulfilled, as a finish does. The report can still be signed after; the reason stays. Repeating it, or a finish after it, returns the finished encounter unchanged. For the appointment's practitioner. Plan visit-close, package 1.1. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [CloseVisitRequest] closeVisitRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> closeVisitWithHttpInfo(
    String id,
    CloseVisitRequest closeVisitRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path =
        r'/clinic/appointments/{id}/visit/close'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody = closeVisitRequest;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Close an in-person visit without a report
  ///
  /// Finishes the in-person visit's encounter without a signed visit report, with a reason: `patient_left`, or `other` with a note of 1 to 200 characters (trimmed). The appointment is marked fulfilled, as a finish does. The report can still be signed after; the reason stays. Repeating it, or a finish after it, returns the finished encounter unchanged. For the appointment's practitioner. Plan visit-close, package 1.1. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [CloseVisitRequest] closeVisitRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<VisitEncounter?> closeVisit(
    String id,
    CloseVisitRequest closeVisitRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await closeVisitWithHttpInfo(
      id,
      closeVisitRequest,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'VisitEncounter',
      ) as VisitEncounter;
    }
    return null;
  }

  /// The patient confirms they will come
  ///
  /// The patient's own appointment, while booked and ahead; confirming again answers the same. Recorded in its history (`via` `app`). Not cached. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> confirmAppointmentWithHttpInfo(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments/{id}/confirm'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// The patient confirms they will come
  ///
  /// The patient's own appointment, while booked and ahead; confirming again answers the same. Recorded in its history (`via` `app`). Not cached. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> confirmAppointment(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await confirmAppointmentWithHttpInfo(
      id,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Finish an in-person visit
  ///
  /// Finishes the in-person visit's encounter and marks the appointment fulfilled, once its visit report is signed; without one, close it with a reason (POST .../visit/close). Repeating it returns the finished encounter, as a close left it. For the appointment's practitioner. Built in package 1.1 of plan visit-record, the report's rule in plan visit-close. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> finishVisitWithHttpInfo(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path =
        r'/clinic/appointments/{id}/visit/finish'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Finish an in-person visit
  ///
  /// Finishes the in-person visit's encounter and marks the appointment fulfilled, once its visit report is signed; without one, close it with a reason (POST .../visit/close). Repeating it returns the finished encounter, as a close left it. For the appointment's practitioner. Built in package 1.1 of plan visit-record, the report's rule in plan visit-close. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<VisitEncounter?> finishVisit(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await finishVisitWithHttpInfo(
      id,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'VisitEncounter',
      ) as VisitEncounter;
    }
    return null;
  }

  /// What the patient may do with their appointment now
  ///
  /// For the patient's app: whether confirming, cancelling and rescheduling are possible, until when, and how many reschedules are left, by the clinic's rules. Not cached. Audited as a read of the appointment.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  Future<Response> getAppointmentActionsWithHttpInfo(
    String id, {
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments/{id}/actions'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'GET',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// What the patient may do with their appointment now
  ///
  /// For the patient's app: whether confirming, cancelling and rescheduling are possible, until when, and how many reschedules are left, by the clinic's rules. Not cached. Audited as a read of the appointment.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  Future<AppointmentActions?> getAppointmentActions(
    String id, {
    Future<void>? abortTrigger,
  }) async {
    final response = await getAppointmentActionsWithHttpInfo(
      id,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'AppointmentActions',
      ) as AppointmentActions;
    }
    return null;
  }

  /// The admin's clinic's appointment settings
  ///
  /// The defaults (reminders 24 hours and 1 hour before, no SMS, rescheduling until 24 hours before and twice at most, no waitlist with a 15-minute hold, no no-show flag) until the admin sets them (docs/plans/appointments.md). The ETag is the version read, `W/\"0\"` while none are stored; a save sends it as If-Match.
  ///
  /// Note: This method returns the HTTP [Response].
  Future<Response> getAppointmentSettingsWithHttpInfo({
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointment-settings';

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'GET',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// The admin's clinic's appointment settings
  ///
  /// The defaults (reminders 24 hours and 1 hour before, no SMS, rescheduling until 24 hours before and twice at most, no waitlist with a 15-minute hold, no no-show flag) until the admin sets them (docs/plans/appointments.md). The ETag is the version read, `W/\"0\"` while none are stored; a save sends it as If-Match.
  Future<AppointmentSettings?> getAppointmentSettings({
    Future<void>? abortTrigger,
  }) async {
    final response = await getAppointmentSettingsWithHttpInfo(
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'AppointmentSettings',
      ) as AppointmentSettings;
    }
    return null;
  }

  /// The desk's visits of a day
  ///
  /// Every visit of the clinic on the day (today in the clinic's zone when no date is given), by practitioner and time, with its visit mode, service and the patient's name, birth date and phone (W2). For the clinic's admin and its receptionists; the screen is package F3's. Built in package F2. Audited.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [DateTime] date:
  ///
  /// * [String] locationId:
  ///   Only the visits at this location, and the video visits (x-salus-package cms-lc1).
  Future<Response> getDeskDayWithHttpInfo({
    DateTime? date,
    String? locationId,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/desk/today';

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (date != null) {
      queryParams.addAll(_queryParams('', 'date', date));
    }
    if (locationId != null) {
      queryParams.addAll(_queryParams('', 'locationId', locationId));
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'GET',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// The desk's visits of a day
  ///
  /// Every visit of the clinic on the day (today in the clinic's zone when no date is given), by practitioner and time, with its visit mode, service and the patient's name, birth date and phone (W2). For the clinic's admin and its receptionists; the screen is package F3's. Built in package F2. Audited.
  ///
  /// Parameters:
  ///
  /// * [DateTime] date:
  ///
  /// * [String] locationId:
  ///   Only the visits at this location, and the video visits (x-salus-package cms-lc1).
  Future<DeskDay?> getDeskDay({
    DateTime? date,
    String? locationId,
    Future<void>? abortTrigger,
  }) async {
    final response = await getDeskDayWithHttpInfo(
      date: date,
      locationId: locationId,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'DeskDay',
      ) as DeskDay;
    }
    return null;
  }

  /// An appointment's history
  ///
  /// Its confirmations, reschedules and statuses, oldest first, for whoever sees the appointment in full: the patient their own, its practitioner and the clinic's admin with the patient's consent. Who made a change is never in it. Not cached. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  Future<Response> listAppointmentChangesWithHttpInfo(
    String id, {
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments/{id}/changes'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'GET',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// An appointment's history
  ///
  /// Its confirmations, reschedules and statuses, oldest first, for whoever sees the appointment in full: the patient their own, its practitioner and the clinic's admin with the patient's consent. Who made a change is never in it. Not cached. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  Future<AppointmentChangeList?> listAppointmentChanges(
    String id, {
    Future<void>? abortTrigger,
  }) async {
    final response = await listAppointmentChangesWithHttpInfo(
      id,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'AppointmentChangeList',
      ) as AppointmentChangeList;
    }
    return null;
  }

  /// Repeat no-show flags beside the calendar's appointments
  ///
  /// For the clinic's staff, with the clinic's threshold on: the appointments starting in [from, to) (at most 62 days) the caller sees in full whose patient missed at least the threshold of appointments at the clinic in the last `window_days` days (`noshows` of them); empty when the rule is off. Computed on read, never stored, never shown to the patient and never a reason to refuse a booking (docs/plans/appointments.md Q7). Every appointment of the range seen in full is audited, flagged or not. Not cached.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [DateTime] from (required):
  ///
  /// * [DateTime] to (required):
  ///
  /// * [String] practitioner:
  ///   A Practitioner id: only that practitioner's appointments are read, flagged and audited (the calendar shows one practitioner's week). A practitioner naming another, or an unknown id, gets none.
  Future<Response> listNoShowFlagsWithHttpInfo(
    DateTime from,
    DateTime to, {
    String? practitioner,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/noshow-flags';

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    queryParams.addAll(_queryParams('', 'from', from));
    queryParams.addAll(_queryParams('', 'to', to));
    if (practitioner != null) {
      queryParams.addAll(_queryParams('', 'practitioner', practitioner));
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'GET',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Repeat no-show flags beside the calendar's appointments
  ///
  /// For the clinic's staff, with the clinic's threshold on: the appointments starting in [from, to) (at most 62 days) the caller sees in full whose patient missed at least the threshold of appointments at the clinic in the last `window_days` days (`noshows` of them); empty when the rule is off. Computed on read, never stored, never shown to the patient and never a reason to refuse a booking (docs/plans/appointments.md Q7). Every appointment of the range seen in full is audited, flagged or not. Not cached.
  ///
  /// Parameters:
  ///
  /// * [DateTime] from (required):
  ///
  /// * [DateTime] to (required):
  ///
  /// * [String] practitioner:
  ///   A Practitioner id: only that practitioner's appointments are read, flagged and audited (the calendar shows one practitioner's week). A practitioner naming another, or an unknown id, gets none.
  Future<NoShowFlags?> listNoShowFlags(
    DateTime from,
    DateTime to, {
    String? practitioner,
    Future<void>? abortTrigger,
  }) async {
    final response = await listNoShowFlagsWithHttpInfo(
      from,
      to,
      practitioner: practitioner,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'NoShowFlags',
      ) as NoShowFlags;
    }
    return null;
  }

  /// The patient arrived at the desk
  ///
  /// Sets an in-person visit `arrived` (W6 of docs/clinic-cms), with the time; a video visit is refused. For the clinic's admin and its receptionists. Built in package F2. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> markArrivedWithHttpInfo(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointments/{id}/arrive'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// The patient arrived at the desk
  ///
  /// Sets an in-person visit `arrived` (W6 of docs/clinic-cms), with the time; a video visit is refused. For the clinic's admin and its receptionists. Built in package F2. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> markArrived(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await markArrivedWithHttpInfo(
      id,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Read an in-person visit's outcome
  ///
  /// The state of the in-person visit, the reason it was closed without its signed visit report, and whether the report is signed; nothing of the report. For the appointment's practitioner and the clinic's administrator; reception, the patient and anyone else never receive the reason. Plan visit-close, package 1.3. Audited as a read of the encounter, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  Future<Response> readVisitWithHttpInfo(
    String id, {
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointments/{id}/visit'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'GET',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Read an in-person visit's outcome
  ///
  /// The state of the in-person visit, the reason it was closed without its signed visit report, and whether the report is signed; nothing of the report. For the appointment's practitioner and the clinic's administrator; reception, the patient and anyone else never receive the reason. Plan visit-close, package 1.3. Audited as a read of the encounter, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  Future<VisitOutcome?> readVisit(
    String id, {
    Future<void>? abortTrigger,
  }) async {
    final response = await readVisitWithHttpInfo(
      id,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'VisitOutcome',
      ) as VisitOutcome;
    }
    return null;
  }

  /// The patient moves their appointment to another free slot of the same practitioner role
  ///
  /// The same appointment at a new time (ADR 0015): within the clinic's notice and limit, never once the consultation's join window has opened. The new slot is held and the old one freed (and offered to the waitlist) in one transaction; the reminders are scheduled again; choosing the time confirms it; the patient gets an e-mail with the new time. Not cached. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [RescheduleAppointmentRequest] rescheduleAppointmentRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> rescheduleAppointmentWithHttpInfo(
    String id,
    RescheduleAppointmentRequest rescheduleAppointmentRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments/{id}/reschedule'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody = rescheduleAppointmentRequest;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// The patient moves their appointment to another free slot of the same practitioner role
  ///
  /// The same appointment at a new time (ADR 0015): within the clinic's notice and limit, never once the consultation's join window has opened. The new slot is held and the old one freed (and offered to the waitlist) in one transaction; the reminders are scheduled again; choosing the time confirms it; the patient gets an e-mail with the new time. Not cached. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [RescheduleAppointmentRequest] rescheduleAppointmentRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> rescheduleAppointment(
    String id,
    RescheduleAppointmentRequest rescheduleAppointmentRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await rescheduleAppointmentWithHttpInfo(
      id,
      rescheduleAppointmentRequest,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Move a patient's visit to another slot
  ///
  /// By the clinic's admin or receptionist: a booked visit to any free slot of the clinic of the same visit mode, another practitioner's too (docs/clinic-cms WAVE4 V4). Not counted toward the patient's own reschedules and not a confirmation; recorded as staff's with the account; the reminders follow and the patient with an account is e-mailed the new time. A video visit stops moving when its join window opens. Built in package M1. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] ifMatch (required):
  ///   The version read, as a weak ETag, `W/\"<versionId>\"`.
  ///
  /// * [StaffRescheduleRequest] staffRescheduleRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> rescheduleForPatientWithHttpInfo(
    String id,
    String ifMatch,
    StaffRescheduleRequest staffRescheduleRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointments/{id}/reschedule'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody = staffRescheduleRequest;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }
    headerParams[r'If-Match'] = parameterToString(ifMatch);

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Move a patient's visit to another slot
  ///
  /// By the clinic's admin or receptionist: a booked visit to any free slot of the clinic of the same visit mode, another practitioner's too (docs/clinic-cms WAVE4 V4). Not counted toward the patient's own reschedules and not a confirmation; recorded as staff's with the account; the reminders follow and the patient with an account is e-mailed the new time. A video visit stops moving when its join window opens. Built in package M1. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] ifMatch (required):
  ///   The version read, as a weak ETag, `W/\"<versionId>\"`.
  ///
  /// * [StaffRescheduleRequest] staffRescheduleRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> rescheduleForPatient(
    String id,
    String ifMatch,
    StaffRescheduleRequest staffRescheduleRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await rescheduleForPatientWithHttpInfo(
      id,
      ifMatch,
      staffRescheduleRequest,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Replace the admin's clinic's appointment settings
  ///
  /// Every field required; the ranges are the schema's, and the reminder offsets are distinct. If-Match is the version read (the GET's ETag): a save after another one came first is refused with 412, so no admin's change is lost silently. A change applies to appointments booked, accepted or rescheduled after it. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] ifMatch (required):
  ///   The version read, as a weak ETag, `W/\"<versionId>\"`.
  ///
  /// * [AppointmentSettings] appointmentSettings (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> setAppointmentSettingsWithHttpInfo(
    String ifMatch,
    AppointmentSettings appointmentSettings, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointment-settings';

    // ignore: prefer_final_locals
    Object? postBody = appointmentSettings;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }
    headerParams[r'If-Match'] = parameterToString(ifMatch);

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'PUT',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Replace the admin's clinic's appointment settings
  ///
  /// Every field required; the ranges are the schema's, and the reminder offsets are distinct. If-Match is the version read (the GET's ETag): a save after another one came first is refused with 412, so no admin's change is lost silently. A change applies to appointments booked, accepted or rescheduled after it. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] ifMatch (required):
  ///   The version read, as a weak ETag, `W/\"<versionId>\"`.
  ///
  /// * [AppointmentSettings] appointmentSettings (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<AppointmentSettings?> setAppointmentSettings(
    String ifMatch,
    AppointmentSettings appointmentSettings, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await setAppointmentSettingsWithHttpInfo(
      ifMatch,
      appointmentSettings,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'AppointmentSettings',
      ) as AppointmentSettings;
    }
    return null;
  }

  /// Mark an appointment fulfilled or no-show, or correct it
  ///
  /// The appointment's practitioner marks it `fulfilled` or `noshow` once its start has passed, once, kept in its history (GET /appointments/{id}/changes). The practitioner and the clinic's admin also correct a `noshow` to `fulfilled` and back within 30 days of the start (SAL-36, docs/plans/appointments.md Q6), kept in its history as `status_corrected`; 409 `correction_window_closed` after. Not cached. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [SetAppointmentStatusRequest] setAppointmentStatusRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> setAppointmentStatusWithHttpInfo(
    String id,
    SetAppointmentStatusRequest setAppointmentStatusRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/appointments/{id}/status'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody = setAppointmentStatusRequest;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>['application/json'];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Mark an appointment fulfilled or no-show, or correct it
  ///
  /// The appointment's practitioner marks it `fulfilled` or `noshow` once its start has passed, once, kept in its history (GET /appointments/{id}/changes). The practitioner and the clinic's admin also correct a `noshow` to `fulfilled` and back within 30 days of the start (SAL-36, docs/plans/appointments.md Q6), kept in its history as `status_corrected`; 409 `correction_window_closed` after. Not cached. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [SetAppointmentStatusRequest] setAppointmentStatusRequest (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Appointment?> setAppointmentStatus(
    String id,
    SetAppointmentStatusRequest setAppointmentStatusRequest, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await setAppointmentStatusWithHttpInfo(
      id,
      setAppointmentStatusRequest,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'Appointment',
      ) as Appointment;
    }
    return null;
  }

  /// Start an in-person visit
  ///
  /// Starts the in-person visit of the appointment once the patient has arrived: an Encounter of class AMB, its subject and participant the appointment's. Repeating it returns the same encounter. A video visit starts when its practitioner joins the call, not here. For the appointment's practitioner with the patient's active care consent. Built in package 1.1 of plan visit-record. Audited, also when refused.
  ///
  /// Note: This method returns the HTTP [Response].
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<Response> startVisitWithHttpInfo(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    // ignore: prefer_const_declarations
    final path = r'/clinic/appointments/{id}/visit'.replaceAll('{id}', id);

    // ignore: prefer_final_locals
    Object? postBody;

    final queryParams = <QueryParam>[];
    final headerParams = <String, String>{};
    final formParams = <String, String>{};

    if (xSalusCSRF != null) {
      headerParams[r'X-Salus-CSRF'] = parameterToString(xSalusCSRF);
    }

    const contentTypes = <String>[];

    return apiClient.invokeAPI(
      path,
      'POST',
      queryParams,
      postBody,
      headerParams,
      formParams,
      contentTypes.isEmpty ? null : contentTypes.first,
      abortTrigger: abortTrigger,
    );
  }

  /// Start an in-person visit
  ///
  /// Starts the in-person visit of the appointment once the patient has arrived: an Encounter of class AMB, its subject and participant the appointment's. Repeating it returns the same encounter. A video visit starts when its practitioner joins the call, not here. For the appointment's practitioner with the patient's active care consent. Built in package 1.1 of plan visit-record. Audited, also when refused.
  ///
  /// Parameters:
  ///
  /// * [String] id (required):
  ///
  /// * [String] xSalusCSRF:
  ///   Sent as `1` by the web app on every write. Required with the session cookie on POST, PUT, PATCH and DELETE (403 `csrf` without it). On the login steps it asks for the session in the cookie instead of the body.
  Future<VisitEncounter?> startVisit(
    String id, {
    String? xSalusCSRF,
    Future<void>? abortTrigger,
  }) async {
    final response = await startVisitWithHttpInfo(
      id,
      xSalusCSRF: xSalusCSRF,
      abortTrigger: abortTrigger,
    );
    if (response.statusCode >= HttpStatus.badRequest) {
      throw ApiException(response.statusCode, await _decodeBodyBytes(response));
    }
    // When a remote server returns no body with a status of 204, we shall not decode it.
    // At the time of writing this, `dart:convert` will throw an "Unexpected end of input"
    // FormatException when trying to decode an empty string.
    if (response.body.isNotEmpty &&
        response.statusCode != HttpStatus.noContent) {
      return await apiClient.deserializeAsync(
        await _decodeBodyBytes(response),
        'VisitEncounter',
      ) as VisitEncounter;
    }
    return null;
  }
}
