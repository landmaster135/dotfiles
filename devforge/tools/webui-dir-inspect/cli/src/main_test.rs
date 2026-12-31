use super::*;
use forge_infra_fs::{Entry, EntryKind};
use std::cell::Cell;
use std::io;

struct Reader {
  text: Option<&'static str>,
}
impl TextReader for Reader {
  fn read_text(&self, _path: &Path) -> io::Result<String> {
    self
      .text
      .map(str::to_owned)
      .ok_or_else(|| io::Error::other("read failed"))
  }
}

struct FakeFs {
  calls: Cell<usize>,
  fail: bool,
}
impl DirectoryReader for FakeFs {
  fn read_directory(&self, path: &Path) -> io::Result<Vec<Entry>> {
    assert_eq!(path, Path::new("target/."));
    self.calls.set(self.calls.get() + 1);
    if self.fail {
      return Err(io::Error::other("list failed"));
    }
    Ok(vec![Entry {
      name: "bad".into(),
      kind: EntryKind::File,
    }])
  }
}

fn strings(args: &[&str]) -> Vec<String> {
  args.iter().map(|s| s.to_string()).collect()
}

#[test]
fn end_to_end_in_memory() {
  let text = r#"{"version":1,"rules":[{"top_directory":".","required":{"file":{"type":"file","resources":["wanted"]}},"allowed":{"file":{"type":"file","resources":["wanted"]}},"forbidden":{"file":{"type":"file","resources":["bad"]}}}]}"#;
  let reader = Reader { text: Some(text) };
  let fs = FakeFs {
    calls: Cell::new(0),
    fail: false,
  };
  let mut out = Vec::new();
  let mut err = Vec::new();
  let code = run(
    &strings(&[
      "--operation=inspect",
      "--target-json=spec",
      "--target-dir=target",
      "--json",
      "-v",
    ]),
    &reader,
    &fs,
    &mut out,
    &mut err,
  );
  assert_eq!(code, 1);
  let value: serde_json::Value = serde_json::from_slice(&out).unwrap();
  assert_eq!(value["status"], "violations");
  assert_eq!(value["violations"].as_array().unwrap().len(), 2);
  assert_eq!(value["violations"][0]["top_directory"], ".");
  assert_eq!(value["violations"][0]["matched_directory"], ".");
  assert_eq!(value["violations"][0]["rule_type"], "required");
  assert_eq!(value["violations"][1]["rule_type"], "forbidden");
  assert!(String::from_utf8(err).unwrap().contains("checks: 3"));
}

#[test]
fn errors_are_reported_before_or_after_inspection_as_appropriate() {
  let args = strings(&[
    "--operation=inspect",
    "--target-json=spec",
    "--target-dir=target",
    "--json",
  ]);
  for (reader, fail, expected_code, expected_status, expected_calls) in [
    (Reader { text: None }, false, 3, "io-error", 0),
    (
      Reader {
        text: Some("invalid"),
      },
      false,
      2,
      "invalid-spec",
      0,
    ),
    (
      Reader {
        text: Some(r#"{"version":1,"rules":[{"top_directory":"."}]}"#),
      },
      true,
      3,
      "io-error",
      1,
    ),
    (
      Reader {
        text: Some(r#"{"version":1,"rules":[]}"#),
      },
      false,
      0,
      "ok",
      1,
    ),
    (
      Reader {
        text: Some(r#"{"version":1,"rules":[]}"#),
      },
      true,
      3,
      "io-error",
      1,
    ),
  ] {
    let fs = FakeFs {
      calls: Cell::new(0),
      fail,
    };
    let mut out = Vec::new();
    let mut err = Vec::new();
    assert_eq!(run(&args, &reader, &fs, &mut out, &mut err), expected_code);
    assert_eq!(
      serde_json::from_slice::<serde_json::Value>(&out).unwrap()["status"],
      expected_status
    );
    assert_eq!(fs.calls.get(), expected_calls);
    assert!(err.is_empty());
  }
  let fs = FakeFs {
    calls: Cell::new(0),
    fail: false,
  };
  let mut out = Vec::new();
  let mut err = Vec::new();
  assert_eq!(
    run(
      &strings(&["--json"]),
      &Reader { text: None },
      &fs,
      &mut out,
      &mut err
    ),
    2
  );
  assert_eq!(
    serde_json::from_slice::<serde_json::Value>(&out).unwrap()["status"],
    "invalid-arguments"
  );
  out.clear();
  assert_eq!(
    run(
      &strings(&["--operation=inspect", "--target-json=spec", "--json"]),
      &Reader { text: None },
      &fs,
      &mut out,
      &mut err
    ),
    2
  );
  let value: serde_json::Value = serde_json::from_slice(&out).unwrap();
  assert_eq!(value["error"]["message"], "--target-dir is required");
  assert_eq!(fs.calls.get(), 0);
}

#[test]
fn invalid_spec_identifies_input_file_in_text_and_json() {
  let reader = Reader {
    text: Some(
      r#"{"version":1,"rules":[{"top_directory":"src/*","required":{"file":{"type":"file","resources":["index.ts"]}}}]}"#,
    ),
  };
  for json in [false, true] {
    let fs = FakeFs {
      calls: Cell::new(0),
      fail: false,
    };
    let mut args = strings(&[
      "--operation=inspect",
      "--target-json=rules.json",
      "--target-dir=target",
    ]);
    if json {
      args.push("--json".into());
    }
    let mut out = Vec::new();
    let mut err = Vec::new();
    assert_eq!(run(&args, &reader, &fs, &mut out, &mut err), 2);
    let message = if json {
      serde_json::from_slice::<serde_json::Value>(&out).unwrap()["error"]["message"]
        .as_str()
        .unwrap()
        .to_owned()
    } else {
      String::from_utf8(err).unwrap()
    };
    assert!(
      message.contains("rules.json: rules[0] (top_directory \"src/*\")"),
      "{message}"
    );
    assert!(message.contains("required.file.resources[0]"), "{message}");
    assert_eq!(fs.calls.get(), 0);
  }
}

#[test]
fn unlisted_file_is_reported_by_cli() {
  let reader = Reader {
    text: Some(
      r#"{"version":1,"rules":[{"top_directory":".","allowed":{"file":{"type":"file","resources":["index.ts","index.test.ts"]}}}]}"#,
    ),
  };
  let fs = FakeFs {
    calls: Cell::new(0),
    fail: false,
  };
  let args = strings(&[
    "--operation=inspect",
    "--target-json=spec",
    "--target-dir=target",
    "--json",
  ]);
  let mut out = Vec::new();
  let mut err = Vec::new();
  assert_eq!(run(&args, &reader, &fs, &mut out, &mut err), 1);
  let result: serde_json::Value = serde_json::from_slice(&out).unwrap();
  assert_eq!(result["violations"][0]["kind"], "not_allowed");
  assert_eq!(result["violations"][0]["path"], "bad");
  assert_eq!(result["violations"][0]["rule_type"], "allowed");
}
