use super::*;

fn strings(args: &[&str]) -> Vec<String> {
  args.iter().map(|s| s.to_string()).collect()
}

#[test]
fn parses_flags_and_values() {
  assert_eq!(
    parse(&strings(&[
      "--operation=inspect",
      "--target-json",
      "spec.json",
      "--target-dir=webui",
      "--json",
      "-v"
    ])),
    Ok(Args {
      target_json: "spec.json".into(),
      target_dir: "webui".into(),
      json: true,
      verbose: true
    })
  );
  assert!(
    parse(&strings(&[
      "--operation",
      "inspect",
      "--target-json=spec.json",
      "--target-dir",
      "webui",
      "--verbose"
    ]))
    .is_ok()
  );
}

#[test]
fn rejects_invalid_arguments() {
  assert_eq!(
    parse(&strings(&["--operation=inspect", "--target-json=x"])),
    Err("--target-dir is required".into())
  );
  for case in [
    vec![],
    vec!["--operation=inspect"],
    vec!["--operation=inspect", "--target-json=x"],
    vec!["--operation=inspect", "--target-json=x", "--target-dir="],
    vec![
      "--operation=inspect",
      "--target-json=x",
      "--target-dir=a",
      "--target-dir=b",
    ],
    vec!["--operation=other", "--target-json=x"],
    vec!["--operation", "--json"],
    vec!["--operation=inspect", "--target-json="],
    vec!["--operation=inspect", "--target-json=x", "--oops"],
    vec![
      "--operation=inspect",
      "--operation=inspect",
      "--target-json=x",
    ],
  ] {
    assert!(parse(&strings(&case)).is_err(), "{case:?}");
  }
}
