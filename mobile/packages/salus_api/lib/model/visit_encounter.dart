//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class VisitEncounter {
  /// Returns a new [VisitEncounter] instance.
  VisitEncounter({
    required this.id,
    required this.appointmentId,
    required this.class_,
    required this.status,
    required this.periodStart,
    this.periodEnd,
    this.closedReason,
    this.closedNote,
    required this.versionId,
  });

  String id;

  String appointmentId;

  /// VR for a video consultation, AMB for an in-person visit (v3-ActCode).
  VisitEncounterClass_Enum class_;

  VisitEncounterStatusEnum status;

  DateTime periodStart;

  /// Absent while in progress.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  DateTime? periodEnd;

  /// Why the in-person visit was closed without its signed report; absent otherwise. Part of the clinical record: sent to the visit's practitioner only (the clinic's administrator reads it in VisitOutcome), never to the desk, the patient or another clinic.
  VisitEncounterClosedReasonEnum? closedReason;

  /// The note of the reason other; absent otherwise.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? closedNote;

  int versionId;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is VisitEncounter &&
          other.id == id &&
          other.appointmentId == appointmentId &&
          other.class_ == class_ &&
          other.status == status &&
          other.periodStart == periodStart &&
          other.periodEnd == periodEnd &&
          other.closedReason == closedReason &&
          other.closedNote == closedNote &&
          other.versionId == versionId;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (id.hashCode) +
      (appointmentId.hashCode) +
      (class_.hashCode) +
      (status.hashCode) +
      (periodStart.hashCode) +
      (periodEnd == null ? 0 : periodEnd!.hashCode) +
      (closedReason == null ? 0 : closedReason!.hashCode) +
      (closedNote == null ? 0 : closedNote!.hashCode) +
      (versionId.hashCode);

  @override
  String toString() =>
      'VisitEncounter[id=$id, appointmentId=$appointmentId, class_=$class_, status=$status, periodStart=$periodStart, periodEnd=$periodEnd, closedReason=$closedReason, closedNote=$closedNote, versionId=$versionId]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'id'] = this.id;
    json[r'appointmentId'] = this.appointmentId;
    json[r'class'] = this.class_;
    json[r'status'] = this.status;
    json[r'periodStart'] = this.periodStart.toUtc().toIso8601String();
    if (this.periodEnd != null) {
      json[r'periodEnd'] = this.periodEnd!.toUtc().toIso8601String();
    } else {
      json[r'periodEnd'] = null;
    }
    if (this.closedReason != null) {
      json[r'closedReason'] = this.closedReason;
    } else {
      json[r'closedReason'] = null;
    }
    if (this.closedNote != null) {
      json[r'closedNote'] = this.closedNote;
    } else {
      json[r'closedNote'] = null;
    }
    json[r'versionId'] = this.versionId;
    return json;
  }

  /// Returns a new [VisitEncounter] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static VisitEncounter? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'id'),
            'Required key "VisitEncounter[id]" is missing from JSON.');
        assert(json[r'id'] != null,
            'Required key "VisitEncounter[id]" has a null value in JSON.');
        assert(json.containsKey(r'appointmentId'),
            'Required key "VisitEncounter[appointmentId]" is missing from JSON.');
        assert(json[r'appointmentId'] != null,
            'Required key "VisitEncounter[appointmentId]" has a null value in JSON.');
        assert(json.containsKey(r'class'),
            'Required key "VisitEncounter[class]" is missing from JSON.');
        assert(json[r'class'] != null,
            'Required key "VisitEncounter[class]" has a null value in JSON.');
        assert(json.containsKey(r'status'),
            'Required key "VisitEncounter[status]" is missing from JSON.');
        assert(json[r'status'] != null,
            'Required key "VisitEncounter[status]" has a null value in JSON.');
        assert(json.containsKey(r'periodStart'),
            'Required key "VisitEncounter[periodStart]" is missing from JSON.');
        assert(json[r'periodStart'] != null,
            'Required key "VisitEncounter[periodStart]" has a null value in JSON.');
        assert(json.containsKey(r'versionId'),
            'Required key "VisitEncounter[versionId]" is missing from JSON.');
        assert(json[r'versionId'] != null,
            'Required key "VisitEncounter[versionId]" has a null value in JSON.');
        return true;
      }());

      return VisitEncounter(
        id: mapValueOfType<String>(json, r'id')!,
        appointmentId: mapValueOfType<String>(json, r'appointmentId')!,
        class_: VisitEncounterClass_Enum.fromJson(json[r'class'])!,
        status: VisitEncounterStatusEnum.fromJson(json[r'status'])!,
        periodStart: mapDateTime(json, r'periodStart', r'')!,
        periodEnd: mapDateTime(json, r'periodEnd', r''),
        closedReason:
            VisitEncounterClosedReasonEnum.fromJson(json[r'closedReason']),
        closedNote: mapValueOfType<String>(json, r'closedNote'),
        versionId: mapValueOfType<int>(json, r'versionId')!,
      );
    }
    return null;
  }

  static List<VisitEncounter> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitEncounter>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitEncounter.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, VisitEncounter> mapFromJson(dynamic json) {
    final map = <String, VisitEncounter>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = VisitEncounter.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of VisitEncounter-objects as value to a dart map
  static Map<String, List<VisitEncounter>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<VisitEncounter>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = VisitEncounter.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'id',
    'appointmentId',
    'class',
    'status',
    'periodStart',
    'versionId',
  };
}

/// VR for a video consultation, AMB for an in-person visit (v3-ActCode).
enum VisitEncounterClass_Enum {
  VR._(r'VR'),
  AMB._(r'AMB'),
  ;

  /// Instantiate a new enum with the provided value.
  const VisitEncounterClass_Enum._(this._value);

  /// The underlying value of this enum member.
  final String _value;

  @override
  String toString() => _value;

  /// Encodes this enum as a value suitable for JSON.
  String toJson() => _value;

  /// Returns the instance of [VisitEncounterClass_Enum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static VisitEncounterClass_Enum? fromJson(dynamic value) =>
      VisitEncounterClass_EnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [VisitEncounterClass_Enum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<VisitEncounterClass_Enum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitEncounterClass_Enum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitEncounterClass_Enum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [VisitEncounterClass_Enum] to String,
/// and [decode] dynamic data back to [VisitEncounterClass_Enum].
class VisitEncounterClass_EnumTypeTransformer {
  factory VisitEncounterClass_EnumTypeTransformer() =>
      _instance ??= const VisitEncounterClass_EnumTypeTransformer._();

  const VisitEncounterClass_EnumTypeTransformer._();

  String encode(VisitEncounterClass_Enum data) => data._value;

  /// Returns the instance of [VisitEncounterClass_Enum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  VisitEncounterClass_Enum? decode(dynamic data, {bool allowNull = true}) {
    if (data is VisitEncounterClass_Enum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case r'VR':
          return VisitEncounterClass_Enum.VR;
        case r'AMB':
          return VisitEncounterClass_Enum.AMB;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static VisitEncounterClass_EnumTypeTransformer? _instance;
}

enum VisitEncounterStatusEnum {
  inProgress._(r'in-progress'),
  finished._(r'finished'),
  ;

  /// Instantiate a new enum with the provided value.
  const VisitEncounterStatusEnum._(this._value);

  /// The underlying value of this enum member.
  final String _value;

  @override
  String toString() => _value;

  /// Encodes this enum as a value suitable for JSON.
  String toJson() => _value;

  /// Returns the instance of [VisitEncounterStatusEnum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static VisitEncounterStatusEnum? fromJson(dynamic value) =>
      VisitEncounterStatusEnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [VisitEncounterStatusEnum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<VisitEncounterStatusEnum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitEncounterStatusEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitEncounterStatusEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [VisitEncounterStatusEnum] to String,
/// and [decode] dynamic data back to [VisitEncounterStatusEnum].
class VisitEncounterStatusEnumTypeTransformer {
  factory VisitEncounterStatusEnumTypeTransformer() =>
      _instance ??= const VisitEncounterStatusEnumTypeTransformer._();

  const VisitEncounterStatusEnumTypeTransformer._();

  String encode(VisitEncounterStatusEnum data) => data._value;

  /// Returns the instance of [VisitEncounterStatusEnum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  VisitEncounterStatusEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data is VisitEncounterStatusEnum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case r'in-progress':
          return VisitEncounterStatusEnum.inProgress;
        case r'finished':
          return VisitEncounterStatusEnum.finished;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static VisitEncounterStatusEnumTypeTransformer? _instance;
}

/// Why the in-person visit was closed without its signed report; absent otherwise. Part of the clinical record: sent to the visit's practitioner only (the clinic's administrator reads it in VisitOutcome), never to the desk, the patient or another clinic.
enum VisitEncounterClosedReasonEnum {
  patientLeft._(r'patient_left'),
  other._(r'other'),
  ;

  /// Instantiate a new enum with the provided value.
  const VisitEncounterClosedReasonEnum._(this._value);

  /// The underlying value of this enum member.
  final String _value;

  @override
  String toString() => _value;

  /// Encodes this enum as a value suitable for JSON.
  String toJson() => _value;

  /// Returns the instance of [VisitEncounterClosedReasonEnum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static VisitEncounterClosedReasonEnum? fromJson(dynamic value) =>
      VisitEncounterClosedReasonEnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [VisitEncounterClosedReasonEnum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<VisitEncounterClosedReasonEnum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitEncounterClosedReasonEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitEncounterClosedReasonEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [VisitEncounterClosedReasonEnum] to String,
/// and [decode] dynamic data back to [VisitEncounterClosedReasonEnum].
class VisitEncounterClosedReasonEnumTypeTransformer {
  factory VisitEncounterClosedReasonEnumTypeTransformer() =>
      _instance ??= const VisitEncounterClosedReasonEnumTypeTransformer._();

  const VisitEncounterClosedReasonEnumTypeTransformer._();

  String encode(VisitEncounterClosedReasonEnum data) => data._value;

  /// Returns the instance of [VisitEncounterClosedReasonEnum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  VisitEncounterClosedReasonEnum? decode(dynamic data,
      {bool allowNull = true}) {
    if (data is VisitEncounterClosedReasonEnum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case r'patient_left':
          return VisitEncounterClosedReasonEnum.patientLeft;
        case r'other':
          return VisitEncounterClosedReasonEnum.other;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static VisitEncounterClosedReasonEnumTypeTransformer? _instance;
}
