//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class VisitDiagnosis {
  /// Returns a new [VisitDiagnosis] instance.
  VisitDiagnosis({
    this.code,
    this.text,
    this.detail,
    this.provisional,
  });

  /// Absent: text is required.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? code;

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
  String? detail;

  /// Suspected rather than confirmed; false when absent.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  bool? provisional;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is VisitDiagnosis &&
          other.code == code &&
          other.text == text &&
          other.detail == detail &&
          other.provisional == provisional;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (code == null ? 0 : code!.hashCode) +
      (text == null ? 0 : text!.hashCode) +
      (detail == null ? 0 : detail!.hashCode) +
      (provisional == null ? 0 : provisional!.hashCode);

  @override
  String toString() =>
      'VisitDiagnosis[code=$code, text=$text, detail=$detail, provisional=$provisional]';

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
    if (this.detail != null) {
      json[r'detail'] = this.detail;
    } else {
      json[r'detail'] = null;
    }
    if (this.provisional != null) {
      json[r'provisional'] = this.provisional;
    } else {
      json[r'provisional'] = null;
    }
    return json;
  }

  /// Returns a new [VisitDiagnosis] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static VisitDiagnosis? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        return true;
      }());

      return VisitDiagnosis(
        code: mapValueOfType<String>(json, r'code'),
        text: mapValueOfType<String>(json, r'text'),
        detail: mapValueOfType<String>(json, r'detail'),
        provisional: mapValueOfType<bool>(json, r'provisional'),
      );
    }
    return null;
  }

  static List<VisitDiagnosis> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <VisitDiagnosis>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = VisitDiagnosis.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, VisitDiagnosis> mapFromJson(dynamic json) {
    final map = <String, VisitDiagnosis>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = VisitDiagnosis.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of VisitDiagnosis-objects as value to a dart map
  static Map<String, List<VisitDiagnosis>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<VisitDiagnosis>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = VisitDiagnosis.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{};
}
