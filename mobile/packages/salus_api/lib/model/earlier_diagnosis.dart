//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class EarlierDiagnosis {
  /// Returns a new [EarlierDiagnosis] instance.
  EarlierDiagnosis({
    this.code,
    this.text,
    this.diagnosis,
    required this.recordedAt,
    required this.provisional,
  });

  /// Absent for a diagnosis without a code.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? code;

  /// The diagnosis's own text
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? text;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  MKB10Diagnosis? diagnosis;

  DateTime recordedAt;

  bool provisional;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is EarlierDiagnosis &&
          other.code == code &&
          other.text == text &&
          other.diagnosis == diagnosis &&
          other.recordedAt == recordedAt &&
          other.provisional == provisional;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (code == null ? 0 : code!.hashCode) +
      (text == null ? 0 : text!.hashCode) +
      (diagnosis == null ? 0 : diagnosis!.hashCode) +
      (recordedAt.hashCode) +
      (provisional.hashCode);

  @override
  String toString() =>
      'EarlierDiagnosis[code=$code, text=$text, diagnosis=$diagnosis, recordedAt=$recordedAt, provisional=$provisional]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    if (this.code != null) {
      json[r'code'] = this.code;
    } else {
      json[r'code'] = null;
    }
    if (this.text != null) {
      json[r'text'] = this.text;
    } else {
      json[r'text'] = null;
    }
    if (this.diagnosis != null) {
      json[r'diagnosis'] = this.diagnosis;
    } else {
      json[r'diagnosis'] = null;
    }
    json[r'recordedAt'] = this.recordedAt.toUtc().toIso8601String();
    json[r'provisional'] = this.provisional;
    return json;
  }

  /// Returns a new [EarlierDiagnosis] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static EarlierDiagnosis? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'recordedAt'),
            'Required key "EarlierDiagnosis[recordedAt]" is missing from JSON.');
        assert(json[r'recordedAt'] != null,
            'Required key "EarlierDiagnosis[recordedAt]" has a null value in JSON.');
        assert(json.containsKey(r'provisional'),
            'Required key "EarlierDiagnosis[provisional]" is missing from JSON.');
        assert(json[r'provisional'] != null,
            'Required key "EarlierDiagnosis[provisional]" has a null value in JSON.');
        return true;
      }());

      return EarlierDiagnosis(
        code: mapValueOfType<String>(json, r'code'),
        text: mapValueOfType<String>(json, r'text'),
        diagnosis: MKB10Diagnosis.fromJson(json[r'diagnosis']),
        recordedAt: mapDateTime(json, r'recordedAt', r'')!,
        provisional: mapValueOfType<bool>(json, r'provisional')!,
      );
    }
    return null;
  }

  static List<EarlierDiagnosis> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <EarlierDiagnosis>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = EarlierDiagnosis.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, EarlierDiagnosis> mapFromJson(dynamic json) {
    final map = <String, EarlierDiagnosis>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = EarlierDiagnosis.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of EarlierDiagnosis-objects as value to a dart map
  static Map<String, List<EarlierDiagnosis>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<EarlierDiagnosis>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = EarlierDiagnosis.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'recordedAt',
    'provisional',
  };
}
