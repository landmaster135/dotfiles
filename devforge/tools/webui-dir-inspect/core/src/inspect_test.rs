use crate::*;
struct Fake;
impl FileSystem for Fake {
  fn list(&self, path: &str) -> Result<Vec<Entry>, String> {
    Ok(match path {
      "." => vec![Entry {
        name: "src".into(),
        kind: Kind::Directory,
      }],
      "src" => vec![Entry {
        name: "bad.rs".into(),
        kind: Kind::File,
      }],
      _ => vec![],
    })
  }
}
#[test]
fn detects_missing_and_forbidden() {
  let s = parse_spec(r#"{"version":1,"rules":[{"top_directory":"src","required":{"file":{"type":"file","resources":["good.rs"]}},"allowed":{"file":{"type":"file","resources":["good.rs"]}},"forbidden":{"file":{"type":"file","resources":["*.rs"]}}}]}"#).unwrap();
  let r = inspect(&s, &Fake).unwrap();
  assert_eq!(r.violations.len(), 2);
  assert_eq!(r.violations[0].path, "src/good.rs");
  assert_eq!(r.violations[1].path, "src/bad.rs");
  assert_eq!(r.violations[0].top_directory, "src");
  assert_eq!(r.violations[0].matched_directory, "src");
  assert_eq!(r.violations[0].rule_type, "required");
  assert_eq!(r.violations[1].rule_type, "forbidden");
  assert_eq!(r.checks, 3);
}
#[test]
fn rejects_invalid_specs() {
  for s in [
    r#"{"version":1,"rules":[{"top_directory":".","required":{"file":{"type":"file","resources":["x"]}}}]}"#,
    r#"{"version":1,"rules":[{"top_directory":"../x"}]}"#,
    r#"{"version":2,"rules":[]}"#,
  ] {
    assert!(parse_spec(s).is_err());
  }
}

#[test]
fn validates_all_four_relationships() {
  for kind in ["file", "directory"] {
    for category in ["required", "forbidden"] {
      let document = |allowed: &str| {
        format!(
          r#"{{"version":1,"rules":[{{"top_directory":".","{category}":{{"{kind}":{{"type":"{kind}","resources":["item"]}}}},"allowed":{{"{kind}":{{"type":"{kind}","resources":[{allowed}]}}}}}}]}}"#
        )
      };
      let included = parse_spec(&document("\"item\""));
      let absent = parse_spec(&document(""));
      if category == "required" {
        assert!(included.is_ok());
        assert!(absent.is_err());
      } else {
        assert!(included.is_err());
        assert!(absent.is_ok());
      }
    }
  }
}

#[test]
fn rejects_wrong_types_and_duplicate_keys() {
  for s in [
    r#"{"version":1,"rules":[{"top_directory":".","required":{"file":{"type":"directory","resources":[]}}}]}"#,
    r#"{"version":1,"rules":[{"top_directory":".","allowed":{"file":{"type":"file","resources":[]},"files":{"type":"file","resources":[]}}}]}"#,
    r#"{"version":1,"rules":[{"top_directory":".","forbidden":{"file":{"type":"file","resources":["["]}}}]}"#,
    r#"{"version":1,"rules":[{"top_directory":".","forbidden":{"file":{"type":"file","resources":["../x"]}}}]}"#,
    r#"{"version":1,"rules":[{"top_directory":".","allowed":[]}]}"#,
  ] {
    assert!(parse_spec(s).is_err(), "{s}");
  }
}

struct Fixture;
impl FileSystem for Fixture {
  fn list(&self, path: &str) -> Result<Vec<Entry>, String> {
    let items: Vec<(&str, Kind)> = match path {
      "." => vec![
        ("cats", Kind::Directory),
        ("dogs", Kind::Directory),
        ("link", Kind::Other),
      ],
      "cats" => vec![
        ("alpha.rs", Kind::File),
        (".hidden.rs", Kind::File),
        ("dir", Kind::Directory),
        ("alias.rs", Kind::Other),
      ],
      "dogs" => vec![("alpha.rs", Kind::Directory)],
      _ => return Err(format!("unexpected read {path}")),
    };
    Ok(
      items
        .into_iter()
        .map(|(name, kind)| Entry {
          name: name.into(),
          kind,
        })
        .collect(),
    )
  }
}
#[test]
fn glob_types_hidden_links_and_order() {
  let spec = parse_spec(r#"{"version":1,"rules":[{"top_directory":"*s","required":{"file":{"type":"file","resources":["alpha.rs"]}},"allowed":{"file":{"type":"file","resources":["alpha.rs"]}},"forbidden":{"file":{"type":"file","resources":["*.rs"]},"directory":{"type":"directory","resources":["dir"]}}}]}"#).unwrap();
  let report = inspect(&spec, &Fixture).unwrap();
  let observed: Vec<_> = report
    .violations
    .iter()
    .map(|v| (v.kind, v.path.as_str()))
    .collect();
  assert_eq!(
    observed,
    [
      ("forbidden", "cats/.hidden.rs"),
      ("forbidden", "cats/alpha.rs"),
      ("forbidden", "cats/dir"),
      ("missing", "dogs/alpha.rs")
    ]
  );
  assert_eq!(report.directories, ["cats", "dogs"]);
  assert_eq!(report.violations[0].top_directory, "*s");
  assert_eq!(report.violations[0].matched_directory, "cats");
  assert_eq!(report.checks, 8);
}

struct AllowedFixture;
impl FileSystem for AllowedFixture {
  fn list(&self, _: &str) -> Result<Vec<Entry>, String> {
    Ok(vec![
      Entry {
        name: "index.ts".into(),
        kind: Kind::File,
      },
      Entry {
        name: "index.test.ts".into(),
        kind: Kind::File,
      },
      Entry {
        name: "aaa.ts".into(),
        kind: Kind::File,
      },
      Entry {
        name: "private".into(),
        kind: Kind::Directory,
      },
      Entry {
        name: "link".into(),
        kind: Kind::Other,
      },
    ])
  }
}

#[test]
fn checks_only_specified_allowed_resource_types() {
  let cases = [
    (
      r#"{"file":{"type":"file","resources":["index.ts","index.test.ts"]}}"#,
      vec![("not_allowed", "file", "aaa.ts")],
    ),
    (r#"{"file":{"type":"file","resources":["*.ts"]}}"#, vec![]),
    (
      r#"{"file":{"type":"file","resources":[]}}"#,
      vec![
        ("not_allowed", "file", "aaa.ts"),
        ("not_allowed", "file", "index.test.ts"),
        ("not_allowed", "file", "index.ts"),
      ],
    ),
    (
      r#"{"directory":{"type":"directory","resources":[]}}"#,
      vec![("not_allowed", "directory", "private")],
    ),
    (r#"{}"#, vec![]),
  ];
  for (allowed, expected) in cases {
    let json = format!(r#"{{"version":1,"rules":[{{"top_directory":".","allowed":{allowed}}}]}}"#);
    let report = inspect(&parse_spec(&json).unwrap(), &AllowedFixture).unwrap();
    let actual: Vec<_> = report
      .violations
      .iter()
      .map(|v| (v.kind, v.resource_type, v.path.as_str()))
      .collect();
    assert_eq!(actual, expected, "{json}");
    assert!(report.violations.iter().all(|v| v.rule_type == "allowed"));
  }
}

#[test]
fn forbidden_match_is_not_reported_twice() {
  let json = r#"{"version":1,"rules":[{"top_directory":".","allowed":{"file":{"type":"file","resources":["index*"]}},"forbidden":{"file":{"type":"file","resources":["aaa.ts"]}}}]}"#;
  let report = inspect(&parse_spec(json).unwrap(), &AllowedFixture).unwrap();
  assert_eq!(report.violations.len(), 1);
  assert_eq!(report.violations[0].kind, "forbidden");
  assert_eq!(report.violations[0].path, "aaa.ts");
}
#[test]
fn no_target_match_means_no_checks() {
  let spec = parse_spec(r#"{"version":1,"rules":[{"top_directory":"none/*","required":{"file":{"type":"file","resources":["x"]}},"allowed":{"file":{"type":"file","resources":["x"]}}}]}"#).unwrap();
  let result = inspect(&spec, &Fixture).unwrap();
  assert!(result.violations.is_empty());
  assert_eq!(result.checks, 0);
}
struct Fails;
impl FileSystem for Fails {
  fn list(&self, _: &str) -> Result<Vec<Entry>, String> {
    Err("permission denied".into())
  }
}
#[test]
fn filesystem_error_propagates() {
  let spec = parse_spec(r#"{"version":1,"rules":[{"top_directory":"."}]}"#).unwrap();
  assert_eq!(inspect(&spec, &Fails).err().unwrap(), "permission denied");
}
#[test]
fn invalid_later_rule_is_rejected_before_inspection() {
  let spec = parse_spec(
    r#"{"version":1,"rules":[{"top_directory":"."},{"top_directory":".","required":{"file":{"type":"file","resources":["x"]}}}]}"#,
  );
  assert!(spec.is_err());
}
