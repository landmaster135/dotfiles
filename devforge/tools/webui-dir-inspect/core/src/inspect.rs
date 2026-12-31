use crate::{FileSystem, Kind, Spec};
use glob::Pattern;
#[derive(Debug)]
pub struct Violation {
  pub kind: &'static str,
  pub resource_type: &'static str,
  pub path: String,
  pub pattern: String,
  pub rule_index: usize,
  pub top_directory: String,
  pub matched_directory: String,
  pub rule_type: &'static str,
}
pub struct Report {
  pub violations: Vec<Violation>,
  pub rule_count: usize,
  pub directories: Vec<String>,
  pub checks: usize,
}
fn join(base: &str, name: &str) -> String {
  if base == "." {
    name.to_string()
  } else {
    format!("{base}/{name}")
  }
}
pub fn inspect(spec: &Spec, fs: &impl FileSystem) -> Result<Report, String> {
  let mut report = Report {
    violations: Vec::new(),
    rule_count: spec.rules.len(),
    directories: Vec::new(),
    checks: 0,
  };
  for (rule_index, rule) in spec.rules.iter().enumerate() {
    let mut dirs = vec![".".to_string()];
    for component in rule.top.split('/') {
      if component == "." {
        continue;
      }
      let pattern = Pattern::new(component).expect("validated pattern");
      let mut next = Vec::new();
      for dir in dirs {
        for entry in fs.list(&dir)? {
          if entry.kind == Kind::Directory && pattern.matches(&entry.name) {
            next.push(join(&dir, &entry.name));
          }
        }
      }
      next.sort();
      dirs = next;
    }
    for dir in dirs {
      report.directories.push(dir.clone());
      let mut entries = fs.list(&dir)?;
      entries.sort_by(|a, b| a.name.cmp(&b.name));
      for (i, allowed) in rule.allowed.iter().enumerate() {
        let Some(allowed) = allowed else { continue };
        let kind = if i == 0 { Kind::File } else { Kind::Directory };
        let resource_type = if i == 0 { "file" } else { "directory" };
        let patterns: Vec<_> = allowed
          .iter()
          .map(|p| Pattern::new(p).expect("validated pattern"))
          .collect();
        let forbidden: Vec<_> = rule.forbidden[i]
          .iter()
          .map(|p| Pattern::new(p).expect("validated pattern"))
          .collect();
        for entry in entries.iter().filter(|entry| entry.kind == kind) {
          report.checks += 1;
          if !patterns.iter().any(|p| p.matches(&entry.name))
            && !forbidden.iter().any(|p| p.matches(&entry.name))
          {
            report.violations.push(Violation {
              kind: "not_allowed",
              resource_type,
              path: join(&dir, &entry.name),
              pattern: String::new(),
              rule_index,
              top_directory: rule.top.clone(),
              matched_directory: dir.clone(),
              rule_type: "allowed",
            });
          }
        }
      }
      for (category, groups) in [("missing", &rule.required), ("forbidden", &rule.forbidden)] {
        for (i, patterns) in groups.iter().enumerate() {
          let kind = if i == 0 { Kind::File } else { Kind::Directory };
          let resource_type = if i == 0 { "file" } else { "directory" };
          for text in patterns {
            report.checks += 1;
            let pattern = Pattern::new(text).expect("validated pattern");
            let matches: Vec<_> = entries
              .iter()
              .filter(|e| e.kind == kind && pattern.matches(&e.name))
              .collect();
            if category == "missing" && matches.is_empty() {
              report.violations.push(Violation {
                kind: category,
                resource_type,
                path: join(&dir, text),
                pattern: text.clone(),
                rule_index,
                top_directory: rule.top.clone(),
                matched_directory: dir.clone(),
                rule_type: "required",
              });
            }
            if category == "forbidden" {
              for entry in matches {
                report.violations.push(Violation {
                  kind: category,
                  resource_type,
                  path: join(&dir, &entry.name),
                  pattern: text.clone(),
                  rule_index,
                  top_directory: rule.top.clone(),
                  matched_directory: dir.clone(),
                  rule_type: "forbidden",
                });
              }
            }
          }
        }
      }
    }
  }
  Ok(report)
}

#[cfg(test)]
#[path = "inspect_test.rs"]
mod tests;
