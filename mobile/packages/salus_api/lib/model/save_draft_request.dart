//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class SaveDraftRequest {
  /// Returns a new [SaveDraftRequest] instance.
  SaveDraftRequest({
    this.fields = const [],
  });

  /// The values of the fields to save, each once; the draft's other fields keep theirs.
  List<DraftValue> fields;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is SaveDraftRequest && _deepEquality.equals(other.fields, fields);

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (fields.hashCode);

  @override
  String toString() => 'SaveDraftRequest[fields=$fields]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'fields'] = this.fields;
    return json;
  }

  /// Returns a new [SaveDraftRequest] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static SaveDraftRequest? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'fields'),
            'Required key "SaveDraftRequest[fields]" is missing from JSON.');
        assert(json[r'fields'] != null,
            'Required key "SaveDraftRequest[fields]" has a null value in JSON.');
        return true;
      }());

      return SaveDraftRequest(
        fields: DraftValue.listFromJson(json[r'fields']),
      );
    }
    return null;
  }

  static List<SaveDraftRequest> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <SaveDraftRequest>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = SaveDraftRequest.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, SaveDraftRequest> mapFromJson(dynamic json) {
    final map = <String, SaveDraftRequest>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = SaveDraftRequest.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of SaveDraftRequest-objects as value to a dart map
  static Map<String, List<SaveDraftRequest>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<SaveDraftRequest>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = SaveDraftRequest.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'fields',
  };
}
