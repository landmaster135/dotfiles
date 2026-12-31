#[derive(Debug, PartialEq)]
pub struct Args {
  pub target_json: String,
  pub target_dir: String,
  pub json: bool,
  pub verbose: bool,
}

pub fn parse(args: &[String]) -> Result<Args, String> {
  let mut operation = None;
  let mut target_json = None;
  let mut target_dir = None;
  let mut json = false;
  let mut verbose = false;
  let mut index = 0;
  while index < args.len() {
    let arg = &args[index];
    let (key, inline) = match arg.split_once('=') {
      Some((key, value)) => (key, Some(value)),
      None => (arg.as_str(), None),
    };
    match key {
      "--operation" | "--target-json" | "--target-dir" => {
        let value = match inline {
          Some(value) if !value.is_empty() => value.to_string(),
          Some(_) => return Err(format!("{key} requires a value")),
          None => {
            index += 1;
            args
              .get(index)
              .filter(|value| !value.starts_with('-'))
              .cloned()
              .ok_or_else(|| format!("{key} requires a value"))?
          }
        };
        let slot = match key {
          "--operation" => &mut operation,
          "--target-json" => &mut target_json,
          _ => &mut target_dir,
        };
        if slot.replace(value).is_some() {
          return Err(format!("{key} specified more than once"));
        }
      }
      "--json" if inline.is_none() => json = true,
      "--verbose" | "-v" if inline.is_none() => verbose = true,
      _ => return Err(format!("unknown argument: {arg}")),
    }
    index += 1;
  }
  match operation.as_deref() {
    Some("inspect") => {}
    Some(value) => return Err(format!("unsupported operation: {value}")),
    None => return Err("--operation is required".into()),
  }
  let target_json = target_json.ok_or_else(|| "--target-json is required".to_string())?;
  let target_dir = target_dir.ok_or_else(|| "--target-dir is required".to_string())?;
  Ok(Args {
    target_json,
    target_dir,
    json,
    verbose,
  })
}

#[cfg(test)]
#[path = "args_test.rs"]
mod tests;
