use super::parse_spec;

#[test]
fn empty_rules_are_valid() {
  assert!(parse_spec(r#"{"version":1,"rules":[]}"#).is_ok());
}

#[test]
fn malformed_json_is_invalid() {
  assert!(parse_spec("{").is_err());
}

#[test]
fn rejects_old_plural_keys_for_allowed_and_forbidden() {
  for group in ["allowed", "forbidden"] {
    for (old, new) in [("files", "file"), ("directories", "directory")] {
      let json = format!(
        r#"{{"version":1,"rules":[{{"top_directory":".","{group}":{{"{old}":{{"type":"{new}","resources":[]}}}}}}]}}"#
      );
      let error = parse_spec(&json).unwrap_err();
      assert!(
        error.contains(&format!("invalid {group}.{old}; use {group}.{new}")),
        "{error}"
      );
    }
  }
}

#[test]
fn inconsistency_errors_identify_rule_directory_and_fields() {
  for (spec, fields) in [
    (
      r#"{"version":1,"rules":[{"top_directory":"src/*","required":{"file":{"type":"file","resources":["index.ts"]}}}]}"#,
      "required.file.resources[0] = \"index.ts\" does not match any pattern in allowed.file.resources",
    ),
    (
      r#"{"version":1,"rules":[{"top_directory":"src/*","required":{"directory":{"type":"directory","resources":["assets"]}},"allowed":{"directory":{"type":"directory","resources":[]}}}]}"#,
      "required.directory.resources[0] = \"assets\" does not match any pattern in allowed.directory.resources",
    ),
    (
      r#"{"version":1,"rules":[{"top_directory":"src/*","forbidden":{"file":{"type":"file","resources":["bad"]}},"allowed":{"file":{"type":"file","resources":["bad"]}}}]}"#,
      "forbidden.file.resources[0] = \"bad\" matches a pattern in allowed.file.resources",
    ),
    (
      r#"{"version":1,"rules":[{"top_directory":"src/*","forbidden":{"directory":{"type":"directory","resources":["bad"]}},"allowed":{"directory":{"type":"directory","resources":["bad"]}}}]}"#,
      "forbidden.directory.resources[0] = \"bad\" matches a pattern in allowed.directory.resources",
    ),
  ] {
    let error = parse_spec(spec).unwrap_err();
    assert!(
      error.contains("rules[0] (top_directory \"src/*\")"),
      "{error}"
    );
    assert!(error.contains(fields), "{error}");
  }
}

#[test]
fn allowed_globs_validate_required_and_forbidden_resources() {
  for kind in ["file", "directory"] {
    for (category, resource, allowed, valid) in [
      ("required", "index.ts", "*", true),
      ("required", "index.ts", "*.ts", true),
      ("required", "index.js", "*.ts", false),
      ("forbidden", "index.ts", "*.ts", false),
      ("forbidden", "index.js", "*.ts", true),
      ("required", "[ab].ts", "[ab].ts", true),
      ("forbidden", "[ab].ts", "[ab].ts", false),
      ("required", "*.ts", "*", true),
      // パターンの一致範囲同士ではなく、パターン文字列を照合する。
      ("required", "a*", "a?*", true),
      ("forbidden", "*.ts", "foo*.ts", true),
    ] {
      let spec = format!(
        r#"{{"version":1,"rules":[{{"top_directory":".","{category}":{{"{kind}":{{"type":"{kind}","resources":["{resource}"]}}}},"allowed":{{"{kind}":{{"type":"{kind}","resources":["{allowed}"]}}}}}}]}}"#
      );
      assert_eq!(parse_spec(&spec).is_ok(), valid, "{spec}");
    }
  }
}
