//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class MKB10Chapter {
  /// Returns a new [MKB10Chapter] instance.
  MKB10Chapter({
    required this.number,
    required this.name,
  });

  /// Minimum value: 1
  /// Maximum value: 22
  int number;

  /// The chapter's name in the source (Serbian
  String name;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MKB10Chapter && other.number == number && other.name == name;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (number.hashCode) + (name.hashCode);

  @override
  String toString() => 'MKB10Chapter[number=$number, name=$name]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'number'] = this.number;
    json[r'name'] = this.name;
    return json;
  }

  /// Returns a new [MKB10Chapter] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static MKB10Chapter? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'number'),
            'Required key "MKB10Chapter[number]" is missing from JSON.');
        assert(json[r'number'] != null,
            'Required key "MKB10Chapter[number]" has a null value in JSON.');
        assert(json.containsKey(r'name'),
            'Required key "MKB10Chapter[name]" is missing from JSON.');
        assert(json[r'name'] != null,
            'Required key "MKB10Chapter[name]" has a null value in JSON.');
        return true;
      }());

      return MKB10Chapter(
        number: mapValueOfType<int>(json, r'number')!,
        name: mapValueOfType<String>(json, r'name')!,
      );
    }
    return null;
  }

  static List<MKB10Chapter> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <MKB10Chapter>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = MKB10Chapter.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, MKB10Chapter> mapFromJson(dynamic json) {
    final map = <String, MKB10Chapter>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = MKB10Chapter.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of MKB10Chapter-objects as value to a dart map
  static Map<String, List<MKB10Chapter>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<MKB10Chapter>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = MKB10Chapter.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'number',
    'name',
  };
}
