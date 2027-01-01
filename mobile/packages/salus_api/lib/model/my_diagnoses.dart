//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class MyDiagnoses {
  /// Returns a new [MyDiagnoses] instance.
  MyDiagnoses({
    this.favourites = const [],
    this.recent = const [],
    this.patient = const [],
  });

  List<MKB10Diagnosis> favourites;

  /// The codes the caller used last, most recent first.
  List<MKB10Diagnosis> recent;

  /// The patient's earlier diagnoses at the clinic, most recent first; empty without a patient.
  List<EarlierDiagnosis> patient;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MyDiagnoses &&
          _deepEquality.equals(other.favourites, favourites) &&
          _deepEquality.equals(other.recent, recent) &&
          _deepEquality.equals(other.patient, patient);

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (favourites.hashCode) + (recent.hashCode) + (patient.hashCode);

  @override
  String toString() =>
      'MyDiagnoses[favourites=$favourites, recent=$recent, patient=$patient]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'favourites'] = this.favourites;
    json[r'recent'] = this.recent;
    json[r'patient'] = this.patient;
    return json;
  }

  /// Returns a new [MyDiagnoses] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static MyDiagnoses? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'favourites'),
            'Required key "MyDiagnoses[favourites]" is missing from JSON.');
        assert(json[r'favourites'] != null,
            'Required key "MyDiagnoses[favourites]" has a null value in JSON.');
        assert(json.containsKey(r'recent'),
            'Required key "MyDiagnoses[recent]" is missing from JSON.');
        assert(json[r'recent'] != null,
            'Required key "MyDiagnoses[recent]" has a null value in JSON.');
        assert(json.containsKey(r'patient'),
            'Required key "MyDiagnoses[patient]" is missing from JSON.');
        assert(json[r'patient'] != null,
            'Required key "MyDiagnoses[patient]" has a null value in JSON.');
        return true;
      }());

      return MyDiagnoses(
        favourites: MKB10Diagnosis.listFromJson(json[r'favourites']),
        recent: MKB10Diagnosis.listFromJson(json[r'recent']),
        patient: EarlierDiagnosis.listFromJson(json[r'patient']),
      );
    }
    return null;
  }

  static List<MyDiagnoses> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <MyDiagnoses>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = MyDiagnoses.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, MyDiagnoses> mapFromJson(dynamic json) {
    final map = <String, MyDiagnoses>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = MyDiagnoses.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of MyDiagnoses-objects as value to a dart map
  static Map<String, List<MyDiagnoses>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<MyDiagnoses>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = MyDiagnoses.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'favourites',
    'recent',
    'patient',
  };
}
