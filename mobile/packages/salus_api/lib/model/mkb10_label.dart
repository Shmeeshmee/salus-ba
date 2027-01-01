//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class MKB10Label {
  /// Returns a new [MKB10Label] instance.
  MKB10Label({
    required this.language,
    required this.label,
    required this.preferred,
    this.draft,
  });

  TermLanguage language;

  String label;

  /// The source's Serbian (sr-Latn) or Latin (la) name; false for a synonym.
  bool preferred;

  /// A synonym a doctor has not reviewed yet; false when absent.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  bool? draft;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MKB10Label &&
          other.language == language &&
          other.label == label &&
          other.preferred == preferred &&
          other.draft == draft;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (language.hashCode) +
      (label.hashCode) +
      (preferred.hashCode) +
      (draft == null ? 0 : draft!.hashCode);

  @override
  String toString() =>
      'MKB10Label[language=$language, label=$label, preferred=$preferred, draft=$draft]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'language'] = this.language;
    json[r'label'] = this.label;
    json[r'preferred'] = this.preferred;
    if (this.draft != null) {
      json[r'draft'] = this.draft;
    } else {
      json[r'draft'] = null;
    }
    return json;
  }

  /// Returns a new [MKB10Label] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static MKB10Label? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'language'),
            'Required key "MKB10Label[language]" is missing from JSON.');
        assert(json[r'language'] != null,
            'Required key "MKB10Label[language]" has a null value in JSON.');
        assert(json.containsKey(r'label'),
            'Required key "MKB10Label[label]" is missing from JSON.');
        assert(json[r'label'] != null,
            'Required key "MKB10Label[label]" has a null value in JSON.');
        assert(json.containsKey(r'preferred'),
            'Required key "MKB10Label[preferred]" is missing from JSON.');
        assert(json[r'preferred'] != null,
            'Required key "MKB10Label[preferred]" has a null value in JSON.');
        return true;
      }());

      return MKB10Label(
        language: TermLanguage.fromJson(json[r'language'])!,
        label: mapValueOfType<String>(json, r'label')!,
        preferred: mapValueOfType<bool>(json, r'preferred')!,
        draft: mapValueOfType<bool>(json, r'draft'),
      );
    }
    return null;
  }

  static List<MKB10Label> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <MKB10Label>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = MKB10Label.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, MKB10Label> mapFromJson(dynamic json) {
    final map = <String, MKB10Label>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = MKB10Label.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of MKB10Label-objects as value to a dart map
  static Map<String, List<MKB10Label>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<MKB10Label>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = MKB10Label.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'language',
    'label',
    'preferred',
  };
}
