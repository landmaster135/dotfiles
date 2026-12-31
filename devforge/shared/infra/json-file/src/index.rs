use std::io::Read;
use std::path::Path;
use std::{fs, io};

pub trait TextReader {
  fn read_text(&self, path: &Path) -> io::Result<String>;
}

pub struct OsTextReader;

impl TextReader for OsTextReader {
  fn read_text(&self, path: &Path) -> io::Result<String> {
    read_from(fs::File::open(path)?)
  }
}

fn read_from(mut input: impl Read) -> io::Result<String> {
  let mut text = String::new();
  input.read_to_string(&mut text)?;
  Ok(text)
}

pub fn read_text(path: &Path) -> io::Result<String> {
  OsTextReader.read_text(path)
}

#[cfg(test)]
#[path = "index_test.rs"]
mod tests;
