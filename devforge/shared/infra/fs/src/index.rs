use std::ffi::OsString;
use std::path::Path;
use std::{fs, io};

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum EntryKind {
  File,
  Directory,
  Symlink,
  Other,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct Entry {
  pub name: OsString,
  pub kind: EntryKind,
}

pub trait DirectoryReader {
  fn read_directory(&self, path: &Path) -> io::Result<Vec<Entry>>;
}

pub struct OsDirectoryReader;

impl DirectoryReader for OsDirectoryReader {
  fn read_directory(&self, path: &Path) -> io::Result<Vec<Entry>> {
    fs::read_dir(path)?
      .map(|result| {
        let entry = result?;
        let file_type = entry.file_type()?;
        let kind = classify(
          file_type.is_symlink(),
          file_type.is_file(),
          file_type.is_dir(),
        );
        Ok(Entry {
          name: entry.file_name(),
          kind,
        })
      })
      .collect()
  }
}

fn classify(symlink: bool, file: bool, directory: bool) -> EntryKind {
  if symlink {
    EntryKind::Symlink
  } else if file {
    EntryKind::File
  } else if directory {
    EntryKind::Directory
  } else {
    EntryKind::Other
  }
}

pub fn read_directory(path: &Path) -> io::Result<Vec<Entry>> {
  OsDirectoryReader.read_directory(path)
}

#[cfg(test)]
#[path = "index_test.rs"]
mod tests;
