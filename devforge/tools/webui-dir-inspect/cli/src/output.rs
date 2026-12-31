use serde_json::json;

#[derive(Debug)]
pub struct Violation {
  pub kind: String,
  pub resource_type: String,
  pub path: String,
  pub pattern: String,
  pub rule_index: usize,
  pub top_directory: String,
  pub matched_directory: String,
  pub rule_type: String,
}

pub fn render(violations: &[Violation], json_output: bool) -> String {
  if json_output {
    let entries: Vec<_> = violations
      .iter()
      .map(|v| {
        json!({
          "kind": v.kind, "resource_type": v.resource_type, "path": v.path,
          "pattern": if v.rule_type == "allowed" { None } else { Some(&v.pattern) }, "rule_index": v.rule_index,
          "top_directory": v.top_directory, "matched_directory": v.matched_directory,
          "rule_type": v.rule_type
        })
      })
      .collect();
    return format!(
      "{}\n",
      json!({"status": if entries.is_empty() { "ok" } else { "violations" }, "violations": entries, "error": null})
    );
  }
  if violations.is_empty() {
    return "OK: no violations\n".to_string();
  }
  let mut result = format!("VIOLATIONS: {}\n", violations.len());
  for violation in violations {
    let pattern = if violation.rule_type == "allowed" {
      String::new()
    } else {
      format!(", pattern {:?}", violation.pattern)
    };
    result.push_str(&format!(
      "{} {} {} (rule {}, top_directory {:?}, directory {:?}, {}{})\n",
      violation.kind,
      violation.resource_type,
      violation.path,
      violation.rule_index,
      violation.top_directory,
      violation.matched_directory,
      violation.rule_type,
      pattern
    ));
  }
  result
}

pub fn error(status: &str, message: &str, json_output: bool) -> String {
  if json_output {
    format!(
      "{}\n",
      json!({"status": status, "violations": [], "error": {"message": message}})
    )
  } else {
    format!("{status}: {message}\n")
  }
}

#[cfg(test)]
#[path = "output_test.rs"]
mod tests;
