mod args;
mod fs_adapter;
mod output;

use std::io::{self, Write};
use std::path::Path;

use forge_infra_fs::{DirectoryReader, OsDirectoryReader};
use forge_infra_json_file::{OsTextReader, TextReader};
use fs_adapter::FsAdapter;
use webui_dir_inspect_core::{FileSystem, inspect, parse_spec};

fn run(
  args: &[String],
  reader: &impl TextReader,
  dir_reader: &impl DirectoryReader,
  out: &mut impl Write,
  err: &mut impl Write,
) -> i32 {
  let json_requested = args.iter().any(|arg| arg == "--json");
  let parsed = match args::parse(args) {
    Ok(value) => value,
    Err(message) => return write_error("invalid-arguments", &message, json_requested, 2, out, err),
  };
  let text = match reader.read_text(Path::new(&parsed.target_json)) {
    Ok(text) => text,
    Err(error) => {
      return write_error(
        "io-error",
        &format!("{}: {error}", parsed.target_json),
        parsed.json,
        3,
        out,
        err,
      );
    }
  };
  let spec = match parse_spec(&text) {
    Ok(spec) => spec,
    Err(message) => {
      return write_error(
        "invalid-spec",
        &format!("{}: {message}", parsed.target_json),
        parsed.json,
        2,
        out,
        err,
      );
    }
  };
  let fs = FsAdapter {
    root: parsed.target_dir.into(),
    reader: dir_reader,
  };
  if let Err(message) = fs.list(".") {
    return write_error("io-error", &message, parsed.json, 3, out, err);
  }
  let report = match inspect(&spec, &fs) {
    Ok(report) => report,
    Err(message) => return write_error("io-error", &message, parsed.json, 3, out, err),
  };
  if parsed.verbose {
    let _ = writeln!(err, "rules: {}", report.rule_count);
    for directory in &report.directories {
      let _ = writeln!(err, "directory: {directory}");
    }
    let _ = writeln!(err, "checks: {}", report.checks);
  }
  let violations: Vec<_> = report
    .violations
    .into_iter()
    .map(|v| output::Violation {
      kind: v.kind.into(),
      resource_type: v.resource_type.into(),
      path: v.path,
      pattern: v.pattern,
      rule_index: v.rule_index,
      top_directory: v.top_directory,
      matched_directory: v.matched_directory,
      rule_type: v.rule_type.into(),
    })
    .collect();
  let code = if violations.is_empty() { 0 } else { 1 };
  if write!(out, "{}", output::render(&violations, parsed.json)).is_err() {
    return 3;
  }
  code
}

fn write_error(
  status: &str,
  message: &str,
  json: bool,
  code: i32,
  out: &mut impl Write,
  err: &mut impl Write,
) -> i32 {
  let text = output::error(status, message, json);
  let _ = if json {
    write!(out, "{text}")
  } else {
    write!(err, "{text}")
  };
  code
}

fn main() {
  let args: Vec<_> = std::env::args().skip(1).collect();
  let dir_reader = OsDirectoryReader;
  let code = run(
    &args,
    &OsTextReader,
    &dir_reader,
    &mut io::stdout().lock(),
    &mut io::stderr().lock(),
  );
  std::process::exit(code);
}

#[cfg(test)]
#[path = "main_test.rs"]
mod tests;
