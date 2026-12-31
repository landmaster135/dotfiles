use glob::Pattern;
use serde_json::Value;
#[derive(Debug)]
pub struct Spec {
  pub(crate) rules: Vec<Rule>,
}
#[derive(Debug)]
pub(crate) struct Rule {
  pub(crate) top: String,
  pub(crate) required: [Vec<String>; 2],
  pub(crate) forbidden: [Vec<String>; 2],
  pub(crate) allowed: [Option<Vec<String>>; 2],
}
fn group(rule: &Value, name: &str) -> Result<[Vec<String>; 2], String> {
  let mut result = [Vec::new(), Vec::new()];
  let Some(v) = rule.get(name) else {
    return Ok(result);
  };
  let obj = v.as_object().ok_or(format!("{name} must be an object"))?;
  for (i, (one, many)) in [("file", "files"), ("directory", "directories")]
    .iter()
    .enumerate()
  {
    if name != "required" && obj.contains_key(*many) {
      return Err(format!("invalid {name}.{many}; use {name}.{one}"));
    }
    if obj.contains_key(*one) && obj.contains_key(*many) {
      return Err(format!("duplicate {name}.{one}"));
    }
    let Some(item) = obj.get(*one).or_else(|| obj.get(*many)) else {
      continue;
    };
    if item.get("type").and_then(Value::as_str) != Some(*one) {
      return Err(format!("invalid {name}.{one}.type"));
    }
    for value in item
      .get("resources")
      .and_then(Value::as_array)
      .ok_or(format!("invalid {name}.{one}.resources"))?
    {
      let text = value.as_str().ok_or("resource must be a string")?;
      if text.is_empty() || text.contains('/') || text.contains('\\') || text == ".." || text == "."
      {
        return Err(format!("invalid resource: {text}"));
      }
      Pattern::new(text).map_err(|e| e.to_string())?;
      result[i].push(text.to_owned());
    }
  }
  Ok(result)
}
pub fn parse_spec(input: &str) -> Result<Spec, String> {
  let value: Value = serde_json::from_str(input).map_err(|e| e.to_string())?;
  if value.get("version").and_then(Value::as_u64) != Some(1) {
    return Err("unsupported version".into());
  }
  let rules = value
    .get("rules")
    .and_then(Value::as_array)
    .ok_or("rules must be an array")?;
  let mut output = Vec::new();
  for (index, rule) in rules.iter().enumerate() {
    let top = rule
      .get("top_directory")
      .and_then(Value::as_str)
      .ok_or(format!("rule {index}: missing top_directory"))?;
    if top.is_empty()
      || top.starts_with('/')
      || top.contains('\\')
      || top.split('/').any(|p| p == ".." || p.is_empty())
    {
      return Err(format!("rule {index}: invalid top_directory"));
    }
    for part in top.split('/') {
      Pattern::new(part).map_err(|e| format!("rules[{index}].top_directory {top:?}: {e}"))?;
    }
    let context = |error| format!("rules[{index}] (top_directory {top:?}): {error}");
    let required = group(rule, "required").map_err(context)?;
    let allowed = group(rule, "allowed").map_err(context)?;
    let forbidden = group(rule, "forbidden").map_err(context)?;
    for i in 0..2 {
      let (singular, plural) = if i == 0 {
        ("file", "files")
      } else {
        ("directory", "directories")
      };
      let key = |group: &str, default_plural: bool| {
        if rule.get(group).and_then(|v| v.get(singular)).is_some() {
          singular
        } else if rule.get(group).and_then(|v| v.get(plural)).is_some() {
          plural
        } else {
          if default_plural { plural } else { singular }
        }
      };
      let is_allowed = |resource: &str| {
        allowed[i].iter().any(|pattern| {
          pattern == resource
            || Pattern::new(pattern)
              .expect("validated allowed pattern")
              .matches(resource)
        })
      };
      for (resource_index, p) in required[i].iter().enumerate() {
        if !is_allowed(p) {
          return Err(format!(
            "rules[{index}] (top_directory {top:?}): required.{}.resources[{resource_index}] = {p:?} does not match any pattern in allowed.{}.resources",
            key("required", false),
            key("allowed", false)
          ));
        }
      }
      for (resource_index, p) in forbidden[i].iter().enumerate() {
        if is_allowed(p) {
          return Err(format!(
            "rules[{index}] (top_directory {top:?}): forbidden.{}.resources[{resource_index}] = {p:?} matches a pattern in allowed.{}.resources",
            key("forbidden", false),
            key("allowed", false)
          ));
        }
      }
    }
    output.push(Rule {
      top: top.to_owned(),
      required,
      forbidden,
      allowed: std::array::from_fn(|i| {
        let singular = if i == 0 { "file" } else { "directory" };
        rule
          .get("allowed")
          .and_then(Value::as_object)
          .filter(|obj| obj.contains_key(singular))
          .map(|_| allowed[i].clone())
      }),
    });
  }
  Ok(Spec { rules: output })
}

#[cfg(test)]
#[path = "spec_test.rs"]
mod tests;
