//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of salus_api;

class MKB10Diagnosis {
  /// Returns a new [MKB10Diagnosis] instance.
  MKB10Diagnosis({
    required this.code,
    required this.level,
    this.parentCode,
    required this.chapter,
    this.labels = const [],
    this.similarity,
    required this.source_,
  });

  String code;

  /// The number of places.
  MKB10DiagnosisLevelEnum level;

  /// A four-place code's three-place code; absent for a three-place one.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? parentCode;

  MKB10Chapter chapter;

  List<MKB10Label> labels;

  /// A search's similarity
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  double? similarity;

  /// Who publishes the list, to be named where it is shown.
  String source_;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MKB10Diagnosis &&
          other.code == code &&
          other.level == level &&
          other.parentCode == parentCode &&
          other.chapter == chapter &&
          _deepEquality.equals(other.labels, labels) &&
          other.similarity == similarity &&
          other.source_ == source_;

  @override
  int get hashCode =>
      // ignore: unnecessary_parenthesis
      (code.hashCode) +
      (level.hashCode) +
      (parentCode == null ? 0 : parentCode!.hashCode) +
      (chapter.hashCode) +
      (labels.hashCode) +
      (similarity == null ? 0 : similarity!.hashCode) +
      (source_.hashCode);

  @override
  String toString() =>
      'MKB10Diagnosis[code=$code, level=$level, parentCode=$parentCode, chapter=$chapter, labels=$labels, similarity=$similarity, source_=$source_]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    json[r'code'] = this.code;
    json[r'level'] = this.level;
    if (this.parentCode != null) {
      json[r'parentCode'] = this.parentCode;
    } else {
      json[r'parentCode'] = null;
    }
    json[r'chapter'] = this.chapter;
    json[r'labels'] = this.labels;
    if (this.similarity != null) {
      json[r'similarity'] = this.similarity;
    } else {
      json[r'similarity'] = null;
    }
    json[r'source'] = this.source_;
    return json;
  }

  /// Returns a new [MKB10Diagnosis] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static MKB10Diagnosis? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'code'),
            'Required key "MKB10Diagnosis[code]" is missing from JSON.');
        assert(json[r'code'] != null,
            'Required key "MKB10Diagnosis[code]" has a null value in JSON.');
        assert(json.containsKey(r'level'),
            'Required key "MKB10Diagnosis[level]" is missing from JSON.');
        assert(json[r'level'] != null,
            'Required key "MKB10Diagnosis[level]" has a null value in JSON.');
        assert(json.containsKey(r'chapter'),
            'Required key "MKB10Diagnosis[chapter]" is missing from JSON.');
        assert(json[r'chapter'] != null,
            'Required key "MKB10Diagnosis[chapter]" has a null value in JSON.');
        assert(json.containsKey(r'labels'),
            'Required key "MKB10Diagnosis[labels]" is missing from JSON.');
        assert(json[r'labels'] != null,
            'Required key "MKB10Diagnosis[labels]" has a null value in JSON.');
        assert(json.containsKey(r'source'),
            'Required key "MKB10Diagnosis[source]" is missing from JSON.');
        assert(json[r'source'] != null,
            'Required key "MKB10Diagnosis[source]" has a null value in JSON.');
        return true;
      }());

      return MKB10Diagnosis(
        code: mapValueOfType<String>(json, r'code')!,
        level: MKB10DiagnosisLevelEnum.fromJson(json[r'level'])!,
        parentCode: mapValueOfType<String>(json, r'parentCode'),
        chapter: MKB10Chapter.fromJson(json[r'chapter'])!,
        labels: MKB10Label.listFromJson(json[r'labels']),
        similarity: mapValueOfType<double>(json, r'similarity'),
        source_: mapValueOfType<String>(json, r'source')!,
      );
    }
    return null;
  }

  static List<MKB10Diagnosis> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <MKB10Diagnosis>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = MKB10Diagnosis.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, MKB10Diagnosis> mapFromJson(dynamic json) {
    final map = <String, MKB10Diagnosis>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = MKB10Diagnosis.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of MKB10Diagnosis-objects as value to a dart map
  static Map<String, List<MKB10Diagnosis>> mapListFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final map = <String, List<MKB10Diagnosis>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = MKB10Diagnosis.listFromJson(
          entry.value,
          growable: growable,
        );
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'code',
    'level',
    'chapter',
    'labels',
    'source',
  };
}

/// The number of places.
enum MKB10DiagnosisLevelEnum {
  number3._(3),
  number4._(4),
  ;

  /// Instantiate a new enum with the provided value.
  const MKB10DiagnosisLevelEnum._(this._value);

  /// The underlying value of this enum member.
  final int _value;

  @override
  String toString() => _value.toString();

  /// Encodes this enum as a value suitable for JSON.
  int toJson() => _value;

  /// Returns the instance of [MKB10DiagnosisLevelEnum] that was successfully decoded
  /// from the passed [value] on success, null otherwise.
  static MKB10DiagnosisLevelEnum? fromJson(dynamic value) =>
      MKB10DiagnosisLevelEnumTypeTransformer().decode(value);

  /// Returns a [List] containing instances of [MKB10DiagnosisLevelEnum]
  /// that were successfully decoded from the passed [JSON][json].
  static List<MKB10DiagnosisLevelEnum> listFromJson(
    dynamic json, {
    bool growable = false,
  }) {
    final result = <MKB10DiagnosisLevelEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = MKB10DiagnosisLevelEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [MKB10DiagnosisLevelEnum] to int,
/// and [decode] dynamic data back to [MKB10DiagnosisLevelEnum].
class MKB10DiagnosisLevelEnumTypeTransformer {
  factory MKB10DiagnosisLevelEnumTypeTransformer() =>
      _instance ??= const MKB10DiagnosisLevelEnumTypeTransformer._();

  const MKB10DiagnosisLevelEnumTypeTransformer._();

  int encode(MKB10DiagnosisLevelEnum data) => data._value;

  /// Returns the instance of [MKB10DiagnosisLevelEnum] that was successfully decoded
  /// from the passed [data] value on success, null otherwise.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  MKB10DiagnosisLevelEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data is MKB10DiagnosisLevelEnum) {
      return data;
    }
    if (data != null) {
      switch (data) {
        case 3:
          return MKB10DiagnosisLevelEnum.number3;
        case 4:
          return MKB10DiagnosisLevelEnum.number4;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// The singleton instance of this transformer.
  static MKB10DiagnosisLevelEnumTypeTransformer? _instance;
}
