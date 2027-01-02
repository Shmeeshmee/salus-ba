//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class VisitOutcome {
  /// Returns a new [VisitOutcome] instance.
  VisitOutcome({
    required this.status,
    this.closedReason,
    this.closedNote,
    required this.reportSigned,
  });

  VisitOutcomeStatusEnum status;

  /// Why the visit was closed without its signed report; absent otherwise. Part of the clinical record.
  VisitOutcomeClosedReasonEnum? closedReason;

  /// The note of the reason other; absent otherwise.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? closedNote;

  /// The visit report is signed (also after a close).
  bool reportSigned;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is VisitOutcome &&
          other.status == status &&
          other.closedReason == closedReason &&
          other.closedNote == closedNote &&
          other.reportSigned == reportSigned;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (status.hashCode) +
      (closedReason == null ? 0 : closedReason!.hashCode) +
      (closedNote == null ? 0 : closedNote!.hashCode) +
      (reportSigned.hashCode);

  @override
  String toString() =>
      'VisitOutcome[status=$status, closedReason=$closedReason, closedNote=$closedNote, reportSigned=$reportSigned]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'status'] = this.status;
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
    json[r'reportSigned'] = this.reportSigned;
    return json;
  }

  /// Returns a new [VisitOutcome] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static VisitOutcome? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'status'),
            'Required key "VisitOutcome[status]" is missing from JSON.');
        assert(json[r'status'] != null,
            'Required key "VisitOutcome[status]" has a null value in JSON.');
        assert(json.containsKey(r'reportSigned'),
            'Required key "VisitOutcome[reportSigned]" is missing from JSON.');
        assert(json[r'reportSigned'] != null,
            'Required key "VisitOutcome[reportSigned]" has a null value in JSON.');
        return true;
      }());

      return VisitOutcome(
        status: VisitOutcomeStatusEnum.fromJson(json[r'status'])!,
        closedReason:
            VisitOutcomeClosedReasonEnum.fromJson(json[r'closedReason']),
        closedNote: mapValueOfType<String>(json, r'closedNote'),
        reportSigned: mapValueOfType<bool>(json, r'reportSigned')!,
      );
    }
    return null;
  }

  static List<VisitOutcome> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitOutcome>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitOutcome.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, VisitOutcome> mapFromJson(dynamic json) {
    final map = <String, VisitOutcome>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = VisitOutcome.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of VisitOutcome-objects as value to a dart map
  static Map<String, List<VisitOutcome>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<VisitOutcome>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = VisitOutcome.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'status',
    'reportSigned',
  };
}

enum VisitOutcomeStatusEnum {
  inProgress._(r'in-progress'),
  finished._(r'finished'),
  ;

  /// Instantiate a new enum with the provided value.
  const VisitOutcomeStatusEnum._(this._value);

  /// The underlying value of this enum member.
  final String _value;

  @override
  String toString() => _value;

  /// Encodes this enum as a value suitable for JSON.
  String toJson() => _value;

  /// Returns the instance of [VisitOutcomeStatusEnum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static VisitOutcomeStatusEnum? fromJson(dynamic value) =>
      VisitOutcomeStatusEnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [VisitOutcomeStatusEnum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<VisitOutcomeStatusEnum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitOutcomeStatusEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitOutcomeStatusEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [VisitOutcomeStatusEnum] to String,
/// and [decode] dynamic data back to [VisitOutcomeStatusEnum].
class VisitOutcomeStatusEnumTypeTransformer {
  factory VisitOutcomeStatusEnumTypeTransformer() =>
      _instance ??= const VisitOutcomeStatusEnumTypeTransformer._();

  const VisitOutcomeStatusEnumTypeTransformer._();

  String encode(VisitOutcomeStatusEnum data) => data._value;

  /// Returns the instance of [VisitOutcomeStatusEnum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  VisitOutcomeStatusEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data is VisitOutcomeStatusEnum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case r'in-progress':
          return VisitOutcomeStatusEnum.inProgress;
        case r'finished':
          return VisitOutcomeStatusEnum.finished;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static VisitOutcomeStatusEnumTypeTransformer? _instance;
}

/// Why the visit was closed without its signed report; absent otherwise. Part of the clinical record.
enum VisitOutcomeClosedReasonEnum {
  patientLeft._(r'patient_left'),
  other._(r'other'),
  ;

  /// Instantiate a new enum with the provided value.
  const VisitOutcomeClosedReasonEnum._(this._value);

  /// The underlying value of this enum member.
  final String _value;

  @override
  String toString() => _value;

  /// Encodes this enum as a value suitable for JSON.
  String toJson() => _value;

  /// Returns the instance of [VisitOutcomeClosedReasonEnum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static VisitOutcomeClosedReasonEnum? fromJson(dynamic value) =>
      VisitOutcomeClosedReasonEnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [VisitOutcomeClosedReasonEnum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<VisitOutcomeClosedReasonEnum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitOutcomeClosedReasonEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitOutcomeClosedReasonEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [VisitOutcomeClosedReasonEnum] to String,
/// and [decode] dynamic data back to [VisitOutcomeClosedReasonEnum].
class VisitOutcomeClosedReasonEnumTypeTransformer {
  factory VisitOutcomeClosedReasonEnumTypeTransformer() =>
      _instance ??= const VisitOutcomeClosedReasonEnumTypeTransformer._();

  const VisitOutcomeClosedReasonEnumTypeTransformer._();

  String encode(VisitOutcomeClosedReasonEnum data) => data._value;

  /// Returns the instance of [VisitOutcomeClosedReasonEnum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  VisitOutcomeClosedReasonEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data is VisitOutcomeClosedReasonEnum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case r'patient_left':
          return VisitOutcomeClosedReasonEnum.patientLeft;
        case r'other':
          return VisitOutcomeClosedReasonEnum.other;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static VisitOutcomeClosedReasonEnumTypeTransformer? _instance;
}
