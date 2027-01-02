//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class CloseVisitRequest {
  /// Returns a new [CloseVisitRequest] instance.
  CloseVisitRequest({
    required this.reason,
    this.note,
  });

  CloseVisitRequestReasonEnum reason;

  /// Required with other (1 to 200 characters), absent with patient_left.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? note;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is CloseVisitRequest &&
          other.reason == reason &&
          other.note == note;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (reason.hashCode) + (note == null ? 0 : note!.hashCode);

  @override
  String toString() => 'CloseVisitRequest[reason=$reason, note=$note]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'reason'] = this.reason;
    if (this.note != null) {
      json[r'note'] = this.note;
    } else {
      json[r'note'] = null;
    }
    return json;
  }

  /// Returns a new [CloseVisitRequest] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static CloseVisitRequest? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'reason'),
            'Required key "CloseVisitRequest[reason]" is missing from JSON.');
        assert(json[r'reason'] != null,
            'Required key "CloseVisitRequest[reason]" has a null value in JSON.');
        return true;
      }());

      return CloseVisitRequest(
        reason: CloseVisitRequestReasonEnum.fromJson(json[r'reason'])!,
        note: mapValueOfType<String>(json, r'note'),
      );
    }
    return null;
  }

  static List<CloseVisitRequest> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <CloseVisitRequest>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = CloseVisitRequest.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, CloseVisitRequest> mapFromJson(dynamic json) {
    final map = <String, CloseVisitRequest>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = CloseVisitRequest.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of CloseVisitRequest-objects as value to a dart map
  static Map<String, List<CloseVisitRequest>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<CloseVisitRequest>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = CloseVisitRequest.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'reason',
  };
}

enum CloseVisitRequestReasonEnum {
  patientLeft._(r'patient_left'),
  other._(r'other'),
  ;

  /// Instantiate a new enum with the provided value.
  const CloseVisitRequestReasonEnum._(this._value);

  /// The underlying value of this enum member.
  final String _value;

  @override
  String toString() => _value;

  /// Encodes this enum as a value suitable for JSON.
  String toJson() => _value;

  /// Returns the instance of [CloseVisitRequestReasonEnum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static CloseVisitRequestReasonEnum? fromJson(dynamic value) =>
      CloseVisitRequestReasonEnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [CloseVisitRequestReasonEnum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<CloseVisitRequestReasonEnum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <CloseVisitRequestReasonEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = CloseVisitRequestReasonEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [CloseVisitRequestReasonEnum] to String,
/// and [decode] dynamic data back to [CloseVisitRequestReasonEnum].
class CloseVisitRequestReasonEnumTypeTransformer {
  factory CloseVisitRequestReasonEnumTypeTransformer() =>
      _instance ??= const CloseVisitRequestReasonEnumTypeTransformer._();

  const CloseVisitRequestReasonEnumTypeTransformer._();

  String encode(CloseVisitRequestReasonEnum data) => data._value;

  /// Returns the instance of [CloseVisitRequestReasonEnum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  CloseVisitRequestReasonEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data is CloseVisitRequestReasonEnum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case r'patient_left':
          return CloseVisitRequestReasonEnum.patientLeft;
        case r'other':
          return CloseVisitRequestReasonEnum.other;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static CloseVisitRequestReasonEnumTypeTransformer? _instance;
}
