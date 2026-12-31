use super::*;

#[test]
fn renders_empty_and_violations() {
  assert_eq!(render(&[], false), "OK: no violations\n");
  let violations = vec![
    Violation {
      kind: "missing".into(),
      resource_type: "file".into(),
      path: "src/example/x".into(),
      pattern: "x".into(),
      rule_index: 0,
      top_directory: "src/*".into(),
      matched_directory: "src/example".into(),
      rule_type: "required".into(),
    },
    Violation {
      kind: "forbidden".into(),
      resource_type: "directory".into(),
      path: "src/no".into(),
      pattern: "n*".into(),
      rule_index: 1,
      top_directory: "src".into(),
      matched_directory: "src".into(),
      rule_type: "forbidden".into(),
    },
  ];
  assert_eq!(
    render(&violations, false),
    "VIOLATIONS: 2\nmissing file src/example/x (rule 0, top_directory \"src/*\", directory \"src/example\", required, pattern \"x\")\nforbidden directory src/no (rule 1, top_directory \"src\", directory \"src\", forbidden, pattern \"n*\")\n"
  );
  let parsed: serde_json::Value = serde_json::from_str(&render(&violations, true)).unwrap();
  assert_eq!(parsed["status"], "violations");
  assert_eq!(parsed["violations"][1]["pattern"], "n*");
  assert_eq!(parsed["violations"][0]["top_directory"], "src/*");
  assert_eq!(parsed["violations"][0]["matched_directory"], "src/example");
  assert_eq!(parsed["violations"][0]["rule_type"], "required");
  assert_eq!(parsed["violations"][1]["rule_type"], "forbidden");
  assert!(parsed["error"].is_null());
  assert_eq!(
    serde_json::from_str::<serde_json::Value>(&render(&[], true)).unwrap()["status"],
    "ok"
  );
}

#[test]
fn renders_errors_in_both_formats() {
  assert_eq!(
    error("io-error", "cannot read", false),
    "io-error: cannot read\n"
  );
  let parsed: serde_json::Value =
    serde_json::from_str(&error("invalid-spec", "bad \"value\"", true)).unwrap();
  assert_eq!(parsed["error"]["message"], "bad \"value\"");
  assert_eq!(parsed["status"], "invalid-spec");
}

#[test]
fn renders_unallowed_entries_without_a_matching_pattern() {
  let violation = Violation {
    kind: "not_allowed".into(),
    resource_type: "file".into(),
    path: "src/lib/util/aaa.ts".into(),
    pattern: String::new(),
    rule_index: 37,
    top_directory: "src/lib/util".into(),
    matched_directory: "src/lib/util".into(),
    rule_type: "allowed".into(),
  };
  let items = [violation];
  assert_eq!(
    render(&items, false),
    "VIOLATIONS: 1\nnot_allowed file src/lib/util/aaa.ts (rule 37, top_directory \"src/lib/util\", directory \"src/lib/util\", allowed)\n"
  );
  let result: serde_json::Value = serde_json::from_str(&render(&items, true)).unwrap();
  assert!(result["violations"][0]["pattern"].is_null());
  assert_eq!(result["violations"][0]["rule_type"], "allowed");
}
